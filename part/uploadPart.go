package part

import "time"

type UploadPart struct {
	ID string
	State string
	Priority int
	Enabled bool
	Tags map[string]string
	UpdatedAt time.Time
}

func (e UploadPart) Clone() UploadPart {
	out := e
	out.Tags = e.Tags
	return out
}

func (e *UploadPart) AddTag(key, value string) {
	if e.Tags == nil { e.Tags = make(map[string]string) }
	e.Tags[key] = value
}
