package app

import (
	"runtime"

	"github.com/egoist/mygo/ui"
	"github.com/yetone/alma/desktop-native/internal/i18n"
	"github.com/yetone/alma/desktop-native/internal/theme"
)

// mobileRelayLANRow replaces the account and relay controls only while
// LAN mode is active. Pairing, QR refresh and device management stay shared.
func (a *App) mobileRelayLANRow(c *ui.Context, p *theme.Palette, st *mobileRelayState, v mobileRelayView) bool {
	active := v.status.LANOnly
	if runtime.GOOS != "darwin" || (v.status.Enabled && !active) {
		return false
	}
	T := i18n.T
	spec := sRowSpec{
		title: T("asterion.lanOnly", "LAN only"),
		desc:  T("asterion.lanOnlyHint", ""),
	}
	label := T("asterion.lanStart", "Enable LAN only")
	if active {
		label = T("common.disable", "Disable")
		spec.desc = mobileRelayHost(v.status.ServerURL)
		if st.qrLink == "" {
			spec.desc = T("asterion.lanWaiting", "")
		}
		if st.err != "" && !st.errHo {
			spec.alert = st.err
		} else if v.status.State == "error" {
			spec.alert = v.lastErr
		}
	}
	spec.control = func() {
		if !sButton(c.Key("mr-lan-toggle"), p, btnOutlineSm, label, st.busy).Clicked() {
			return
		}
		st.appQR, st.pairOpen = "", false
		if active {
			a.mobileRelayPost(st, "disable", nil, nil)
		} else {
			a.mobileRelayPost(st, "enable", map[string]any{"lanOnly": true}, nil)
		}
	}
	sRowOf(c.Key("mr-lan-only"), p, spec)
	return active
}
