package main

import (
	"encoding/xml"
	"net/http"
	"time"

	tr2 "onvif-virtual/onvifmedia2"
)

const nsTR2 = "http://www.onvif.org/ver20/media/wsdl"

// ------- Device -------

func deviceHandler(cfg Cfg, dev Device) http.HandlerFunc {
	xDev := cfg.Server.XAddrBase + dev.BasePath + "/onvif/device_service"
	xMed := cfg.Server.XAddrBase + dev.BasePath + "/onvif/media_service"

	return func(w http.ResponseWriter, r *http.Request) {
		name, _, err := readBodyRootName(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if name.Space != nsTDS {
			http.Error(w, "bad namespace", http.StatusBadRequest)
			return
		}

		switch name.Local {
		case "GetServices":
			type ver struct{ Major, Minor int }
			type svc struct {
				Namespace string `xml:"Namespace"`
				XAddr     string `xml:"XAddr"`
				Version   ver    `xml:"Version"`
			}
			resp := struct {
				XMLName  xml.Name `xml:"tds:GetServicesResponse"`
				XmlnsTds string   `xml:"xmlns:tds,attr"`
				Service  []svc    `xml:"tds:Service"`
			}{
				XmlnsTds: nsTDS,
				Service: []svc{
					{Namespace: nsTDS, XAddr: xDev, Version: ver{2, 42}},
					{Namespace: nsTR2, XAddr: xMed, Version: ver{2, 42}},
				},
			}
			writeSOAP(w, resp)

		case "GetCapabilities":
			resp := struct {
				XMLName  xml.Name `xml:"tds:GetCapabilitiesResponse"`
				XmlnsTds string   `xml:"xmlns:tds,attr"`
				C        struct {
					Device struct {
						XAddr string `xml:"XAddr"`
					} `xml:"Device"`
					Media struct {
						XAddr string `xml:"XAddr"`
					} `xml:"Media"`
				} `xml:"Capabilities"`
			}{XmlnsTds: nsTDS}
			resp.C.Device.XAddr = xDev
			resp.C.Media.XAddr = xMed
			writeSOAP(w, resp)

		case "GetDeviceInformation":
			resp := struct {
				XMLName      xml.Name `xml:"tds:GetDeviceInformationResponse"`
				XmlnsTds     string   `xml:"xmlns:tds,attr"`
				Manufacturer string   `xml:"tds:Manufacturer"`
				Model        string   `xml:"tds:Model"`
				Firmware     string   `xml:"tds:FirmwareVersion"`
				Serial       string   `xml:"tds:SerialNumber"`
				HardwareId   string   `xml:"tds:HardwareId"`
			}{
				XmlnsTds:     nsTDS,
				Manufacturer: cfg.Server.Manufacturer,
				Model:        cfg.Server.Model,
				Firmware:     cfg.Server.Firmware,
				Serial:       dev.Serial,
				HardwareId:   dev.ID,
			}
			writeSOAP(w, resp)

		case "GetSystemDateAndTime":
			now := time.Now().UTC()
			type dt struct {
				Time struct{ Hour, Minute, Second int } `xml:"Time"`
				Date struct{ Year, Month, Day int }     `xml:"Date"`
			}
			u := dt{}
			u.Time.Hour, u.Time.Minute, u.Time.Second = now.Hour(), now.Minute(), now.Second()
			u.Date.Year, u.Date.Month, u.Date.Day = now.Year(), int(now.Month()), now.Day()
			resp := struct {
				XMLName xml.Name `xml:"tds:GetSystemDateAndTimeResponse"`
				Xmlns   string   `xml:"xmlns:tds,attr"`
				SDT     struct {
					UTCDateTime     dt   `xml:"UTCDateTime"`
					DaylightSavings bool `xml:"DaylightSavings"`
					TimeZone        struct {
						TZ string `xml:"TZ"`
					} `xml:"TimeZone"`
				} `xml:"SystemDateAndTime"`
			}{Xmlns: nsTDS}
			resp.SDT.UTCDateTime = u
			resp.SDT.TimeZone.TZ = "UTC"
			writeSOAP(w, resp)

		default:
			http.Error(w, "not implemented", http.StatusNotImplemented)
		}
	}
}

// ------- Media Handler -------

const defaultVS = "VideoSource_1"

func mediaHandler(_ Cfg, dev Device) http.HandlerFunc {

	tok2uri := map[string]string{}
	tok2name := map[string]string{}
	for _, pr := range dev.Profiles {
		tok2uri[pr.Token] = pr.RTSP
		tok2name[pr.Token] = pr.Name
	}

	type modeMeta struct {
		name    string
		enabled bool
	}
	modeByProfile := map[string]modeMeta{}
	for _, pr := range dev.Profiles {
		modeByProfile[pr.Token] = modeMeta{name: pr.Name, enabled: true}
	}

	type envReq struct {
		XMLName xml.Name `xml:"http://www.w3.org/2003/05/soap-envelope Envelope"`
		Body    struct {
			GetProfiles         *tr2.GetProfiles         `xml:"http://www.onvif.org/ver20/media/wsdl GetProfiles"`
			GetStreamUri        *tr2.GetStreamUri        `xml:"http://www.onvif.org/ver20/media/wsdl GetStreamUri"`
			GetVideoSourceModes *tr2.GetVideoSourceModes `xml:"http://www.onvif.org/ver20/media/wsdl GetVideoSourceModes"`
			SetVideoSourceMode  *tr2.SetVideoSourceMode  `xml:"http://www.onvif.org/ver20/media/wsdl SetVideoSourceMode"`
		} `xml:"Body"`
	}

	return func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()

		var in envReq
		if err := xml.NewDecoder(r.Body).Decode(&in); err != nil {
			http.Error(w, "malformed SOAP", http.StatusBadRequest)
			return
		}

		switch {
		// -------- GetProfiles  --------
		case in.Body.GetProfiles != nil:
			profiles := make([]*tr2.MediaProfile, 0, len(tok2uri))
			for tok := range tok2uri {
				t := tr2.ReferenceToken(tok)
				n := tr2.Name(tok2name[tok])
				profiles = append(profiles, &tr2.MediaProfile{
					Token: &t, // *ReferenceToken
					Name:  &n, // *Name
				})
			}
			writeSOAP(w, &tr2.GetProfilesResponse{Profiles: profiles})
			return

		// -------- GetStreamUri --------
		case in.Body.GetStreamUri != nil:
			tok := "main"
			if in.Body.GetStreamUri.ProfileToken != nil && *in.Body.GetStreamUri.ProfileToken != "" {
				tok = string(*in.Body.GetStreamUri.ProfileToken)
			}
			uri := tok2uri[tok]
			if uri == "" {
				http.Error(w, "unknown ProfileToken", http.StatusBadRequest)
				return
			}
			writeSOAP(w, &tr2.GetStreamUriResponse{Uri: tr2.AnyURI(uri)})
			return

		// -------- GetVideoSourceModes --------
		case in.Body.GetVideoSourceModes != nil:
			vsTok := defaultVS
			if in.Body.GetVideoSourceModes.VideoSourceToken != nil && *in.Body.GetVideoSourceModes.VideoSourceToken != "" {
				vsTok = string(*in.Body.GetVideoSourceModes.VideoSourceToken)
			}
			if vsTok != defaultVS {
				http.Error(w, "unknown VideoSourceToken", http.StatusBadRequest)
				return
			}

			modes := make([]*tr2.VideoSourceMode, 0, len(modeByProfile))
			for modeTok := range modeByProfile {
				mt := tr2.ReferenceToken(modeTok)

				modes = append(modes, &tr2.VideoSourceMode{
					Token: &mt, // *ReferenceToken
				})
			}

			writeSOAP(w, &tr2.GetVideoSourceModesResponse{
				VideoSourceModes: modes,
			})
			return

		// -------- SetVideoSourceMode  --------
		case in.Body.SetVideoSourceMode != nil:
			req := in.Body.SetVideoSourceMode

			vsTok := defaultVS
			if req.VideoSourceToken != nil && *req.VideoSourceToken != "" {
				vsTok = string(*req.VideoSourceToken)
			}
			if vsTok != defaultVS {
				http.Error(w, "unknown VideoSourceToken", http.StatusBadRequest)
				return
			}
			if req.VideoSourceModeToken == nil || *req.VideoSourceModeToken == "" {
				http.Error(w, "missing VideoSourceModeToken", http.StatusBadRequest)
				return
			}
			modeTok := string(*req.VideoSourceModeToken)
			if _, ok := modeByProfile[modeTok]; !ok {
				http.Error(w, "unknown VideoSourceModeToken", http.StatusBadRequest)
				return
			}

			writeSOAP(w, &tr2.SetVideoSourceModeResponse{
				Reboot: true,
			})
			return
		}

		http.Error(w, "unsupported operation", http.StatusNotImplemented)
	}
}
