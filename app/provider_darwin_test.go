package main

import "testing"

func TestParseMac(t *testing.T) {
	ts, err := parseMac([]byte(`[{"id":"com.spotify.client","title":"T","playing":true,"pos":3.5,"dur":200,"art":"https://x/y"}]`))
	if err != nil || len(ts) != 1 || ts[0].Dur != 200 || ts[0].ArtID != "https://x/y" {
		t.Fatalf("%+v %v", ts, err)
	}
}

// 真的跑一次腳本：就算沒有東西在播，也要回傳合法的清單。
func TestScriptRuns(t *testing.T) {
	ts, err := newProvider().Poll()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d 筆", len(ts))
}
