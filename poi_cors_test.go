package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"pittsburg-saildata/internal/poigrid"
)

// Explicit test fixtures, never production defaults.
const poiPreviewFixture = "https://feature-issue-64.sailing-gps-map.pages.dev"
const poiExpiredPreviewFixture = "https://feature-issue-62-poi-browser.sailing-gps-map.pages.dev"
const poiOtherPreviewFixture = "https://fix-issue-999.sailing-gps-map.pages.dev"

func TestPOICanonicalOrigins(t *testing.T) {
	t.Setenv(poiPreviewDisableEnv, "")
	// The discarded v450 variable has no effect even if an old export remains.
	t.Setenv("SAILING_POI_ALLOWED_ORIGINS", `["`+poiExpiredPreviewFixture+`"]`)
	p := newPOIService(nil, poigrid.Manifest{})
	p.disablePreviewOrigins = loadPOIPreviewsDisabled()
	for _, tc := range []struct {
		origin string
		want int
	}{
		{"", 200}, {poiOrigin, 200}, {poiPreviewFixture, 200},
		{poiOtherPreviewFixture, 200},
		{"https://feature-issue-1.sailing-gps-map.pages.dev", 200},
		{"https://fix-issue-1.sailing-gps-map.pages.dev", 200},
		{"https://feature-issue-"+strings.Repeat("9",49)+".sailing-gps-map.pages.dev", 200},
		{"https://feature-issue-"+strings.Repeat("9",50)+".sailing-gps-map.pages.dev", 403},
		{"https://fix-issue-"+strings.Repeat("9",53)+".sailing-gps-map.pages.dev", 200},
		{"https://fix-issue-"+strings.Repeat("9",54)+".sailing-gps-map.pages.dev", 403},
		{poiExpiredPreviewFixture, 403},
		{"https://feature-issue-64-tracking-di.sailing-gps-map.pages.dev", 403},
		{"https://f7f39230.sailing-gps-map.pages.dev", 403},
		{"https://sailing-gps-map.pages.dev", 403},
		{"https://feature-issue-0.sailing-gps-map.pages.dev", 403},
		{"https://feature-issue-064.sailing-gps-map.pages.dev", 403},
		{"https://feature-issue-.sailing-gps-map.pages.dev", 403},
		{"https://feature-issue--64.sailing-gps-map.pages.dev", 403},
		{"https://feat-issue-64.sailing-gps-map.pages.dev", 403},
		{"https://feature-issue-64.sailing-gps-map-other.pages.dev", 403},
		{"https://FEATURE-issue-64.sailing-gps-map.pages.dev", 403},
		{"https://feature-issue-64.sailing-gps-map.pages.dev.", 403},
		{"https://user@feature-issue-64.sailing-gps-map.pages.dev", 403},
		{poiPreviewFixture+":443", 403}, {poiPreviewFixture+"/", 403},
		{poiPreviewFixture+"/path", 403}, {poiPreviewFixture+"?x=1", 403},
		{poiPreviewFixture+"#x", 403}, {poiPreviewFixture+".evil.example", 403},
		{"http://feature-issue-64.sailing-gps-map.pages.dev", 403},
		{"https://*.sailing-gps-map.pages.dev", 403},
		{"https://a.feature-issue-64.sailing-gps-map.pages.dev", 403},
		{"null", 403}, {"https://other.pages.dev", 403},
	} {
		headers := map[string]string{}
		if tc.origin != "" {
			headers["Origin"] = tc.origin
		}
		w := poiTestRequest(p, "GET", poiStatusPath, headers)
		wantOrigin := ""
		if tc.want == 200 {
			wantOrigin = tc.origin
		}
		if w.Code != tc.want || w.Header().Get("Access-Control-Allow-Origin") != wantOrigin || w.Header().Get("Access-Control-Allow-Credentials") != "" || !strings.Contains(strings.Join(w.Header().Values("Vary"), ","), "Origin") {
			t.Fatalf("%s: %d %v", tc.origin, w.Code, w.Header())
		}
	}
}

func TestPOIPreviewEmergencyDisable(t *testing.T) {
	for _, tc := range []struct {
		value string
		disabled bool
	}{
		{"", false}, {"0", false}, {"1", true}, {"invalid", true},
	} {
		t.Setenv(poiPreviewDisableEnv, tc.value)
		p := newPOIService(nil, poigrid.Manifest{})
		p.disablePreviewOrigins = loadPOIPreviewsDisabled()
		if p.disablePreviewOrigins != tc.disabled {
			t.Fatalf("switch %q: got %v", tc.value, p.disablePreviewOrigins)
		}
		for _, origin := range []string{poiOrigin, poiPreviewFixture, poiOtherPreviewFixture} {
			want := 200
			if tc.disabled && origin != poiOrigin {
				want = 403
			}
			w := poiTestRequest(p, "GET", poiStatusPath, map[string]string{"Origin":origin})
			if w.Code != want || (want == 403 && w.Header().Get("Access-Control-Allow-Origin") != "") || (want == 200 && w.Header().Get("Access-Control-Allow-Origin") != origin) {
				t.Fatalf("switch %q origin %q: %d %v", tc.value, origin, w.Code, w.Header())
			}
		}
		w := poiTestRequest(p, "GET", poiStatusPath, nil)
		if w.Code != 200 || w.Header().Get("Access-Control-Allow-Origin") != "" {
			t.Fatal(w.Code,w.Header())
		}
	}
}

func TestPOICanonicalCORSPreflight(t *testing.T) {
	p := newPOIService(nil, poigrid.Manifest{})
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
		{"OPTIONS", []string{poiOtherPreviewFixture}, "GET", "", "", 204},
		{"OPTIONS", []string{poiExpiredPreviewFixture}, "GET", "", "", 403},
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
			if w.Header().Get("Access-Control-Allow-Origin") != tc.origins[0] || w.Header().Get("Access-Control-Allow-Methods") != "GET, OPTIONS" || w.Header().Get("Access-Control-Allow-Headers") != "If-None-Match" || !strings.Contains(vary,"Origin") || !strings.Contains(vary,"Access-Control-Request-Method") || !strings.Contains(vary,"Access-Control-Request-Headers") {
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
