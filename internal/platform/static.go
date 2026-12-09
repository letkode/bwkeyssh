package platform

import "context"

// Static is a Platform with fixed values, for tests of other packages.
type Static struct {
	KindValue  Kind
	Home       string
	SSH        string
	Config     string
	Cache      string
	CacheErr   error
	WinHome    string
	WinHomeErr error
}

func (s *Static) Kind() Kind                { return s.KindValue }
func (s *Static) HomeDir() string           { return s.Home }
func (s *Static) SSHDir() string            { return s.SSH }
func (s *Static) ConfigDir() string         { return s.Config }
func (s *Static) CacheDir() (string, error) { return s.Cache, s.CacheErr }

func (s *Static) WindowsHome(context.Context) (string, error) {
	if s.KindValue != WSL {
		return "", ErrNotWSL
	}
	return s.WinHome, s.WinHomeErr
}

var _ Platform = (*Static)(nil)
