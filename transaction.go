package main

import "time"

type Transaction struct {
	ID          string
	Date        time.Time // don't really need it as time.Time?
	Side        string
	Noz         int
	SeqNr       int
	Volume      int // centilitres, e.g. 3636 = 36.36 L
	Amount      int // pence, e.g. 4680 = £46.80
	UnitPrice   int // pence per litre, e.g. 1287 = 128.7p/L
	PresetType  int
	VolPreset   int
	Duration    int // seconds
	ReasonEOT   int
	MaxFlowRate int
	Temperature int
	RawData     []string
}

func newTransaction() *Transaction {
	return &Transaction{
		ID:          "",
		Date:        time.Date(1900, 1, 1, 0, 0, 0, 0, time.Local),
		Side:        "",
		Noz:         -1,
		SeqNr:       -1,
		Volume:      -1,
		Amount:      -1,
		UnitPrice:   -1,
		PresetType:  -1,
		VolPreset:   -1,
		Duration:    -1,
		ReasonEOT:   -1,
		MaxFlowRate: -1,
		Temperature: -1,
	}
}

var headers = [...]string{
	"ID",
	"Date",
	"Side",
	"Noz",
	"SeqNr",
	"Volume",
	"Amount",
	"UnitPrice",
	"PresetType",
	"VolPreset",
	"Duration",
	"ReasonEOT",
	"MaxFlowRate",
	"Temperature",
}
