package fulgor

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDecodeVoucherEnvelope(t *testing.T) {
	raw := []byte(`{"request":1,"code":30,"msg":"","data":{"err":30,"transactionId":1001,"voucherCode":"ABC","merchantName":"STUB","posAddress":"addr","dateTime":"20260823120000","amount":10}}`)
	m, err := DecodeBody(raw)
	if err != nil {
		t.Fatal(err)
	}
	if m["err"] != "30" || m["tid"] != "1001" || m["vc"] != "ABC" || m["mn"] != "STUB" || m["pa"] != "addr" || m["dts"] != "20260823120000" || m["amt"] != "10" {
		t.Fatalf("map %#v", m)
	}
}

func TestDecodeLogin(t *testing.T) {
	raw := []byte(`{"err":60,"services":"rE,rM","printable":"rE","appVer":"1.0","sessionId":"abc","posName":"STUB-POS","operatorConfig":{"currency":"KM","operators":{"xBon":{"amounts":[5,10]}}}}`)
	m, err := DecodeBody(raw)
	if err != nil {
		t.Fatal(err)
	}
	if m["err"] != "60" || m["servisi"] != "rE,rM" || m["sessionId"] != "abc" {
		t.Fatalf("map %#v", m)
	}
	if _, ok := m["operatorConfig"]; ok {
		t.Fatalf("nested operatorConfig should not flatten: %#v", m)
	}
	ov := ParseOperatorConfig(raw)
	if ov.Currency != "KM" || len(ov.Amounts["xBon"]) != 2 || ov.Amounts["xBon"][0] != 5 {
		t.Fatalf("overlay %#v", ov)
	}
	lim := ParseOperatorConfig([]byte(`{"operatorConfig":{"currency":"EUR","operators":{"xBon":{"min":2,"max":100}}}}`))
	if lo, hi := lim.CustomRange("xBon", 1, 200); lo != 2 || hi != 100 {
		t.Fatalf("limits %d-%d", lo, hi)
	}
}

func TestDecodeRegister(t *testing.T) {
	raw := []byte(`{"err":116,"newSerialNumber":"POS1120000"}`)
	m, err := DecodeBody(raw)
	if err != nil {
		t.Fatal(err)
	}
	if m["err"] != "116" || m["nSn"] != "POS1120000" {
		t.Fatalf("map %#v", m)
	}
}

func TestDecodeSumReport(t *testing.T) {
	raw := []byte(`{"merchantName":"STUB","posAddress":"addr","forDate":"230826","dateTime":"now","data":[{"operaterName":"Eronet","count":2,"amount":20.5}],"footer":{"count":2,"amount":20.5}}`)
	m, err := DecodeBody(raw)
	if err != nil {
		t.Fatal(err)
	}
	if m["i1.1"] != "Eronet" || m["i1.2"] != "2" || m["i1.3"] != "20.5" || m["sum1"] != "2" || m["sum2"] != "20.5" || m["sum3"] != "20.5" {
		t.Fatalf("map %#v", m)
	}
}

func TestDecodeVoucherFields(t *testing.T) {
	raw := []byte(`{"request":1,"code":30,"data":{"err":30,"transactionId":9,"voucherCode":"ABC","voucherSerialNumber":"SN1","expiryDateTime":"20270101","text1":"p1"}}`)
	m, err := DecodeBody(raw)
	if err != nil {
		t.Fatal(err)
	}
	if m["vsN"] != "SN1" || m["exp"] != "20270101" || m["pm1"] != "p1" {
		t.Fatalf("map %#v", m)
	}
	if m["vsn"] != "SN1" || m["edt"] != "01.01.2027." {
		t.Fatalf("receipt keys %#v", m)
	}
}

func TestDecodeStockAndLampica(t *testing.T) {
	stock := []byte(`{"err":30,"merchantName":"STUB","products":[{"productName":"P1","quantity":4}]}`)
	m, err := DecodeBody(stock)
	if err != nil {
		t.Fatal(err)
	}
	if m["i1.1"] != "P1" || m["i1.2"] != "4" || m["mn"] != "STUB" {
		t.Fatalf("stock %#v", m)
	}
	lamp := []byte(`{"request":0,"code":30,"data":{"merchantName":"STUB","forDay":"260826","purchaseAmount":10.5,"voucherAmount":3}}`)
	m, err = DecodeBody(lamp)
	if err != nil {
		t.Fatal(err)
	}
	if m["err"] != "30" || m["i1.1"] != "10.5" || m["i1.2"] != "3" || m["rh"] != "260826" {
		t.Fatalf("lampica %#v", m)
	}
}

func TestResolveHappyAndStock(t *testing.T) {
	req, err := resolve(map[string]string{"com": "rY", "amt": "10", "phN": "061", "rc": "2"})
	if err != nil || req.path != "/v2/happy/topup" {
		t.Fatalf("happy topup: %+v %v", req, err)
	}
	req, err = resolve(map[string]string{"com": "rYv", "amt": "5", "rc": "3"})
	if err != nil || req.path != "/v2/happy/voucher" || req.body["amount"] != 5 {
		t.Fatalf("happy voucher: %+v %v", req, err)
	}
	req, err = resolve(map[string]string{"com": "rdPSell", "tsN": "POS1"})
	if err != nil || req.method != "GET" || req.path != "/api/v2/product/store/POS1" {
		t.Fatalf("stock: %+v %v", req, err)
	}
}

func TestResolveVoucherAndStorno(t *testing.T) {
	req, err := resolve(map[string]string{"com": "rE", "tsN": "POS1", "amt": "10", "rc": "3"})
	if err != nil || req.method != "POST" || req.path != "/v2/eronet/voucher" {
		t.Fatalf("sell: %+v %v", req, err)
	}
	if req.body["amount"] != 10 || req.body["requestId"] != 3 {
		t.Fatalf("body %#v", req.body)
	}
	if _, ok := req.body["posIdent"]; ok {
		t.Fatalf("post-login body should not repeat posIdent: %#v", req.body)
	}
	req, err = resolve(map[string]string{"com": "cEt", "tsN": "POS1", "stid": "1001", "rc": "4"})
	if err != nil || req.path != "/v2/eronet/topup/storno" || req.body["transactionId"] != "1001" {
		t.Fatalf("storno: %+v %v", req, err)
	}
}

func TestClientLoginRegisterDispatch(t *testing.T) {
	var lastPath, lastUser, lastSession, lastAuth string
	var lastBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lastPath = r.URL.Path
		lastUser = r.Header.Get("userId")
		lastSession = r.Header.Get("sessionId")
		lastAuth = r.Header.Get("Authorization")
		if r.Body != nil {
			b, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(b, &lastBody)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v2/register":
			_, _ = w.Write([]byte(`{"err":116,"newSerialNumber":"POS1120000"}`))
		case "/v2/login":
			if lastUser != "" || r.Header.Get("token") != "" {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"err":400}`))
				return
			}
			_, _ = w.Write([]byte(`{"err":60,"services":"rE,rM","printable":"rE","appVer":"1.0","sessionId":"sid-1","operatorConfig":{"currency":"KM","operators":{"ero":{"amounts":[2,5,10]}}}}`))
		case "/v2/eronet/voucher":
			if lastSession != "sid-1" || lastAuth != "Bearer sid-1" {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"request":0,"code":92,"msg":"not authenticated","data":null}`))
				return
			}
			_, _ = w.Write([]byte(`{"request":1,"code":30,"msg":"","data":{"err":30,"transactionId":9,"voucherCode":"V"}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := New(Config{BaseURL: srv.URL})
	reg, err := c.Register("POS1")
	if err != nil || reg["nSn"] != "POS1120000" || lastUser != "" {
		t.Fatalf("register %#v %v user=%s", reg, err, lastUser)
	}
	login, err := c.Login("POS1120000")
	if err != nil || login["err"] != "60" || c.Session() != "sid-1" || login["servisi"] != "rE,rM" {
		t.Fatalf("login %#v %v sid=%s", login, err, c.Session())
	}
	if ov := c.Operators(); ov.Currency != "KM" || ov.Amounts["ero"][0] != 2 {
		t.Fatalf("operators %#v", ov)
	}
	sold, err := c.Dispatch(map[string]string{"com": "rE", "tsN": "POS1120000", "amt": "10", "rc": "1"})
	if err != nil || sold["err"] != "30" || sold["tid"] != "9" || sold["vc"] != "V" {
		t.Fatalf("sell %#v %v path=%s", sold, err, lastPath)
	}
	if lastPath != "/v2/eronet/voucher" || lastSession != "sid-1" || lastAuth != "Bearer sid-1" {
		t.Fatalf("path=%s session=%s auth=%s", lastPath, lastSession, lastAuth)
	}
	reg, err = c.Register("POS1120000")
	if err != nil || lastUser != "" || lastSession != "sid-1" {
		t.Fatalf("register-with-session user=%s session=%s %#v %v", lastUser, lastSession, reg, err)
	}
}

func TestSkipTLSVerifyLoopbackHTTPS(t *testing.T) {
	if !skipTLSVerify("https://127.0.0.1:9494") || !skipTLSVerify("https://localhost:9494") {
		t.Fatal("expected skip for loopback https")
	}
	if skipTLSVerify("http://127.0.0.1:9494") || skipTLSVerify("https://pos.example:9494") {
		t.Fatal("did not expect skip for http or remote https")
	}
}
func TestEnsureUTF8DecodesWindows1250(t *testing.T) {
	// "čćžšđČĆŽĐŠ" in cp1250, as the backend sends merchant data.
	raw := []byte{'{', '"', 'm', 'e', 'r', 'c', 'h', 'a', 'n', 't', 'N', 'a', 'm', 'e', '"', ':', '"',
		0xE8, 0xE6, 0x9E, 0x9A, 0xF0, 0xC8, 0xC6, 0x8E, 0xD0, 0x8A, '"', '}'}
	m, err := DecodeBody(ensureUTF8(raw))
	if err != nil {
		t.Fatal(err)
	}
	if m["mn"] != "čćžšđČĆŽĐŠ" {
		t.Fatalf("mn %q", m["mn"])
	}
	utf := []byte(`{"merchantName":"čćž"}`)
	if got := ensureUTF8(utf); string(got) != string(utf) {
		t.Fatalf("valid utf8 changed: %q", got)
	}
}

func TestDecodeWeekReport(t *testing.T) {
	raw := []byte(`{"request":0,"code":30,"data":{"distrubuterName":"DIST","distrubuterAddress":"Ulica 1","distrubuterPhone":"033","posName":"KUPAC","posAddress":"BB",` +
		`"fromDate":"02.11.2026.","toDate":"08.11.2026.","bankName1":"Banka","bankAddress1":"123","dateTime":"09.11.2026. 15:26",` +
		`"data":[["xBon","216.00"],["Mtel","10.00"]],"footer":["226.00"]}}`)
	m, err := DecodeBody(raw)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"err": "30", "dn": "DIST", "da": "Ulica 1", "dt": "033", "pn": "KUPAC", "pa": "BB", "f": "02.11.2026.", "t": "08.11.2026.",
		"bn1": "Banka", "ba1": "123", "i1.1": "xBon", "i1.2": "216.00", "i2.1": "Mtel", "i2.2": "10.00", "sum2": "226.00", "rf": "09.11.2026. 15:26"}
	for k, v := range want {
		if m[k] != v {
			t.Errorf("%s = %q, want %q", k, m[k], v)
		}
	}
	if _, ok := m["i3.1"]; ok {
		t.Errorf("unexpected third row: %#v", m)
	}
}

func TestDispatchReportTimeRangeAndWeek(t *testing.T) {
	cases := []struct {
		name   string
		fields map[string]string
		path   string
		body   map[string]any
	}{
		{"detail with range", map[string]string{"com": "rdNv", "fd": "091126", "fromTime": "1000", "toTime": "1330"}, "/v2/xpay/voucher/report/detail",
			map[string]any{"forDay": "091126", "fromTime": "1000", "toTime": "1330"}},
		{"summary with range", map[string]string{"com": "rsA", "fd": "091126", "fromTime": "0800", "toTime": "1200"}, "/v2/recharge/report/summary",
			map[string]any{"forDay": "091126", "fromTime": "0800", "toTime": "1200"}},
		{"no range keeps the whole day", map[string]string{"com": "rdNv", "fd": "091126"}, "/v2/xpay/voucher/report/detail",
			map[string]any{"forDay": "091126"}},
		{"week", map[string]string{"com": "rsW", "fd": "091126", "fromTime": "1000"}, "/v2/recharge/report/week", map[string]any{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req, err := resolve(c.fields)
			if err != nil {
				t.Fatal(err)
			}
			if req.path != c.path {
				t.Fatalf("path %q, want %q", req.path, c.path)
			}
			got, _ := json.Marshal(req.body)
			want, _ := json.Marshal(c.body)
			if string(got) != string(want) {
				t.Fatalf("body %s, want %s", got, want)
			}
		})
	}
}

func TestParseOperatorConfigInfoLines(t *testing.T) {
	ov := ParseOperatorConfig([]byte(`{"operatorConfig":{"currency":"KM","operators":{"xBon":{"amounts":[5],"info":["a","b"]},"ero":{"amounts":[2]}}}}`))
	if got := ov.InfoFor("xBon"); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("xBon info = %#v", got)
	}
	if got := ov.InfoFor("ero"); len(got) != 0 {
		t.Fatalf("ero info = %#v", got)
	}
}

func TestParseOperatorConfigLanguages(t *testing.T) {
	ov := ParseOperatorConfig([]byte(`{"operatorConfig":{"currency":"KM","languages":["bs","sr-ekav"],"operators":{}}}`))
	if strings.Join(ov.Languages, ",") != "bs,sr-ekav" {
		t.Fatalf("languages: %v", ov.Languages)
	}
}
