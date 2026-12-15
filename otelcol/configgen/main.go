package main

import (
	"fmt"
	"io"
	"os"

	"gopkg.in/yaml.v3"
)

const (
	defaultOptionsPath     = "/data/options.json"
	defaultExtraConfigPath = "/share/otelcol/extra_config.yaml"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "otelcol-config:", err)
		os.Exit(1)
	}
}

// run reads options from args[0] (default /data/options.json), merges the
// optional extra_config.yaml from /share/otelcol/, writes the generated YAML
// to stdout and warnings to stderr. Any error is fatal: the collector must not
// start without a config.
func run(args []string, stdout, stderr io.Writer) error {
	path := defaultOptionsPath
	if len(args) > 0 && args[0] != "" {
		path = args[0]
	}

	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	opts, err := decodeOptions(f)
	if err != nil {
		return err
	}

	cfg, warnings := buildConfig(opts)
	for _, w := range warnings {
		fmt.Fprintln(stderr, w)
	}

	// Fusionar extra_config.yaml si existe
	extraPath := defaultExtraConfigPath
	if data, err := os.ReadFile(extraPath); err == nil {
		var extra map[string]any
		if err := yaml.Unmarshal(data, &extra); err != nil {
			return fmt.Errorf("parsing %s: %w", extraPath, err)
		}
		// Convertir cfg a map para fusionar
		cfgMap := map[string]any{}
		b, err := yaml.Marshal(cfg)
		if err != nil {
			return fmt.Errorf("marshaling cfg for merge: %w", err)
		}
		if err := yaml.Unmarshal(b, &cfgMap); err != nil {
			return fmt.Errorf("unmarshaling cfg for merge: %w", err)
		}
		mergeMap(cfgMap, extra)
		// Volver a convertir cfgMap a Config
		b, err = yaml.Marshal(cfgMap)
		if err != nil {
			return fmt.Errorf("marshaling merged cfg: %w", err)
		}
		if err := yaml.Unmarshal(b, cfg); err != nil {
			return fmt.Errorf("unmarshaling merged cfg: %w", err)
		}
		fmt.Fprintf(stderr, "extra_config merged from %s\n", extraPath)
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("reading %s: %w", extraPath, err)
	}

	out, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("marshaling config: %w", err)
	}
	_, err = stdout.Write(out)
	return err
}

// mergeMap fusiona src en dst de forma recursiva. Las claves de src
// sobrescriben las de dst si son valores simples; si son mapas, se fusionan.
func mergeMap(dst, src map[string]any) {
	for k, v := range src {
		if sv, ok := v.(map[string]any); ok {
			if dv, ok := dst[k].(map[string]any); ok {
				mergeMap(dv, sv)
				continue
			}
		}
		dst[k] = v
	}
}
