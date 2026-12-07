package fakecartoons_test

import (
	"slices"
	"strings"
	"testing"

	"go.laravel.com/factory"

	fakecartoons "github.com/jeffersongoncalves/laravel-go-fake-cartoons"
)

func TestNamesAreUniqueAndNonEmpty(t *testing.T) {
	seen := map[string]bool{}
	for _, name := range fakecartoons.Companies {
		if strings.TrimSpace(name) == "" || seen[name] {
			t.Errorf("bad or repeated name %q", name)
		}
		seen[name] = true
	}
	if !seen["Planet Express"] {
		t.Error("Planet Express missing")
	}
}

func TestCompanyPicksFromTheList(t *testing.T) {
	fake := &factory.Faker{Seed: 42}
	for range 50 {
		if name := fakecartoons.Company(fake); !slices.Contains(fakecartoons.Companies, name) {
			t.Fatalf("Company = %q", name)
		}
	}
	if fakecartoons.Company(&factory.Faker{Seed: 7}) != fakecartoons.Company(&factory.Faker{Seed: 7}) {
		t.Error("same seed, same name")
	}
}
