package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

const saildroneERDDAP = "https://data.pmel.noaa.gov/pmel/erddap"
const saildroneCatalogURL = saildroneERDDAP + "/tabledap/allDatasets.json?datasetID,title,dataStructure,maxTime"
const saildroneRecentWindow = 72 * time.Hour

var saildroneDatasetID = regexp.MustCompile(`(?i)^sd([0-9]+)_`)

type saildroneDataset struct {
	id    string
	title string
}

// Request explicit columns in order. Ongoing missions can have a null catalog
// maxTime, so use the timestamp in the observation itself to determine age.
func discoverSaildroneDatasets(client *http.Client, now time.Time) ([]saildroneDataset, error) {
	req, err := http.NewRequest(http.MethodGet, saildroneCatalogURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "pittsburg-saildata/"+appVersion)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("catalog HTTP %d", resp.StatusCode)
	}
	var payload struct {
		Table struct {
			ColumnNames []string
			Rows        [][]string
		}
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, (4<<20)+1))
	if err != nil {
		return nil, err
	}
	if len(body) > 4<<20 {
		return nil, fmt.Errorf("catalog response exceeds limit")
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}
	if strings.Join(payload.Table.ColumnNames, ",") != "datasetID,title,dataStructure,maxTime" || payload.Table.Rows == nil {
		return nil, fmt.Errorf("unexpected PMEL catalog schema")
	}
	var datasets []saildroneDataset
	for _, row := range payload.Table.Rows {
		if len(row) != 4 {
			return nil, fmt.Errorf("incomplete PMEL catalog row")
		}
		id, title := row[0], row[1]
		if row[2] == "table" && (strings.Contains(strings.ToLower(title), "saildrone") || saildroneDatasetID.MatchString(id)) {
			// Skip only archives whose published upper bound is already stale.
			// Missing or unparseable bounds require reading the latest observation.
			end, err := time.Parse(time.RFC3339Nano, row[3])
			if err == nil && now.Sub(end) > saildroneRecentWindow {
				continue
			}
			datasets = append(datasets, saildroneDataset{id, title})
		}
	}
	return datasets, nil
}

func loadSaildroneFeed(client *http.Client, now time.Time) SaildroneFeed {
	feed := SaildroneFeed{
		Updated:      now.UTC().Format(time.RFC3339),
		Source:       "NOAA PMEL public ERDDAP Saildrone datasets",
		Observations: []SaildroneObservation{},
	}
	datasets, err := discoverSaildroneDatasets(client, now)
	if err != nil {
		feed.CatalogError = err.Error()
		return feed
	}

	type report struct {
		obs SaildroneObservation
		err error
	}
	results := make(chan report, len(datasets))
	jobs := make(chan saildroneDataset, len(datasets))
	for _, ds := range datasets {
		jobs <- ds
	}
	close(jobs)
	var workers sync.WaitGroup
	for i := 0; i < min(4, len(datasets)); i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for ds := range jobs {
				obs, err := fetchLatestSaildroneObservation(client, ds.id, ds.title)
				results <- report{obs, err}
			}
		}()
	}
	workers.Wait()
	close(results)

	latest := make(map[string]SaildroneObservation)
	timestamps := make(map[string]time.Time)
	for r := range results {
		obs := r.obs
		if r.err != nil {
			feed.Errors = append(feed.Errors, obs.DatasetID+": "+r.err.Error())
			continue
		}
		t, err := time.Parse(time.RFC3339Nano, obs.Time)
		if err != nil || t.After(now) {
			feed.Errors = append(feed.Errors, obs.DatasetID+": invalid observation timestamp")
			continue
		}
		age := now.Sub(t)
		if age > saildroneRecentWindow {
			continue
		}
		previous := timestamps[obs.DroneID]
		if t.After(previous) || (t.Equal(previous) && obs.DatasetID < latest[obs.DroneID].DatasetID) {
			obs.AgeHours = age.Hours()
			latest[obs.DroneID] = obs
			timestamps[obs.DroneID] = t
		}
	}
	for _, obs := range latest {
		feed.Observations = append(feed.Observations, obs)
	}
	sort.Slice(feed.Observations, func(i, j int) bool {
		return feed.Observations[i].DroneID < feed.Observations[j].DroneID
	})
	sort.Strings(feed.Errors)
	return feed
}
