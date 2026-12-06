package files

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/aunefyren/wrapperr/models"
)

// Every page-text field needs a default: the front page shows these strings
// as they are, so an empty one would leave a blank button or message.
func TestDefaultPageTextIsComplete(t *testing.T) {
	defaults, err := DefaultCustomize()
	if err != nil {
		t.Fatalf("DefaultCustomize: %v", err)
	}
	text := defaults.PageText()
	if len(text) == 0 {
		t.Fatal("PageText returned no fields")
	}
	for name, value := range text {
		if value == "" {
			t.Errorf("configDefault.json has no default for %s", name)
		}
	}
}

func TestFillEmptyPageTextKeepsCustomValues(t *testing.T) {
	defaults, err := DefaultCustomize()
	if err != nil {
		t.Fatalf("DefaultCustomize: %v", err)
	}
	custom := models.WrapperrCustomize{WrapperrUnwrap: "Pakk opp"}
	custom.FillEmptyPageText(defaults)

	if custom.WrapperrUnwrap != "Pakk opp" {
		t.Errorf("custom value replaced: got %q", custom.WrapperrUnwrap)
	}
	if custom.WrapperrSignOut != defaults.WrapperrSignOut {
		t.Errorf("empty value not filled: got %q, want %q", custom.WrapperrSignOut, defaults.WrapperrSignOut)
	}
}

// A config saved before the page-text fields existed gets them on load.
func TestVerifyNonEmptyCustomValuesFillsPageText(t *testing.T) {
	defaults, err := DefaultCustomize()
	if err != nil {
		t.Fatalf("DefaultCustomize: %v", err)
	}
	config, err := VerifyNonEmptyCustomValues(models.WrapperrConfig{}, models.WrapperrConfig{WrapperrCustomize: defaults})
	if err != nil {
		t.Fatalf("VerifyNonEmptyCustomValues: %v", err)
	}
	for name, value := range config.WrapperrCustomize.PageText() {
		if value == "" {
			t.Errorf("%s still empty after load", name)
		}
	}
}

// web/js/functions.js keeps a copy of the defaults (pageTextDefaults) for the
// moment before the version reply arrives. It must match configDefault.json.
func TestPageTextDefaultsMatchJS(t *testing.T) {
	source, err := os.ReadFile(filepath.Join("..", "web", "js", "functions.js"))
	if err != nil {
		t.Fatalf("read functions.js: %v", err)
	}
	block := regexp.MustCompile(`(?s)var pageTextDefaults = (\{.*?\});`).FindSubmatch(source)
	if block == nil {
		t.Fatal("pageTextDefaults not found in functions.js")
	}
	jsDefaults := map[string]string{}
	if err := json.Unmarshal(block[1], &jsDefaults); err != nil {
		t.Fatalf("pageTextDefaults is not plain JSON: %v", err)
	}

	defaults, err := DefaultCustomize()
	if err != nil {
		t.Fatalf("DefaultCustomize: %v", err)
	}
	goDefaults := defaults.PageText()
	if len(jsDefaults) != len(goDefaults) {
		t.Errorf("functions.js has %d page-text defaults, configDefault.json %d", len(jsDefaults), len(goDefaults))
	}
	for name, want := range goDefaults {
		if got := jsDefaults[name]; got != want {
			t.Errorf("%s: functions.js %q, configDefault.json %q", name, got, want)
		}
	}
}
