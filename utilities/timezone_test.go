package utilities

import (
	"bytes"
	"log"
	"regexp"
	"sync"
	"testing"
	"time"
)

// The time zone can change while requests read it (run with -race).
func TestLocationCanChangeWhileRead(t *testing.T) {
	defer SetLocation(Location())
	oslo, err := time.LoadLocation("Europe/Oslo")
	if err != nil {
		t.Skip("no tzdata")
	}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(2)
		go func() { defer wg.Done(); SetLocation(oslo); SetLocation(time.UTC) }()
		go func() { defer wg.Done(); _ = Now().Format(time.RFC3339) }()
	}
	wg.Wait()
	SetLocation(nil)
	if Location() == nil {
		t.Fatal("SetLocation(nil) cleared the location")
	}
}

// Log lines keep the log.LstdFlags format the admin log page parses, in the
// configured zone.
func TestTimestampWriterFormat(t *testing.T) {
	var out bytes.Buffer
	writer := NewTimestampWriter(&out).(*timestampWriter)
	writer.now = func() time.Time { return time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC) }
	logger := log.New(writer, "", 0)
	logger.Println("hello")
	if got := out.String(); got != "2026/03/04 05:06:07 hello\n" {
		t.Fatalf("got %q", got)
	}
	parsed := regexp.MustCompile(`([0-9]{4,4}\/{1,1}[0-9]{2,2}\/[0-9]{2,2})\s([0-9]{2,2}:[0-9]{2,2}:[0-9]{2,2})\s([^\n]{1,})`)
	if !parsed.MatchString(out.String()) {
		t.Fatal("the admin log page cannot parse the line")
	}
}
