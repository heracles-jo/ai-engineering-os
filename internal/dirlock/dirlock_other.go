//go:build !unix && !windows

package dirlock

import "errors"

// No lock is known here: what is written under one is not written.
type lock struct{}

func open(string, string) (*lock, error) {
	return nil, errors.New("dirlock: this system has no lock this build knows")
}

func (*lock) try() (bool, error) { return false, nil }
func (*lock) close()             {}
func (*lock) release()           {}
