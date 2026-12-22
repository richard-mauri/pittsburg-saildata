package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const conditionsQuery = conditionsPath + "?lat=38&lon=-122"

func fixtureConditions(p *poiService) *conditionsService {
	s := newConditionsService(p)
	now := time.Date(2026, 12, 23, 23, 59, 0, 0, time.UTC)
	s.now = func() time.Time { return now }
	s.last = now
	s.windStations = func() ([]NDBCStation, error) {
		return []NDBCStation{
			{ID: "far", Lat: 38.2, Lon: -122},
			{ID: "fresh", Lat: 38.1, Lon: -122},
			{ID: "old", Lat: 38, Lon: -122},
		}, nil
	}
	s.observations = func(id string) ([]Observation, error) {
		at := now.Add(-time.Minute)
		if id == "old" {
			at = now.Add(-currentWindMaxAge - time.Second)
		}
		return []Observation{{Time: at, HasWind: true, HasDir: true, HasGust: true}}, nil
	}
	s.currentStations = func() ([]CurrentStation, error) {
		return []CurrentStation{
			{ID: "other", Lat: 38.1, Lon: -122},
			{ID: "here", Lat: 38, Lon: -122},
		}, nil
	}
	s.predictions = func(st CurrentStation, at time.Time, interval string) ([]pointSample, bool) {
		if interval == "6" {
			return decodePointSamples(strings.NewReader(`{"current_predictions":{"cp":[
				{"Time":"2026-12-23 23:54","Velocity_Major":1.2},
				{"Time":"2026-12-24 00:00","Velocity_Major":-0.4,"meanEbbDir":0}]}}`))
		}
		return decodePointSamples(strings.NewReader(`{"current_predictions":{"cp":[
			{"Time":"2026-12-24 00:40","Type":"ebb","Velocity_Major":-2.9},
			{"Time":"2026-12-24 02:00","Type":"slack"}]}}`))
	}
	return s
}

func TestConditionsPoint(t *testing.T) {
	s := fixtureConditions(&poiService{})
	w := poiTestRequest(s, "GET", conditionsQuery, nil)
	var data pointConditions
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &data) != nil {
		t.Fatal(w.Code, w.Body.String())
	}
	a, b := data.Wind, data.Current
	if a == nil || a.StationID != "fresh" || a.SpeedKT != 0 || a.AgeMinutes != 1 ||
		a.From == nil || *a.From != 0 || a.GustKT == nil || *a.GustKT != 0 ||
		!strings.Contains(w.Body.String(), `"speed_kt":0`) {
		t.Fatal(w.Body.String())
	}
	if b == nil || b.StationID != "here" || b.SpeedKT != 0.4 || b.Phase != "ebb" ||
		b.MeanToward == nil || *b.MeanToward != 0 || b.PredictedAt.Day() != 24 ||
		b.NextSlack == nil || b.NextSlack.Hour() != 2 {
		t.Fatal(w.Body.String())
	}
	if w := poiTestRequest(s, "GET", conditionsPath+"?lat=0&lon=0", nil); w.Code != 503 {
		t.Fatal("out of range", w.Code)
	}
}

func TestConditionsPartialAndMissing(t *testing.T) {
	for _, missing := range []string{"wind", "current", "both"} {
		s := fixtureConditions(&poiService{})
		if missing != "current" {
			s.windStations = func() ([]NDBCStation, error) { return nil, errors.New("private details") }
		}
		if missing != "wind" {
			s.predictions = func(CurrentStation, time.Time, string) ([]pointSample, bool) {
				return []pointSample{{At: s.now()}}, true
			}
		}
		w := poiTestRequest(s, "GET", conditionsQuery, nil)
		var data pointConditions
		if json.Unmarshal(w.Body.Bytes(), &data) != nil || strings.Contains(w.Body.String(), "private") ||
			(data.Wind != nil) != (missing == "current") || (data.Current != nil) != (missing == "wind") ||
			(w.Code == 503) != (missing == "both") {
			t.Fatal(missing, w.Code, w.Body.String())
		}
	}
	for _, v := range []float64{0, 1.2} {
		s := fixtureConditions(&poiService{})
		s.predictions = func(_ CurrentStation, at time.Time, interval string) ([]pointSample, bool) {
			if interval != "6" {
				return nil, false
			}
			return []pointSample{{At: at, Velocity: &v}}, true
		}
		c := s.current(context.Background(), s.now(), 38, -122)
		if c == nil || c.MeanToward != nil || c.NextSlack != nil || c.SpeedKT != v ||
			(v == 0 && c.Phase != "slack") || (v > 0 && c.Phase != "flood") {
			t.Fatal(c)
		}
	}
}

func TestConditionsPublicBoundary(t *testing.T) {
	p := &poiService{}
	s := fixtureConditions(p)
	mux := http.NewServeMux()
	mux.Handle(conditionsPath, s)
	gate, err := NewSailingHTTPAuth(NewSailingSuiteGate())
	if err != nil {
		t.Fatal(err)
	}
	h := gate.ProtectWeather(mux)
	for _, path := range []string{"/api/%63onditions", "/api/conditions/", "/api//conditions", "/api/conditions/x", "/report?format=json"} {
		if w := poiTestRequest(h, "GET", path, nil); w.Code != 401 {
			t.Fatal(path, w.Code)
		}
	}
	for _, method := range []string{"HEAD", "POST", "PUT"} {
		if w := poiTestRequest(h, method, conditionsQuery, nil); w.Code != 401 {
			t.Fatal(method, w.Code)
		}
	}
	for _, q := range []string{"", "lat=1", "lat=0&lat=1&lon=1", "lat=NaN&lon=1", "lat=-91&lon=0",
		"lat=1&lon=181", "lat=38&lon=-122&station=ABC", "lat=1&lon=%GG", "lat=1&lon=Inf"} {
		if w := poiTestRequest(h, "GET", conditionsPath+"?"+q, nil); w.Code != 400 {
			t.Fatal(q, w.Code)
		}
	}
	preview := "https://feature-issue-62.sailing-gps-map.pages.dev"
	for _, origin := range []string{"", poiOrigin, preview} {
		headers := map[string]string{"Cookie": "test=unused", "Authorization": "Bearer invalid"}
		if origin != "" {
			headers["Origin"] = origin
		}
		w := poiTestRequest(h, "GET", conditionsQuery, headers)
		if w.Code != 200 || w.Header().Get("Access-Control-Allow-Origin") != origin ||
			w.Header().Get("Access-Control-Allow-Credentials") != "" || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(origin, w.Code, w.Header())
		}
	}
	headers := map[string]string{"Origin": preview, "Access-Control-Request-Method": "GET"}
	if w := poiTestRequest(h, "OPTIONS", conditionsQuery, headers); w.Code != 204 {
		t.Fatal(w.Code)
	}
	headers["Access-Control-Request-Headers"] = "Authorization"
	if w := poiTestRequest(h, "OPTIONS", conditionsQuery, headers); w.Code != 403 {
		t.Fatal(w.Code)
	}
	p.disablePreviewOrigins = true
	for _, origin := range []string{preview, "https://evil.example"} {
		if w := poiTestRequest(h, "GET", conditionsQuery, map[string]string{"Origin": origin}); w.Code != 403 {
			t.Fatal(origin, w.Code)
		}
	}
	if w := poiTestRequest(h, "GET", conditionsQuery, map[string]string{"Origin": poiOrigin}); w.Code != 200 {
		t.Fatal(w.Code)
	}
	s.tokens = 0
	if w := poiTestRequest(h, "GET", conditionsQuery, nil); w.Code != 429 || w.Header().Get("Retry-After") != "1" {
		t.Fatal(w.Code)
	}
}

func TestConditionsStationCacheAndCancellation(t *testing.T) {
	var cache stationCache[int]
	var calls atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			x, ok := cache.get(context.Background(), "station", time.Minute, func() (int, bool) {
				calls.Add(1)
				return 1, true
			})
			if !ok || x != 1 {
				t.Error(x, ok)
			}
		}()
	}
	wg.Wait()
	if calls.Load() != 1 {
		t.Fatal(calls.Load())
	}
	s := fixtureConditions(&poiService{})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s.windStations = func() ([]NDBCStation, error) { t.Error("wind started"); return nil, nil }
	s.currentStations = func() ([]CurrentStation, error) { t.Error("current started"); return nil, nil }
	s.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", conditionsQuery, nil).WithContext(ctx))
}

func TestConditionsRecomputeForEachClick(t *testing.T) {
	s := fixtureConditions(&poiService{})
	at := s.now()
	ctx := context.Background()
	first := s.wind(ctx, at, 38, -122)
	next := s.wind(ctx, at.Add(time.Minute), 38.1, -122)
	if first == nil || next == nil || first.StationID != next.StationID ||
		first.DistanceNM == next.DistanceNM || next.AgeMinutes != 2 {
		t.Fatal(first, next)
	}
	if w := s.wind(ctx, at.Add(currentWindMaxAge), 38, -122); w != nil {
		t.Fatal("cached wind did not expire", w)
	}
	if c := s.current(ctx, at, 38, -122); c == nil {
		t.Fatal("missing initial prediction")
	}
	if c := s.current(ctx, at.Add(5*time.Minute), 38, -122); c != nil {
		t.Fatal("reused distant sample", c)
	}
}

func TestConditionsInFlightCancellation(t *testing.T) {
	s := fixtureConditions(&poiService{})
	started, release := make(chan struct{}), make(chan struct{})
	defer close(release)
	s.windStations = func() ([]NDBCStation, error) {
		close(started)
		<-release
		return nil, nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	go func() {
		defer close(done)
		s.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", conditionsQuery, nil).WithContext(ctx))
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("lookup did not start")
	}
	cancel()
	select {
	case <-done:
		if len(s.slots) != 1 {
			t.Fatal("released admission while upstream work still active")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("client remained blocked after cancellation")
	}
}
