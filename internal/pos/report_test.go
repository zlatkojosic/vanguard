package pos

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"nts/vanguard/internal/fulgor"
	"nts/vanguard/internal/print"
	"nts/vanguard/internal/store"
)

type fakeFulgor struct {
	mu     sync.Mutex
	bodies map[string]map[string]any
	reply  map[string]string
}

func newFakeFulgor(t *testing.T, reply map[string]string) (*Session, *fakeFulgor) {
	t.Helper()
	f := &fakeFulgor{bodies: map[string]map[string]any{}, reply: reply}
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		f.mu.Lock()
		f.bodies[r.URL.Path] = body
		out := f.reply[r.URL.Path]
		f.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(out))
	}))
	t.Cleanup(srv.Close)
	u, _ := url.Parse(srv.URL)
	port, _ := strconv.Atoi(u.Port())
	s := New(store.NewMemory())
	s.Pref.PutString("serverIp", u.Hostname())
	s.Pref.PutInt("serverPort", port)
	s.Pref.PutBool("registered", true)
	s.Mem.PutString("printable", "true")
	s.mu.Lock()
	s.stack = []screen{{ID: "home", Title: "Home"}}
	s.tab = "apps"
	s.mu.Unlock()
	return s, f
}

func (f *fakeFulgor) body(path string) map[string]any {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.bodies[path]
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

const detailReply = `{"request":0,"code":30,"data":{"merchantName":"M","posAddress":"A","forDate":"x","dateTime":"09.11.2026. 15:26",` +
	`"data":[{"transactionId":"201000010855","amount":19999,"time":"11:34"},{"transactionId":"201000010977","amount":5000,"time":"12:01"}],` +
	`"footer":{"count":2,"amount":24999}}}`

func TestReportSendsTimeRangeAndResetsOnReentry(t *testing.T) {
	s, f := newFakeFulgor(t, map[string]string{"/v2/xpay/voucher/report/detail": detailReply})

	s.Tap("go:xbon.voucher")
	s.Tap("report:report.detail:rdNv:detail")
	if ui := s.State(); ui.Kind != "report" || ui.Summary != "" || len(ui.Table.Rows) != 0 {
		t.Fatalf("fresh report should be empty: %+v", ui)
	}

	s.Submit(map[string]string{"fd": "091126", "fromTime": "1000", "toTime": "1330"})
	waitFor(t, "report rows", func() bool { return len(s.State().Table.Rows) == 2 })

	body := f.body("/v2/xpay/voucher/report/detail")
	if body["forDay"] != "091126" || body["fromTime"] != "1000" || body["toTime"] != "1330" {
		t.Fatalf("time range not sent to Fulgor: %v", body)
	}
	ui := s.State()
	if !strings.Contains(ui.Summary, "2") || !strings.Contains(ui.Summary, "24999") {
		t.Fatalf("detail summary should show count 2 and amount 24999: %q", ui.Summary)
	}
	if got := ui.Fields[1].Value; got != "10:00" {
		t.Fatalf("from field %q", got)
	}

	// leave and come back: nothing from the previous visit may be shown
	s.Back()
	s.Tap("report:report.detail:rdNv:detail")
	ui = s.State()
	if ui.Summary != "" || len(ui.Table.Rows) != 0 {
		t.Fatalf("report remembered the previous result: %+v", ui)
	}
	if ui.Fields[1].Value != "00:00" || ui.Fields[2].Value != "23:59" {
		t.Fatalf("time range not reset: %+v", ui.Fields)
	}
}

func TestLateReportReplyIsDroppedAfterLeaving(t *testing.T) {
	s, _ := newFakeFulgor(t, map[string]string{"/v2/xpay/voucher/report/detail": detailReply})
	s.Tap("go:xbon.voucher")
	s.Tap("report:report.detail:rdNv:detail")
	s.mu.Lock()
	gen := s.reportGen
	s.mu.Unlock()
	s.Back()
	s.mu.Lock()
	stale := s.reportGen != gen
	s.mu.Unlock()
	if !stale {
		t.Fatal("leaving a report must invalidate in-flight replies")
	}
}

func TestReportRejectsInvertedTimeRange(t *testing.T) {
	s, f := newFakeFulgor(t, map[string]string{"/v2/xpay/voucher/report/detail": detailReply})
	s.Tap("go:xbon.voucher")
	s.Tap("report:report.detail:rdNv:detail")
	s.Submit(map[string]string{"fd": "091126", "fromTime": "1500", "toTime": "1000"})
	if got := s.State().Toast; got != s.T("toast.bad_time_range") {
		t.Fatalf("toast %q", got)
	}
	if f.body("/v2/xpay/voucher/report/detail") != nil {
		t.Fatal("an inverted range must not be sent")
	}
}

func TestSummaryReportCountsTransactions(t *testing.T) {
	reply := `{"request":0,"code":30,"data":{"merchantName":"M","posAddress":"A","forDate":"x","dateTime":"d",` +
		`"data":[{"operaterName":"xBon","count":3,"amount":34999},{"operaterName":"Mtel TopUp","count":2,"amount":10}],"footer":{"amount":35009}}}`
	s, f := newFakeFulgor(t, map[string]string{"/v2/recharge/report/summary": reply})
	s.Tap("go:xbon.voucher")
	s.Tap("report:report.sum:rsA:sum")
	s.Submit(map[string]string{"fd": "091126", "fromTime": "0800", "toTime": "1200"})
	waitFor(t, "sum rows", func() bool { return len(s.State().Table.Rows) == 2 })
	if body := f.body("/v2/recharge/report/summary"); body["fromTime"] != "0800" || body["toTime"] != "1200" {
		t.Fatalf("time range not sent: %v", body)
	}
	if got := s.State().Summary; !strings.Contains(got, ": 5") || !strings.Contains(got, "35009") {
		t.Fatalf("summary %q", got)
	}
}

func TestWeekReportLoadsOnEntry(t *testing.T) {
	reply := `{"request":0,"code":30,"data":{"distrubuterName":"DISTRIBUTER","distrubuterAddress":"Ulica 1","distrubuterPhone":"033",` +
		`"posName":"KUPAC","posAddress":"BB","fromDate":"02.11.2026.","toDate":"08.11.2026.","bankName1":"Banka","bankAddress1":"123",` +
		`"bankName2":"","bankAddress2":"","bankName3":"","bankAddress3":"","bankName4":"","bankAddress4":"","dateTime":"09.11.2026. 15:26",` +
		`"data":[["xBon","216.00"],["Mtel","10.00"]],"footer":["226.00"]}}`
	s, f := newFakeFulgor(t, map[string]string{"/v2/recharge/report/week": reply})
	s.Tap("other")
	s.Tap("report:report.week:rsW:week")
	waitFor(t, "week rows", func() bool { return len(s.State().Table.Rows) == 2 })
	if f.body("/v2/recharge/report/week") == nil {
		t.Fatal("week report was not requested")
	}
	ui := s.State()
	if len(ui.Fields) != 0 {
		t.Fatalf("week report has nothing to pick: %+v", ui.Fields)
	}
	if len(ui.Table.Heads) != 2 || len(ui.Table.Rows[0]) != 2 || ui.Table.Rows[0][0] != "xBon" || ui.Table.Rows[0][1] != "216.00" {
		t.Fatalf("week table %+v", ui.Table)
	}
	if !strings.Contains(ui.Summary, "226.00") || strings.Contains(ui.Summary, "Broj transakcija") {
		t.Fatalf("week summary %q", ui.Summary)
	}
	s.mu.Lock()
	last := s.reportLast
	s.mu.Unlock()
	slip := print.Render(print.WeekReport(), print.FromMap(last), 30, s.P)
	t.Logf("week slip:\n%s", slip)
	for _, want := range []string{"DISTRIBUTER", "Tel: 033", "02.11.2026. - 08.11.2026.", "Banka", "xBon", "216.00", "Ukupan iznos: 226.00 KM"} {
		if !strings.Contains(slip, want) {
			t.Errorf("week slip is missing %q:\n%s", want, slip)
		}
	}
	for k, want := range map[string]string{"dn": "DISTRIBUTER", "dt": "033", "pn": "KUPAC", "f": "02.11.2026.", "t": "08.11.2026.", "bn1": "Banka", "ba1": "123", "sum2": "226.00"} {
		if last[k] != want {
			t.Errorf("week print param %s = %q, want %q", k, last[k], want)
		}
	}
}

func TestPrinterScreenListsOSPrinters(t *testing.T) {
	s := New(store.NewMemory())
	s.Pref.PutString("printerName", "BIXOLON SRP-330")
	s.mu.Lock()
	s.printers = []string{"HP_LaserJet", "\\\\SERVER\\Kasa 1"}
	s.stack = []screen{{ID: "printer", Title: "Printer"}}
	s.mu.Unlock()
	f := s.State().Fields[0]
	want := []string{"BIXOLON SRP-330", "HP_LaserJet", "\\\\SERVER\\Kasa 1"}
	if strings.Join(f.Options, "|") != strings.Join(want, "|") || f.Value != "BIXOLON SRP-330" {
		t.Fatalf("printer options %q value %q", f.Options, f.Value)
	}
}

// A network printer the OS does not list can be typed in; the typed path wins over the dropdown.
func TestPrinterManualEntryWins(t *testing.T) {
	s := New(store.NewMemory())
	s.mu.Lock()
	s.stack = []screen{{ID: "home"}, {ID: "printer", Title: "Printer"}}
	s.mu.Unlock()
	s.savePrinter(map[string]string{"printerName": "HP_LaserJet", "printerManual": "  \\\\SERVER\\Kasa 1 "})
	if got := s.Pref.GetString("printerName", ""); got != "\\\\SERVER\\Kasa 1" {
		t.Fatalf("printerName %q", got)
	}
	s.savePrinter(map[string]string{"printerName": "HP_LaserJet", "printerManual": ""})
	if got := s.Pref.GetString("printerName", ""); got != "HP_LaserJet" {
		t.Fatalf("printerName %q", got)
	}
}

// A Fulgor xBon sale reply carries the promo lines as text1..text3; they must reach the slip.
func TestXBonPromoLinesReachTheSlip(t *testing.T) {
	raw := []byte(`{"request":1,"code":30,"data":{"err":30,"transactionId":10164242309352,"voucherCode":"39830010296385","voucherSerialNumber":"101017556248",` +
		`"merchantName":"M","posAddress":"A","dateTime":"23.10.2026./10:02:13","amount":5.0,"expiryDateTime":"20271023",` +
		`"text1":"0c: xBon-om možete dopuniti OLX.","text2":"1c: Xbon-om možete dopuniti SVEX."}}`)
	m, err := fulgor.DecodeBody(raw)
	if err != nil {
		t.Fatal(err)
	}
	set, _ := print.SetFor("xBon")
	got := print.Render(set.Recharge, print.FromMap(m), 32, New(store.NewMemory()).P)
	for _, want := range []string{"xBon-om možete dopuniti OLX.", "Xbon-om možete dopuniti SVEX."} {
		if !strings.Contains(got, want) {
			t.Errorf("slip is missing %q:\n%s", want, got)
		}
	}
}
