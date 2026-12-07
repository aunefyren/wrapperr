package routes

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/aunefyren/wrapperr/files"
	"github.com/aunefyren/wrapperr/models"
	"github.com/aunefyren/wrapperr/modules"

	"github.com/gin-gonic/gin"
)

const (
	testPrivateKey = "test-private-key-0123456789abcdef0123456789"
	testApiKeyOne  = "FAKEKEYONE000000000000000000000001"
	testApiKeyTwo  = "FAKEKEYTWO000000000000000000000002"
)

// The files package resolves ./config/ against the working directory when the
// package loads, which for these tests is the routes folder. Create a throwaway
// config folder there and remove it afterwards. A marker file identifies a
// folder left by an interrupted test run; any other existing folder is never
// touched.
func TestMain(m *testing.M) {
	const marker = "config/.routes-test-data"
	if _, err := os.Stat("config"); err == nil {
		if _, err := os.Stat(marker); err != nil {
			fmt.Println("routes/config already exists; refusing to overwrite it with test data")
			os.Exit(1)
		}
		os.RemoveAll("config")
	}
	if err := os.Mkdir("config", 0700); err != nil {
		fmt.Println("failed to create test config folder: " + err.Error())
		os.Exit(1)
	}
	if err := os.WriteFile(marker, nil, 0600); err != nil {
		fmt.Println("failed to create test marker: " + err.Error())
		os.RemoveAll("config")
		os.Exit(1)
	}
	gin.SetMode(gin.TestMode)

	code := m.Run()

	os.RemoveAll("config")
	os.Exit(code)
}

func testServers() []models.TautulliConfig {
	return []models.TautulliConfig{
		{TautulliApiKey: testApiKeyOne, TautulliIP: "127.0.0.1", TautulliPort: 8181, TautulliLength: 5000, TautulliName: "one"},
		{TautulliApiKey: testApiKeyTwo, TautulliIP: "tautulli.example", TautulliPort: 443, TautulliHttps: true, TautulliRoot: "tautulli", TautulliLength: 5000, TautulliName: "two"},
	}
}

func seedConfig(t *testing.T, servers []models.TautulliConfig) {
	t.Helper()
	config := models.WrapperrConfig{
		WrapperrVersion: "{{RELEASE_TAG}}",
		Timezone:        "Europe/Paris",
		WrappedStart:    1,
		WrappedEnd:      2,
		PrivateKey:      testPrivateKey,
		TautulliConfig:  servers,
		WrapperrCustomize: models.WrapperrCustomize{
			StatsIntroTitle: "Intro",
		},
	}
	if err := files.SaveConfig(config); err != nil {
		t.Fatalf("seed config: %v", err)
	}
}

func storedConfig(t *testing.T) models.WrapperrConfig {
	t.Helper()
	config, err := files.GetConfig()
	if err != nil {
		t.Fatalf("get config: %v", err)
	}
	return config
}

func postJSON(t *testing.T, handler gin.HandlerFunc, body any) *httptest.ResponseRecorder {
	t.Helper()
	var payload []byte
	if body != nil {
		var err error
		payload, err = json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
	}
	router := gin.New()
	router.POST("/test", handler)
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/test", bytes.NewReader(payload))
	request.Header.Set("Content-Type", "application/json")
	// ApiGetConfig authenticates the caller itself, so send an admin session
	// signed with the seeded private key.
	request.Header.Set("Authorization", "Bearer "+adminTestToken(t))
	router.ServeHTTP(recorder, request)
	return recorder
}

// adminTestToken returns an admin JWT signed with the seeded private key and
// bound to the stored admin session epoch (started at 1 if the server has not
// been claimed, since admin tokens without an epoch are refused).
func adminTestToken(t *testing.T) string {
	t.Helper()
	epoch := 0
	err := files.UpdateAdminConfig(func(config *models.AdminConfig) error {
		if config.SessionEpoch < 1 {
			config.SessionEpoch = 1
		}
		epoch = config.SessionEpoch
		return nil
	})
	if err != nil {
		t.Fatalf("set admin epoch: %v", err)
	}
	token, err := modules.CreateAdminToken("fakeadmin", epoch)
	if err != nil {
		t.Fatalf("create admin token: %v", err)
	}
	return token
}

// getConfigData calls get/config and returns the raw response and its "data" object.
func getConfigData(t *testing.T) (string, map[string]any) {
	t.Helper()
	recorder := postJSON(t, ApiGetConfig, nil)
	if recorder.Code != http.StatusOK {
		t.Fatalf("get/config status %d: %s", recorder.Code, recorder.Body.String())
	}
	var reply struct {
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &reply); err != nil {
		t.Fatalf("decode get/config: %v", err)
	}
	return recorder.Body.String(), reply.Data
}

func assertSecretsUnchanged(t *testing.T, want []models.TautulliConfig) {
	t.Helper()
	config := storedConfig(t)
	if config.PrivateKey != testPrivateKey {
		t.Errorf("private key changed")
	}
	if len(config.TautulliConfig) != len(want) {
		t.Fatalf("got %d Tautulli servers, want %d", len(config.TautulliConfig), len(want))
	}
	for i := range want {
		if config.TautulliConfig[i].TautulliApiKey != want[i].TautulliApiKey {
			t.Errorf("server %d: API key changed", i)
		}
	}
}

func TestRedactConfigForAdminDoesNotModifyInput(t *testing.T) {
	config := models.WrapperrConfig{PrivateKey: testPrivateKey, TautulliConfig: testServers()}
	config.TautulliConfig = append(config.TautulliConfig, models.TautulliConfig{TautulliName: "no key"})

	redacted := redactConfigForAdmin(config)

	if redacted.WrapperrConfig.PrivateKey != "" || redacted.PrivateKey != "" {
		t.Errorf("private key not removed")
	}
	if redacted.TautulliConfig[0].TautulliApiKey != tautulliApiKeyPlaceholder || redacted.TautulliConfig[1].TautulliApiKey != tautulliApiKeyPlaceholder {
		t.Errorf("API keys not masked")
	}
	if redacted.TautulliConfig[2].TautulliApiKey != "" {
		t.Errorf("an empty API key must stay empty so the UI can show it as missing")
	}
	if config.PrivateKey != testPrivateKey || config.TautulliConfig[0].TautulliApiKey != testApiKeyOne {
		t.Errorf("input config was modified")
	}
}

func TestResolveTautulliApiKey(t *testing.T) {
	stored := testServers()
	masked := func(server models.TautulliConfig) models.TautulliConfig {
		server.TautulliApiKey = tautulliApiKeyPlaceholder
		return server
	}

	tests := []struct {
		name     string
		incoming models.TautulliConfig
		want     string
		wantErr  bool
	}{
		{"new key is used as sent", models.TautulliConfig{TautulliApiKey: "NEWKEY", TautulliIP: "127.0.0.1", TautulliPort: 8181}, "NEWKEY", false},
		{"placeholder for first server", masked(stored[0]), testApiKeyOne, false},
		{"placeholder for second server", masked(stored[1]), testApiKeyTwo, false},
		{"renamed server keeps key", func() models.TautulliConfig { s := masked(stored[1]); s.TautulliName = "renamed"; return s }(), testApiKeyTwo, false},
		{"changed IP", func() models.TautulliConfig { s := masked(stored[0]); s.TautulliIP = "203.0.113.5"; return s }(), "", true},
		{"changed port", func() models.TautulliConfig { s := masked(stored[0]); s.TautulliPort = 9999; return s }(), "", true},
		{"changed root", func() models.TautulliConfig { s := masked(stored[1]); s.TautulliRoot = "other"; return s }(), "", true},
		{"https turned off", func() models.TautulliConfig { s := masked(stored[1]); s.TautulliHttps = false; return s }(), "", true},
		{"new server with placeholder", models.TautulliConfig{TautulliApiKey: tautulliApiKeyPlaceholder, TautulliIP: "10.0.0.9", TautulliPort: 8181}, "", true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := resolveTautulliApiKey(test.incoming, stored)
			if (err != nil) != test.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, test.wantErr)
			}
			if got != test.want {
				t.Errorf("got key %q, want %q", got, test.want)
			}
		})
	}
}

func TestResolveTautulliApiKeyAmbiguous(t *testing.T) {
	stored := testServers()
	stored[1] = stored[0]
	stored[1].TautulliApiKey = testApiKeyTwo
	incoming := stored[0]
	incoming.TautulliApiKey = tautulliApiKeyPlaceholder

	if _, err := resolveTautulliApiKey(incoming, stored); err == nil {
		t.Errorf("expected an error when two stored servers with different keys share an address")
	}
}

func TestApiGetConfigOmitsSecrets(t *testing.T) {
	seedConfig(t, testServers())

	body, data := getConfigData(t)

	if strings.Contains(body, "private_key") {
		t.Errorf("response contains a private_key field")
	}
	for _, secret := range []string{testPrivateKey, testApiKeyOne, testApiKeyTwo} {
		if strings.Contains(body, secret) {
			t.Errorf("response contains a stored secret")
		}
	}
	servers := data["tautulli_config"].([]any)
	for i, server := range servers {
		if got := server.(map[string]any)["tautulli_apikey"]; got != tautulliApiKeyPlaceholder {
			t.Errorf("server %d: tautulli_apikey = %v, want placeholder", i, got)
		}
	}
	if data["timezone"] != "Europe/Paris" || data["wrapperr_customize"] == nil {
		t.Errorf("non-secret fields missing from response")
	}
}

// Saves every section the admin UI saves, using the values get/config returned,
// and checks the private key and API keys are byte-identical afterwards.
func TestApiSetConfigRoundTripKeepsSecrets(t *testing.T) {
	servers := testServers()
	seedConfig(t, servers)
	originalLocal := time.Local
	t.Cleanup(func() { time.Local = originalLocal })

	_, data := getConfigData(t)

	requests := []map[string]any{
		{"data_type": "tautulli_config", "tautulli_config": data["tautulli_config"], "wrapperr_data": map[string]any{}, "wrapperr_customize": map[string]any{}},
		{"data_type": "wrapperr_customize", "tautulli_config": []any{}, "wrapperr_data": map[string]any{}, "wrapperr_customize": data["wrapperr_customize"]},
		{"data_type": "wrapperr_data", "tautulli_config": []any{}, "wrapperr_customize": map[string]any{}, "wrapperr_data": data},
	}

	for _, request := range requests {
		recorder := postJSON(t, ApiSetConfig, request)
		if recorder.Code != http.StatusOK {
			t.Fatalf("set/config %v: status %d: %s", request["data_type"], recorder.Code, recorder.Body.String())
		}
		assertSecretsUnchanged(t, servers)
	}

	if storedConfig(t).WrapperrCustomize.StatsIntroTitle != "Intro" {
		t.Errorf("customization not kept")
	}
}

func TestApiSetConfigReorderedAndRemovedServersKeepTheirKeys(t *testing.T) {
	servers := testServers()
	seedConfig(t, servers)
	_, data := getConfigData(t)

	// The UI removes the first server, so only the second (masked) one is sent.
	remaining := data["tautulli_config"].([]any)[1:]
	recorder := postJSON(t, ApiSetConfig, map[string]any{"data_type": "tautulli_config", "tautulli_config": remaining})
	if recorder.Code != http.StatusOK {
		t.Fatalf("status %d: %s", recorder.Code, recorder.Body.String())
	}
	assertSecretsUnchanged(t, servers[1:])
}

func TestApiSetConfigUpdatesTypedKey(t *testing.T) {
	seedConfig(t, testServers())
	_, data := getConfigData(t)

	tautulli := data["tautulli_config"].([]any)
	tautulli[0].(map[string]any)["tautulli_apikey"] = "NEWLYTYPEDKEY00000000000000000003"
	recorder := postJSON(t, ApiSetConfig, map[string]any{"data_type": "tautulli_config", "tautulli_config": tautulli})
	if recorder.Code != http.StatusOK {
		t.Fatalf("status %d: %s", recorder.Code, recorder.Body.String())
	}

	config := storedConfig(t)
	if config.TautulliConfig[0].TautulliApiKey != "NEWLYTYPEDKEY00000000000000000003" {
		t.Errorf("typed key was not saved")
	}
	if config.TautulliConfig[1].TautulliApiKey != testApiKeyTwo {
		t.Errorf("untouched key changed")
	}
	if config.PrivateKey != testPrivateKey {
		t.Errorf("private key changed")
	}
}

func TestApiSetConfigRejectsMaskedKeyForNewAddress(t *testing.T) {
	servers := testServers()
	seedConfig(t, servers)
	_, data := getConfigData(t)

	tautulli := data["tautulli_config"].([]any)
	tautulli[0].(map[string]any)["tautulli_ip"] = "203.0.113.5"
	recorder := postJSON(t, ApiSetConfig, map[string]any{"data_type": "tautulli_config", "tautulli_config": tautulli})
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status %d, want 400: %s", recorder.Code, recorder.Body.String())
	}
	assertSecretsUnchanged(t, servers)
	if storedConfig(t).TautulliConfig[0].TautulliIP != "127.0.0.1" {
		t.Errorf("config was saved despite the error")
	}
}

func TestApiGetTautulliConnectionWithMaskedKey(t *testing.T) {
	var receivedKeys []string
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.Query().Get("apikey")
		receivedKeys = append(receivedKeys, key)
		w.Header().Set("Content-Type", "application/json")
		if key != testApiKeyOne {
			fmt.Fprint(w, `{"response":{"result":"error","message":"Invalid apikey","data":{}}}`)
			return
		}
		fmt.Fprint(w, `{"response":{"result":"success","message":null,"data":{}}}`)
	}))
	defer stub.Close()

	stubURL, _ := url.Parse(stub.URL)
	stubPort, _ := strconv.Atoi(stubURL.Port())
	servers := testServers()
	servers[0].TautulliIP = stubURL.Hostname()
	servers[0].TautulliPort = stubPort
	seedConfig(t, servers)

	request := map[string]any{"tautulli_https": false, "tautulli_apikey": tautulliApiKeyPlaceholder, "tautulli_port": stubPort, "tautulli_root": "", "tautulli_ip": stubURL.Hostname()}

	recorder := postJSON(t, ApiGetTautulliConncection, request)
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), `"data":true`) {
		t.Fatalf("masked key test failed: status %d: %s", recorder.Code, recorder.Body.String())
	}
	if len(receivedKeys) != 1 || receivedKeys[0] != testApiKeyOne {
		t.Errorf("stub did not receive the stored key")
	}

	// A typed key is still used as sent.
	request["tautulli_apikey"] = "WRONGKEY"
	recorder = postJSON(t, ApiGetTautulliConncection, request)
	if recorder.Code == http.StatusOK {
		t.Errorf("wrong typed key should fail: %s", recorder.Body.String())
	}

	// The stored key is never sent to an address it was not saved for.
	receivedKeys = nil
	request["tautulli_apikey"] = tautulliApiKeyPlaceholder
	request["tautulli_root"] = "elsewhere"
	recorder = postJSON(t, ApiGetTautulliConncection, request)
	if recorder.Code != http.StatusBadRequest {
		t.Errorf("status %d, want 400: %s", recorder.Code, recorder.Body.String())
	}
	if len(receivedKeys) != 0 {
		t.Errorf("stub was called for an unsaved address")
	}
}

// When the server swaps in the stored key and the request fails, the error
// returned to the browser must not contain the key, raw or URL-escaped.
func TestApiGetTautulliConnectionErrorDoesNotLeakStoredKey(t *testing.T) {
	closed := httptest.NewServer(http.NotFoundHandler())
	closedURL, _ := url.Parse(closed.URL)
	closedPort, _ := strconv.Atoi(closedURL.Port())
	closed.Close()

	const storedKey = "FAKE+KEY/WITH=ESCAPES&AND SPACE"
	servers := testServers()
	servers[0].TautulliApiKey = storedKey
	servers[0].TautulliIP = closedURL.Hostname()
	servers[0].TautulliPort = closedPort
	seedConfig(t, servers)

	request := map[string]any{"tautulli_https": false, "tautulli_apikey": tautulliApiKeyPlaceholder, "tautulli_port": closedPort, "tautulli_root": "", "tautulli_ip": closedURL.Hostname()}
	recorder := postJSON(t, ApiGetTautulliConncection, request)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status %d, want 500: %s", recorder.Code, recorder.Body.String())
	}
	var reply struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &reply); err != nil {
		t.Fatalf("decode reply: %v", err)
	}
	if !strings.Contains(reply.Error, "REDACTED") {
		t.Errorf("expected the failed URL to be shown redacted, got: %s", reply.Error)
	}
	for _, form := range []string{storedKey, url.QueryEscape(storedKey), "FAKE"} {
		if strings.Contains(reply.Error, form) {
			t.Errorf("error message contains the stored key")
		}
	}
}
