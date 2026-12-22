package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"
)

const conditionsPath = "/api/conditions"

type pointWind struct {
	StationID   string    `json:"station_id"`
	StationName string    `json:"station_name"`
	DistanceNM  float64   `json:"distance_nm"`
	Source      string    `json:"source"`
	ObservedAt  time.Time `json:"observed_at"`
	AgeMinutes  int       `json:"age_minutes"`
	SpeedKT     float64   `json:"speed_kt"`
	GustKT      *float64  `json:"gust_kt,omitempty"`
	From        *float64  `json:"from_deg,omitempty"`
}

type pointCurrent struct {
	StationID   string     `json:"station_id"`
	StationName string     `json:"station_name"`
	DistanceNM  float64    `json:"distance_nm"`
	PredictedAt time.Time  `json:"predicted_at"`
	SpeedKT     float64    `json:"speed_kt"`
	Phase       string     `json:"phase"`
	MeanToward  *int       `json:"mean_toward_deg,omitempty"`
	NextSlack   *time.Time `json:"next_slack,omitempty"`
}

type pointConditions struct {
	Wind    *pointWind    `json:"observed_wind"`
	Current *pointCurrent `json:"predicted_current"`
}

// Store station data only. A distance, age or phase computed for a particular
// click must never be reused as the result for a different point or time.
type stationEntry[T any] struct {
	ready   chan struct{}
	expires time.Time
	value   T
	ok      bool
}

type stationCache[T any] struct {
	mu      sync.Mutex
	entries map[string]*stationEntry[T]
}

func (c *stationCache[T]) get(ctx context.Context, key string, ttl time.Duration, load func() (T, bool)) (T, bool) {
	var zero T
	if ctx.Err() != nil {
		return zero, false
	}
	c.mu.Lock()
	if c.entries == nil {
		c.entries = make(map[string]*stationEntry[T])
	}
	now := time.Now()
	if e := c.entries[key]; e != nil && (e.expires.IsZero() || now.Before(e.expires)) {
		c.mu.Unlock()
		select {
		case <-ctx.Done():
			return zero, false
		case <-e.ready:
			return e.value, e.ok
		}
	}
	if len(c.entries) >= 128 {
		var oldest time.Time
		var victim string
		for k, item := range c.entries {
			if !item.expires.IsZero() && (oldest.IsZero() || item.expires.Before(oldest)) {
				oldest, victim = item.expires, k
			}
		}
		if oldest.IsZero() {
			c.mu.Unlock()
			return zero, false
		}
		delete(c.entries, victim)
	}
	e := &stationEntry[T]{ready: make(chan struct{})}
	c.entries[key] = e
	c.mu.Unlock()

	e.value, e.ok = load()
	if !e.ok {
		ttl = 10 * time.Second
	}
	c.mu.Lock()
	e.expires = time.Now().Add(ttl)
	close(e.ready)
	c.mu.Unlock()
	return e.value, e.ok
}

type conditionsService struct {
	mapAdmission
	cors            func(http.ResponseWriter, *http.Request) bool
	windStations    func() ([]NDBCStation, error)
	currentStations func() ([]CurrentStation, error)
	observations    func(string) ([]Observation, error)
	predictions     func(CurrentStation, time.Time, string) ([]pointSample, bool)
	winds           stationCache[Observation]
	currents        stationCache[[]pointSample]
}

func newConditionsService(p *poiService) *conditionsService {
	return &conditionsService{
		mapAdmission:    newMapAdmission(),
		cors:            p.poiCORS,
		windStations:    getActiveNDBCStations,
		currentStations: getCurrentPredictionStations,
		observations:    getWindStation,
		predictions:     fetchPointSamples,
	}
}

func parsePoint(raw string) (float64, float64, bool) {
	q, err := url.ParseQuery(raw)
	if err != nil || len(q) != 2 {
		return 0, 0, false
	}
	read := func(key string, limit float64) (float64, bool) {
		if len(q[key]) != 1 || !poiDecimal.MatchString(q.Get(key)) {
			return 0, false
		}
		v, err := strconv.ParseFloat(q.Get(key), 64)
		return v, err == nil && math.Abs(v) <= limit
	}
	lat, a := read("lat", 90)
	lon, b := read("lon", 180)
	return lat, lon, a && b
}

func (s *conditionsService) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	if r.URL.Path != conditionsPath || r.URL.RawPath != "" || r.URL.EscapedPath() != conditionsPath {
		poiError(w, 404, "not found")
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodOptions {
		w.Header().Set("Allow", "GET, OPTIONS")
		poiError(w, 405, "method not allowed")
		return
	}
	if !s.cors(w, r) {
		return
	}
	if len(r.URL.RawQuery) > 128 || r.ContentLength != 0 || len(r.TransferEncoding) > 0 {
		poiError(w, 400, "invalid request")
		return
	}
	lat, lon, ok := parsePoint(r.URL.RawQuery)
	if !ok && (r.Method == http.MethodGet || r.URL.RawQuery != "") {
		poiError(w, 400, "expected latitude and longitude")
		return
	}
	if !s.admit() {
		poiError(w, 429, "conditions request limit")
		return
	}
	if r.Method == http.MethodOptions {
		<-s.slots
		w.WriteHeader(204)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 9*time.Second)
	defer cancel()
	// The shared metadata and wind clients have independent HTTP timeouts.
	// Keep the admission slot until both workers exit even on disconnect.
	results := make(chan pointConditions, 2)
	var wg sync.WaitGroup
	wg.Add(2)
	now := s.now().UTC()
	go func() {
		defer wg.Done()
		results <- pointConditions{Wind: s.wind(ctx, now, lat, lon)}
	}()
	go func() {
		defer wg.Done()
		results <- pointConditions{Current: s.current(ctx, now, lat, lon)}
	}()
	go func() {
		wg.Wait()
		<-s.slots
		close(results)
	}()

	var out pointConditions
collect:
	for {
		select {
		case part, open := <-results:
			if !open {
				break collect
			}
			if part.Wind != nil {
				out.Wind = part.Wind
			}
			if part.Current != nil {
				out.Current = part.Current
			}
		case <-ctx.Done():
			break collect
		}
	}
	if r.Context().Err() != nil {
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if out.Wind == nil && out.Current == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
	}
	_ = json.NewEncoder(w).Encode(out)
}

func (s *conditionsService) wind(ctx context.Context, now time.Time, lat, lon float64) *pointWind {
	if ctx.Err() != nil {
		return nil
	}
	stations, err := s.windStations()
	if err != nil {
		return nil
	}
	for _, candidate := range nearbyWindStations(stations, lat, lon) {
		if ctx.Err() != nil {
			return nil
		}
		st := candidate.Station
		o, ok := s.winds.get(ctx, st.ID, time.Minute, func() (Observation, bool) {
			rows, err := s.observations(st.ID)
			if err != nil {
				return Observation{}, false
			}
			return newestValidWind(rows, now)
		})
		if !ok || now.Sub(o.Time) > currentWindMaxAge || o.Time.After(now.Add(5*time.Minute)) {
			continue
		}
		source := o.Source
		if source == "" {
			source = "NDBC"
		}
		w := &pointWind{
			StationID: st.ID, StationName: st.Name, DistanceNM: round1(candidate.DistanceNM),
			Source: source, ObservedAt: o.Time.UTC(), AgeMinutes: max(0, int(now.Sub(o.Time).Minutes())),
			SpeedKT: round1(o.WindMS * msToKnots),
		}
		if o.HasDir && o.Direction >= 0 && o.Direction <= 360 {
			w.From = &o.Direction
		}
		if o.HasGust && o.GustMS >= 0 && !math.IsInf(o.GustMS, 0) {
			gust := round1(o.GustMS * msToKnots)
			w.GustKT = &gust
		}
		return w
	}
	return nil
}

// Pointers preserve the distinction between missing fields and true zero.
type pointSample struct {
	At       time.Time `json:"-"`
	Time     string    `json:"Time"`
	Type     string    `json:"Type"`
	Velocity *float64  `json:"Velocity_Major"`
	Flood    *int      `json:"meanFloodDir"`
	Ebb      *int      `json:"meanEbbDir"`
}

func fetchPointSamples(st CurrentStation, now time.Time, interval string) ([]pointSample, bool) {
	// Include tomorrow so the nearest slot and next slack work across UTC midnight.
	target := chartPredictionURL(st.ID, st.CurrBin, now.Format("20060102"), now.AddDate(0, 0, 1).Format("20060102"), interval)
	req, err := http.NewRequest(http.MethodGet, target, nil)
	if err != nil {
		return nil, false
	}
	req.Header.Set("User-Agent", "pittsburg-saildata/"+appVersion)
	client := http.Client{Timeout: 4 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	resp, err := client.Do(req)
	if err != nil {
		return nil, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, false
	}
	return decodePointSamples(io.LimitReader(resp.Body, 1<<20))
}

func decodePointSamples(r io.Reader) ([]pointSample, bool) {
	var data struct {
		Predictions struct {
			CP []pointSample `json:"cp"`
		} `json:"current_predictions"`
	}
	if json.NewDecoder(r).Decode(&data) != nil || len(data.Predictions.CP) == 0 {
		return nil, false
	}
	rows := data.Predictions.CP
	for i := range rows {
		at, err := time.Parse(noaaCurrentTimeFormat, rows[i].Time)
		if err != nil {
			return nil, false
		}
		rows[i].At = at
	}
	return rows, true
}

func (s *conditionsService) current(ctx context.Context, now time.Time, lat, lon float64) *pointCurrent {
	if ctx.Err() != nil {
		return nil
	}
	stations, err := s.currentStations()
	if err != nil {
		return nil
	}
	st, err := selectPointCurrentStation(stations, lat, lon)
	if err != nil || st == nil || ctx.Err() != nil {
		return nil
	}
	load := func(interval string) []pointSample {
		key := fmt.Sprintf("%s/%d/%s/%s", st.ID, st.CurrBin, now.Format("20060102"), interval)
		rows, _ := s.currents.get(ctx, key, time.Hour, func() ([]pointSample, bool) {
			return s.predictions(*st, now, interval)
		})
		return rows
	}
	samples := load("6")
	var best *pointSample
	for i := range samples {
		row := &samples[i]
		delta := absDuration(row.At.Sub(now))
		if row.Velocity != nil && delta <= 3*time.Minute && (best == nil || delta < absDuration(best.At.Sub(now))) {
			best = row
		}
	}
	if best == nil {
		return nil
	}
	v := *best.Velocity
	result := &pointCurrent{
		StationID: st.ID, StationName: st.Name, DistanceNM: round1(st.DistanceNM),
		PredictedAt: best.At, SpeedKT: math.Abs(v), Phase: "slack",
	}
	switch {
	case v > 0.05:
		result.Phase, result.MeanToward = "flood", best.Flood
	case v < -0.05:
		result.Phase, result.MeanToward = "ebb", best.Ebb
	}
	if d := result.MeanToward; d != nil && (*d < 0 || *d > 360) {
		result.MeanToward = nil
	}
	for _, e := range load("max_slack") {
		if e.Type == "slack" && e.At.After(now) && (result.NextSlack == nil || e.At.Before(*result.NextSlack)) {
			at := e.At
			result.NextSlack = &at
		}
	}
	return result
}
