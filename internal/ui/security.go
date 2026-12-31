package ui

// This server can open a shell and edit files, and it listens on an address that
// any website the learner visits can send requests to. Every request passes
// these checks:
//
//   - Host is exactly the local address and port, so that a name that resolves
//     to 127.0.0.1 (DNS rebinding) reaches nothing.
//   - It carries the cookie, which only the address opened at the start gives.
//   - Anything that changes something, and every WebSocket, says with Origin
//     that it comes from this page. No CORS headers are ever sent.

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"strings"
	"sync"
)

type guard struct {
	host    string // "127.0.0.1:port".
	token   string // In the address opened once.
	session string // In the cookie.

	mu   sync.Mutex
	used bool
}

func newGuard(host string) (*guard, error) {
	secret := func() (string, error) {
		b := make([]byte, 32)
		_, err := rand.Read(b)
		return hex.EncodeToString(b), err
	}
	token, err := secret()
	if err != nil {
		return nil, err
	}
	session, err := secret()
	if err != nil {
		return nil, err
	}
	return &guard{host: host, token: token, session: session}, nil
}

// Cookies are not separated by port, so the name carries it.
func (g *guard) cookie() string {
	_, port, _ := strings.Cut(g.host, ":")
	return "refault-" + port
}

func (g *guard) origin() string { return "http://" + g.host }

func equal(a, b string) bool { return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1 }

// redeem uses up the start token.
func (g *guard) redeem(token string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.used || !equal(token, g.token) {
		return false
	}
	g.used = true
	return true
}

func (g *guard) wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		// Scripts come from this server only. Styles may be written in the page,
		// because the terminal writes them; nothing can be loaded from elsewhere.
		h.Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; "+
			"img-src 'self' data:; font-src 'self' data:; connect-src 'self' ws://"+g.host+"; "+
			"object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("Cache-Control", "no-store")

		if r.Host != g.host {
			http.Error(w, "This address is not served here.", http.StatusMisdirectedRequest)
			return
		}
		cookie, err := r.Cookie(g.cookie())
		signedIn := err == nil && equal(cookie.Value, g.session)

		if token := r.URL.Query().Get("token"); token != "" && r.URL.Path == "/" && r.Method == http.MethodGet {
			if g.redeem(token) {
				http.SetCookie(w, &http.Cookie{Name: g.cookie(), Value: g.session, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
				signedIn = true
			}
			if signedIn {
				http.Redirect(w, r, "/", http.StatusSeeOther) // The token leaves the address bar.
				return
			}
			http.Error(w, "This address has been used. Stop `refault ui` and start it again for a new one.", http.StatusForbidden)
			return
		}
		if !signedIn {
			http.Error(w, "Open the address that `refault ui` printed, or start it again for a new one.", http.StatusUnauthorized)
			return
		}
		changes := r.Method != http.MethodGet && r.Method != http.MethodHead
		if (changes || r.Header.Get("Upgrade") != "") && r.Header.Get("Origin") != g.origin() {
			http.Error(w, "This request did not come from the page of `refault ui`.", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}
