package data

import "os"

func IsJSFeatureEnabled() bool {
	return os.Getenv("JS") == "true"
}
