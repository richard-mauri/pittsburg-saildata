package main

import (
 "context"
 "encoding/json"
 "os"
 "strings"
 "testing"

 "pittsburg-saildata/internal/poigrid"
)

func TestMarineAssetAndCommonPOIHTTP(t *testing.T) {
 m, err := loadMarineLayer("assets/marine_places.json")
 if err != nil || len(m.rows) != 465 { t.Fatal(err) }
 raw, err := os.ReadFile("assets/marine_places.json")
 if err != nil { t.Fatal(err) }
 raw[0] ^= 1
 if _, err = decodeMarineLayer(raw); err == nil { t.Fatal("modified asset accepted") }
 if _, err = loadMarineLayer("missing-marine-asset"); err == nil { t.Fatal("missing asset accepted") }
 links := 0
 for _, r := range m.rows { if r.website != "" { links++ } }
 if links == 0 || m.counts["pumpout"] != 0 { t.Fatal("website or pumpout mismatch") }
 p := poiTestService(func(_ context.Context, q poigrid.Query) (poigrid.Result,error) {
  if len(q.Categories) != 1 || q.Categories[0] != "coffee" { t.Fatal(q) }
  return poigrid.Result{Records: []json.RawMessage{poiTestRecord("coffee","poi-ovt-a")}},nil
 })
 p.marine = m
 p.allowedOrigins, err = parsePOIAllowedOrigins(`["`+poiPreviewFixture+`"]`)
 if err != nil { t.Fatal(err) }
 for _, origin := range []string{"", poiOrigin, poiPreviewFixture} {
  h := map[string]string{}
  if origin != "" { h["Origin"] = origin }
  w := poiTestRequest(p,"GET",poiStatusPath,h)
  var status poiStatus
  if w.Code != 200 || json.Unmarshal(w.Body.Bytes(),&status) != nil || status.CategoryCounts["marina"] != 234 || status.CategoryCounts["boat_ramp"] != 151 || status.CategoryCounts["marine_fuel"] != 80 || status.CategoryCounts["pumpout"] != 0 || status.DatasetVersion == nil || !strings.HasSuffix(*status.DatasetVersion,"-marine-"+marineAssetDigest) || w.Header().Get("Cache-Control") != "public, max-age=60" || w.Header().Get("Access-Control-Allow-Origin") != origin { t.Fatal(w.Code,w.Body.String(),w.Header()) }
  w = poiTestRequest(p,"GET",poiCategoriesPath,h)
  var cats poiCategoriesResponse
  if w.Code != 200 || json.Unmarshal(w.Body.Bytes(),&cats) != nil || !cats.Categories["marina"].Available || cats.Categories["pumpout"].Available { t.Fatal(w.Code,w.Body.String()) }
  path := poiTestBBox+"&category=marina&category=pumpout"
  w = poiTestRequest(p,"GET",path,h)
  var out poiBBoxResponse
  if w.Code != 200 || json.Unmarshal(w.Body.Bytes(),&out) != nil || len(out.Records) < 2 || len(out.UnavailableCategories) != 1 || out.UnavailableCategories[0] != "pumpout" { t.Fatal(w.Code,w.Body.String()) }
  last := ""
  for _, record := range out.Records { var wp poigrid.Waypoint; if json.Unmarshal(record.Waypoint,&wp) != nil || wp.ID <= last || wp.Category != record.ProviderCategories[0] { t.Fatal("order/category mismatch") }; last = wp.ID }
  tag := w.Header().Get("ETag")
  if tag == "" { t.Fatal("missing validator") }
  h["If-None-Match"] = tag
  w = poiTestRequest(p,"GET",path,h)
  if w.Code != 304 || w.Body.Len() != 0 { t.Fatal("conditional request",w.Code) }
  delete(h,"If-None-Match")
  w = poiTestRequest(p,"GET",poiAttributionPath,h)
  if w.Code != 200 || !strings.Contains(w.Body.String(),"REGIONAL MARINE FACILITIES") || !strings.Contains(w.Body.String(),"opendatacommons.org/licenses/odbl/1-0/") || w.Header().Get("Cache-Control") != "public, max-age=60" { t.Fatal("missing notice",w.Code) }
 }
 // The normal global bucket is intentionally bounded. Use a fresh service
 // for the remaining independent assertions.
 p = poiTestService(func(_ context.Context,q poigrid.Query)(poigrid.Result,error){return poigrid.Result{Records:[]json.RawMessage{poiTestRecord("coffee","poi-ovt-a")}},nil})
 p.marine=m
 p.allowedOrigins, err = parsePOIAllowedOrigins(`["`+poiPreviewFixture+`"]`)
 if err != nil { t.Fatal(err) }
 w := poiTestRequest(p,"GET",poiTestBBox+"&category=marina&limit=1",nil)
 var out poiBBoxResponse
 if w.Code != 200 || json.Unmarshal(w.Body.Bytes(),&out) != nil || !out.Truncated || len(out.Records) != 1 { t.Fatal("global limit",w.Code) }
 w = poiTestRequest(p,"OPTIONS",poiBBoxPath,map[string]string{"Origin":poiPreviewFixture,"Access-Control-Request-Method":"GET","Access-Control-Request-Headers":"If-None-Match"})
 if w.Code != 204 || w.Header().Get("Access-Control-Allow-Origin") != poiPreviewFixture || w.Header().Get("Access-Control-Allow-Credentials") != "" { t.Fatal("preview preflight",w.Code,w.Header()) }
 for _, origin := range []string{"https://other.pages.dev","https://preview.sailing-gps-map.pages.dev.evil.example","null"} {
  w = poiTestRequest(p,"GET",poiStatusPath,map[string]string{"Origin":origin})
  if w.Code != 403 || w.Header().Get("Access-Control-Allow-Origin") != "" { t.Fatal("unexpected origin",origin,w.Code) }
 }
}
