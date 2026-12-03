package feature_test

import (
	"testing"

	"app/tests"
	"github.com/devfaysal/laravel-bangladesh-geocode-go/seeders"
)

func TestLocationSelectorUsesEachSelectionsChildren(t *testing.T) {
	app := tests.New(t)
	if err := seeders.BangladeshGeocode(app.Context()); err != nil {
		t.Fatal(err)
	}
	app.Get("/locations").AssertOK().AssertInertia("Locations").
		AssertProp("divisions.0.name", "Barisal").AssertProp("divisions.0.bn_name", "বরিশাল").
		AssertPropMissing("districts")
	for _, tc := range []struct {
		path  string
		count int
		first string
	}{
		{"/locations/divisions/1/districts", 11, "Bandarban"},
		{"/locations/districts/1/upazilas", 17, "Barura"},
		{"/locations/upazilas/1/unions", 15, "Barkamta"},
	} {
		app.GetJSON(tc.path).AssertOK().AssertJSONCount("", tc.count).
			AssertJSONPath("0.name", tc.first).AssertJSONCount("0", 3)
	}
}

func TestLocationSelectorReturnsNotFoundForMissingParents(t *testing.T) {
	app := tests.New(t)
	for _, path := range []string{"/locations/divisions/99999/districts", "/locations/districts/99999/upazilas", "/locations/upazilas/invalid/unions"} {
		app.GetJSON(path).AssertNotFound()
	}
}
