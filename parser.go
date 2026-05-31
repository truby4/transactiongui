package main

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type ParseWarning struct {
	LineNumber int
	Line       string
	Message    string
}

func parseTransactions(r io.Reader) ([]Transaction, []ParseWarning, error) {
	scanner := bufio.NewScanner(r)

	lines := []string{}

	for scanner.Scan() {
		lines = append(lines, strings.TrimSpace(scanner.Text()))
	}

	if err := scanner.Err(); err != nil {
		return nil, nil, fmt.Errorf("read transactions: %w", err)
	}

	if len(lines) == 0 {
		return nil, nil, fmt.Errorf("empty file")
	}

	if lines[0] != "Transaction-Datas" {
		return nil, nil, fmt.Errorf("file start not matching, should be %q, not %q", "Transaction-Datas", lines[0])
	}

	var txs []Transaction
	var warnings []ParseWarning
	var tx *Transaction

	var headerRe = regexp.MustCompile(`^(\d+)\s+(\d{2}/\d{2}/\d{2})\s+(\d{2}:\d{2}:\d{2})\s+Side\s+(\S+)\s+Noz\s+(\d+)\s*$`)
	var seqRe = regexp.MustCompile(`^\s*SeqNr:\s+(\d+)\s+Vol:\s+(\d+)\s+Am:\s+(\d+)\s+UP:\s+(\d+)\s*$`)
	var presetRe = regexp.MustCompile(`^\s*Preset Type:\s+(\d+)\s+Vol Preset:\s+(\d+)\s*$`)
	var durationRe = regexp.MustCompile(`^\s*Duration:\s+(\d+)s\s+ReasonEOT:\s+(\d+)\s*$`)
	var maxFlowRe = regexp.MustCompile(`^\s*MaxFlowRate:\s+(\d+)(?:\s+Temperature\s+(\d+))?\s*$`)

	// check transaction is not nil
	// each row check checks to see if transaction has been created
	// if it hasnt itll keep skipping till it finds a header
	// this may miss some corrupted transactions but better than alternative
	txCheck := func(lineNumber int, line, msg string) bool {
		if tx == nil {
			warnings = append(warnings, ParseWarning{
				LineNumber: lineNumber,
				Line:       line,
				Message:    msg,
			})
			return true
		}
		return false
	}

	appendWarnings := func(lineNumber int, line string, msgs []string) {
		for _, msg := range msgs {
			warnings = append(warnings, ParseWarning{
				LineNumber: lineNumber,
				Line:       line,
				Message:    msg,
			})
		}
	}

	// now start to parse skipping file header and the blank space
	for i, line := range lines[2:] {
		lineNumber := i + 3
		// if line is blank it must be between transactions
		if line == "" {
			if tx != nil {
				txs = append(txs, *tx)
				tx = nil
			}
			continue
		}

		// new transaction made when the header is found
		if matches := headerRe.FindStringSubmatch(line); matches != nil {
			tx = newTransaction()

			// if theres an error with header parsing..
			if w := tx.parseHeader(matches); w != nil {
				for _, msg := range w {
					warnings = append(warnings, ParseWarning{
						LineNumber: lineNumber,
						Line:       line,
						Message:    msg,
					})
				}
			}
			tx.RawData = append(tx.RawData, line)
			continue
		}

		if matches := seqRe.FindStringSubmatch(line); matches != nil {
			if txCheck(lineNumber, line, "sequence row found before transaction header") {
				continue
			}

			if w := tx.parseSeqRow(matches); w != nil {
				appendWarnings(lineNumber, line, w)
			}
			tx.RawData = append(tx.RawData, line)
			continue
		}

		if matches := presetRe.FindStringSubmatch(line); matches != nil {
			if txCheck(lineNumber, line, "preset row found before transaction header") {
				continue
			}

			if w := tx.parsePresetRow(matches); w != nil {
				appendWarnings(lineNumber, line, w)
			}
			tx.RawData = append(tx.RawData, line)
			continue
		}

		if matches := durationRe.FindStringSubmatch(line); matches != nil {
			if txCheck(lineNumber, line, "duration row found before transaction header") {
				continue
			}

			if w := tx.parseDurationRow(matches); w != nil {
				appendWarnings(lineNumber, line, w)
			}
			tx.RawData = append(tx.RawData, line)
			continue
		}

		if matches := maxFlowRe.FindStringSubmatch(line); matches != nil {
			if txCheck(lineNumber, line, "maxflow row found before transaction header") {
				continue
			}

			if w := tx.parseMaxFlowRow(matches); w != nil {
				appendWarnings(lineNumber, line, w)
			}
			tx.RawData = append(tx.RawData, line)
			continue
		}
	}

	// just incase no blank line at bottom of file
	if tx != nil {
		txs = append(txs, *tx)
		tx = nil
	}

	return txs, warnings, nil
}

func (t *Transaction) parseHeader(s []string) (w []string) {
	// e.g. "10172  07/03/26 17:10:49  Side A    Noz 1"
	datePart := s[2]
	timePart := s[3]
	dateTime, err := time.Parse("01/02/06 15:04:05", datePart+" "+timePart)
	if err != nil {
		w = append(w, fmt.Sprintf("parse date time %q %q: %s", datePart, timePart, err))
	} else {
		t.Date = dateTime
	}

	nozzle, err := strconv.Atoi(s[5])
	if err != nil {
		w = append(w, fmt.Sprintf("parse nozzle to int error: %s", err))
	} else {
		t.Noz = nozzle
	}

	t.ID = s[1]
	t.Side = s[4]

	return w
}

func (t *Transaction) parseSeqRow(s []string) (w []string) {
	// e.g. "SeqNr: 9249 Vol:      691 Am:      986 UP:   1427"
	seqNo, err := strconv.Atoi(s[1])
	if err != nil {
		w = append(w, fmt.Sprintf("parse seqnum to int error: %s", err))
	} else {
		t.SeqNr = seqNo
	}

	vol, err := strconv.Atoi(s[2])
	if err != nil {
		w = append(w, fmt.Sprintf("parse volume to int error: %s", err))
	} else {
		t.Volume = vol
	}

	am, err := strconv.Atoi(s[3])
	if err != nil {
		w = append(w, fmt.Sprintf("parse amount to int error: %s", err))
	} else {
		t.Amount = am
	}

	up, err := strconv.Atoi(s[4])
	if err != nil {
		w = append(w, fmt.Sprintf("parse unitprice to int error: %s", err))
	} else {
		t.UnitPrice = up
	}

	return w
}

func (t *Transaction) parsePresetRow(s []string) (w []string) {
	// e.g. "Preset Type: 2 Vol Preset:      0"
	preset, err := strconv.Atoi(s[1])
	if err != nil {
		w = append(w, fmt.Sprintf("parse preset to int error: %s", err))
	} else {
		t.PresetType = preset
	}

	volPreset, err := strconv.Atoi(s[2])
	if err != nil {
		w = append(w, fmt.Sprintf("parse volume to int error: %s", err))
	} else {
		t.VolPreset = volPreset
	}

	return w
}

func (t *Transaction) parseDurationRow(s []string) (w []string) {
	// e.g. "Duration:   1s ReasonEOT: 1"
	duration, err := strconv.Atoi(s[1])
	if err != nil {
		w = append(w, fmt.Sprintf("parse duration to int error: %s", err))
	} else {
		t.Duration = duration
	}

	reasonEOT, err := strconv.Atoi(s[2])
	if err != nil {
		w = append(w, fmt.Sprintf("parse reasonEOT to int error: %s", err))
	} else {
		t.ReasonEOT = reasonEOT
	}

	return w
}

func (t *Transaction) parseMaxFlowRow(s []string) (w []string) {
	// e.g. "MaxFlowRate:   40   Temperature 878"
	maxFlow, err := strconv.Atoi(s[1])
	if err != nil {
		w = append(w, fmt.Sprintf("parse maxflow to int error: %s", err))
	}

	t.MaxFlowRate = maxFlow

	if len(s) > 2 && s[2] > "" {
		temp, err := strconv.Atoi(s[2])
		if err != nil {
			w = append(w, fmt.Sprintf("parse temp to int error: %s", err))
		} else {
			t.Temperature = temp
		}

	}
	return w
}
