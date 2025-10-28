package portforwards

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"k8s.io/apimachinery/pkg/util/yaml"
)

const (
	jsonType = "json"
	yamlType = "yaml"
	ymlType  = "yml"
)

type Configs []config

type config struct {
	Alias       string `json:"alias,omitempty" yaml:"alias"`
	KubeContext string `json:"context,omitempty" yaml:"context"`
	Namespace   string `json:"namespace,omitempty" yaml:"namespace"`
	Labels      []struct {
		Key   string `json:"key,omitempty" yaml:"key"`
		Value string `json:"value,omitempty" yaml:"value"`
	} `json:"labels,omitempty" yaml:"labels"`
	labelSelector string
	Ports         []struct {
		Local string `json:"local,omitempty" yaml:"local"`
		Pod   string `json:"pod,omitempty" yaml:"pod"`
	} `json:"ports,omitempty" yaml:"ports"`
}

func New() *Configs {
	c := make(Configs, 0)
	return &c
}

func (c *Configs) ReadFromFile(path string) error {
	s := strings.Split(path, ".")
	ftype := s[len(s)-1]
	f, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	switch ftype {
	case jsonType:
		err = json.Unmarshal(f, &c)
		if err != nil {
			return err
		}
	case yamlType, ymlType:
		err = yaml.Unmarshal(f, &c)
		if err != nil {
			return err
		}
	default:
		return fmt.Errorf("file type not supported: %s", ftype)
	}
	tmpPorts := make(map[string]bool, 0)
	for i := range *c {
		for _, p := range (*c)[i].Ports {
			if _, ok := tmpPorts[p.Local]; ok {
				return fmt.Errorf("Duplicated local port on config file, check services with port: %s", p)
			} else {
				tmpPorts[p.Local] = true
			}
		}
		(*c)[i].buildLabelSelector()
	}
	return nil
}

func (c *Configs) GetContexts() []string {
	x := make([]string, 0)
	for _, v := range *c {
		x = append(x, v.KubeContext)
	}
	return x
}

func (c *config) buildLabelSelector() {
	c.labelSelector = ""
	for _, v := range c.Labels {
		c.labelSelector += fmt.Sprintf(`%s=%s,`, v.Key, v.Value)
	}
	c.labelSelector = c.labelSelector[:len(c.labelSelector)-1]
}

func (c *config) GetLabelSelector() string {
	return c.labelSelector
}
