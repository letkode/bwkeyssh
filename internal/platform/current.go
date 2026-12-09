package platform

import "runtime"

// Current detects the system the process runs on.
func Current() (Platform, error) {
	return Detect(SystemEnv(runtime.GOOS))
}
