package main

import (
	"log"
	"net/http"
)

func main() {
	cfg := mustLoadCfg("config/devices.yaml")

	mux := http.NewServeMux()
	for _, d := range cfg.Devices {
		p := d.BasePath
		mux.Handle(p+"/onvif/device_service", deviceHandler(cfg, d))
		mux.Handle(p+"/onvif/media_service", mediaHandler(cfg, d))
		log.Printf("ONVIF %s em %s", d.ID, p)
	}

	log.Println("HTTP SOAP em", cfg.Server.ListenHTTP)
	log.Fatal(http.ListenAndServe(cfg.Server.ListenHTTP, mux))
}
