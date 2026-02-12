package model

import "time"

type ConversionRecord struct {
	From      string    `json:"from"`
	To        string    `json:"to"`
	Amount    float64   `json:"amount"`
	Result    float64   `json:"result"`
	Timestamp time.Time `json:"timestamp"`
}
