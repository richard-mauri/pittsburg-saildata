package main

import (
	"log"
	"os"
	"regexp"
)

const poiPreviewDisableEnv = "SAILING_POI_DISABLE_PREVIEWS"

// Only this Pages project's canonical branch aliases. This is a browser
// policy for public, credential-free reads, not an authentication boundary.
// A DNS label is limited to 63 bytes; do not accept truncated/noncanonical
// names, arbitrary deployment hashes, or aliases of other Pages projects.
var poiCanonicalPreviewOrigin = regexp.MustCompile(`^https://(feature|fix)-issue-[1-9][0-9]*\.sailing-gps-map\.pages\.dev$`)

func (p *poiService) poiOriginAllowed(origin string) bool {
	if origin == poiOrigin {
		return true
	}
	return !p.disablePreviewOrigins &&
		len(origin) <= len("https://")+63+len(".sailing-gps-map.pages.dev") &&
		poiCanonicalPreviewOrigin.MatchString(origin)
}

// Normal launches need no preview settings. The optional global emergency
// switch is not a per-branch allowlist; an invalid value disables previews.
func loadPOIPreviewsDisabled() bool {
	switch os.Getenv(poiPreviewDisableEnv) {
	case "", "0":
		return false
	case "1":
		log.Print("Sailing POI: canonical preview CORS disabled; production only")
	default:
		log.Print("Sailing POI: invalid preview disable setting; production only")
	}
	return true
}
