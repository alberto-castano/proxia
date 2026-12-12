package managementasset

import (
	_ "embed"
	"net/url"
	"strings"
)

//go:embed proxia.svg
var Icon string

var iconURI = "data:image/svg+xml," + strings.ReplaceAll(url.PathEscape(Icon), "'", "%27")

// BrandPanel leaves the downloaded file untouched so upstream checksum checks
// and automatic updates continue to work. Keep browser storage keys unchanged.
func BrandPanel(html string) string {
	if start := strings.Index(html, `<link rel="icon"`); start >= 0 {
		if end := strings.IndexByte(html[start:], '>'); end >= 0 {
			html = html[:start] + `<link rel="icon" type="image/svg+xml" href="` + iconURI + `">` + html[start+end+1:]
		}
	}
	// The header and login screen share the same inline JPEG. Identify it by
	// the brandLogo class so provider logos and other images are unaffected.
	if marker := strings.Index(html, ".brandLogo}"); marker >= 0 {
		if start := strings.LastIndex(html[:marker], "data:image/jpeg;base64,"); start >= 0 {
			if end := strings.IndexAny(html[start:marker], "\u0060\"'"); end > 0 && marker-start-end < 120 {
				html = strings.ReplaceAll(html, html[start:start+end], iconURI)
			}
		}
	}
	return panelNames.Replace(html)
}

var panelNames = strings.NewReplacer(
	"https://github.com/router-for-me/CLIProxyAPI\u0060", "https://github.com/alberto-castano/proxia\u0060",
	"CLI Proxy API Management Center", "Proxia",
	"CPA (CLI Proxy API)", "Proxia",
	"CLI Proxy API (CPA)", "Proxia",
	"CLIProxyAPI (CPA)", "Proxia",
	"CLI Proxy API", "Proxia",
	"CLIProxyAPI", "Proxia",
	"CPAMC", "Proxia",
	"CPA ", "Proxia ",
)
