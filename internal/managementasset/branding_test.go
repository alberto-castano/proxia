package managementasset

import (
	"strings"
	"testing"
)

func TestBrandPanel(t *testing.T) {
	const logo = "data:image/jpeg;base64,ABCD"
	const storage = "cli-proxy-api-webui::secure-storage"
	html := "<link rel=\"icon\" href=\"old\"><title>CLI Proxy API Management Center</title>" +
		"const x=`" + logo + "`;{src:`" + logo + "`,alt:``,className:Ng.brandLogo} " + storage +
		" data:image/jpeg;base64,other https://github.com/router-for-me/CLIProxyAPI`"
	got := BrandPanel(html)
	for _, want := range []string{"<title>Proxia</title>", storage, "data:image/jpeg;base64,other", "https://github.com/alberto-castano/proxia`"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Count(got, iconURI) != 3 || strings.Contains(got, logo) {
		t.Error("favicon or embedded brand images not updated")
	}
	if BrandPanel(got) != got {
		t.Error("branding should be idempotent")
	}
}
