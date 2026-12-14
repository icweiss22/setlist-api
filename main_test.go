package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAgainstAllSubsets(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	for trial := 0; trial < 500; trial++ {
		q := Request{Limit: 1 + rng.Intn(50)}
		for i := 0; i < 9; i++ {
			q.Songs = append(q.Songs, Song{fmt.Sprint(i), 1 + rng.Intn(25), 1 + rng.Intn(8)})
		}
		wantP, wantS := 0, 0
		for mask := 0; mask < 1<<len(q.Songs); mask++ {
			p, s := 0, 0
			for i, song := range q.Songs {
				if mask&(1<<i) != 0 {
					p += song.Priority
					s += song.Seconds
				}
			}
			if s <= q.Limit && (p > wantP || p == wantP && s > wantS) {
				wantP, wantS = p, s
			}
		}
		got := choose(q)
		p, s, next := 0, 0, 0
		for _, song := range got.Songs {
			for next < len(q.Songs) && q.Songs[next] != song {
				next++
			}
			if next == len(q.Songs) {
				t.Fatalf("invalid subsequence: %+v", got)
			}
			next++
			p += song.Priority
			s += song.Seconds
		}
		if p != wantP || s != wantS || got.Priority != p || got.Seconds != s {
			t.Fatalf("%+v: got %+v, want priority %d in %d seconds", q, got, wantP, wantS)
		}
	}
}

func TestAPI(t *testing.T) {
	h := routes()
	const valid = `{"limit_seconds":300,"songs":[{"title":"A","seconds":240,"priority":9},{"title":"B","seconds":150,"priority":6},{"title":"C","seconds":150,"priority":6}]}`
	for _, tc := range []struct {
		body   string
		status int
	}{
		{valid, 200}, {valid + "{}", 400}, {`{"extra":1}`, 400}, {"{", 400}, {"{}", 422}, {strings.Repeat(" ", 65537), 413},
		{strings.Replace(valid, "300", "14401", 1), 422}, {strings.Replace(valid, "240", "-1", 1), 422},
	} {
		r := httptest.NewRequest("POST", "/v1/plan", strings.NewReader(tc.body))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.status || !json.Valid(w.Body.Bytes()) {
			t.Fatalf("expected %d, got %d %s", tc.status, w.Code, w.Body)
		}
		if tc.status == 200 {
			var p Plan
			if err := json.Unmarshal(w.Body.Bytes(), &p); err != nil || p.Priority != 12 || p.Seconds != 300 || len(p.Songs) != 2 {
				t.Fatal(p, err)
			}
		}
	}
	for _, tc := range []struct {
		method, path string
		status       int
	}{{"GET", "/healthz", 204}, {"GET", "/v1/plan", 405}, {"POST", "/v1/plan", 415}} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
		if w.Code != tc.status {
			t.Errorf("%v: got %d", tc, w.Code)
		}
	}
}
