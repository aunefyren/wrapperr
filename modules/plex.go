package modules

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/aunefyren/wrapperr/models"
)

var content_type string = "application/json"
var x_plex_product string = "Wrapperr"
var strong bool = true
var x_plex_model string = "Plex OAuth"
var x_plex_language string = "en"

// Default Plex endpoints. They can only be changed at start-up through
// SetPlexEndpoints (command-line flag / environment variable), never through
// config.json or the admin API, so an admin session cannot redirect Plex
// tokens to another host. Used by the docker-test harness to point Wrapperr
// at a local mock of plex.tv.
const defaultPlexAPIBase = "https://plex.tv"
const defaultPlexAppAuthURL = "https://app.plex.tv/auth"

// plexClient is used for every call to plex.tv. It has a timeout, so a slow
// plex.tv cannot hold requests open, and it does not follow redirects: the
// request carries the user's Plex token, and a 307/308 would send it again to
// wherever the redirect points.
var plexClient = &http.Client{
	Timeout: 30 * time.Second,
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

// maxPlexResponseBytes caps a plex.tv reply. The pin and user replies are a
// few kilobytes.
const maxPlexResponseBytes = 1 << 20

// plexDo sends req to plex.tv and decodes the JSON reply into out. A non-2xx
// status (such as 401 for a revoked token), an oversized body or a body that
// is not JSON is an error. The body is not included in the error, as it may
// echo the token.
func plexDo(req *http.Request, out any) error {
	res, err := plexClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode > 299 {
		return fmt.Errorf("plex.tv replied with status %d", res.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(res.Body, maxPlexResponseBytes+1))
	if err != nil {
		return err
	}
	if len(body) > maxPlexResponseBytes {
		return errors.New("plex.tv reply is too large")
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("plex.tv reply could not be parsed: %w", err)
	}
	return nil
}

var plexAPIBase = defaultPlexAPIBase
var plexAppAuthURL = defaultPlexAppAuthURL
var plexPublicURL = ""

// SetPlexEndpoints overrides the plex.tv endpoints.
//
// apiBase is the base URL Wrapperr itself calls (e.g. "http://mock-plex:8080").
// publicBase is the base URL the browser calls for pins and the login page
// (e.g. "http://localhost:8183"). Empty values keep the defaults. When only
// apiBase is set, it is also used for the browser.
func SetPlexEndpoints(apiBase string, publicBase string) {
	apiBase = strings.TrimRight(strings.TrimSpace(apiBase), "/")
	publicBase = strings.TrimRight(strings.TrimSpace(publicBase), "/")

	if apiBase == "" && publicBase == "" {
		plexAPIBase = defaultPlexAPIBase
		plexAppAuthURL = defaultPlexAppAuthURL
		plexPublicURL = ""
		return
	}

	if apiBase != "" {
		plexAPIBase = apiBase
	}
	if publicBase == "" {
		publicBase = apiBase
	}
	plexPublicURL = publicBase
	plexAppAuthURL = publicBase + "/auth"
}

// GetPlexPublicURL returns the overridden browser-facing Plex base URL, or an
// empty string when the real plex.tv is in use.
func GetPlexPublicURL() string {
	return plexPublicURL
}

func GetPin(ClientKey string, WrapperrVersion string) (*models.PlexGetPinReply, error) {

	url_string := plexAPIBase + "/api/v2/pins"

	params := url.Values{}
	params.Add("strong", strconv.FormatBool(strong))
	params.Add("X-Plex-Product", x_plex_product)
	params.Add("X-Plex-Client-Identifier", ClientKey)
	params.Add("X-Plex-Version", WrapperrVersion)
	params.Add("X-Plex-Model", x_plex_model)
	params.Add("X-Plex-Language", x_plex_language)

	payload := strings.NewReader(params.Encode())

	req, err := http.NewRequest("POST", url_string, payload)
	if err != nil {
		return nil, err
	}

	req.Header.Add("Accept", content_type)
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	var body_reply models.PlexGetPinReply
	if err := plexDo(req, &body_reply); err != nil {
		return nil, err
	}

	return &body_reply, nil
}

func GetLoginURLString(client_id string, code string, home_url string) string {

	base := plexAppAuthURL + "#?"
	forwardUrl := home_url + "?close_me=true"

	return base + "clientID=" + url.QueryEscape(client_id) + "&code=" + url.QueryEscape(code) + "&context%5Bdevice%5D%5Bproduct%5D=" + url.QueryEscape(x_plex_product) + "&forwardUrl=" + url.QueryEscape(forwardUrl)

}

func GetPlexAuthLogin(ID int, Code string, WrapperrVersion string, ClientKey string) (*models.PlexGetPinReply, error) {

	url_string := plexAPIBase + "/api/v2/pins/" + strconv.Itoa(ID)

	params := url.Values{}
	params.Add("X-Plex-Client-Identifier", ClientKey)
	params.Add("X-Plex-Version", WrapperrVersion)
	params.Add("X-Plex-Model", x_plex_model)
	params.Add("X-Plex-Language", x_plex_language)
	params.Add("code", Code)

	payload := strings.NewReader(params.Encode())

	req, err := http.NewRequest("GET", url_string, payload)
	if err != nil {
		return nil, err
	}

	req.Header.Add("Accept", content_type)
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	var body_reply models.PlexGetPinReply
	if err := plexDo(req, &body_reply); err != nil {
		return nil, err
	}

	return &body_reply, nil
}

func PlexAuthValidateToken(PlexAuth string, ClientKey string, WrapperrVersion string) (*models.PlexGetUserReply, error) {

	url_string := plexAPIBase + "/api/v2/user"

	params := url.Values{}
	params.Add("X-Plex-Client-Identifier", ClientKey)
	params.Add("X-Plex-Version", WrapperrVersion)
	params.Add("X-Plex-Product", x_plex_product)
	params.Add("X-Plex-Model", x_plex_model)
	params.Add("X-Plex-Language", x_plex_language)
	params.Add("X-Plex-Token", PlexAuth)

	payload := strings.NewReader(params.Encode())

	req, err := http.NewRequest("GET", url_string, payload)
	if err != nil {
		return nil, err
	}

	req.Header.Add("Accept", content_type)
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	var body_reply models.PlexGetUserReply
	if err := plexDo(req, &body_reply); err != nil {
		return nil, err
	}

	// Users are keyed by this ID, so a reply without one must not be
	// treated as a user.
	if body_reply.ID == 0 {
		return nil, errors.New("plex.tv reply has no user ID")
	}

	return &body_reply, nil
}
