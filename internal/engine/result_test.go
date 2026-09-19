package engine

import (
	"encoding/json"
	"reconix/internal/scanner"
	"testing"
)

func TestScanResultJSONContract(t *testing.T) {
	result := ScanResult{
		SchemaVersion: "1.0",
		Scan:          ScanMetadata{Target: "example.com"},
		Results: map[string][]scanner.Observation{
			"dns": {{Type: "dns", Evidence: map[string]any{"ip": "192.0.2.1"}}},
		},
	}
	data, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	var decoded ScanResult
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.SchemaVersion != "1.0" || decoded.Scan.Target != "example.com" {
		t.Fatalf("unexpected contract: %+v", decoded)
	}
	if len(decoded.Results["dns"]) != 1 {
		t.Fatalf("missing structured result: %+v", decoded.Results)
	}
}
