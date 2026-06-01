package router

import (
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
)

func withWebBrandingForRouterTest(t *testing.T, systemName string, logo string) {
	t.Helper()

	originalSystemName := common.SystemName
	originalLogo := common.Logo
	common.SystemName = systemName
	common.Logo = logo

	t.Cleanup(func() {
		common.SystemName = originalSystemName
		common.Logo = originalLogo
	})
}

func TestRenderIndexPageWithShareMetaUsesConfiguredBranding(t *testing.T) {
	withWebBrandingForRouterTest(t, "AIPass <Gateway>", "https://aipass.digquant.com/web_static/logo1.png?x=1&y=2")

	html := []byte(`<!doctype html><html><head><link rel="icon" href="/logo.png" /><title>New API</title><meta name="title" content="New API" /><meta name="description" content="Unified AI API gateway and admin dashboard." /></head><body></body></html>`)
	rendered := string(renderIndexPageWithShareMeta(html))

	expectedSnippets := []string{
		`<link rel="icon" href="https://aipass.digquant.com/web_static/logo1.png?x=1&amp;y=2" />`,
		`<title>AIPass &lt;Gateway&gt;</title>`,
		`<meta name="title" content="AIPass &lt;Gateway&gt;" />`,
		`<meta name="description" content="AIPass &lt;Gateway&gt;" />`,
		`<meta property="og:title" content="AIPass &lt;Gateway&gt;" />`,
		`<meta property="og:description" content="AIPass &lt;Gateway&gt;" />`,
		`<meta property="og:image" content="https://aipass.digquant.com/web_static/logo1.png?x=1&amp;y=2" />`,
		`<meta name="twitter:title" content="AIPass &lt;Gateway&gt;" />`,
		`<meta name="twitter:image" content="https://aipass.digquant.com/web_static/logo1.png?x=1&amp;y=2" />`,
	}
	for _, snippet := range expectedSnippets {
		if !strings.Contains(rendered, snippet) {
			t.Fatalf("expected rendered index to contain %q, got %s", snippet, rendered)
		}
	}

	if strings.Count(rendered, `<meta property="og:title"`) != 1 {
		t.Fatalf("expected one og:title tag, got %s", rendered)
	}
}

func TestRenderIndexPageWithShareMetaFallsBackToDefaultLogo(t *testing.T) {
	withWebBrandingForRouterTest(t, "AIPass", "")

	html := []byte(`<!doctype html><html><head><title>New API</title></head><body></body></html>`)
	rendered := string(renderIndexPageWithShareMeta(html))

	if !strings.Contains(rendered, `<meta property="og:image" content="/logo.png" />`) {
		t.Fatalf("expected rendered index to use default logo fallback, got %s", rendered)
	}
}
