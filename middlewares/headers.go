package middlewares

import (
	"net/url"
	"strings"

	"github.com/aunefyren/wrapperr/modules"
	"github.com/gin-gonic/gin"
)

// defaultPlexOrigin is where the browser creates Plex Auth PINs, unless the
// development override (-plexpublicurl) points elsewhere.
const defaultPlexOrigin = "https://plex.tv"

// ContentSecurityPolicy returns the policy for Wrapperr's pages. Scripts only
// load from Wrapperr's own files, so injected markup cannot run script: inline
// <script> blocks and on* attributes are refused. Inline style attributes are
// still allowed (the pages use many), as are Google Fonts. The browser itself
// talks to Wrapperr and to plex.tv (Plex Auth PINs).
func ContentSecurityPolicy() string {
	plexOrigin := defaultPlexOrigin
	if public := modules.GetPlexPublicURL(); public != "" {
		if parsed, err := url.Parse(public); err == nil && parsed.Scheme != "" && parsed.Host != "" {
			plexOrigin = parsed.Scheme + "://" + parsed.Host
		}
	}

	return strings.Join([]string{
		"default-src 'self'",
		"script-src 'self'",
		"style-src 'self' 'unsafe-inline' https://fonts.googleapis.com",
		"font-src 'self' https://fonts.gstatic.com",
		"img-src 'self' data:",
		"connect-src 'self' " + plexOrigin,
		"object-src 'none'",
		"base-uri 'self'",
		"form-action 'self'",
		"frame-ancestors 'none'",
	}, "; ")
}

// SecurityHeaders sets the Content-Security-Policy and related headers on
// every response.
func SecurityHeaders() gin.HandlerFunc {
	return func(context *gin.Context) {
		header := context.Writer.Header()
		header.Set("Content-Security-Policy", ContentSecurityPolicy())
		header.Set("X-Content-Type-Options", "nosniff")
		header.Set("X-Frame-Options", "DENY")
		header.Set("Referrer-Policy", "same-origin")
		context.Next()
	}
}
