package configsync

import "time"

const (
	// steadyRetries is how long changes that the Control Plane fails to
	// publish are sent again at the interval. Only the waits and the looks
	// that sent them count: not the time in which no heads were told.
	steadyRetries = 5 * time.Minute
	// slowestRetry is the longest wait after that, doubled from the
	// interval's. With the interval to the next look (4.8 s at most) it is
	// five minutes, or a little less.
	slowestRetry = 290 * time.Second
	// sameCommit is how long they are sent as the same commit. The Control
	// Plane forgets one that waits an hour after it came. A call that began
	// before this has ended by then, so none meets that hour.
	sameCommit = 50 * time.Minute
	// landsWithin is how long after it was sent last a commit may still become a
	// revision. A call goes on for minutes, the commit it brought waits an hour at
	// the Control Plane, where somebody else can publish it too (publishConfig),
	// and what began before that hour ended goes on for minutes. That would be 75
	// in all, but the hour is told by the Control Plane's wall clock from a date
	// that is written down: set back, it is as much longer. So there is as much again.
	landsWithin = 2 * time.Hour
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
	// first is the date of the commit sent last, by both clocks. Its date in
	// the record (proposed.At) has the wall clock's alone.
	first time.Time
	// anew says that the Control Plane did not find that commit: the next one
	// is another.
	anew bool
	// sent is when each commit the record has as not answered was sent last, or
	// was first found there. It outlives the failure (forget), and is handed on
	// with it: else a connection that ends often would let go of none.
	sent map[string]time.Time
	// wait is the time from a look that sent it to the next, when that is more
	// than retryAfter, and lasted what steadyRetries is compared with.
	wait, lasted time.Duration
}

// goesAgain says whether a proposal that was sent and not answered may be sent
// again as the commit it is: while its date is less than sameCommit ago by both
// clocks, and the Control Plane did not say that it does not find it. The Control
// Plane's hour goes on while the PC sleeps, which only the wall clock tells, and
// when that is set back, which only the monotonic one tells. (Asleep and then set
// back by as much as it slept, or started anew and set back: neither tells.)
func (s *Syncer) goesAgain(scopeID string, p proposed) bool {
	f, first := s.failed[scopeID], time.Unix(p.At, 0)
	if f.first.Unix() == p.At {
		first = f.first
	}
	ran, passed := s.began.Sub(first), s.began.Round(0).Sub(first.Round(0))
	return !f.anew && ran < sameCommit && passed >= 0 && passed < sameCommit
}

// mayLand gives those of the proposals not answered that may still become a
// revision. What this drops is not known as this PC's any more when it lands after
// all, so its age is told by the clock of the process alone, which nobody sets: a
// process that starts begins it again, and where that clock stands still while the
// PC sleeps it only takes longer.
func (s *Syncer) mayLand(scopeID string, unanswered []proposed) (out []proposed) {
	f, sent := s.failed[scopeID], map[string]time.Time{}
	for _, p := range unanswered {
		at, known := f.sent[p.Commit]
		if !known {
			at = s.began
		}
		if s.began.Sub(at) < landsWithin {
			out, sent[p.Commit] = append(out, p), at
		}
	}
	f.sent = sent
	s.failed[scopeID] = f
	return out
}

// wasSent notes that commit was sent now, whatever the answer was.
func (s *Syncer) wasSent(scopeID, commit string) {
	f := s.failed[scopeID]
	if f.sent == nil {
		f.sent = map[string]time.Time{}
	}
	f.sent[commit] = s.now()
	s.failed[scopeID] = f
}

// forget ends the memory of a failure: what is sent next is sent at once.
func (s *Syncer) forget(scopeID string) {
	if sent := s.failed[scopeID].sent; len(sent) > 0 {
		s.failed[scopeID] = failedProposal{sent: sent}
	} else {
		delete(s.failed, scopeID)
	}
}

// lostItsPlace says whether not finding a commit that was sent before is no refusal:
// it can have been forgotten between its own upload and its publication. Asked once:
// sent anew and not found again, it is one.
func (s *Syncer) lostItsPlace(scopeID string, answer Published) bool {
	return answer.NotFound && !s.failed[scopeID].anew
}

// notTaken notes that the Control Plane, which told the heads in this look, did
// not answer the publication of p.
func (s *Syncer) notTaken(scopeID string, p proposed) {
	f := s.failed[scopeID]
	if f.lasted >= steadyRetries {
		f.wait = min(2*max(f.wait, s.retryAfter), slowestRetry)
	}
	f.lasted += max(f.wait, s.retryAfter) + s.now().Sub(s.began)
	if f.anew = false; p.At != f.first.Unix() {
		if f.first = time.Unix(p.At, 0); p.At == s.began.Unix() {
			f.first = s.began
		}
	}
	s.failed[scopeID] = f
}

// sendAnew has the next look send the same changes as another commit, for the
// Control Plane does not find the one that was sent before. It is asked so once:
// when it does not find that one either, that is a refusal, as for any commit that
// is sent for the first time. The pace does not begin anew: when that one is not
// taken, the wait after it is the one that was due.
// What said states is noted with it: what was sent before can be known from the
// record alone (the Worker started since, or something else was saved and taken
// back), and the next look would take the same changes for others and forget that
// they go anew.
func (s *Syncer) sendAnew(scopeID, said string) {
	f := s.failed[scopeID]
	f.said, f.anew = said, true
	f.lasted += s.retryAfter + s.now().Sub(s.began)
	f.until = s.began.Add(s.retryAfter)
	s.failed[scopeID] = f
}

// sendLater remembers that what said states was not published in this look.
func (s *Syncer) sendLater(scopeID, said string) {
	f := s.failed[scopeID]
	f.said, f.until = said, s.began.Add(max(f.wait, s.retryAfter))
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
