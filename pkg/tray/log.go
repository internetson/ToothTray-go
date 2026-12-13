package tray

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/internetson/ToothTray-go/pkg/config"
)

var logMu sync.Mutex

// logf appends a line to toothtray.log next to the executable. The log is
// truncated when it grows past 1 MB.
func logf(format string, args ...any) {
	logMu.Lock()
	defer logMu.Unlock()

	path := filepath.Join(filepath.Dir(config.ConfigFilePath()), "toothtray.log")
	if st, err := os.Stat(path); err == nil && st.Size() > 1<<20 {
		_ = os.Remove(path)
	}

	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	defer f.Close()

	fmt.Fprintf(f, "%s %s\n", time.Now().Format("2006-01-02 15:04:05"), fmt.Sprintf(format, args...))
}
