package main

import (
 "fmt"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
 "time"
)

func TestTileDiagnosticServerAuthorization(t *testing.T) {
 role := "admin"
 authority := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
  fmt.Fprintf(w, `{"user":"test","role":%q,"expiresAt":%q}`, role, time.Now().Add(time.Hour).UTC().Format(time.RFC3339))
 }))
 defer authority.Close()
 gate, err := NewSailingHTTPAuth(&SailingSuiteGate{ProfileURL: authority.URL, Client: authority.Client()})
 if err != nil { t.Fatal(err) }
 handler := gate.ProtectWeather(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request) {
  fmt.Fprint(w, sailingTileAdmin(r.Context()))
 }))
 for _, test := range []struct{ role, path, method string; token bool; status int; body string }{
  {"admin","/api/map/tile-diagnostics","GET",true,204,""},
  {"user","/api/map/tile-diagnostics","GET",true,403,"administrator required"},
  {"guest","/api/map/tile-diagnostics","GET",true,403,"administrator required"},
  {"admin","/api/map/tile-diagnostics","GET",false,401,""},
  {"admin","/api/map/tile-diagnostics","POST",true,405,""},
  {"admin","/report?format=json","GET",true,200,"true"},
  {"user","/report?format=json&tile_diag=1","GET",true,200,"false"},
  {"guest","/report?format=json","GET",true,200,"false"},
  {"admin","/health","GET",true,200,"false"},
 } {
  role=test.role
  req:=httptest.NewRequest(test.method,"https://weather.themauris.org"+test.path,nil)
  req.Header.Set("X-Role","admin")
  if test.token { req.Header.Set("Authorization","Bearer "+strings.Repeat("a",64)) }
  rec:=httptest.NewRecorder()
  handler.ServeHTTP(rec,req)
  if rec.Code!=test.status || !strings.Contains(rec.Body.String(),test.body) {
   t.Errorf("%s %s: got %d %q; want %d %q",test.role,test.path,rec.Code,rec.Body.String(),test.status,test.body)
  }
 }
}

func TestTileDiagnosticTemplateConditional(t *testing.T) {
 page := readSailingUITemplate("web/templates/sailing.html")
 if !strings.Contains(page,"{{if .TileDiagnosticsAdmin}}\n// Embedded only") ||
    !strings.Contains(page,"installTileDiagnostics(map, el, [") {
  t.Fatal("administrator diagnostic template guard missing")
 }
}

func TestTileDiagnosticRenderedAdminOnly(t *testing.T) {
 for _, planning := range []bool{false, true} {
  for _, admin := range []bool{false, true} {
   var output strings.Builder
   if err := sailingHTMLTemplate.Execute(&output, htmlReportData{PlanningDetails: planning, TileDiagnosticsAdmin: admin}); err != nil { t.Fatal(err) }
   if strings.Contains(output.String(), "function installTileDiagnostics(") != admin {
    t.Errorf("planning=%v admin=%v: unexpected diagnostic script visibility", planning, admin)
   }
  }
 }
}
