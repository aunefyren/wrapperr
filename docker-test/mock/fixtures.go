package main

// Fixture data shared by the Tautulli and plex.tv mocks. Every name below is
// fictional. User IDs are the same in both mocks because Wrapperr maps a Plex
// account to a Tautulli user by its numeric ID.

type User struct {
	ID           int
	Username     string
	FriendlyName string
	Email        string
	Active       bool
	Admin        bool
	// Taste weights (relative) for movie / episode / track plays.
	MovieW, ShowW, MusicW int
	// Probability (0-100) of watching anything on a given day.
	DailyChance int
	// Favourite show/artist indexes get extra weight.
	FavShows   []int
	FavArtists []int
	Platform   string
	Player     string
}

var users = []User{
	{ID: 1001, Username: "demo-owner", FriendlyName: "Server Owner", Email: "owner@test.local", Active: true, Admin: true,
		MovieW: 5, ShowW: 4, MusicW: 1, DailyChance: 70, FavShows: []int{0, 3}, FavArtists: []int{2}, Platform: "Android", Player: "Living Room TV"},
	{ID: 1002, Username: "kari", FriendlyName: "Kari Nordmann", Email: "kari@test.local", Active: true,
		MovieW: 2, ShowW: 7, MusicW: 1, DailyChance: 65, FavShows: []int{0, 1}, FavArtists: []int{0}, Platform: "iOS", Player: "Kari's iPad"},
	{ID: 1003, Username: "ola", FriendlyName: "Ola Nordmann", Email: "ola@test.local", Active: true,
		MovieW: 6, ShowW: 3, MusicW: 0, DailyChance: 45, FavShows: []int{0, 5}, Platform: "Chrome", Player: "Chrome"},
	{ID: 1004, Username: "astrid", FriendlyName: "Astrid", Email: "astrid@test.local", Active: true,
		MovieW: 1, ShowW: 1, MusicW: 8, DailyChance: 80, FavShows: []int{6}, FavArtists: []int{1, 4}, Platform: "Plexamp", Player: "Plexamp"},
	{ID: 1005, Username: "retired-user", FriendlyName: "Former Friend", Email: "retired@test.local", Active: false,
		MovieW: 3, ShowW: 3, MusicW: 0, DailyChance: 25, FavShows: []int{2}, Platform: "Roku", Player: "Roku"},
	{ID: 1006, Username: "quiet", FriendlyName: "Quiet Quentin", Email: "quiet@test.local", Active: true,
		DailyChance: 0, Platform: "Web", Player: "Firefox"},
}

// Plex accounts that exist on "plex.tv" but are unknown to Tautulli, for
// testing how Wrapperr handles a valid Plex login with no Tautulli user.
var plexOnlyUsers = []User{
	{ID: 1999, Username: "stranger", FriendlyName: "Stranger (not in Tautulli)", Email: "stranger@test.local", Active: true},
}

func allPlexUsers() []User {
	return append(append([]User{}, users...), plexOnlyUsers...)
}

func userByID(id int) *User {
	for _, u := range allPlexUsers() {
		if u.ID == id {
			return &u
		}
	}
	return nil
}

type Movie struct {
	Title   string
	Year    int
	Minutes int
}

// Section 1. Include a few pre-1950/1975/2000 titles so the "oldest movie"
// variants in configDefault.json all get exercised.
var movies = []Movie{
	{"The Clockmaker's Daughter", 1938, 94},
	{"Harbor of Lanterns", 1949, 101},
	{"Silver Mesa", 1962, 118},
	{"Midnight at the Observatory", 1971, 109},
	{"Neon Tide", 1984, 97},
	{"The Quiet Orchard", 1993, 124},
	{"Paper Comets", 1998, 106},
	{"Glass Meridian", 2003, 131},
	{"Fjord Runner", 2007, 112},
	{"The Last Cartographer", 2011, 143},
	{"Copper Skies", 2014, 99},
	{"Velvet Static", 2016, 115},
	{"Northern Relay", 2018, 128},
	{"A Room Full of Clocks", 2019, 103},
	{"Satellite Summer", 2020, 96},
	{"The Ninth Lighthouse", 2021, 137},
	{"Ember Protocol", 2022, 121},
	{"Saltwater Kings", 2023, 110},
	{"Lumen", 2024, 92},
	{"Cartwheel Galaxy", 2024, 148},
	{"Frost Signal", 2025, 117},
	{"Moth & Moon", 2025, 105},
}

type Show struct {
	Title    string
	Year     int
	Seasons  int
	Episodes int // per season
	Minutes  int
}

// Section 2. Show 0 is a shared favourite so the "show buddy" stat fires.
var shows = []Show{
	{"The Lighthouse Keepers", 2019, 4, 10, 48},
	{"Bureau of Small Miracles", 2021, 2, 8, 32},
	{"Tundra Medical", 2008, 6, 12, 42},
	{"Night Shift Bakery", 2016, 3, 10, 24},
	{"Orbit Station Seven", 1997, 5, 22, 44},
	{"Cold Case Fjord", 2022, 2, 6, 58},
	{"Garden Wars", 2013, 7, 8, 28},
	{"The Long Commute", 2024, 1, 8, 36},
}

type Artist struct {
	Name   string
	Albums []Album
}

type Album struct {
	Title  string
	Year   int
	Tracks []string
}

// Section 3.
var artists = []Artist{
	{"The Velvet Moose", []Album{
		{"Antler Season", 2018, []string{"Rutting Call", "Pinewood", "Salt Lick", "Moose on the Loose"}},
		{"Winter Coat", 2022, []string{"First Snow", "Hibernation Blues", "Northern Lights"}},
	}},
	{"Aurora Static", []Album{
		{"Signal Lost", 2015, []string{"Carrier Wave", "Dead Air", "Frequency"}},
		{"Polar Drift", 2023, []string{"Magnetosphere", "Solar Wind", "Drift", "Corona"}},
	}},
	{"Fjordwave", []Album{
		{"Tidal", 1999, []string{"Undertow", "High Water", "Brine"}},
	}},
	{"Kettle & Drum", []Album{
		{"Kitchen Sessions", 2011, []string{"Whistle", "Simmer", "Boil Over"}},
	}},
	{"Lumi", []Album{
		{"Snowblind", 2020, []string{"Whiteout", "Crystal", "Thaw", "Meltwater", "Spring"}},
	}},
	{"The Paper Planes", []Album{
		{"Origami", 2009, []string{"Fold", "Crease", "Glide"}},
	}},
}

const (
	sectionMovies = 1
	sectionShows  = 2
	sectionMusic  = 3
)
