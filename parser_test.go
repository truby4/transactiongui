package main

import (
	"strings"
	"testing"
	"time"
)

func TestParser(t *testing.T) {
	input := strings.NewReader(`Transaction-Datas

27134  04/07/25 09:24:28  Side B    Noz 4
     SeqNr: 1113 Vol:     1420 Am:     2001 UP:   1409
     Preset Type: ffffff Vol Preset:  10000
     Duration:  44s ReasonEOT: 1
     MaxFlowRate:   35   Temperature 1335
     VolTot: 10296041  AmTot: 14495173 NbTot 3762

27133  04/07/25 09:21:56  Side A    Noz 4
     SeqNr: 6091 Vol:     2839 Am:     4000 UP:   1409
     Preset Type: 5 Vol Preset:  10000
     Duration:  74s ReasonEOT: 1
     MaxFlowRate:   36   Temperature 1285
     VolTot: 15352066  AmTot: 21526744 NbTot 5957

`)

	got, _, err := parseTransactions(input)

	if err != nil {
		t.Fatalf("Unexpected err during parse %s", err)
	}

	want := []Transaction{
		{
			ID:          "27134",
			Date:        time.Date(2025, 4, 7, 9, 24, 28, 0, time.UTC),
			Side:        "@",
			Noz:         4,
			SeqNr:       1113,
			Volume:      1420,
			Amount:      2001,
			UnitPrice:   1409,
			PresetType:  -1,
			VolPreset:   10000,
			Duration:    44,
			ReasonEOT:   1,
			MaxFlowRate: 35,
			Temperature: 1335,
			RawData: []string{
				"27134  04/07/25 09:24:28  Side B    Noz 4",
				"SeqNr: 1113 Vol:     1420 Am:     2001 UP:   1409",
				"Preset Type: 5 Vol Preset:  10000",
				"Duration:  44s ReasonEOT: 1",
				"MaxFlowRate:   35   Temperature 1335",
			},
		},
		{
			ID:          "27133",
			Date:        time.Date(2025, 4, 7, 9, 21, 56, 0, time.UTC),
			Side:        "A",
			Noz:         4,
			SeqNr:       6091,
			Volume:      2839,
			Amount:      4000,
			UnitPrice:   1409,
			PresetType:  5,
			VolPreset:   10000,
			Duration:    74,
			ReasonEOT:   1,
			MaxFlowRate: 36,
			Temperature: 1285,
			RawData: []string{
				"27133  04/07/25 09:21:56  Side A    Noz 4",
				"SeqNr: 6091 Vol:     2839 Am:     4000 UP:   1409",
				"Preset Type: 5 Vol Preset:  10000",
				"Duration:  74s ReasonEOT: 1",
				"MaxFlowRate:   36   Temperature 1285",
			},
		},
	}

	if len(got) != len(want) {
		t.Fatalf("got %d transactions, want %d", len(got), len(want))
	}
}
