package cli

import (
	"path/filepath"

	"github.com/letkode/bwkeyssh/internal/config"
	"github.com/letkode/bwkeyssh/internal/platform"
)

// otherProfile is the active profile when it is not the default account,
// else "". The default account keeps the places it has always used.
func otherProfile(cfg config.Config) string {
	if cfg.ActiveProfile == config.DefaultProfile {
		return ""
	}
	return cfg.ActiveProfile
}

// profileDataDir holds what belongs only to a profile.
func profileDataDir(plat platform.Platform, profile string) string {
	return filepath.Join(plat.ConfigDir(), "profiles", profile)
}

// profileBWDir is the data folder of bw for a profile.
func profileBWDir(plat platform.Platform, profile string) string {
	return filepath.Join(profileDataDir(plat, profile), "bw")
}

// profileCacheDir is the folder of a profile's cached session.
func profileCacheDir(cacheDir, profile string) string {
	return filepath.Join(cacheDir, "profiles", profile)
}
