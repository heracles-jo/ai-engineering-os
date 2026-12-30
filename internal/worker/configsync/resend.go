package configsync

import "time"

const (
	// steadyRetries is how long changes that the Control Plane fails to
	// publish are sent again at the interval. Only the waits and the looks
	// that sent them count: not the time in which no heads were told.
	steadyRetries = 5 * time.Minute
	// slowestRetry is the longest wait after that, doubled from the
	// interval's. With the interval to the next look (9.6 s at most) it is
	// five minutes.
	slowestRetry = 290 * time.Second
	// sameCommit is how long they are sent as the same commit. The Control
	// Plane forgets one that waits an hour after it came. A call that began
	// before this has ended by then, so none meets that hour.
	sameCommit = 50 * time.Minute
)

// failedProposal is a publication that failed: the statement of its
// changes, on the revision they were made on, and when it may be sent
// again. It is kept past that time, until something else may be sent or
// nothing is left to: it says how long this lasts.
type failedProposal struct {
	said  string
	until time.Time
	// first is the date of its commit: the same changes at the same date are
	// the same commit, which waits once at the Control Plane however often it
	// is sent.
	first time.Time
	// wait is the time from a look that sent it to the next, when that is more
	// than retryAfter, and lasted what steadyRetries is compared with.
	wait, lasted time.Duration
}

// firstTry is the date for the commit this look may send for a scope.
func (s *Syncer) firstTry(scopeID string) time.Time {
	if f, again := s.failed[scopeID]; again && s.began.Sub(f.first) < sameCommit {
		return f.first
	}
	return s.began.Round(0) // by the wall clock: the hour goes on while a PC sleeps
}

// notTaken notes that the Control Plane, which told the heads in this look, did
// not answer a publication.
func (s *Syncer) notTaken(scopeID string) {
	f := s.failed[scopeID]
	if f.lasted >= steadyRetries {
		f.wait = min(2*max(f.wait, s.retryAfter), slowestRetry)
	}
	f.lasted += max(f.wait, s.retryAfter) + s.now().Sub(s.began)
	s.failed[scopeID] = f
}

// sendLater remembers that what said states was not published in this look.
func (s *Syncer) sendLater(scopeID, said string) {
	f := s.failed[scopeID]
	f.said, f.first = said, s.firstTry(scopeID)
	f.until = s.began.Add(max(f.wait, s.retryAfter))
	s.failed[scopeID] = f
}
