package validation

import "encoding/json"

// MarshalJSON makes warnings an array even for the untouched strict stub's
// zero-value report, and spells out the implicit strict mode on the wire.
func (r EntailmentGateReport) MarshalJSON() ([]byte, error) {
	type wire EntailmentGateReport
	if r.Mode == "" {
		r.Mode = "strict"
	}
	if r.Warnings == nil {
		r.Warnings = []GateWarning{}
	}
	return json.Marshal(wire(r))
}

// GateWarning describes a policy restriction on a certified loose reading.
type GateWarning struct {
	Line        int      `json:"line,omitempty"`
	Rules       []string `json:"rules,omitempty"`
	Step        int      `json:"step"`
	Rule        string   `json:"rule"`
	Why         string   `json:"why"`
	Hint        string   `json:"hint"`
	Reading     string   `json:"reading"`
	Alternative string   `json:"alternative"`
}
