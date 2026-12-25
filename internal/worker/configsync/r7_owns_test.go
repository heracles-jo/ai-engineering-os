package configsync

import (
	"errors"
	"testing"
)

// owns is the one rule (ownJournal): the root decides where there is one;
// the mark only where there is none; neither binds a journal of before.
func TestR7JournalOwnershipTable(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name                  string
		root, dir, here, mark string
		ok, remount           bool
	}{
		{"unix, same directory", "16777220:123", "m1", "16777220:123", "m1", true, false},
		{"unix, same directory, mark gone in place", "16777220:123", "m1", "16777220:123", "", true, false},
		{"unix, another directory with the same mark", "16777220:123", "m1", "16777220:456", "m1", false, false},
		{"unix, another directory", "16777220:123", "m1", "16777220:456", "m2", false, false},
		{"unix, the device number only changed", "16777220:123", "m1", "16777221:123", "m1", false, true},
		{"windows, same directory", "2864434397:281474976710661", "", "2864434397:281474976710661", "", true, false},
		{"windows, another directory", "2864434397:281474976710661", "", "2864434397:281474976710662", "", false, false},
		{"no identity, the mark binds", "", "m1", "", "m1", true, false},
		{"no identity, another mark", "", "m1", "", "m2", false, false},
		{"no identity, the mark gone", "", "m1", "", "", false, false},
		{"a journal of before binds nothing", "", "", "16777220:456", "m2", true, false},
		{"shared, no identity", "", "", "", "", true, false},
		{"a root where none is given now", "16777220:123", "m1", "", "m1", false, false},
	} {
		err := owns(c.root, c.dir, c.here, c.mark)
		if (err == nil) != c.ok {
			t.Errorf("%s: %v, want accepted %v", c.name, err, c.ok)
			continue
		}
		if err == nil {
			continue
		}
		if !errors.Is(err, errOtherDirectory) {
			t.Errorf("%s: %v is not errOtherDirectory", c.name, err)
		}
		if got := errors.Is(err, errRemounted); got != c.remount {
			t.Errorf("%s: remount hint %v, want %v (%v)", c.name, got, c.remount, err)
		}
	}
}
