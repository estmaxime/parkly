package entity_test

import (
	"testing"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/entity"
)

func TestParkingPerks_NewParkingPerks(t *testing.T) {
	t.Parallel()

	perks := entity.NewParkingPerks(true, false, true, false, true)
	if !perks.EasyAccess || perks.Safe || !perks.AccurateListing || perks.GreatHost || !perks.Clean {
		t.Fatalf("unexpected perks: %+v", perks)
	}
}
