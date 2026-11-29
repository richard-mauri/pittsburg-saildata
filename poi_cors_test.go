package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"pittsburg-saildata/internal/poigrid"
)

// Explicit test fixtures, never production defaults.
const poiPreviewFixture = "https://feature-issue-64-tracking-di.sailing-gps-map.pages.dev"
const poiExpiredPreviewFixture = "https://feature-issue-62-poi-browser.sailing-gps-map.pages.dev"
const poiOtherPreviewFixture = "https://fix-issue-999.sailing-gps-map.pages.dev"

func TestPOIOriginConfiguration(t *testing.T) {
	for _, raw := range []string{"", " ", "[]"} {
		allowed, err := parsePOIAllowedOrigins(raw)
		if err != nil || len(allowed) != 0 {
			t.Fatalf("empty config: %v", err)
		}
	}
	many := make([]string, 17)
	for i := range many {
		many[i] = fmt.Sprintf("https://fix-issue-%d.sailing-gps-map.pages.dev", i+1)
	}
	oversized, _ := json.Marshal(many)
	for _, raw := range []string{
		"null", "{}", "[null]", "[1]", "[", "[] true",
		`["http://feature-issue-64-tracking-di.sailing-gps-map.pages.dev"]`,
		`["https://*.sailing-gps-map.pages.dev"]`,
		`["https://other.pages.dev"]`,
		`["https://preview.sailing-gps-map.pages.dev.evil.example"]`,
		`["https://user@preview.sailing-gps-map.pages.dev"]`,
		`["https://preview.sailing-gps-map.pages.dev:443"]`,
		`["https://preview.sailing-gps-map.pages.dev/"]`,
		`["https://preview.sailing-gps-map.pages.dev/path"]`,
		`["https://preview.sailing-gps-map.pages.dev?x=1"]`,
		`["https://preview.sailing-gps-map.pages.dev#x"]`,
		`["https://PREVIEW.sailing-gps-map.pages.dev"]`,
		`["https://a.b.sailing-gps-map.pages.dev"]`,
		`["https://-preview.sailing-gps-map.pages.dev"]`,
		`["https://preview-.sailing-gps-map.pages.dev"]`,
		`["https://gps.themauris.org"]`,
		`["`+poiPreviewFixture+`","`+poiPreviewFixture+`"]`,
		`["`+poiPreviewFixture+`","https://evil.example"]`,
		string(oversized), strings.Repeat(" ", 4097),
	} {
		allowed, err := parsePOIAllowedOrigins(raw)
		if err == nil || len(allowed) != 0 {
			t.Fatalf("invalid configuration accepted: %.100q", raw)
		}
	}
	t.Setenv(poiOriginsEnv, "")
	empty := newPOIService(nil, poigrid.Manifest{})
	empty.allowedOrigins = loadPOIAllowedOrigins()
	t.Setenv(poiOriginsEnv, `["`+poiPreviewFixture+`"]`)
	first := newPOIService(nil, poigrid.Manifest{})
	first.allowedOrigins = loadPOIAllowedOrigins()
	t.Setenv(poiOriginsEnv, `["`+poiOtherPreviewFixture+`"]`)
	second := newPOIService(nil, poigrid.Manifest{})
	second.allowedOrigins = loadPOIAllowedOrigins()
	t.Setenv(poiOriginsEnv, `["`+poiPreviewFixture+`","https://evil.example"]`)
	fallback := newPOIService(nil, poigrid.Manifest{})
	fallback.allowedOrigins = loadPOIAllowedOrigins()
	for _, tc := range []struct {
		p      *poiService
		origin string
		want   int
	}{
		{empty, poiOrigin, 200}, {empty, "", 200}, {empty, poiPreviewFixture, 403},
		{first, poiPreviewFixture, 200}, {first, poiOtherPreviewFixture, 403},
		{second, poiPreviewFixture, 403}, {second, poiOtherPreviewFixture, 200},
		{fallback, poiPreviewFixture, 403}, {fallback, poiOrigin, 200},
		{fallback, "", 200}, {first, poiOrigin, 200},
		{first, poiExpiredPreviewFixture, 403}, {empty, poiExpiredPreviewFixture, 403},
	} {
		headers := map[string]string{}
		if tc.origin != "" {
			headers["Origin"] = tc.origin
		}
		w := poiTestRequest(tc.p, "GET", poiStatusPath, headers)
		wantOrigin := ""
		if tc.want == 200 {
			wantOrigin = tc.origin
		}
		if w.Code != tc.want || w.Header().Get("Access-Control-Allow-Origin") != wantOrigin || w.Header().Get("Access-Control-Allow-Credentials") != "" || !strings.Contains(strings.Join(w.Header().Values("Vary"), ","), "Origin") {
			t.Fatalf("%s: %d %v", tc.origin, w.Code, w.Header())
		}
	}
}

func TestPOIConfiguredCORSPreflight(t *testing.T) {
	t.Setenv(poiOriginsEnv, `["`+poiPreviewFixture+`"]`)
	p := newPOIService(nil, poigrid.Manifest{})
	p.allowedOrigins = loadPOIAllowedOrigins()
	for _, tc := range []struct {
		method         string
		origins        []string
		requestMethod  string
		headers        string
		privateNetwork string
		want           int
	}{
		{"GET", []string{poiPreviewFixture}, "", "", "", 200},
		{"GET", []string{poiPreviewFixture, poiPreviewFixture}, "", "", "", 403},
		{"GET", []string{poiPreviewFixture+", "+poiOrigin}, "", "", "", 403},
		{"GET", []string{poiPreviewFixture+"/"}, "", "", "", 403},
		{"GET", []string{strings.Replace(poiPreviewFixture,"https:","http:",1)}, "", "", "", 403},
		{"GET", []string{poiPreviewFixture+".evil.example"}, "", "", "", 403},
		{"GET", []string{"https://other.pages.dev"}, "", "", "", 403},
		{"OPTIONS", []string{poiPreviewFixture}, "GET", "If-None-Match", "", 204},
		{"OPTIONS", []string{poiPreviewFixture}, "POST", "", "", 403},
		{"OPTIONS", []string{poiPreviewFixture}, "GET", "Authorization", "", 403},
		{"OPTIONS", []string{poiPreviewFixture}, "GET", "Cookie", "", 403},
		{"OPTIONS", []string{poiPreviewFixture}, "GET", "", "true", 403},
		{"OPTIONS", nil, "GET", "", "", 403},
		{"POST", []string{poiPreviewFixture}, "", "", "", 405},
	} {
		req := httptest.NewRequest(tc.method, "https://weather.themauris.org"+poiStatusPath, nil)
		for _, origin := range tc.origins {
			req.Header.Add("Origin", origin)
		}
		for k, v := range map[string]string{"Access-Control-Request-Method":tc.requestMethod,"Access-Control-Request-Headers":tc.headers,"Access-Control-Request-Private-Network":tc.privateNetwork} {
			if v != "" {
				req.Header.Set(k,v)
			}
		}
		w := httptest.NewRecorder()
		p.ServeHTTP(w,req)
		if w.Code != tc.want || w.Header().Get("Access-Control-Allow-Credentials") != "" {
			t.Fatalf("%+v: %d %v",tc,w.Code,w.Header())
		}
		if tc.want == 204 {
			vary := strings.Join(w.Header().Values("Vary"),",")
			if w.Header().Get("Access-Control-Allow-Origin") != poiPreviewFixture || w.Header().Get("Access-Control-Allow-Methods") != "GET, OPTIONS" || w.Header().Get("Access-Control-Allow-Headers") != "If-None-Match" || !strings.Contains(vary,"Origin") || !strings.Contains(vary,"Access-Control-Request-Method") || !strings.Contains(vary,"Access-Control-Request-Headers") {
				t.Fatal(w.Header())
			}
		}
	}
	mux := http.NewServeMux()
	mux.Handle(poiStatusPath,p)
	mux.HandleFunc("/",func(w http.ResponseWriter,r *http.Request){w.WriteHeader(204)})
	gate,err := NewSailingHTTPAuth(NewSailingSuiteGate())
	if err != nil {t.Fatal(err)}
	h := gate.ProtectWeather(mux)
	for _, path := range []string{"/point-weather","/api/charts/tiles/1/2/3.png","/api/activity/identity","/api/poi/unknown"} {
		w := poiTestRequest(h,"GET",path,map[string]string{"Origin":poiPreviewFixture})
		if w.Code != 401 {t.Fatal(path,w.Code)}
	}
}
