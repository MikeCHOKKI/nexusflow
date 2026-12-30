package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

// answering starts a service whose /health gives this answer.
func answering(t *testing.T, code int, body string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(code)
		w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestStatesAreThoseGivenByTheServices(t *testing.T) {
	stopped := httptest.NewServer(nil)
	stopped.Close()
	probe := NewServiceProbe("fine=" + answering(t, 200, `{"status":"up","dependencies":{"postgres":"up"}}`) +
		", slowed=" + answering(t, 200, `{"status":"degraded","dependencies":{"postgres":"up","redis":"down"}}`) +
		",broken=" + answering(t, 503, `{"status":"down","dependencies":{"smtp":"down","redis":"down"}}`) +
		",strange=" + answering(t, 200, `<html>`) +
		",stopped=" + stopped.URL)

	want := []ServiceState{
		{Name: "fine", Status: "up", Missing: []string{}},
		{Name: "slowed", Status: "degraded", Missing: []string{"redis"}},
		{Name: "broken", Status: "down", Missing: []string{"redis", "smtp"}},
		{Name: "strange", Status: "down", Missing: []string{}},
		{Name: "stopped", Status: "down", Missing: []string{}},
	}
	got := probe.States(context.Background())
	for i := range got {
		got[i].LatencyMs = 0
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

func TestPublicHealthHidesTheDependencies(t *testing.T) {
	probe := NewServiceProbe("service-user=" + answering(t, 200, `{"status":"degraded","dependencies":{"redis":"down"}}`))
	rec := httptest.NewRecorder()
	NewHealthHandler(probe).Check(rec, httptest.NewRequest(http.MethodGet, "/health", nil))

	var body struct{ Data map[string]any }
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"status": "degraded", "services": map[string]any{"service-user": "degraded"}}
	if !reflect.DeepEqual(body.Data, want) {
		t.Errorf("got %v, want %v", body.Data, want)
	}
}
