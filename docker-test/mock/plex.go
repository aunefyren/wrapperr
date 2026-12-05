package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// A tiny stand-in for plex.tv: PIN creation/polling, token → user lookup and a
// fake login page. Tokens look like "mock-token-<userID>".

type pin struct {
	ID        int
	Code      string
	ClientID  string
	AuthToken string
	CreatedAt time.Time
}

type plexServer struct {
	mu          sync.Mutex
	pins        map[int]*pin
	nextID      int
	autoApprove string // username; when set every new PIN is approved for it
}

func newPlexServer(autoApprove string) *plexServer {
	return &plexServer{pins: map[int]*pin{}, nextID: 1000, autoApprove: autoApprove}
}

func tokenFor(u User) string { return "mock-token-" + strconv.Itoa(u.ID) }

func userForToken(token string) *User {
	id, err := strconv.Atoi(strings.TrimPrefix(token, "mock-token-"))
	if err != nil || !strings.HasPrefix(token, "mock-token-") {
		return nil
	}
	return userByID(id)
}

func userByName(name string) *User {
	for _, u := range allPlexUsers() {
		if strings.EqualFold(u.Username, name) || strings.EqualFold(u.Email, name) {
			return &u
		}
	}
	return nil
}

func randomCode() string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// formValues merges query string and body parameters. Wrapperr sends its Plex
// parameters as a form body even on GET requests, which net/http's ParseForm
// ignores, so the body is parsed by hand.
func formValues(r *http.Request) url.Values {
	vals := r.URL.Query()
	if r.Body != nil {
		body, _ := io.ReadAll(io.LimitReader(r.Body, 1<<16))
		if parsed, err := url.ParseQuery(string(body)); err == nil {
			for k, v := range parsed {
				vals[k] = append(vals[k], v...)
			}
		}
	}
	return vals
}

func (p *plexServer) pinJSON(pn *pin) map[string]any {
	var token any
	if pn.AuthToken != "" {
		token = pn.AuthToken
	}
	return map[string]any{
		"id":               pn.ID,
		"code":             pn.Code,
		"product":          "Wrapperr",
		"trusted":          false,
		"clientIdentifier": pn.ClientID,
		"location": map[string]any{
			"code": "NO", "european_union_member": false, "continent_code": "EU", "country": "Norway",
			"city": "Mockville", "time_zone": "Europe/Oslo", "postal_code": "0000",
			"in_privacy_restricted_country": false, "subdivisions": "", "coordinates": "0, 0",
		},
		"expiresIn":       1800,
		"createdAt":       pn.CreatedAt.Format(time.RFC3339),
		"expiresAt":       pn.CreatedAt.Add(30 * time.Minute).Format(time.RFC3339),
		"authToken":       token,
		"newRegistration": nil,
	}
}

func (p *plexServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// The browser calls /api/v2/pins directly from the Wrapperr front page.
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Accept, X-Plex-Token, X-Plex-Client-Identifier, X-Plex-Product, X-Plex-Version")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	path := strings.TrimRight(r.URL.Path, "/")
	switch {
	case path == "/api/v2/pins" && r.Method == http.MethodPost:
		p.createPin(w, r)
	case strings.HasPrefix(path, "/api/v2/pins/"):
		p.getPin(w, r, strings.TrimPrefix(path, "/api/v2/pins/"))
	case path == "/api/v2/user":
		p.getUser(w, r)
	case path == "/auth":
		p.authPage(w, r)
	case path == "/__mock/plex/approve" && r.Method == http.MethodPost:
		p.approve(w, r)
	default:
		http.NotFound(w, r)
	}
}

func (p *plexServer) createPin(w http.ResponseWriter, r *http.Request) {
	vals := formValues(r)
	p.mu.Lock()
	p.nextID++
	pn := &pin{ID: p.nextID, Code: randomCode(), ClientID: vals.Get("X-Plex-Client-Identifier"), CreatedAt: time.Now()}
	if u := userByName(p.autoApprove); u != nil {
		pn.AuthToken = tokenFor(*u)
	}
	p.pins[pn.ID] = pn
	body := p.pinJSON(pn)
	p.mu.Unlock()
	writeJSON(w, http.StatusCreated, body)
}

func (p *plexServer) getPin(w http.ResponseWriter, r *http.Request, idStr string) {
	id, err := strconv.Atoi(idStr)
	vals := formValues(r)
	p.mu.Lock()
	defer p.mu.Unlock()
	pn, ok := p.pins[id]
	if err != nil || !ok || (vals.Get("code") != "" && vals.Get("code") != pn.Code) {
		writeJSON(w, http.StatusNotFound, map[string]any{"errors": []map[string]any{{"code": 1020, "message": "Code not found or expired"}}})
		return
	}
	writeJSON(w, http.StatusOK, p.pinJSON(pn))
}

func (p *plexServer) getUser(w http.ResponseWriter, r *http.Request) {
	vals := formValues(r)
	token := r.Header.Get("X-Plex-Token")
	if token == "" {
		token = vals.Get("X-Plex-Token")
	}
	u := userForToken(token)
	if u == nil {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"errors": []map[string]any{{"code": 1001, "message": "User could not be authenticated"}}})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"id": u.ID, "uuid": fmt.Sprintf("mock-uuid-%d", u.ID), "username": u.Username, "title": u.Username,
		"email": u.Email, "friendlyName": u.FriendlyName, "locale": nil, "confirmed": true,
		"emailOnlyAuth": false, "hasPassword": true, "protected": false,
		"thumb": fmt.Sprintf("https://plex.tv/users/mock%d/avatar", u.ID), "authToken": tokenFor(*u),
	})
}

// approve marks a PIN as signed in. Body: {"code": "...", "username": "kari"}.
// Also usable from scripts/agents to skip the login page entirely.
func (p *plexServer) approve(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Code     string `json:"code"`
		Username string `json:"username"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid JSON"})
		return
	}
	u := userByName(req.Username)
	if u == nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "unknown user"})
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, pn := range p.pins {
		if pn.Code == req.Code {
			pn.AuthToken = tokenFor(*u)
			writeJSON(w, http.StatusOK, map[string]any{"approved": true, "pin_id": pn.ID, "username": u.Username})
			return
		}
	}
	writeJSON(w, http.StatusNotFound, map[string]any{"error": "unknown code"})
}

var authTemplate = template.Must(template.New("auth").Parse(`<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><title>Mock Plex sign-in</title>
<style>
 body{font-family:system-ui,sans-serif;background:#1f1f1f;color:#eee;display:flex;justify-content:center;padding:2em}
 main{max-width:360px;width:100%}
 h1{font-size:1.2em;color:#e5a00d}
 button{display:block;width:100%;margin:.4em 0;padding:.8em;border:0;border-radius:6px;background:#e5a00d;color:#1f1f1f;font-size:1em;cursor:pointer}
 button.inactive{background:#777}
 #status{margin-top:1em;color:#aaa;min-height:1.2em}
</style></head>
<body><main>
<h1>Mock Plex sign-in</h1>
<p>Local test double for plex.tv. Pick an account:</p>
{{range .}}<button data-user="{{.Username}}" {{if not .Active}}class="inactive"{{end}}>{{.FriendlyName}} ({{.Username}}){{if not .Active}} - inactive in Tautulli{{end}}</button>
{{end}}<div id="status"></div>
</main>
<script>
 // app.plex.tv puts its parameters after "#?" so they never reach the server.
 const params = new URLSearchParams(location.hash.replace(/^#\??/, ""));
 const code = params.get("code");
 const forwardUrl = params.get("forwardUrl");
 const status = document.getElementById("status");
 if (!code) status.textContent = "No PIN code in the URL fragment.";
 document.querySelectorAll("button[data-user]").forEach(btn => btn.addEventListener("click", async () => {
   status.textContent = "Signing in as " + btn.dataset.user + "...";
   const res = await fetch("/__mock/plex/approve", {method: "POST", headers: {"Content-Type": "application/json"},
     body: JSON.stringify({code, username: btn.dataset.user})});
   if (!res.ok) { status.textContent = "Approval failed: " + (await res.text()); return; }
   status.textContent = "Signed in.";
   if (forwardUrl && /^https?:\/\//.test(forwardUrl)) location.href = forwardUrl; else window.close();
 }));
</script>
</body></html>`))

func (p *plexServer) authPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = authTemplate.Execute(w, allPlexUsers())
}
