package internal

import (
	"os"

	"github.com/RPW-11/cli-task-runner/internal/graph"
	"gopkg.in/yaml.v3"
)

type TaskDef struct {
	Cmd  string   `yaml:"cmd"`
	Deps []string `yaml:"deps"`
}

type Config struct {
	Tasks map[string]*TaskDef `yaml:"tasks"`
}

func (c *Config) BuildGraph() (*graph.Graph, error) {
	g := graph.NewGraph()
	for k, t := range c.Tasks {
		g.AddNode(k, t.Cmd)
	}

	for k, t := range c.Tasks {
		for _, dep := range t.Deps {
			if err := g.AddEdge(k, dep); err != nil {
				return nil, err
			}
		}
	}

	return g, nil
}

func ParseConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
