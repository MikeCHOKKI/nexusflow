package telemetry

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"testing"
)

func TestLibraryMessagesAreJSONLinesWithTheRequestIdentifier(t *testing.T) {
	var out bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(newLogger(&out, "api-gateway"))
	defer slog.SetDefault(previous)

	LibraryLogger{}.Printf(WithRequestID(t.Context(), "abc"), "failed to dial after %d attempts", 5)

	var line map[string]any
	if err := json.Unmarshal(out.Bytes(), &line); err != nil {
		t.Fatalf("not a JSON line: %q", out.String())
	}
	if line["msg"] != "failed to dial after 5 attempts" || line["level"] != "WARN" || line["request_id"] != "abc" {
		t.Errorf("unexpected line: %v", line)
	}
}
