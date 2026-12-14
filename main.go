package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"strings"
	"time"
)

type Song struct {
	Title    string `json:"title"`
	Seconds  int    `json:"seconds"`
	Priority int    `json:"priority"`
}
type Request struct {
	Limit int    `json:"limit_seconds"`
	Songs []Song `json:"songs"`
}
type Plan struct {
	Songs    []Song `json:"songs"`
	Seconds  int    `json:"seconds"`
	Priority int    `json:"priority"`
}

func (q Request) validate() error {
	if q.Limit < 1 || q.Limit > 14400 {
		return errors.New("limit_seconds must be 1–14400")
	}
	if len(q.Songs) < 1 || len(q.Songs) > 100 {
		return errors.New("provide 1–100 songs")
	}
	for _, s := range q.Songs {
		if strings.TrimSpace(s.Title) == "" || s.Seconds < 1 || s.Priority < 1 || s.Priority > 100 {
			return errors.New("each song needs a title, positive seconds and priority 1–100")
		}
	}
	return nil
}

func respond(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func plan(w http.ResponseWriter, r *http.Request) {
	fail := func(status int, msg string) { respond(w, status, map[string]string{"error": msg}) }
	if media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); media != "application/json" {
		fail(415, "expected application/json")
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 65536))
	if err != nil {
		var size *http.MaxBytesError
		if errors.As(err, &size) {
			fail(413, "body exceeds 64 KiB")
		} else {
			fail(400, "cannot read body")
		}
		return
	}
	var q Request
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if dec.Decode(&q) != nil || dec.Decode(new(any)) != io.EOF {
		fail(400, "expected one JSON object with known fields")
		return
	}
	if err := q.validate(); err != nil {
		fail(422, err.Error())
		return
	}
	respond(w, 200, choose(q))
}

func routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/plan", plan)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })
	return mux
}
func main() {
	server := http.Server{Addr: "127.0.0.1:8080", Handler: routes(), ReadTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second}
	log.Fatal(server.ListenAndServe())
}
