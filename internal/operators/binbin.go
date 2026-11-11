package operators

import "strings"

type binbinOp struct{}

func (binbinOp) Owns(id string) bool {
	return strings.HasPrefix(id, "binbin")
}

func (binbinOp) View(id string, t Text) Screen {
	return flowScreen(id, t)
}

func (binbinOp) Submit(id string, form map[string]string, rt Runtime) {
	if strings.HasSuffix(id, ".charge") {
		runCharge(id, form["stid"], rt)
	}
}

func (binbinOp) Tap(id string, act Action, rt Runtime) bool {
	switch act.Kind {
	case ActLast:
		runLast(act.Target, rt)
		return true
	case ActCode:
		runCodeBuy(id, act.Target, rt)
		return true
	default:
		return false
	}
}

func binbinProducts(t Text) Screen {
	s := Screen{Kind: "menu", Columns: 2, Items: []Item{
		codeItem("100019", t("binbin.p100019")),
		codeItem("100042", t("binbin.p100042")),
		codeItem("100044", t("binbin.p100044")),
	}}
	return s
}
