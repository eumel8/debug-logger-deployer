package main

import (
	"gopkg.in/yaml.v2"
	"io/ioutil"
)

type Config struct {
	Metadata struct {
		Name      string `yaml:"name"`
		Namespace string `yaml:"namespace"`
	} `yaml:"metadata"`
	Service struct {
		Port       int32  `yaml:"port"`
		TargetPort string `yaml:"targetPort"`
	} `yaml:"service"`
	Deployment struct {
		Image string `yaml:"image"`
		Args  []string `yaml:"args"`
	} `yaml:"deployment"`
	ClusterOutput struct {
		Endpoint string `yaml:"endpoint"`
	} `yaml:"clusterOutput"`
	ClusterFlow struct {
		Namespaces []string `yaml:"namespaces"`
	} `yaml:"clusterFlow"`
}

func LoadConfig(filename string) (*Config, error) {
	data, err := ioutil.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var config Config
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		return nil, err
	}

	return &config, nil
}