package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Workflow struct {
	Name        string       `yaml:"name"`
	Trigger     string       `yaml:"trigger"`
	Nodes       []Node       `yaml:"nodes"`
	Connections []Connection `yaml:"connections"`
}

type Node struct {
	ID     string                 `yaml:"id"`
	Type   string                 `yaml:"type"`
	Params map[string]interface{} `yaml:"params"`
}

type Connection struct {
	From string `yaml:"from"`
	To   string `yaml:"to"`
}

func LoadConfig(filename string) (*Workflow, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var workflow Workflow
	err = yaml.Unmarshal(data, &workflow)
	if err != nil {
		return nil, err
	}

	return &workflow, nil
}
