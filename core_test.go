package main

import "testing"

func TestDemoSkyHasOrionSeason(t *testing.T) {
	res, err := Find(DemoSky())
	if err != nil {
		t.Fatal(err)
	}
	if res.VisibleCount < 4 {
		t.Fatalf("expected several constellations, got %d", res.VisibleCount)
	}
	found := false
	for _, c := range res.Constellations {
		if c.Name == "Orion" {
			found = true
		}
		if c.Altitude < 12 || c.Score <= 0 || c.Score > 100 {
			t.Fatalf("bad entry %+v", c)
		}
	}
	if !found {
		t.Fatal("Orion should be well placed on a December southern evening")
	}
}

func TestRankingSorted(t *testing.T) {
	res, _ := Find(DemoSky())
	for i := 1; i < len(res.Constellations); i++ {
		if res.Constellations[i].Score > res.Constellations[i-1].Score {
			t.Fatal("not sorted by score")
		}
	}
	if res.Best != res.Constellations[0].Name {
		t.Fatal("best mismatch")
	}
}

func TestNorthernWinter(t *testing.T) {
	res, err := Find(SkyRequest{Hemisphere: "north", Month: 1, Hour: 21, Latitude: 45})
	if err != nil || res.VisibleCount == 0 {
		t.Fatalf("north winter: %v %+v", err, res)
	}
	for _, c := range res.Constellations {
		if c.Name == "Crux" {
			t.Fatal("Crux must not appear from 45N")
		}
	}
}

func TestLocalSidereal(t *testing.T) {
	if got := LocalSidereal(3, 12); got != 0 {
		t.Fatalf("March noon LST = %v, want 0", got)
	}
	if got := LocalSidereal(12, 22); got != 4 {
		t.Fatalf("December 22h LST = %v, want 4", got)
	}
}

func TestValidation(t *testing.T) {
	bad := []SkyRequest{
		{Hemisphere: "east", Month: 6, Hour: 22},
		{Hemisphere: "south", Month: 13, Hour: 22},
		{Hemisphere: "south", Month: 6, Hour: 25},
		{Hemisphere: "south", Month: 6, Hour: 22, Latitude: -80},
	}
	for _, r := range bad {
		if _, err := Find(r); err == nil {
			t.Fatalf("expected error for %+v", r)
		}
	}
}

func TestChartDeterministic(t *testing.T) {
	if ChartSVG() != ChartSVG() {
		t.Fatal("chart not deterministic")
	}
}
