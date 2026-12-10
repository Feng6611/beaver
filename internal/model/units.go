package model

// InstallUnit is the smallest boundary delegated to an original installer.
// Copies are path summaries; safety decisions use the complete Report facts.
type UnitCopy struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	Path             string `json:"path"`
	RealPath         string `json:"real_path"`
	RuntimeComponent bool   `json:"runtime_component,omitempty"`
}
type InstallUnit struct {
	ID          string     `json:"id"`
	Kind        string     `json:"kind"`
	OwnerDetail string     `json:"owner_detail"`
	Root        string     `json:"root"`
	Copies      []UnitCopy `json:"copies"`
	Notes       []string   `json:"notes"`
}

func ProviderCount(t Tool) int {
	ids := map[string]bool{}
	for _, c := range t.Copies {
		if c.UnitID != "" {
			ids[c.UnitID] = true
		}
	}
	return len(ids)
}
