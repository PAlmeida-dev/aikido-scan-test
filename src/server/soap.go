package main

import (
	"bytes"
	"encoding/xml"
	"io"
	"net/http"
	"strings"
)

const (
	nsSOAP12 = "http://www.w3.org/2003/05/soap-envelope"
	nsTDS    = "http://www.onvif.org/ver10/device/wsdl"
	nsTRT    = "http://www.onvif.org/ver10/media/wsdl"
	nsTT     = "http://www.onvif.org/ver10/schema"
	nsW      = "http://schemas.xmlsoap.org/ws/2004/08/addressing"
	nsD      = "http://schemas.xmlsoap.org/ws/2005/04/discovery"
)

func readBodyRootName(r io.Reader) (xml.Name, []byte, error) {
	b, err := io.ReadAll(r)
	if err != nil {
		return xml.Name{}, nil, err
	}
	dec := xml.NewDecoder(bytes.NewReader(b))
	for {
		t, err := dec.Token()
		if err != nil {
			return xml.Name{}, nil, err
		}
		if se, ok := t.(xml.StartElement); ok {
			if se.Name.Space == nsSOAP12 && (se.Name.Local == "Envelope" || se.Name.Local == "Body") {
				continue
			}
			return se.Name, b, nil
		}
	}
}

func writeSOAP(w http.ResponseWriter, body any) {
	env := struct {
		XMLName xml.Name `xml:"s:Envelope"`
		S       string   `xml:"xmlns:s,attr"`
		Body    any      `xml:"s:Body"`
	}{S: nsSOAP12, Body: body}
	w.Header().Set("Content-Type", "application/soap+xml; charset=utf-8")
	enc := xml.NewEncoder(w)
	enc.Indent("", "  ")
	_ = enc.Encode(env)
}

func findTag(raw []byte, tag string) (val string, ok bool) {
	s := string(raw)
	open := "<" + tag + ">"
	i := strings.Index(s, open)
	if i < 0 {
		return "", false
	}
	j := strings.Index(s[i:], "</"+tag+">")
	if j < 0 {
		return "", false
	}
	return s[i+len(open) : i+j], true
}
