package fulgor

import (
	"encoding/json"

	"nts/vanguard/internal/operators"
)

func ParseOperatorConfig(raw []byte) operators.Overlay {
	var body struct {
		OperatorConfig *struct {
			Currency  string   `json:"currency"`
			Languages []string `json:"languages"`
			Operators map[string]struct {
				Amounts []int    `json:"amounts"`
				Min     int      `json:"min"`
				Max     int      `json:"max"`
				Info    []string `json:"info"`
			} `json:"operators"`
		} `json:"operatorConfig"`
	}
	if json.Unmarshal(raw, &body) != nil || body.OperatorConfig == nil {
		return operators.Overlay{}
	}
	ov := operators.Overlay{
		Currency:  body.OperatorConfig.Currency,
		Languages: body.OperatorConfig.Languages,
		Amounts:   map[string][]int{},
		Limits:    map[string]operators.Limit{},
		Info:      map[string][]string{},
	}
	for code, op := range body.OperatorConfig.Operators {
		if op.Min > 0 || op.Max > 0 {
			ov.Limits[code] = operators.Limit{Min: op.Min, Max: op.Max}
		}
		if len(op.Info) > 0 {
			ov.Info[code] = append([]string(nil), op.Info...)
		}
		if len(op.Amounts) > 0 {
			ov.Amounts[code] = append([]int(nil), op.Amounts...)
		}
	}
	return ov
}
