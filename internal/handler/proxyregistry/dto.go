package proxyregistry

type DTO struct {
	Type     string `json:"type,omitempty"`
	Country  string `json:"country,omitempty"`
	Rotation string `json:"rotation,omitempty"`
	Source   string `json:"source,omitempty"`
	Proxy    string `json:"proxy,omitempty"`
}
