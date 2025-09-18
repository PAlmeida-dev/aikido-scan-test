package main

import (
	"log"
	"os"

	yaml "gopkg.in/yaml.v3"
)

type Cfg struct {
	Server struct {
		ListenHTTP   string `yaml:"listen_http"`
		Iface        string `yaml:"iface"`
		XAddrBase    string `yaml:"xaddr_base"`
		Manufacturer string `yaml:"manufacturer"`
		Model        string `yaml:"model"`
		Firmware     string `yaml:"firmware"`
	} `yaml:"server"`
	Devices []Device `yaml:"devices"`
}

type Device struct {
	ID       string    `yaml:"id"`
	Name     string    `yaml:"name"`
	Serial   string    `yaml:"serial"`
	BasePath string    `yaml:"base_path"`
	Profiles []Profile `yaml:"profiles"`
}

type Profile struct {
	Token string `yaml:"token"`
	Name  string `yaml:"name"`
	RTSP  string `yaml:"rtsp"`
}

func mustLoadCfg(path string) Cfg {
	var cfg Cfg
	b, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	if err := yaml.Unmarshal(b, &cfg); err != nil {
		log.Fatal(err)
	}
	if len(cfg.Devices) == 0 {
		log.Fatal("config vazia: devices")
	}
	return cfg
}
