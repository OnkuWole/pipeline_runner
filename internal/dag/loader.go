package dag

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// LoadFromYAML loads a DAG from a YAML file
func LoadFromYAML(filepath string) (*DAG, error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	var d DAG
	if err := yaml.Unmarshal(data, &d); err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %w", err)
	}

	// Initialize dependencies map if nil
	if d.Dependencies == nil {
		d.Dependencies = make(map[string][]string)
	}

	return &d, nil
}

// SaveToYAML saves a DAG to a YAML file
func SaveToYAML(d *DAG, filepath string) error {
	data, err := yaml.Marshal(d)
	if err != nil {
		return fmt.Errorf("failed to marshal YAML: %w", err)
	}

	if err := os.WriteFile(filepath, data, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

