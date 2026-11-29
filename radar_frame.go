package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sync"
	"time"
)

// IEM publishes five-minute N0Q composites in its UTC archive. Consult the
// directory index, not the mutable latest tile alias or a guessed clock slot.
// https://mesonet.agron.iastate.edu/docs/nexrad_composites/
const radarArchiveBase = "https://mesonet.agron.iastate.edu/archive/data/"
const radarFrameLayout = "200601021504"
var radarFrameLink = regexp.MustCompile("href=\"n0q_([0-9]{12})\\.png\"")

func newestRadarFrame(body []byte, day, now time.Time) time.Time {
	var newest time.Time
	for _, match := range radarFrameLink.FindAllSubmatch(body, -1) {
		t, err := time.Parse(radarFrameLayout, string(match[1]))
		if err != nil || t.Minute()%5 != 0 || t.Format("20060102") != day.UTC().Format("20060102") ||
			t.After(now) || now.Sub(t) > 30*time.Minute {
			continue
		}
		if t.After(newest) { newest = t }
	}
	return newest
}

type radarFrameService struct {
	mu sync.Mutex
	client *http.Client
	base string
	now func() time.Time
	checked time.Time
	frame time.Time
}

func newRadarFrameService() *radarFrameService {
	return &radarFrameService{
		client: &http.Client{Timeout: 5*time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}},
		base: radarArchiveBase, now: time.Now,
	}
}

func (s *radarFrameService) discover(day, now time.Time) (time.Time, error) {
	req, err := http.NewRequest(http.MethodGet, s.base+day.UTC().Format("2006/01/02")+"/GIS/uscomp/", nil)
	if err != nil { return time.Time{}, err }
	req.Header.Set("User-Agent", "pittsburg-saildata/"+appVersion)
	req.Header.Set("Accept", "text/html")
	resp, err := s.client.Do(req)
	if err != nil { return time.Time{}, err }
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK { return time.Time{}, fmt.Errorf("archive status %d", resp.StatusCode) }
	const limit = 2 << 20
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || len(body) > limit { return time.Time{}, fmt.Errorf("invalid archive index") }
	return newestRadarFrame(body, day, now), nil
}

func (s *radarFrameService) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if r.URL.RawQuery != "" {
		http.Error(w, "query not supported", http.StatusBadRequest)
		return
	}
	// Coalesce across browser tabs and rate-limit even unsuccessful discovery.
	// No background fetch and no raster bytes pass through this endpoint.
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now().UTC()
	if s.checked.IsZero() || now.Sub(s.checked) >= time.Minute {
		s.checked = now
		frame, err := s.discover(now, now)
		if (err != nil || frame.IsZero()) && now.Hour() == 0 && now.Minute() < 30 {
			frame, err = s.discover(now.AddDate(0,0,-1), now)
		}
		if err == nil && frame.After(s.frame) { s.frame = frame }
	}
	if s.frame.IsZero() || s.frame.After(now) || now.Sub(s.frame) > 30*time.Minute {
		http.Error(w, "recent radar composite unavailable", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(struct {
		Frame string `json:"frame"`
		ValidTime string `json:"validTime"`
	}{s.frame.Format(radarFrameLayout), s.frame.Format(time.RFC3339)})
}
