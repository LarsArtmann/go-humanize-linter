package main

import (
	"fmt"
	"os"
	"time"
)

// checkIdleDays validates a report against the filesystem. It mentions "ago"
// and calls time.Since, but only inside an error message: there is no
// duration threshold anywhere, so this is not a relative-time formatter.
// H003 may fire only at medium confidence.
func checkIdleDays(path string, updatedAt time.Time, idleDays float64, number int) error {
	if _, err := os.Stat(path); err != nil {
		return err
	}

	localIdle := time.Since(updatedAt).Hours() / 24
	if localIdle != idleDays {
		return fmt.Errorf(
			"report claims idle_days %.1f but #%d was updated %.1f days ago",
			idleDays, number, localIdle,
		)
	}

	return nil
}

func main() {
	_ = checkIdleDays("report.json", time.Now(), 0, 1)
}
