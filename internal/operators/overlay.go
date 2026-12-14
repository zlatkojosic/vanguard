package operators

import (
	"strconv"
	"strings"
)

const DefaultCurrency = "KM"

// Overlay is voucher amounts + currency from Fulgor. Empty fields keep catalog defaults.
type Overlay struct {
	Currency  string
	Languages []string // languages the POS may use, default first; empty allows all
	Amounts   map[string][]int
	Limits    map[string]Limit
	Info      map[string][]string // extra slip lines per service, from Fulgor operators.json
}

// InfoFor returns the configured extra slip lines for a service.
func (o Overlay) InfoFor(service string) []string {
	return o.Info[service]
}

// Limit is the allowed direct-entry amount range for one service. Zero fields keep catalog defaults.
type Limit struct {
	Min, Max int
}

// CustomRange returns the direct-entry range for service, falling back per field to the given defaults.
func (o Overlay) CustomRange(service string, defMin, defMax int) (int, int) {
	l := o.Limits[service]
	if l.Min > 0 {
		defMin = l.Min
	}
	if l.Max > 0 {
		defMax = l.Max
	}
	return defMin, defMax
}

func (o Overlay) CurrencyOr(def string) string {
	c := strings.TrimSpace(o.Currency)
	if c == "" {
		return def
	}
	return c
}

func (o Overlay) amountsFor(service string, fallback []int) []int {
	if o.Amounts != nil {
		if a, ok := o.Amounts[service]; ok && len(a) > 0 {
			return a
		}
	}
	return fallback
}

// ApplyOverlay replaces voucher amount tiles when Fulgor sent a catalog for this service.
func ApplyOverlay(id string, sc Screen, ov Overlay) Screen {
	f, _, ok := FlowByRoute(id)
	if !ok || f == nil || f.Amounts == nil {
		return sc
	}
	if !strings.HasSuffix(id, ".recharge") && !strings.HasSuffix(id, ".vrecharge") {
		return sc
	}
	amounts := ov.amountsFor(f.Service, f.Amounts)
	cur := ov.CurrencyOr(DefaultCurrency)
	out := Screen{Kind: "menu"}
	for _, a := range amounts {
		out.Items = append(out.Items, buyItem(strconv.Itoa(a), strconv.Itoa(a)+" "+cur))
	}
	for _, it := range sc.Items {
		if act := Decode(it.ID); act.Kind != ActBuy {
			out.Items = append(out.Items, it)
		}
	}
	return out
}
