package print

func CommonBlocks() (dateTime, address, transactionID, stornID, voucherCode, phoneNumber *Template) {
	b := NewBuilder()
	dateTime = b.Line().Param("dts").Template()

	b = NewBuilder()
	address = b.Line().Param("mn").Text(",").Param("pa").Template()

	b = NewBuilder()
	transactionID = b.Line().Label("print.id_tx").Line().Param("tid").Template()

	b = NewBuilder()
	stornID = b.Line().Label("print.id_storno_tx").Line().Param("stid").Template()

	b = NewBuilder()
	voucherCode = b.Line().Label("print.code14").Line().Param("vc").Template()

	b = NewBuilder()
	phoneNumber = b.Line().Label("print.phone").Text(" ").Param("phN").Template()
	return
}

func PromoMessages() *Template {
	b := NewBuilder()
	return b.
		Line().Custom(func(p Params) string { return StripPromoPrefix(p["pm1"]) }).
		Line().Custom(func(p Params) string { return StripPromoPrefix(p["pm2"]) }).
		Line().Custom(func(p Params) string { return StripPromoPrefix(p["pm3"]) }).
		Template()
}

// TopupHeader, VoucherHeader and SaleHeader name what a receipt is for.
func TopupHeader(brand string) Label {
	return Label{Key: "print.topup_header", Args: []any{brand}}
}

func VoucherHeader(brand string) Label {
	return Label{Key: "print.voucher_header", Args: []any{brand}}
}

func SaleHeader() Label { return Label{Key: "print.sale_header"} }

func Receipt(header Label, kind string, extra ...*Template) *Template {
	dateTime, address, tid, storn, voucher, phone := CommonBlocks()
	title := func(b *Builder) *Builder { return b.Line().Label(header.Key, header.Args...) }
	b := NewBuilder()
	b.Add(dateTime).Add(address)
	title(b)
	switch kind {
	case "charge":
		title(b).Text(" ").Label("print.storno_topup")
		b.Line().Param("amt").Space(1).Currency()
		b.Add(storn).Add(tid)
	case "last":
		b.Line().Label("print.last_topup")
		b.Line().Param("amt").Space(1).Currency()
		b.Add(tid)
		b.Add(phone)
	case "voucher":
		b.Line().Param("amt").Space(1).Currency()
		b.Add(tid)
		b.Add(voucher)
	default:
		b.Line().Param("amt").Space(1).Currency()
		b.Add(tid)
		b.Add(phone)
	}
	for _, e := range extra {
		if e != nil {
			b.Add(e)
		}
	}
	b.Line()
	return b.Template()
}

// Report column layouts, sized for the default 30 character row.
const (
	colName   = 12 // operator name / transaction id
	colCount  = 6
	colAmount = 10
	colTxID   = 12
	colTxAmt  = 7
	colTxTime = 9
	colWeekN  = 18
)

func SumReport() *Template {
	b := NewBuilder()
	return b.
		Line().Label("report.sum").
		Line().Param("mo").
		Line().Label("print.for_date").Text(" ").Param("rh").
		Line().Param("fromTime").Text("-").Param("toTime").
		Line().Param("mn").Text(",").Param("pa").
		Report(3).ReportColumnFmt(colName, AlignLeft).ReportColumnFmt(colCount, AlignRight).ReportColumnFmt(colAmount, AlignRight).
		LineAlign(AlignLeft).Label("print.total").Space(1).Param("sum3").Space(1).Currency().
		LineAlign(AlignLeft).Label("print.printed").Text(" ").Param("rf").
		Line().
		Template()
}

func DetailReport() *Template {
	b := NewBuilder()
	return b.
		Line().Label("report.detail").
		Line().Param("mo").
		Line().Label("print.for_date").Text(" ").Param("rh").
		Line().Param("fromTime").Text("-").Param("toTime").
		Line().Param("mn").Text(",").Param("pa").
		Report(3).ReportColumnFmt(colTxID, AlignLeft).ReportColumnFmt(colTxAmt, AlignRight).ReportColumnFmt(colTxTime, AlignRight).
		LineAlign(AlignLeft).Label("print.tx_count").Space(1).Param("sum1").
		LineAlign(AlignLeft).Label("print.total").Space(1).Param("sum2").Space(1).Currency().
		LineAlign(AlignLeft).Label("print.printed").Text(" ").Param("rf").
		Line().
		Template()
}

func WeekReport() *Template {
	b := NewBuilder()
	return b.
		Line().Param("dn").
		Line().Param("da").
		Line().Label("print.tel").Text(" ").Param("dt").
		Line().Param("bn1").Line().Param("ba1").
		Line().Param("bn2").Line().Param("ba2").
		Line().Param("bn3").Line().Param("ba3").
		Line().Param("bn4").Line().Param("ba4").
		Line().Label("print.for").Text(" ").Param("pn").
		Line().Param("pa").
		Line().Label("print.period").
		Line().Param("f").Text(" - ").Param("t").
		Report(2).ReportColumnFmt(colWeekN, AlignLeft).ReportColumnFmt(colAmount, AlignRight).
		LineAlign(AlignLeft).Label("print.total").Space(1).Param("sum2").Space(1).Currency().
		LineAlign(AlignLeft).Label("print.printed").Text(" ").Param("rf").
		Line().
		Template()
}
