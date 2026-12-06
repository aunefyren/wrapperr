package middlewares

import (
	"log"
	"net/http"
	"net/url"
	"strings"

	"github.com/aunefyren/wrapperr/files"
	"github.com/aunefyren/wrapperr/modules"
	"github.com/aunefyren/wrapperr/utilities"
	"github.com/gin-gonic/gin"
)

// SessionKind says which session a request uses. Admin pages use the admin
// cookie; the front page (statistics, Plex Auth, share links) the user cookie.
type SessionKind int

const (
	AdminSession SessionKind = iota
	UserSession
)

// sessionTokenKey is where AuthMiddleware stores a JWT that came from the
// session cookie, so a route can re-issue the cookie.
const sessionTokenKey = "wrapperr_session_token"

func (kind SessionKind) cookieName() string {
	if kind == AdminSession {
		return "wrapperr-admin"
	}
	return "wrapperr-user"
}

// ParseSessionKind maps "admin" and "user" to a SessionKind.
func ParseSessionKind(value string) (SessionKind, bool) {
	switch strings.ToLower(value) {
	case "admin":
		return AdminSession, true
	case "user":
		return UserSession, true
	}
	return UserSession, false
}

// cookiePath is the path the session cookies are scoped to: the wrapperr_root
// sub-path when one is set, so other apps on the same host never get them.
func cookiePath() string {
	config, err := files.GetConfig()
	if err != nil || config.WrapperrRoot == "" {
		return "/"
	}
	return "/" + strings.Trim(config.WrapperrRoot, "/") + "/"
}

// writeSessionCookie sets (maxAge > 0) or deletes (maxAge < 0) a cookie. The
// cookie is HttpOnly so page scripts cannot read the session, SameSite=Strict
// so other sites cannot send it, and Secure whenever the page is on HTTPS.
func writeSessionCookie(context *gin.Context, name, value, path string, maxAge int) {
	http.SetCookie(context.Writer, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     path,
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   utilities.RequestIsHTTPS(context),
		SameSite: http.SameSiteStrictMode,
	})
}

// SetSessionCookie stores a session JWT in its HttpOnly cookie.
func SetSessionCookie(context *gin.Context, kind SessionKind, token string) {
	path := cookiePath()
	writeSessionCookie(context, kind.cookieName(), token, path, int(modules.SessionDuration.Seconds()))
	if path != "/" {
		// Older versions set the cookie from JavaScript on "/". Remove it so
		// it is not sent alongside the new one.
		writeSessionCookie(context, kind.cookieName(), "", "/", -1)
	}
}

// ClearSessionCookie removes a session cookie.
func ClearSessionCookie(context *gin.Context, kind SessionKind) {
	path := cookiePath()
	writeSessionCookie(context, kind.cookieName(), "", path, -1)
	if path != "/" {
		writeSessionCookie(context, kind.cookieName(), "", "/", -1)
	}
}

// RefreshSessionCookie re-issues the session cookie when the request was
// authenticated by it. A cookie written by an older version (readable by
// scripts) is replaced by an HttpOnly one this way.
func RefreshSessionCookie(context *gin.Context, kind SessionKind) {
	if token := context.GetString(sessionTokenKey); token != "" {
		SetSessionCookie(context, kind, token)
	}
}

// HasValidSession reports whether the request carries a valid session of the
// given kind. Pages use it (through open routes) to decide between showing a
// login form and validating the session, since they cannot read the cookie.
// It does not contact Plex: a user session counts once its JWT verifies and
// holds a Plex token.
func HasValidSession(context *gin.Context, kind SessionKind) bool {
	header := SessionAuthorization(context, kind)
	if header == "" {
		return false
	}
	config, err := files.GetConfig()
	if err != nil {
		return false
	}
	adminConfig, err := files.GetAdminConfig()
	if err != nil {
		return false
	}
	payload, _, err := AuthGetPayloadFromAuthorization(header, config, adminConfig)
	if err != nil {
		return false
	}
	if kind == AdminSession {
		return payload.Admin
	}
	return !payload.Admin && payload.AuthToken != ""
}

// SessionAuthorization returns the credentials of a request as an
// Authorization header value: a Bearer header sent by an API client, or else
// the session cookie of the given kind. It returns "" when there is neither.
//
// HTTP Basic headers are skipped: Basic is only accepted by the admin login,
// and a browser may keep sending saved Basic credentials next to the cookie.
//
// A cookie is only used for same-origin requests. SameSite=Strict already
// keeps browsers from sending it cross-site; Sec-Fetch-Site (or Origin, for
// browsers that do not send it) is checked as well.
func SessionAuthorization(context *gin.Context, kind SessionKind) string {
	header := context.GetHeader("Authorization")
	scheme, _, _ := strings.Cut(header, " ")
	if header != "" && !strings.EqualFold(scheme, "basic") {
		return header
	}

	token := sessionCookieToken(context, kind)
	if token == "" {
		return ""
	}
	if !sameOriginRequest(context) {
		log.Println("Ignoring session cookie on a cross-site request." + utilities.GetOriginIPString(context))
		return ""
	}
	context.Set(sessionTokenKey, token)
	return "Bearer " + token
}

// sessionCookieToken reads the JWT from a session cookie. Cookies set by older
// versions hold "Bearer <jwt>", URL-encoded.
func sessionCookieToken(context *gin.Context, kind SessionKind) string {
	value, err := context.Cookie(kind.cookieName())
	if err != nil {
		return ""
	}
	value = strings.TrimSpace(value)
	if scheme, rest, found := strings.Cut(value, " "); found && strings.EqualFold(scheme, "bearer") {
		value = strings.TrimSpace(rest)
	}
	return value
}

// SameOriginOnly refuses requests that a browser sent from another site. It
// guards the open routes that set or clear a session or claim the server
// (login, logout, admin creation). They take no session, so SameSite cookies
// do not protect them: a form on another site could otherwise log a visitor
// into the attacker's Plex account, or log them out. API clients, which send
// neither Sec-Fetch-Site nor Origin, are not affected.
func SameOriginOnly() gin.HandlerFunc {
	return func(context *gin.Context) {
		if !sameOriginRequest(context) {
			log.Println("Refused a cross-site request to " + utilities.SanitizeLogValue(context.Request.URL.Path) + "." + utilities.GetOriginIPString(context))
			context.JSON(http.StatusForbidden, gin.H{"error": "Cross-site request refused."})
			context.Abort()
			return
		}
		context.Next()
	}
}

// sameOriginRequest reports whether a request comes from Wrapperr's own pages.
func sameOriginRequest(context *gin.Context) bool {
	switch context.GetHeader("Sec-Fetch-Site") {
	case "same-origin", "none":
		return true
	case "":
		// Older browsers: fall back to Origin, which they send on POST.
	default:
		return false
	}

	origin := context.GetHeader("Origin")
	if origin == "" {
		return true
	}
	parsed, err := url.Parse(origin)
	if err != nil || parsed.Host == "" {
		return false
	}
	return strings.EqualFold(parsed.Host, utilities.RequestHost(context))
}
