package routes

import (
	"errors"
	"net/url"
	"strings"

	"github.com/aunefyren/wrapperr/models"
)

// tautulliApiKeyPlaceholder is sent to the admin UI instead of a stored
// Tautulli API key. When the UI sends it back unchanged, the stored key is kept.
const tautulliApiKeyPlaceholder = "********"

// adminConfigResponse is the config as sent to the admin UI. The outer
// PrivateKey field shadows the embedded one, and with omitempty it is never
// written, so the JWT signing key does not leave the server.
type adminConfigResponse struct {
	models.WrapperrConfig
	PrivateKey string `json:"private_key,omitempty"`
}

// redactConfigForAdmin returns a copy of config that is safe to send to the
// admin UI: no private key, and Tautulli API keys replaced by the placeholder.
func redactConfigForAdmin(config models.WrapperrConfig) adminConfigResponse {
	config.PrivateKey = ""

	servers := make([]models.TautulliConfig, len(config.TautulliConfig))
	copy(servers, config.TautulliConfig)
	for i := range servers {
		if servers[i].TautulliApiKey != "" {
			servers[i].TautulliApiKey = tautulliApiKeyPlaceholder
		}
	}
	config.TautulliConfig = servers

	return adminConfigResponse{WrapperrConfig: config}
}

// sameTautulliTarget reports whether two Tautulli configs point at the same
// server address.
func sameTautulliTarget(a models.TautulliConfig, b models.TautulliConfig) bool {
	return a.TautulliIP == b.TautulliIP &&
		a.TautulliPort == b.TautulliPort &&
		a.TautulliRoot == b.TautulliRoot &&
		a.TautulliHttps == b.TautulliHttps
}

// resolveTautulliApiKey returns the API key to use for incoming. If incoming
// carries the placeholder, the stored key of the server with the same address
// is returned. The stored key is only reused for the same address, so a masked
// key can never be sent to a new host without the admin typing it again.
func resolveTautulliApiKey(incoming models.TautulliConfig, stored []models.TautulliConfig) (string, error) {
	if incoming.TautulliApiKey != tautulliApiKeyPlaceholder {
		return incoming.TautulliApiKey, nil
	}

	key := ""
	for _, server := range stored {
		if server.TautulliApiKey == "" || !sameTautulliTarget(incoming, server) {
			continue
		}
		if key != "" && key != server.TautulliApiKey {
			return "", errors.New("more than one stored Tautulli server matches this address")
		}
		key = server.TautulliApiKey
	}

	if key == "" {
		return "", errors.New("a stored key is only reused for the same IP, port, URL base and HTTPS setting")
	}

	return key, nil
}

// redactApiKey removes an API key from a message, both as typed and in the
// URL-escaped form that appears in request URLs inside Go HTTP errors.
func redactApiKey(message string, apiKey string) string {
	if apiKey == "" {
		return message
	}
	message = strings.ReplaceAll(message, apiKey, "REDACTED")
	return strings.ReplaceAll(message, url.QueryEscape(apiKey), "REDACTED")
}
