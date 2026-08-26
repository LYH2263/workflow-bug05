package checkpoint

import "time"

// Record persists completed steps for resume.
type Record struct {
	RunID      string
	WorkflowID string
	Order      []string
	Names      map[string]string
	Completed  []string
	Current    string
	UpdatedAt  time.Time
	Valid      bool
}

// Clone returns a deep copy.
func (r *Record) Clone() *Record {
	if r == nil {
		return nil
	}
	out := *r
	out.Order = append([]string(nil), r.Order...)
	out.Completed = append([]string(nil), r.Completed...)
	if r.Names != nil {
		out.Names = make(map[string]string, len(r.Names))
		for k, v := range r.Names {
			out.Names[k] = v
		}
	}
	return &out
}
