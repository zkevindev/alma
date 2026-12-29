package i18n

import "testing"

func TestAsterionLANCatalog(t *testing.T) {
	defer SetLanguage(Tag())
	for _, tc := range []struct{ lang, start string }{
		{"en", "Enable LAN only"}, {"zh-CN", "开启纯局域网"},
		{"zh-TW", "開啟純區域網路"}, {"ja", "Enable LAN only"},
	} {
		SetLanguage(tc.lang)
		if got := T("asterion.lanStart", ""); got != tc.start {
			t.Errorf("%s: got %q, want %q", tc.lang, got, tc.start)
		}
	}
}
