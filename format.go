package main

import (
	"fmt"
	"html/template"
	"time"
)

var templateFuncs = template.FuncMap{
	"formatString": func(s string) string {
		if s == "" {
			return "-"
		}
		return s
	},

	"formatPence": func(pence int) string {
		if pence < 0 {
			return "-"
		}
		return fmt.Sprintf("£%.2f", float64(pence)/100)
	},

	"formatVolume": func(centilitres int) string {
		if centilitres < 0 {
			return "-"
		}
		return fmt.Sprintf("%.2f L", float64(centilitres)/100)
	},

	"formatUnitPrice": func(unitPrice int) string {
		if unitPrice < 0 {
			return "-"
		}
		return fmt.Sprintf("%.1f p/L", float64(unitPrice)/10)
	},

	"formatTemp": func(temp int) string {
		if temp < 0 {
			return "-"
		}
		return fmt.Sprintf("%.2f °C", float64(temp)/100)
	},

	"formatDate": func(t time.Time) string {
		if t.IsZero() {
			return "-"
		}
		return t.Format("02/01/06, 15:04")
	},

	"formatNum": func(num int) string {
		if num < 0 {
			return "-"
		}
		return fmt.Sprintf("%d", num)
	},

	"formatPercent": func(value int) string {
		if value < 0 {
			return "-"
		}
		return fmt.Sprintf("%d%%", value)
	},

	"formatFlowRate": func(flow int) string {
		if flow < 0 {
			return "-"
		}
		return fmt.Sprintf("%d L/min", flow)
	},

	"formatDuration": func(secs int) string {
		if secs < 0 {
			return "-"
		}
		return fmt.Sprintf("%ds", secs)
	},
}
