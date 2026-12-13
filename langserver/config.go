package langserver

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"

	"gopkg.in/yaml.v3"
)

// LoadConfig load configuration from file
func LoadConfig(yamlfile string) (*Config, error) {
	var config = Config{
		ProvideDefinition: true, // Enabled by default.
		Commands:          &[]Command{},
		Languages:         &map[string][]Language{},
		RootMarkers:       &[]string{},
	}
	var config1 Config1

	f, err := os.Open(yamlfile)
	if err != nil {
		log.Println("efm-langserver: no configuration file")
		config.Filename = yamlfile
		return &config, nil
	}
	defer f.Close()

	err = yaml.NewDecoder(f).Decode(&config1)
	if errors.Is(err, io.EOF) {
		// Empty config file behaves like a missing one: defaults.
		config.Filename = yamlfile
		return &config, nil
	}
	if err != nil || config1.Version == 2 {
		f, err = os.Open(yamlfile)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		err = yaml.NewDecoder(f).Decode(&config)
		if err != nil {
			return nil, fmt.Errorf("can not read configuration: %v", err)
		}
	} else {
		config.Version = config1.Version
		config.Commands = &config1.Commands
		config.Logger = config1.Logger
		languages := make(map[string][]Language)
		for k, v := range config1.Languages {
			languages[k] = []Language{v}
		}
		config.Languages = &languages
	}
	config.Filename = yamlfile
	// YAML nulls (``commands:`` with no value) decode the pointer fields to
	// nil; restore the defaults so callers can dereference safely.
	if config.Commands == nil {
		config.Commands = &[]Command{}
	}
	if config.Languages == nil {
		config.Languages = &map[string][]Language{}
	}
	if config.RootMarkers == nil {
		config.RootMarkers = &[]string{}
	}
	for _, v := range *config.Languages {
		for i := range v {
			if v[i].HoverChars == "" {
				v[i].HoverChars = "_"
			}
			// Initialize passthrough server configs with defaults if needed
			if v[i].Passthrough != nil && v[i].Passthrough.Command != "" {
				if v[i].Passthrough.Args == nil {
					v[i].Passthrough.Args = []string{}
				}
			}
		}
	}
	return &config, nil
}
