package main

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"regexp"
	"strings"
)

const (
	poiOriginsEnv      = "SAILING_POI_ALLOWED_ORIGINS"
	poiMaxOrigins      = 16
	poiMaxOriginsBytes = 4096
)

// Syntax validation only: only exact entries supplied by the operator are allowed.
var poiPreviewOriginSyntax = regexp.MustCompile(`^https://[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.sailing-gps-map\.pages\.dev$`)

func parsePOIAllowedOrigins(raw string) (map[string]bool, error) {
	if len(raw) > poiMaxOriginsBytes {
		return nil, errors.New("configuration exceeds 4096 bytes")
	}
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	var entries []string
	if err := json.Unmarshal([]byte(raw), &entries); err != nil || entries == nil {
		return nil, errors.New("expected a JSON array of HTTPS preview origins")
	}
	if len(entries) > poiMaxOrigins {
		return nil, errors.New("too many preview origins (maximum 16)")
	}
	allowed := make(map[string]bool, len(entries))
	for _, origin := range entries {
		if !poiPreviewOriginSyntax.MatchString(origin) {
			return nil, errors.New("invalid preview origin; expected exact HTTPS GPS Map Pages host")
		}
		if allowed[origin] {
			return nil, errors.New("duplicate preview origin")
		}
		allowed[origin] = true
	}
	return allowed, nil
}

func loadPOIAllowedOrigins() map[string]bool {
	allowed, err := parsePOIAllowedOrigins(os.Getenv(poiOriginsEnv))
	if err != nil {
		log.Printf("Sailing POI %s rejected: %s; production-only CORS", poiOriginsEnv, err)
		return nil
	}
	log.Printf("Sailing POI CORS: production plus %d configured preview origins", len(allowed))
	return allowed
}
