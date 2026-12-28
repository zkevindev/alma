package app

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/yetone/alma/desktop-native/internal/api"
	"github.com/yetone/alma/desktop-native/internal/i18n"
)

func TestMobileRelayLANOnly(t *testing.T) {
	defer i18n.SetLanguage(i18n.Language())
	i18n.SetLanguage("en")
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()
	a := New()
	defer a.Close()
	a.client = api.NewClient(srv.URL)
	a.settingsTree = map[string]any{}
	a.sw.tab, a.settingsTab, a.settingsOpen = "mobileRelay", "mobileRelay", true
	st := pageState[mobileRelayState](&a.sw, "mobileRelay")
	st.status = &api.MobileRelayStatus{}
	tt := ui.NewTester(a.SettingsView, 980, 820)
	tt.Frame()
	if _, ok := tt.Find("Enable LAN only"); !ok {
		t.Fatal("missing LAN mode without sign-in")
	}
	encrypted := true
	st.status = &api.MobileRelayStatus{Enabled: true, LANOnly: true, E2EEncryption: &encrypted}
	tt.Frame()
	if st.qrImg != nil {
		t.Fatal("unexpected QR without LAN address")
	}
	link := "alma://connect?u=http%3A%2F%2F192.168.1.6%3A23019&k=4hkhciVxqZqxvLkhouES9u8abcdefghijklmnopqrstu&e2e=1"
	st.status.PairingLink = &link
	st.status.ServerURL = "http://192.168.1.6:23019"
	tt.Frame()
	if st.qrImg == nil || st.qrLink != link {
		t.Fatal("missing pairing QR")
	}
	for _, want := range []string{"LAN only", "192.168.1.6:23019", "Disable", "Pair your phone"} {
		if _, ok := tt.Find(want); !ok {
			t.Fatalf("missing %q", want)
		}
	}
	if _, ok := tt.Find("Self-hosted relay"); ok {
		t.Fatal("relay controls visible")
	}
	st.status = &api.MobileRelayStatus{}
	tt.Frame()
	if st.qrImg != nil || st.qrLink != "" {
		t.Fatal("pairing code visible after shutdown")
	}
}
