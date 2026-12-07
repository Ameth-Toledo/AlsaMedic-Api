package security

import (
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// SessionCookieName es la cookie HttpOnly con el JWT de la sesión.
const SessionCookieName = "alsamedic_session"

// CookieSettings define cómo se emite y se acepta la cookie de sesión.
type CookieSettings struct {
	// Secure obliga a enviarla solo por HTTPS; es obligatoria en producción y con SameSite=None.
	Secure bool
	// SameSite: Lax (mismo sitio), Strict o None (front y API en dominios distintos; exige Secure).
	SameSite http.SameSite
	// Domain opcional, p. ej. ".midominio.com" para compartirla entre subdominios.
	Domain string
	// AllowedOrigins son los orígenes que pueden hacer peticiones con la cookie (defensa CSRF).
	AllowedOrigins []string
}

// ParseSameSite traduce el valor de configuración; lo desconocido cae en Lax.
func ParseSameSite(value string) http.SameSite {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "strict":
		return http.SameSiteStrictMode
	case "none":
		return http.SameSiteNoneMode
	default:
		return http.SameSiteLaxMode
	}
}

// SetSessionCookie emite la cookie con el token y su vencimiento.
func (m *JWTManager) SetSessionCookie(ctx *gin.Context, token string, expiresAt time.Time) {
	http.SetCookie(ctx.Writer, &http.Cookie{
		Name:     SessionCookieName,
		Value:    token,
		Path:     "/",
		Domain:   m.cookie.Domain,
		Expires:  expiresAt,
		MaxAge:   int(time.Until(expiresAt).Seconds()),
		HttpOnly: true,
		Secure:   m.cookie.Secure,
		SameSite: m.cookie.SameSite,
	})
}

// ClearSessionCookie borra la cookie de sesión (cierre de sesión).
func (m *JWTManager) ClearSessionCookie(ctx *gin.Context) {
	http.SetCookie(ctx.Writer, &http.Cookie{
		Name:     SessionCookieName,
		Value:    "",
		Path:     "/",
		Domain:   m.cookie.Domain,
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   m.cookie.Secure,
		SameSite: m.cookie.SameSite,
	})
}

// SetCookieSettings configura la cookie; sin llamarla se usa Lax sin Secure (desarrollo local).
func (m *JWTManager) SetCookieSettings(settings CookieSettings) {
	m.cookie = settings
}

// originAllowed protege contra CSRF las peticiones que se autentican solo con cookie:
// las que modifican datos deben venir de un origen permitido.
func (m *JWTManager) originAllowed(ctx *gin.Context) bool {
	switch ctx.Request.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	}

	origin := ctx.GetHeader("Origin")
	if origin == "" {
		// Algunos proxies omiten Origin; el origen del Referer lo respalda.
		if referer, err := url.Parse(ctx.GetHeader("Referer")); err == nil && referer.Scheme != "" && referer.Host != "" {
			origin = referer.Scheme + "://" + referer.Host
		}
	}
	for _, allowed := range m.cookie.AllowedOrigins {
		if origin != "" && origin == allowed {
			return true
		}
	}

	return false
}
