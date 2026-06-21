package checks

type Result struct {
	Name        string   `json:"name"`
	Status      string   `json:"status"`
	Details     []string `json:"details"`
	Error       *string  `json:"error"`
	CheckedHost string   `json:"checked_host,omitempty"`
	DurationMS  int64    `json:"duration_ms,omitempty"`

	Members        []map[string]any `json:"-"`
	Nodes          []GarageNode     `json:"-"`
	ClusterHealthy *bool            `json:"-"`
}

type GarageNode struct {
	Name      string
	Connected bool
}
