package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRadarFrameIndex(t *testing.T) {
	now := time.Date(2026,11,29,14,33,0,0,time.UTC)
	body := []byte("<a href=\"n0q_202611291430.png\">a</a><a href=\"n0q_202611291435.png\">future</a><a href=\"n0q_202611291432.png\">off cadence</a><a href=\"n0q_202611291425.wld\">world</a><a href=\"n0q_202611281430.png\">wrong day</a><a href=\"n0q_202611291300.png\">old</a>")
	if got:=newestRadarFrame(body,now,now).Format(radarFrameLayout);got!="202611291430" {t.Fatal(got)}
	if got:=newestRadarFrame([]byte("<a href=\"n0q_202611291300.png\">old</a>"),now,now);!got.IsZero(){t.Fatal(got)}
}

func TestRadarFrameService(t *testing.T) {
	now:=time.Date(2026,11,29,0,3,0,0,time.UTC)
	calls:=0
	fail:=false
	upstream:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		calls++
		if r.Header.Get("Authorization")!="" || r.Header.Get("Cookie")!="" {t.Error("credential leak")}
		if fail {w.WriteHeader(503);return}
		if strings.Contains(r.URL.Path,"2026/11/28") {fmt.Fprint(w,"<a href=\"n0q_202611282355.png\">frame</a>")}
	}))
	defer upstream.Close()
	s:=&radarFrameService{client:upstream.Client(),base:upstream.URL+"/",now:func()time.Time{return now}}
	check:=func(method,path string,status int,contains string){
		t.Helper()
		rec:=httptest.NewRecorder()
		s.ServeHTTP(rec,httptest.NewRequest(method,path,nil))
		if rec.Code!=status || !strings.Contains(rec.Body.String(),contains) || rec.Header().Get("Cache-Control")!="no-store" {t.Fatalf("%d %s",rec.Code,rec.Body.String())}
	}
	check("GET","/api/map/radar-frame",200,"202611282355")
	check("GET","/api/map/radar-frame",200,"202611282355")
	if calls!=2 {t.Fatal(calls)}
	check("POST","/api/map/radar-frame",405,"")
	check("GET","/api/map/radar-frame?url=x",400,"")
	fail=true
	now=now.Add(2*time.Minute)
	check("GET","/api/map/radar-frame",200,"202611282355")
	now=now.Add(31*time.Minute)
	check("GET","/api/map/radar-frame",503,"unavailable")
}
