package router

import (
	"embed"
	"html"
	"net/http"
	"regexp"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/controller"
	"github.com/QuantumNous/new-api/middleware"
	"github.com/gin-contrib/gzip"
	"github.com/gin-contrib/static"
	"github.com/gin-gonic/gin"
)

var (
	titleTagPattern           = regexp.MustCompile(`(?is)<title>.*?</title>`)
	metaTitleTagPattern       = regexp.MustCompile(`(?is)<meta\s+name=["']title["'][^>]*>`)
	metaDescriptionTagPattern = regexp.MustCompile(`(?is)<meta\s+name=["']description["'][^>]*>`)
	iconLinkTagPattern        = regexp.MustCompile(`(?is)<link\b[^>]*\brel=["']icon["'][^>]*>`)
)

// ThemeAssets holds the embedded frontend assets for both themes.
type ThemeAssets struct {
	DefaultBuildFS   embed.FS
	DefaultIndexPage []byte
	ClassicBuildFS   embed.FS
	ClassicIndexPage []byte
}

func SetWebRouter(router *gin.Engine, assets ThemeAssets) {
	defaultFS := common.EmbedFolder(assets.DefaultBuildFS, "web/default/dist")
	classicFS := common.EmbedFolder(assets.ClassicBuildFS, "web/classic/dist")
	themeFS := common.NewThemeAwareFS(defaultFS, classicFS)

	router.Use(gzip.Gzip(gzip.DefaultCompression))
	router.Use(middleware.GlobalWebRateLimit())
	router.Use(middleware.Cache())
	router.Use(static.Serve("/", themeFS))
	router.NoRoute(func(c *gin.Context) {
		c.Set(middleware.RouteTagKey, "web")
		if strings.HasPrefix(c.Request.RequestURI, "/v1") || strings.HasPrefix(c.Request.RequestURI, "/api") || strings.HasPrefix(c.Request.RequestURI, "/assets") {
			controller.RelayNotFound(c)
			return
		}
		c.Header("Cache-Control", "no-cache")
		if common.GetTheme() == "classic" {
			c.Data(http.StatusOK, "text/html; charset=utf-8", renderIndexPageWithShareMeta(assets.ClassicIndexPage))
		} else {
			c.Data(http.StatusOK, "text/html; charset=utf-8", renderIndexPageWithShareMeta(assets.DefaultIndexPage))
		}
	})
}

func renderIndexPageWithShareMeta(indexPage []byte) []byte {
	systemName := strings.TrimSpace(common.SystemName)
	logo := strings.TrimSpace(common.Logo)
	if logo == "" {
		logo = "/logo.png"
	}

	escapedName := html.EscapeString(systemName)
	escapedLogo := html.EscapeString(logo)
	rendered := string(indexPage)
	rendered = replaceOrInsertHeadTag(rendered, titleTagPattern, `<title>`+escapedName+`</title>`)
	rendered = replaceOrInsertHeadTag(rendered, metaTitleTagPattern, `    <meta name="title" content="`+escapedName+`" />`)
	rendered = replaceOrInsertHeadTag(rendered, metaDescriptionTagPattern, `    <meta name="description" content="`+escapedName+`" />`)
	rendered = replaceOrInsertHeadTag(rendered, iconLinkTagPattern, `    <link rel="icon" href="`+escapedLogo+`" />`)

	shareMeta := strings.Join([]string{
		`    <meta property="og:title" content="` + escapedName + `" />`,
		`    <meta property="og:description" content="` + escapedName + `" />`,
		`    <meta property="og:image" content="` + escapedLogo + `" />`,
		`    <meta name="twitter:card" content="summary" />`,
		`    <meta name="twitter:title" content="` + escapedName + `" />`,
		`    <meta name="twitter:description" content="` + escapedName + `" />`,
		`    <meta name="twitter:image" content="` + escapedLogo + `" />`,
	}, "\n") + "\n"

	return []byte(insertBeforeHeadClose(rendered, shareMeta))
}

func replaceOrInsertHeadTag(rendered string, pattern *regexp.Regexp, replacement string) string {
	if pattern.MatchString(rendered) {
		return pattern.ReplaceAllString(rendered, replacement)
	}
	return insertBeforeHeadClose(rendered, replacement+"\n")
}

func insertBeforeHeadClose(rendered string, insertion string) string {
	return strings.Replace(rendered, "</head>", insertion+"  </head>", 1)
}
