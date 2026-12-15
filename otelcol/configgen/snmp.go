package main

import (
	"fmt"
	"strings"
)

const (
	defaultSNMPPort      = 161
	defaultSNMPCommunity = "public"
	defaultSNMPInterval  = "30s"

	snmpProfileASUS      = "asus"
	snmpProfileTPLinkPoE = "tplink_poe"

	// Attribute names shared by every profile.
	snmpAttrDevice    = "device"
	snmpAttrInterface = "interface_name"
	snmpAttrPoEPort   = "poe_port"

	// SNMPv2-MIB / IF-MIB.
	oidSysUpTime     = "1.3.6.1.2.1.1.3.0"
	oidIfDescr       = "1.3.6.1.2.1.2.2.1.2"
	oidIfOperStatus  = "1.3.6.1.2.1.2.2.1.8"
	oidIfInErrors    = "1.3.6.1.2.1.2.2.1.14"
	oidIfOutErrors   = "1.3.6.1.2.1.2.2.1.20"
	oidIfHCInOctets  = "1.3.6.1.2.1.31.1.1.1.6"
	oidIfHCOutOctets = "1.3.6.1.2.1.31.1.1.1.10"
	oidIfHighSpeed   = "1.3.6.1.2.1.31.1.1.1.15"

	// TPLINK-POWER-OVER-ETHERNET-MIB (T1500G-10MPS and other JetStream PoE
	// switches).
	oidPoEConsumption = "1.3.6.1.4.1.11863.6.56.1.1.1.3.0"
	oidPoERemaining   = "1.3.6.1.4.1.11863.6.56.1.1.1.4.0"
	oidPoEPortIndex   = "1.3.6.1.4.1.11863.6.56.1.1.2.1.1.1"
	oidPoEPortPower   = "1.3.6.1.4.1.11863.6.56.1.1.2.1.1.7"
	oidPoEPortCurrent = "1.3.6.1.4.1.11863.6.56.1.1.2.1.1.8"
	oidPoEPortVoltage = "1.3.6.1.4.1.11863.6.56.1.1.2.1.1.9"
	oidPoEPortStatus  = "1.3.6.1.4.1.11863.6.56.1.1.2.1.1.11"
)

type snmpReceiver struct {
	CollectionInterval string                   `yaml:"collection_interval"`
	Endpoint           string                   `yaml:"endpoint"`
	Version            string                   `yaml:"version"`
	Community          string                   `yaml:"community"`
	Attributes         map[string]snmpAttribute `yaml:"attributes"`
	Metrics            map[string]snmpMetric    `yaml:"metrics"`
}

type snmpAttribute struct {
	OID  string   `yaml:"oid,omitempty"`
	Enum []string `yaml:"enum,omitempty,flow"`
}

type snmpMetric struct {
	Unit       string     `yaml:"unit"`
	Gauge      *snmpGauge `yaml:"gauge,omitempty"`
	Sum        *snmpSum   `yaml:"sum,omitempty"`
	ScalarOIDs []snmpOID  `yaml:"scalar_oids,omitempty"`
	ColumnOIDs []snmpOID  `yaml:"column_oids,omitempty"`
}

type snmpGauge struct {
	ValueType string `yaml:"value_type"`
}

type snmpSum struct {
	Aggregation string `yaml:"aggregation"`
	Monotonic   bool   `yaml:"monotonic"`
	ValueType   string `yaml:"value_type"`
}

type snmpOID struct {
	OID        string        `yaml:"oid"`
	Attributes []snmpAttrRef `yaml:"attributes"`
}

type snmpAttrRef struct {
	Name  string `yaml:"name"`
	Value string `yaml:"value,omitempty"`
}

// buildSNMP renders one receiver per configured device and returns the receiver
// names in configuration order. Devices without a host are skipped.
func buildSNMP(devices []SNMPDeviceOpt) (map[string]snmpReceiver, []string, []string) {
	receivers := map[string]snmpReceiver{}
	var names, warnings []string

	for i, d := range devices {
		host := strings.TrimSpace(d.Host)
		if host == "" {
			warnings = append(warnings, fmt.Sprintf("SNMP device #%d has no host; skipping.", i+1))
			continue
		}
		device := strings.TrimSpace(d.Name)
		if device == "" {
			device = host
		}
		profile := d.Profile
		if profile == "" {
			profile = snmpProfileASUS
		}
		if profile != snmpProfileASUS && profile != snmpProfileTPLinkPoE {
			warnings = append(warnings, fmt.Sprintf("SNMP device '%s' has unknown profile '%s'; skipping.", device, profile))
			continue
		}
		port := defaultSNMPPort
		if d.Port != nil && *d.Port > 0 {
			port = *d.Port
		}
		community := d.Community
		if community == "" {
			community = defaultSNMPCommunity
		}
		interval := d.Interval
		if interval == "" {
			interval = defaultSNMPInterval
		}

		// Two devices may share a name; receiver names must stay unique.
		base := "snmp/" + componentID(device)
		name := base
		for n := 2; ; n++ {
			if _, taken := receivers[name]; !taken {
				break
			}
			name = fmt.Sprintf("%s_%d", base, n)
		}

		receivers[name] = newSNMPReceiver(device, profile, fmt.Sprintf("udp://%s:%d", host, port), community, interval)
		names = append(names, name)
		// The community is a credential: never log it.
		warnings = append(warnings, fmt.Sprintf("SNMP receiver %s enabled for %s:%d (profile %s)", name, host, port, profile))
	}

	if len(names) == 0 {
		warnings = append(warnings, "SNMP receiver disabled (no devices configured)")
	}
	return receivers, names, warnings
}

func newSNMPReceiver(device, profile, endpoint, community, interval string) snmpReceiver {
	// The collector expands $ in its config, so literal ones must be doubled.
	device = escapeDollar(device)

	// A single-value enum is how the receiver attaches a constant attribute.
	deviceRef := snmpAttrRef{Name: snmpAttrDevice, Value: device}
	scalar := func(unit, oid string) snmpMetric {
		return snmpMetric{
			Unit:       unit,
			Gauge:      &snmpGauge{ValueType: "int"},
			ScalarOIDs: []snmpOID{{OID: oid, Attributes: []snmpAttrRef{deviceRef}}},
		}
	}
	column := func(unit, oid, indexAttr string) snmpMetric {
		return snmpMetric{
			Unit:       unit,
			Gauge:      &snmpGauge{ValueType: "int"},
			ColumnOIDs: []snmpOID{{OID: oid, Attributes: []snmpAttrRef{deviceRef, {Name: indexAttr}}}},
		}
	}
	counter := func(unit, oid string) snmpMetric {
		m := column(unit, oid, snmpAttrInterface)
		m.Gauge = nil
		m.Sum = &snmpSum{Aggregation: "cumulative", Monotonic: true, ValueType: "int"}
		return m
	}

	r := snmpReceiver{
		CollectionInterval: interval,
		Endpoint:           endpoint,
		Version:            "v2c",
		Community:          escapeDollar(community),
		Attributes: map[string]snmpAttribute{
			snmpAttrDevice:    {Enum: []string{device}},
			snmpAttrInterface: {OID: oidIfDescr},
		},
		// 64-bit (HC) octet counters: the 32-bit ones wrap every ~34 s on a
		// saturated gigabit port, which is close to the default interval.
		Metrics: map[string]snmpMetric{
			"snmp.system.uptime":       scalar("cs", oidSysUpTime),
			"snmp.interface.rx.bytes":  counter("By", oidIfHCInOctets),
			"snmp.interface.tx.bytes":  counter("By", oidIfHCOutOctets),
			"snmp.interface.rx.errors": counter("{errors}", oidIfInErrors),
			"snmp.interface.tx.errors": counter("{errors}", oidIfOutErrors),
			"snmp.interface.status":    column("1", oidIfOperStatus, snmpAttrInterface),
			"snmp.interface.speed":     column("Mbit/s", oidIfHighSpeed, snmpAttrInterface),
		},
	}

	if profile == snmpProfileTPLinkPoE {
		r.Attributes[snmpAttrPoEPort] = snmpAttribute{OID: oidPoEPortIndex}
		r.Metrics["snmp.poe.consumption"] = scalar("0.1W", oidPoEConsumption)
		r.Metrics["snmp.poe.remaining"] = scalar("0.1W", oidPoERemaining)
		r.Metrics["snmp.poe.port.power"] = column("0.1W", oidPoEPortPower, snmpAttrPoEPort)
		r.Metrics["snmp.poe.port.current"] = column("mA", oidPoEPortCurrent, snmpAttrPoEPort)
		r.Metrics["snmp.poe.port.voltage"] = column("0.1V", oidPoEPortVoltage, snmpAttrPoEPort)
		r.Metrics["snmp.poe.port.status"] = column("1", oidPoEPortStatus, snmpAttrPoEPort)
	}
	return r
}

func escapeDollar(s string) string { return strings.ReplaceAll(s, "$", "$$") }

// componentID turns a free-text device name into a valid collector component
// name suffix.
func componentID(s string) string {
	id := strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-', r == '_', r == '.':
			return r
		case r >= 'A' && r <= 'Z':
			return r + ('a' - 'A')
		}
		return '_'
	}, s)
	return id
}
