package mobilerelay

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/yetone/alma/server-go/internal/jsonx"
	"github.com/yetone/alma/server-go/internal/relaye2e"
	"github.com/yetone/alma/server-go/internal/routetest"
)

func TestLANOnlyAddress(t *testing.T) {
	bad := []lanAdapter{
		{Name: "utun4", IPv4: []string{"10.1.2.3"}, Bits: []int{24}},
		{Name: "bridge100", IPv4: []string{"192.168.9.1"}, Bits: []int{24}},
		{Name: "en0", IPv4: []string{"203.0.113.1", "169.254.1.2", "192.168.0.5"}, Bits: []int{24, 16, 0}},
	}
	if lanOnlyAddress(bad).IsValid() {
		t.Fatal("selected an unsafe interface")
	}
	both := append(bad, lanAdapter{Name: "en5", IPv4: []string{"10.0.0.3"}, Bits: []int{16}}, lanAdapter{Name: "en0", IPv4: []string{"192.168.1.6"}, Bits: []int{24}})
	if got := lanOnlyAddress(both).String(); got != "192.168.1.6/24" {
		t.Fatal(got)
	}
}

func TestLANOnlySettings(t *testing.T) {
	lanFixture(t)
	reg, f := setupWith(t, `{"mobileRelay":{"enabled":false,"serverUrl":"https://relay.alma.now","connectCode":"old","e2eEncryption":false}}`, func(s *Service) {
		s.Sync = func(context.Context) {}
		s.Live = func(context.Context, bool, *jsonx.Object) (*jsonx.Object, error) {
			return parseObj(t, `{"lanOnlyURL":"http://192.168.2.5:23019","state":"stopped"}`), nil
		}
	})
	post := func(action, body string) *jsonx.Object {
		t.Helper()
		w, err := routetest.Do(t, reg, "POST", "/api/mobile-relay/"+action, body)
		if err != nil || w.Code != 200 {
			t.Fatalf("%s: %v, %v", action, err, w)
		}
		return parseObj(t, w.Body.String())
	}
	status := post("enable", `{"lanOnly":true}`)
	if status.Val("lanOnly") != true || status.Val("enabled") != true || status.Val("pairingLink") != "alma://connect?u=http%3A%2F%2F192.168.2.5%3A23019&k=code1&e2e=1" {
		t.Fatal(status)
	}
	if cfg, _ := SyncConfig(parseObj(t, stored(t, f)), "", "", 0); cfg != nil {
		t.Fatal("started relay")
	}
	if post("e2e", `{"enabled":false}`).Val("e2eEncryption") != true {
		t.Fatal("plaintext allowed")
	}
	if !strings.Contains(post("regenerate", "").Val("pairingLink").(string), "&k=code2&") {
		t.Fatal("code unchanged")
	}
	if post("disable", "").Val("pairingLink") != nil {
		t.Fatal("still paired")
	}
	if post("enable", `{"serverUrl":"https://relay.alma.now"}`).Val("pairingLink") != "alma://connect?u=https%3A%2F%2Frelay.alma.now&k=code3&e2e=1" {
		t.Fatal("LAN code reused")
	}
}

func TestLANOnlyNoNetwork(t *testing.T) {
	lanFixture(t)
	rt := NewRuntime(RuntimeConfig{})
	t.Cleanup(rt.Close)
	settings := parseObj(t, `{"mobileRelay":{"lanOnly":true,"connectCode":"lan-code","serverUrl":"https://relay.alma.now"}}`)
	s := NewSyncer(SyncerConfig{Relay: rt, Settings: func(context.Context) (*jsonx.Object, error) { return settings, nil }})
	t.Cleanup(s.Close)
	s.Sync(context.Background())
	if rt.Main() != nil || s.current() != nil || s.LANOnlyURL() != "" {
		t.Fatal("unexpected listener or relay")
	}
	status, _ := publicStatus(readStatusConfig(settings), jsonx.NewObject())
	if status.Val("pairingLink") != nil || status.Val("lanOnly") != true {
		t.Fatal("should wait without a QR")
	}
}

func TestLANOnlyPhone(t *testing.T) {
	lanFixture(t)
	const code = "lan-code"
	l := NewLanDirect(LanDirectConfig{Code: code, LocalAddr: localServer(t), Host: &fakeHost{}, Log: &Logger{}, LANOnly: netip.MustParsePrefix("127.0.0.1/8")})
	if err := l.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(l.Stop)
	if l.mapper != nil || l.CandidatesJSON() != `{"port":`+strconv.Itoa(l.Port())+`,"hosts":["127.0.0.1"]}` {
		t.Fatal(l.CandidatesJSON())
	}
	if _, err := l.AnswerRTC(context.Background(), ""); err != errRTCOff {
		t.Fatal("WebRTC must not open a second route")
	}
	prefix := "/c/" + relaye2e.DeriveRoutingToken(code)
	req := httptest.NewRequest("GET", prefix+"/__alma_presence__", nil)
	for peer, status := range map[string]int{"10.0.0.1:10": 404, "203.0.113.4:80": 404, "127.0.0.1:80": 204} {
		req.RemoteAddr = peer
		rec := httptest.NewRecorder()
		l.serve(rec, req)
		if rec.Code != status {
			t.Fatal(peer, rec.Code)
		}
	}
	p := dialLanPath(t, l.Port(), code, prefix+lanTunnelPath)
	defer p.ws.CloseNow()
	select {
	case <-p.ready:
	case <-time.After(5 * time.Second):
		t.Fatal("pairing failed")
	}
	p.s.SendFrame(frameOf("t", "hreq", "id", "1", "method", "GET", "path", "/hello", "headers", jsonx.NewObject()))
	if p.next(t, "hres").Val("status") != 200.0 {
		t.Fatal("API request failed")
	}
	res, err := http.Get("http://127.0.0.1:" + strconv.Itoa(l.Port()) + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	if res.StatusCode != 404 || len(b) != 0 {
		t.Fatal("plain API exposed")
	}
}
