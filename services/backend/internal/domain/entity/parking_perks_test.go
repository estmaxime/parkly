package entity_test

import (
	"testing"
)

func TestParkingPerks_NewParkingPerks(t *testing.T) {
	t.Parallel()
	perks := NewParkingPerks(true, false, true, false, true)
	if !perks.EasyAccess || perks.Safe || !perks.AccurateListing || perks.GreatHost || !perks.Clean {
		t.Fatalf("unexpected perks: %+v", perks)
	}
}
