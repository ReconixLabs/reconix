package engine

import (
	"time"

	"reconix/internal/scanner"
)

type ScanResult struct {
	SchemaVersion string                           `json:"schema_version"`
	Scan          ScanMetadata                     `json:"scan"`
	Results       map[string][]scanner.Observation `json:"results"`
	Error         string                           `json:"error,omitempty"`
}

type ScanMetadata struct {
	Target      string    `json:"target"`
	StartedAt   time.Time `json:"started_at"`
	CompletedAt time.Time `json:"completed_at"`
}
