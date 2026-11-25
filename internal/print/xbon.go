package print

// Set groups the receipts one service prints, mirroring angmar's per-operator
// RECHARGE / RECHARGE_SHORT / CHARGE / LAST template objects.
type Set struct {
	Recharge *Template // customer slip
	Short    *Template // merchant slip
	Charge   *Template // storno
	Last     *Template // copy of the last transaction
}

// SetFor returns the dedicated templates for a service, if one was ported.
func SetFor(service string) (*Set, bool) {
	switch service {
	case "xBon":
		return xbonSet(), true
	}
	return nil, false
}

func headerMerchant() *Template {
	return NewBuilder().
		Line().Text("Ovo je slip za trgovca i").
		Line().Text("ne moze se prodavati kao bon").
		Template()
}

func xbonSet() *Set {
	cb := func() (dateTime, address, tid, storn *Template) {
		d, a, t, s, _, _ := CommonBlocks()
		return d, a, t, s
	}
	header := NewBuilder().Line().Text("xBon").Template()
	price := NewBuilder().Line().Text("xBon ").Param("amt").Space(1).Currency().Template()
	code := NewBuilder().
		Line().Text("Kod:").
		Line().Custom(func(p Params) string { return Format4433(p["vc"]) }).
		Template()
	serial := NewBuilder().Line().Text("Serijski broj: ").Param("vsn").Template()
	validUntil := NewBuilder().Line().Text("Neaktivirani kod vrijedi do:").Line().Param("edt").Template()
	info := NewBuilder().InfoLines().Template() // rows come from Fulgor operators.json "info"
	price2 := NewBuilder().Line().Text("Cijena ").Space(1).Param("amt").Currency().Template()
	chargeText := NewBuilder().Line().Text("xBon storniranje vaucera").Template()
	copyText := NewBuilder().Line().Text("Kopija posljednjeg bona").Template()

	build := func(parts ...*Template) *Template {
		b := NewBuilder()
		for _, p := range parts {
			b.Add(p)
		}
		b.Line()
		return b.Template()
	}

	dt, addr, tid, storn := cb()
	return &Set{
		Recharge: build(header, addr, dt, price, code, serial, tid, validUntil, info, price2, PromoMessages()),
		Short:    build(header, headerMerchant(), addr, dt, price, serial, tid),
		Charge:   build(addr, dt, chargeText, price, storn, tid),
		Last:     build(header, copyText, addr, dt, price, code, serial, tid, validUntil, price2),
	}
}
