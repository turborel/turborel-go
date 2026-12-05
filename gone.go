package turborel

// Servers gone [CLIENT Several servers]: a database on a store whose
// directory a newer opener took answers SQLSTATE TBS01, and a member
// removed from its replica group TBR04, and either serves nothing more,
// reads included, until it is stopped. The connection is taken as lost,
// and the settings that made it never connect to that server again on
// their own: each connection they make, a pool's next among them, passes
// it for the next host.

import "sync"

// isGone says whether failure says its server is gone.
func isGone(failure *Error) bool {
	return failure.SQLState == sqlstateFenced || failure.SQLState == sqlstateRemoved
}

// goneSet is the servers the settings found gone, each by its address,
// with the failure that said so.
type goneSet struct {
	mu  sync.Mutex
	set map[string]*Error
}

// newGoneSet is an empty set.
func newGoneSet() *goneSet { return &goneSet{set: map[string]*Error{}} }

// add takes the server at as gone, as failure says; a nil set remembers
// nothing.
func (g *goneSet) add(at string, failure *Error) {
	if g == nil {
		return
	}

	g.mu.Lock()
	defer g.mu.Unlock()

	g.set[at] = failure
}

// of gives the failure that said the server at is gone, if one did.
func (g *goneSet) of(at string) (*Error, bool) {
	if g == nil {
		return nil, false
	}

	g.mu.Lock()
	defer g.mu.Unlock()

	failure, ok := g.set[at]

	return failure, ok
}
