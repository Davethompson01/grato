package models

type Node struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	File     string `json:"file"`
	Package  string `json:"package"`
	Position string `json:"position,omitempty"`
	Type     string `json:"type,omitempty"`
	Receiver string `json:"receiver,omitempty"`
}
