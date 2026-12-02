package main

import (
	"fmt"
	"io"
	"net/http"
	"path"
	"strings"
	"testing"
	"time"
)

type saildroneTransport func(*http.Request) (*http.Response, error)

func (f saildroneTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func testCatalogResponse(code int, body string) (*http.Response, error) {
	return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(body))}, nil
}

func TestSaildroneCatalogDiscovery(t *testing.T) {
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	rows := `[["sd3000_first","Saildrone first","table",null],["sd3000_next","Saildrone next","table",null],
		["sd3001_old","Saildrone archive","table",null],["new_campaign","Saildrone by title","table","2026-11-29T12:00:00Z"],
		["sd3002_failed","Saildrone failure","table",null],["unrelated","Weather","table",null],
		["sd3003_archived","Saildrone archive","table","2026-11-29T11:59:59Z"],
		["unrelated_grid","Saildrone model","grid",null]]`
	times := map[string]string{
		"sd3000_first": "2026-12-01T10:00:00Z",
		"sd3000_next":  "2026-12-02T10:00:00Z",
		"sd3001_old":   "2026-11-29T11:59:59Z",
		"new_campaign": "2026-11-29T12:00:00Z",
	}
	client := &http.Client{Transport: saildroneTransport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "data.pmel.noaa.gov" || !strings.HasPrefix(r.URL.Path, "/pmel/erddap/") {
			t.Errorf("unexpected ERDDAP service: %s", r.URL)
			return nil, fmt.Errorf("wrong catalog service")
		}
		if r.URL.String() == saildroneCatalogURL {
			return testCatalogResponse(200, `{"table":{"columnNames":["datasetID","title","dataStructure","maxTime"],"rows":`+rows+`}}`)
		}
		if strings.Contains(r.URL.Path, "/info/") {
			return testCatalogResponse(200, `{"table":{"columnNames":["Variable Name"],"rows":[["time"],["latitude"],["longitude"],["drone_id"]]}}`)
		}
		id := strings.TrimSuffix(path.Base(r.URL.Path), ".json")
		if id == "sd3002_failed" {
			return testCatalogResponse(404, "unknown datasetID")
		}
		stamp, ok := times[id]
		if !ok {
			return nil, fmt.Errorf("unexpected dataset %q", id)
		}
		vehicle := "null"
		if id == "new_campaign" {
			vehicle = `"3010"`
		}
		return testCatalogResponse(200, fmt.Sprintf(`{"table":{"columnNames":["time","latitude","longitude","drone_id"],"rows":[[%q,1,2,%s]]}}`, stamp, vehicle))
	})}
	feed := loadSaildroneFeed(client, now)
	if feed.CatalogError != "" || len(feed.Errors) != 1 || !strings.HasPrefix(feed.Errors[0], "sd3002_failed:") {
		t.Fatalf("unexpected diagnostics: %+v", feed)
	}
	if len(feed.Observations) != 2 || feed.Observations[0].DatasetID != "sd3000_next" ||
		feed.Observations[0].AgeHours != 2 || feed.Observations[1].DroneID != "3010" || feed.Observations[1].AgeHours != 72 {
		t.Fatalf("unexpected vehicles: %+v", feed.Observations)
	}
}

func TestSaildroneEmptyAndFailedCatalog(t *testing.T) {
	for _, tc := range []struct {
		body   string
		status int
		failed bool
	}{
		{`{"table":{"columnNames":["datasetID","title","dataStructure","maxTime"],"rows":[]}}`, 200, false},
		{`{}`, 200, true},
		{"unavailable", 503, true},
	} {
		client := &http.Client{Transport: saildroneTransport(func(*http.Request) (*http.Response, error) {
			return testCatalogResponse(tc.status, tc.body)
		})}
		feed := loadSaildroneFeed(client, time.Now())
		if (feed.CatalogError != "") != tc.failed || len(feed.Observations) != 0 || feed.Observations == nil {
			t.Fatalf("unexpected empty/error result: %+v", feed)
		}
	}
}
