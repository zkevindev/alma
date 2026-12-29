package i18n

import (
	"strings"

	"github.com/yetone/alma/desktop-native/internal/brand"
)

// Keep Mac-only strings outside the generated copies of shared/locales.
// T applies its normal language fallback after loading each catalog.
func applyDesktopOverrides(code string, t map[string]string) {
	switch code {
	case "en":
		t["asterion.lanOnly"] = "LAN only"
		t["asterion.lanOnlyHint"] = "Connect your phone to the same local network. Pair directly with this Mac, without an account or relay."
		t["asterion.lanWaiting"] = "Waiting for a private Wi-Fi or Ethernet address. The code will appear automatically."
		t["asterion.lanStart"] = "Enable LAN only"
	case "zh":
		t["asterion.lanOnly"] = "纯局域网模式"
		t["asterion.lanOnlyHint"] = "手机和这台 Mac 连接同一局域网后扫码配对，无需账号或中继服务器。"
		t["asterion.lanWaiting"] = "正在等待 Wi-Fi 或以太网的内网地址，连接后会自动显示二维码。"
		t["asterion.lanStart"] = "开启纯局域网"
	case "zh-TW":
		t["asterion.lanOnly"] = "純區域網路模式"
		t["asterion.lanOnlyHint"] = "手機和這台 Mac 連上相同區域網路後，掃碼配對，無需帳號或中繼伺服器。"
		t["asterion.lanWaiting"] = "正在等待 Wi-Fi 或乙太網路的內網位址，連線後會自動顯示 QR 碼。"
		t["asterion.lanStart"] = "開啟純區域網路"
	}

	// Only rename desktop labels. Alma accounts, services and mobile clients
	// keep their upstream names, as do values interpolated into translations.
	if brand.Name != "Alma" {
		t["app.name"] = brand.Name
		t["personal.name"] = brand.Name
		for _, key := range []string{"tray.showApp", "tray.quit", "main.heroSubtitle"} {
			if label, ok := t[key]; ok {
				t[key] = strings.ReplaceAll(label, "Alma", brand.Name)
			}
		}
		if title, ok := t["settings.about.title"]; ok {
			t["settings.about.title"] = brand.Name + " · " + title
		}
	}
}
