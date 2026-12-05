package models

type Edge struct {
    ID     string `json:"id"`
    From   string `json:"from"`
    To     string `json:"to"`
    Kind   string `json:"kind"`
}