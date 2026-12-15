package main

import (
	"fmt"
	"strings"
)

const (
	defaultMQTTPort       = 1883
	defaultMQTTClientID   = "otelcol-ha"
	defaultFileExportPath = "/share/otelcol/telemetry.json"
	defaultPromEndpoint   = "0.0.0.0:8889"
	defaultSNMPPort       = 161
	defaultSNMPCommunity  = "public"
	defaultSNMPInterval   = "30s"
)

// Config is the generated middle layer.
type Config struct {
	Receivers  map[string]any `yaml:"receivers"`
	Processors map[string]any `yaml:"processors"`
	Exporters  map[string]any `yaml:"exporters"`
	Extensions map[string]any `yaml:"extensions"`
	Service    Service        `yaml:"service"`
}

type Service struct {
	Extensions []string            `yaml:"extensions,flow"`
	Pipelines  map[string]Pipeline `yaml:"pipelines"`
	Telemetry  *Telemetry          `yaml:"telemetry,omitempty"`
}

type Telemetry struct {
	Metrics TelemetryMetrics `yaml:"metrics"`
}

type TelemetryMetrics struct {
	Readers []TelemetryReader `yaml:"readers"`
}

type TelemetryReader struct {
	Pull TelemetryPull `yaml:"pull"`
}

type TelemetryPull struct {
	Exporter TelemetryExporter `yaml:"exporter"`
}

type TelemetryExporter struct {
	Prometheus TelemetryPrometheus `yaml:"prometheus"`
}

type TelemetryPrometheus struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

type Pipeline struct {
	Receivers  []string `yaml:"receivers,flow"`
	Processors []string `yaml:"processors,flow"`
	Exporters  []string `yaml:"exporters,flow"`
}

type endpointHolder struct {
	Endpoint string `yaml:"endpoint"`
}

type otlpReceiver struct {
	Protocols otlpProtocols `yaml:"protocols"`
}

type otlpProtocols struct {
	GRPC endpointHolder `yaml:"grpc"`
	HTTP endpointHolder `yaml:"http"`
}

type mqttReceiver struct {
	Broker   string   `yaml:"broker"`
	Port     int      `yaml:"port"`
	QoS      int      `yaml:"qos"`
	ClientID string   `yaml:"client_id"`
	TLS      bool     `yaml:"tls"`
	Username string   `yaml:"username,omitempty"`
	Password string   `yaml:"password,omitempty"`
	Topics   []string `yaml:"topics"`
}

type snmpReceiver struct {
	Endpoint           string `yaml:"endpoint"`
	CollectionInterval string `yaml:"collection_interval,omitempty"`
}

type memoryLimiter struct {
	CheckInterval        string `yaml:"check_interval"`
	LimitPercentage      int    `yaml:"limit_percentage"`
	SpikeLimitPercentage int    `yaml:"spike_limit_percentage"`
}

type batchProcessor struct {
	Timeout       string `yaml:"timeout,omitempty"`
	SendBatchSize *int   `yaml:"send_batch_size,omitempty"`
	SendBatchMax  *int   `yaml:"send_batch_max_size,omitempty"`
}

type otlpExporter struct {
	Endpoint string            `yaml:"endpoint"`
	Headers  map[string]string `yaml:"headers,omitempty"`
}

type prometheusExporter struct {
	Endpoint string `yaml:"endpoint"`
}

type fileExporter struct {
	Path string `yaml:"path"`
}

type clickhouseExporter struct {
	Endpoint string `yaml:"endpoint"`
	Database string `yaml:"database,omitempty"`
	Username string `yaml:"username,omitempty"`
	Password string `yaml:"password,omitempty"`
	TTL      string `yaml:"ttl,omitempty"`
	Timeout  string `yaml:"timeout,omitempty"`
}

type debugExporter struct {
	Verbosity string `yaml:"verbosity"`
}

func buildConfig(o *Options) (*Config, []string) {
	var warnings []string

	receivers := map[string]any{
		"otlp": otlpReceiver{Protocols: otlpProtocols{
			GRPC: endpointHolder{Endpoint: "0.0.0.0:4317"},
			HTTP: endpointHolder{Endpoint: "0.0.0.0:4318"},
		}},
	}

	mqttEnabled := false
	mqttSignal := "metrics"
	if o.MQTT != nil && o.MQTT.Broker != "" {
		mqttEnabled = true
		m := o.MQTT
		if m.Signal == "logs" {
			mqttSignal = "logs"
		}
		port := defaultMQTTPort
		if m.Port != nil && *m.Port > 0 {
			port = *m.Port
		}
		qos := 0
		if m.QoS != nil && *m.QoS >= 0 && *m.QoS <= 2 {
			qos = *m.QoS
		}
		clientID := m.ClientID
		if clientID == "" {
			clientID = defaultMQTTClientID
		}
		topics := make([]string, 0, len(m.Topics))
		for _, t := range m.Topics {
			if t != "" {
				topics = append(topics, t)
			}
		}
		receivers["mqtt"] = mqttReceiver{
			Broker:   m.Broker,
			Port:     port,
			QoS:      qos,
			ClientID: clientID,
			TLS:      m.TLS,
			Username: m.Username,
			Password: m.Password,
			Topics:   topics,
		}
		warnings = append(warnings, fmt.Sprintf("MQTT receiver enabled for broker %s", m.Broker))
	} else {
		warnings = append(warnings, "MQTT receiver disabled (no broker configured)")
	}

	snmpEnabled := false
	if o.SNMP != nil && o.SNMP.Enabled {
		snmpEnabled = true
		s := o.SNMP
		host := s.Host
		if host == "" {
			host = "192.168.1.1"
		}
		port := defaultSNMPPort
		if s.Port != nil && *s.Port > 0 {
			port = *s.Port
		}
		community := s.Community
		if community == "" {
			community = defaultSNMPCommunity
		}
		interval := s.Interval
		if interval == "" {
			interval = defaultSNMPInterval
		}
		receivers["snmp"] = snmpReceiver{
			Endpoint:           fmt.Sprintf("udp://%s:%d", host, port),
			CollectionInterval: interval,
		}
		warnings = append(warnings, fmt.Sprintf("SNMP receiver enabled for %s:%d (community=%s)", host, port, community))
	} else {
		warnings = append(warnings, "SNMP receiver disabled")
	}

	processors := map[string]any{
		"memory_limiter": memoryLimiter{
			CheckInterval:        "5s",
			LimitPercentage:      80,
			SpikeLimitPercentage: 25,
		},
		"batch": buildBatch(o.Processors.Batch),
	}

	exporters := map[string]any{}
	var signalExporters, metricExporters []string

	addDebug := func(name string) {
		exporters[name] = debugExporter{Verbosity: "basic"}
		signalExporters = appendUnique(signalExporters, name)
		metricExporters = appendUnique(metricExporters, name)
	}

	if len(o.Exporters) == 0 {
		addDebug("debug")
	} else {
		for i, e := range o.Exporters {
			name := fmt.Sprintf("%s/%d", e.Type, i)
			switch e.Type {
			case "otlp", "otlphttp":
				if e.Endpoint == "" {
					warnings = append(warnings, fmt.Sprintf("Exporter %s has no endpoint; skipping.", name))
					continue
				}
				exporters[name] = otlpExporter{Endpoint: e.Endpoint, Headers: parseHeaders(e.Headers)}
				signalExporters = append(signalExporters, name)
				metricExporters = append(metricExporters, name)
			case "prometheus":
				ep := e.Endpoint
				if ep == "" {
					ep = defaultPromEndpoint
				}
				exporters[name] = prometheusExporter{Endpoint: ep}
				metricExporters = append(metricExporters, name)
			case "file":
				ep := e.Endpoint
				if ep == "" {
					ep = defaultFileExportPath
				}
				exporters[name] = fileExporter{Path: ep}
				signalExporters = append(signalExporters, name)
				metricExporters = append(metricExporters, name)
			case "clickhouse":
				if e.Endpoint == "" {
					warnings = append(warnings, fmt.Sprintf("Exporter %s has no endpoint; skipping.", name))
					continue
				}
				exporters[name] = clickhouseExporter{
					Endpoint: e.Endpoint,
					Database: e.Database,
					Username: e.Username,
					Password: e.Password,
					TTL:      e.TTL,
					Timeout:  e.Timeout,
				}
				signalExporters = append(signalExporters, name)
				metricExporters = append(metricExporters, name)
			case "debug":
				exporters[name] = debugExporter{Verbosity: "basic"}
				signalExporters = append(signalExporters, name)
				metricExporters = append(metricExporters, name)
			default:
				warnings = append(warnings, fmt.Sprintf("Unknown exporter type '%s'; skipping.", e.Type))
			}
		}
	}

	if len(signalExporters) == 0 && len(metricExporters) == 0 {
		warnings = append(warnings, "No valid exporters configured; falling back to debug.")
		addDebug("debug")
	}

	if mqttEnabled && mqttSignal == "logs" && len(signalExporters) == 0 {
		warnings = append(warnings, "MQTT signal is 'logs' but no logs-capable exporter is configured; adding debug.")
		addDebug("debug")
	}

	extensions := map[string]any{
		"health_check": endpointHolder{Endpoint: "0.0.0.0:13133"},
		"pprof":        endpointHolder{Endpoint: "127.0.0.1:1777"},
		"zpages":       endpointHolder{Endpoint: "127.0.0.1:55679"},
	}

	pipelines := map[string]Pipeline{}
	if len(signalExporters) > 0 {
		pipelines["traces"] = Pipeline{
			Receivers:  []string{"otlp"},
			Processors: []string{"memory_limiter", "batch"},
			Exporters:  signalExporters,
		}
		logsReceivers := []string{"otlp"}
		if mqttEnabled && mqttSignal == "logs" {
			logsReceivers = []string{"otlp", "mqtt"}
		}
		pipelines["logs"] = Pipeline{
			Receivers:  logsReceivers,
			Processors: []string{"memory_limiter", "batch"},
			Exporters:  signalExporters,
		}
	}
	if len(metricExporters) > 0 {
		metricsReceivers := []string{"otlp"}
		if mqttEnabled && mqttSignal == "metrics" {
			metricsReceivers = append(metricsReceivers, "mqtt")
		}
		if snmpEnabled {
			metricsReceivers = append(metricsReceivers, "snmp")
		}
		pipelines["metrics"] = Pipeline{
			Receivers:  metricsReceivers,
			Processors: []string{"memory_limiter", "batch"},
			Exporters:  metricExporters,
		}
	}

	return &Config{
		Receivers:  receivers,
		Processors: processors,
		Exporters:  exporters,
		Extensions: extensions,
		Service: Service{
			Extensions: []string{"health_check", "pprof", "zpages"},
			Pipelines:  pipelines,
			Telemetry: &Telemetry{
				Metrics: TelemetryMetrics{
					Readers: []TelemetryReader{
						{
							Pull: TelemetryPull{
								Exporter: TelemetryExporter{
									Prometheus: TelemetryPrometheus{
										Host: "0.0.0.0",
										Port: 8888,
									},
								},
							},
						},
					},
				},
			},
		},
	}, warnings
}

func buildBatch(b *BatchOpt) batchProcessor {
	if b == nil {
		return batchProcessor{}
	}
	return batchProcessor{
		Timeout:       b.Timeout,
		SendBatchSize: b.SendBatchSize,
		SendBatchMax:  b.SendBatchMax,
	}
}

func parseHeaders(hs []string) map[string]string {
	m := make(map[string]string, len(hs))
	for _, h := range hs {
		k, v, found := strings.Cut(h, "=")
		if !found || k == "" {
			continue
		}
		m[k] = v
	}
	if len(m) == 0 {
		return nil
	}
	return m
}

func appendUnique(s []string, v string) []string {
	for _, x := range s {
		if x == v {
			return s
		}
	}
	return append(s, v)
}