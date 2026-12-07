// Package fakecartoons adds cartoon company names to Laravel for Go model factories:
// fakecartoons.Company(fake).
package fakecartoons

import "go.laravel.com/factory"

// Companies is every name Company can return.
var Companies = []string{
	"ACME Corporation",
	"Planet Express",
	"Krusty Krab",
	"Chum Bucket",
	"Monsters, Inc.",
	"Buy n Large",
	"Springfield Nuclear Power Plant",
	"Kwik-E-Mart",
	"Pizza Planet",
	"Mom's Friendly Robot Company",
	"Al's Toy Barn",
	"Blips and Chitz",
	"Pawtucket Patriot Ale",
	"Slurm",
	"Insuricare",
	"Moe's Tavern",
	"Wayne Enterprises",
	"Stark Industries",
	"Oscorp",
}

// Company is a random fictional company, such as Planet Express.
func Company(fake *factory.Faker) string { return fake.Pick(Companies...) }
