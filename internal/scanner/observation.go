package scanner

// Observation is the machine-readable form of one Reconix discovery.
type Observation struct {
	Type     string         `json:"type"`
	Evidence map[string]any `json:"evidence"`
}
