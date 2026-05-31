package main

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strconv"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx context.Context

	*TableView
	Error string
}

type TableView struct {
	Path                 string
	Transactions         []Transaction
	FilteredTransactions []Transaction
	Headers              []string
	Filter               Filter
	ParseWarnings        []ParseWarning
}

func newTableView(p string, txs []Transaction, warnings []ParseWarning) *TableView {
	return &TableView{
		Path:                 p,
		Transactions:         txs,
		FilteredTransactions: txs,
		Headers:              headers[:],
		Filter:               Filter{},
		ParseWarnings:        warnings,
	}
}

type Filter struct {
	Side string
	Nozz int
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) OpenFile() string {
	p, err := openFileDialog(a.ctx)
	if err != nil {
		a.Error = fmt.Sprintf("open file dialog: %s", err)
		return a.renderTemplate()
	}
	if p == "" {
		a.Error = ""
		return a.renderTemplate()
	}

	f, err := os.Open(p)
	if err != nil {
		a.Error = fmt.Sprintf("open file: %s", err)
		return a.renderTemplate()
	}
	defer f.Close()

	txs, warnings, err := parseTransactions(f)
	if err != nil {
		a.Error = fmt.Sprintf("parsefile: %s", err)
		return a.renderTemplate()
	}

	a.TableView = newTableView(p, txs, warnings)
	a.Error = ""

	return a.renderTemplate()
}

func (a *App) CloseFile() string {
	a.TableView = nil

	return a.renderTemplate()
}

func openFileDialog(ctx context.Context) (string, error) {
	p, err := runtime.OpenFileDialog(ctx, runtime.OpenDialogOptions{
		Title: "Select a transaction log",
		Filters: []runtime.FileFilter{
			{
				DisplayName: "Text or dat files",
				Pattern:     "*.TXT;*.txt;*.DAT;*.dat",
			},
		},
	})

	if err != nil {
		return "", fmt.Errorf("open file dialog: %w", err)
	}
	return p, nil
}

func (a *App) ApplyFilter(side string, nozz string) string {
	if a.TableView == nil {
		return a.renderTemplate()
	}

	a.Filter.Side = side

	nozzNum, _ := strconv.Atoi(nozz)
	// if there is an error itll be 0 ("ALL")
	a.Filter.Nozz = nozzNum

	return a.renderTemplate()
}

func (a *App) filterTransactions() []Transaction {
	return slices.Collect(func(yield func(Transaction) bool) {
		for _, tx := range a.Transactions {
			if a.Filter.Side != "" && tx.Side != a.Filter.Side {
				continue
			}

			if a.Filter.Nozz != 0 && tx.Noz != a.Filter.Nozz {
				continue
			}

			if !yield(tx) {
				return
			}
		}
	})
}
