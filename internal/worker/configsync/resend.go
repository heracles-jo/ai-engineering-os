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

// Unpublished is what a Syncer remembers of publications that failed, by scope.
// Who starts one Syncer after another for the same directory hands it on: a new
// connection is no reason to send another commit, or at the interval again.
type Unpublished map[string]failedProposal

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
	// sent says that this commit was sent, and not only made: it may wait there.
	sent bool
	// wait is the time from a look that sent it to the next, when that is more
	// than retryAfter, and lasted what steadyRetries is compared with.
	wait, lasted time.Duration
}

// firstTry is the date for the commit this look may send for a scope: that of
// the first try while that is less than sameCommit ago by both clocks. The
// Control Plane's hour goes on while the PC sleeps, which only the wall clock
// tells, and when that is set back, which only the monotonic one tells. (Asleep
// and then set back by as much as it slept: neither tells.)
func (s *Syncer) firstTry(scopeID string) time.Time {
	first := s.failed[scopeID].first
	ran, passed := s.began.Sub(first), s.began.Round(0).Sub(first.Round(0))
	if !first.IsZero() && ran < sameCommit && passed >= 0 && passed < sameCommit {
		return first
	}
	return s.began
}

// sentBefore says whether the commit this look sends for a scope is one that an
// earlier look sent.
func (s *Syncer) sentBefore(scopeID string) bool {
	f := s.failed[scopeID]
	return f.sent && f.first.Unix() == s.firstTry(scopeID).Unix()
}

// notTaken notes that the Control Plane, which told the heads in this look, did
// not answer a publication.
func (s *Syncer) notTaken(scopeID string) {
	f := s.failed[scopeID]
	if f.lasted >= steadyRetries {
		f.wait = min(2*max(f.wait, s.retryAfter), slowestRetry)
	}
	f.lasted += max(f.wait, s.retryAfter) + s.now().Sub(s.began)
	f.first, f.sent = s.firstTry(scopeID), true
	s.failed[scopeID] = f
}

// sendAnew has the next look send the same changes as another commit, for the
// Control Plane does not find the one that was sent before. It is asked so once:
// when it does not find that one either, that is a refusal, as for any commit that
// is sent for the first time. The pace does not begin anew: when that one is not
// taken, the wait after it is the one that was due.
func (s *Syncer) sendAnew(scopeID string) {
	f := s.failed[scopeID]
	f.first, f.sent = time.Time{}, false
	f.lasted += s.retryAfter + s.now().Sub(s.began)
	f.until = s.began.Add(s.retryAfter)
	s.failed[scopeID] = f
}

// sendLater remembers that what said states was not published in this look.
func (s *Syncer) sendLater(scopeID, said string) {
	f := s.failed[scopeID]
	f.said, f.first, f.sent = said, s.firstTry(scopeID), s.sentBefore(scopeID)
	f.until = s.began.Add(max(f.wait, s.retryAfter))
	s.failed[scopeID] = f
}

// keptBack notes that a scope has changes which wait for the end of a failure's
// time. When that began on a connection before, the looks of this one do not fall
// on it: the first is made at once, and the interval begins anew with it.
func (s *Syncer) keptBack(scopeID string) {
	until := s.failed[scopeID].until
	if s.handed[scopeID] && (s.resume.IsZero() || until.Before(s.resume)) {
		s.resume = until
	}
}
