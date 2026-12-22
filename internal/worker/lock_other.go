//go:build !unix && !windows

package worker

import "errors"

// lockState fails where no lock is known: worker.json is not written
// without one.
func lockState(string) (func(), error) {
	return nil, errors.New("worker: this system has no lock this build knows")
}
