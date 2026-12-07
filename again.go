package turborel

// Connecting again to a server whose database is opened again in place
// [CLIENT Several servers]. Such a server refuses a login with SQLSTATE
// 08T02 until the database is open, as its node starts, is deposed or
// takes over, and then takes it; so does a replica's server whose
// database was made anew, or whose log was lost, until its group's state
// is installed. So a round of the hosts that kept none,
// one of them refusing so, is made again within the connect timeout. Each
// wait is the longer of twice the one before and the time the round
// took, so the rounds cost the server no more than half the time, and the
// last wait ends by the timeout. Each wait is at least 1 ms, so rounds
// never follow each other at once. With no connect timeout there is no
// bound to keep, and no round is made again.

import "time"

// doubled is how much longer each wait is than the one before.
const doubled = 2

// leastWait is the shortest wait, so a round a clock measures as taking
// no time, as a coarse one may, is never made again at once, each wait
// doubling from it.
const leastWait = time.Millisecond

// pause is the wait before the next round, after one that took round and
// the wait before: at least leastWait.
func pause(before, round time.Duration) time.Duration {
	return max(doubled*before, round, leastWait)
}

// again is whether the round that gave all is made again after waiting
// wait, as one host refused for a reopen and the wait ends within limit
// of the first round's start, spent ago. A limit of 0 is none.
func again(all []tried, spent, wait, limit time.Duration) bool {
	if limit <= 0 || spent+wait >= limit {
		return false
	}

	for _, t := range all {
		if t.failure.SQLState == sqlstateReopening {
			return true
		}
	}

	return false
}
