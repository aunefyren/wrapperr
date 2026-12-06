package utilities

import (
	"io"
	"sync"
	"sync/atomic"
	"time"
)

// The time zone Wrapperr works in (the timezone setting). It is read on every
// statistics request and can be changed from the admin page at any time, so
// it is held here instead of in time.Local: assigning time.Local while other
// goroutines read the clock is a data race. Code that needs local dates
// (days of the wrapped period, link dates) takes Location() once and passes
// it along, so one request never mixes two zones.
var currentLocation atomic.Pointer[time.Location]

func init() {
	currentLocation.Store(time.Local)
}

// SetLocation changes the time zone Wrapperr works in. It is safe to call
// while requests are running.
func SetLocation(location *time.Location) {
	if location != nil {
		currentLocation.Store(location)
	}
}

// Location returns the time zone Wrapperr works in.
func Location() *time.Location {
	return currentLocation.Load()
}

// Now returns the current time in Location().
func Now() time.Time {
	return time.Now().In(Location())
}

// logTimeLayout is the timestamp the standard log package writes with
// log.LstdFlags. files.GetLogLines parses it for the admin log page.
const logTimeLayout = "2006/01/02 15:04:05 "

// timestampWriter stamps each log line with the time in Location(), so a
// time zone change shows in the log at once.
type timestampWriter struct {
	mu  sync.Mutex
	out io.Writer
	now func() time.Time
}

// NewTimestampWriter returns a writer for log.SetOutput that prefixes every
// line with the date and time in Location(), in the log.LstdFlags format.
// Use it with log.SetFlags(0).
func NewTimestampWriter(out io.Writer) io.Writer {
	return &timestampWriter{out: out, now: Now}
}

// Write is called once per log entry by the log package.
func (writer *timestampWriter) Write(entry []byte) (int, error) {
	writer.mu.Lock()
	defer writer.mu.Unlock()

	line := make([]byte, 0, len(logTimeLayout)+len(entry))
	line = writer.now().AppendFormat(line, logTimeLayout)
	line = append(line, entry...)
	if _, err := writer.out.Write(line); err != nil {
		return 0, err
	}
	return len(entry), nil
}
