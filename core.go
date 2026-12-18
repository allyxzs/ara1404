package main

import (
	"errors"
	"math"
	"sort"
)

type SkyRequest struct {
	Hemisphere string  `json:"hemisphere"`
	Month      int     `json:"month"`
	Hour       float64 `json:"hour"`
	Latitude   float64 `json:"latitude"`
}

type Constellation struct {
	Name       string  `json:"name"`
	BrightStar string  `json:"brightStar"`
	RAHours    float64 `json:"raHours"`
	DecDeg     float64 `json:"decDeg"`
	Magnitude  float64 `json:"magnitude"`
	Altitude   float64 `json:"altitudeDeg"`
	Score      float64 `json:"score"`
	Direction  string  `json:"direction"`
}

type SkyResult struct {
	LSTHours       float64         `json:"lstHours"`
	VisibleCount   int             `json:"visibleCount"`
	Best           string          `json:"best"`
	Constellations []Constellation `json:"constellations"`
}

var catalog = []Constellation{
	{Name: "Orion", BrightStar: "Rigel", RAHours: 5.6, DecDeg: 0, Magnitude: 0.1},
	{Name: "Taurus", BrightStar: "Aldebaran", RAHours: 4.6, DecDeg: 16, Magnitude: 0.9},
	{Name: "Canis Major", BrightStar: "Sirius", RAHours: 6.8, DecDeg: -22, Magnitude: -1.5},
	{Name: "Gemini", BrightStar: "Pollux", RAHours: 7.5, DecDeg: 28, Magnitude: 1.1},
	{Name: "Leo", BrightStar: "Regulus", RAHours: 10.3, DecDeg: 13, Magnitude: 1.4},
	{Name: "Ursa Major", BrightStar: "Alioth", RAHours: 11.5, DecDeg: 55, Magnitude: 1.8},
	{Name: "Crux", BrightStar: "Acrux", RAHours: 12.5, DecDeg: -60, Magnitude: 0.8},
	{Name: "Centaurus", BrightStar: "Rigil Kentaurus", RAHours: 14.1, DecDeg: -47, Magnitude: -0.3},
	{Name: "Bootes", BrightStar: "Arcturus", RAHours: 14.3, DecDeg: 30, Magnitude: -0.1},
	{Name: "Scorpius", BrightStar: "Antares", RAHours: 16.9, DecDeg: -35, Magnitude: 1.0},
	{Name: "Lyra", BrightStar: "Vega", RAHours: 18.8, DecDeg: 36, Magnitude: 0.0},
	{Name: "Cygnus", BrightStar: "Deneb", RAHours: 20.6, DecDeg: 44, Magnitude: 1.3},
	{Name: "Aquila", BrightStar: "Altair", RAHours: 19.8, DecDeg: 9, Magnitude: 0.8},
	{Name: "Sagittarius", BrightStar: "Kaus Australis", RAHours: 18.4, DecDeg: -30, Magnitude: 1.8},
	{Name: "Pegasus", BrightStar: "Enif", RAHours: 22.7, DecDeg: 20, Magnitude: 2.4},
	{Name: "Andromeda", BrightStar: "Alpheratz", RAHours: 0.8, DecDeg: 35, Magnitude: 2.1},
	{Name: "Perseus", BrightStar: "Mirfak", RAHours: 3.4, DecDeg: 45, Magnitude: 1.8},
	{Name: "Carina", BrightStar: "Canopus", RAHours: 6.4, DecDeg: -53, Magnitude: -0.7},
}

// LocalSidereal approximates LST (hours) from month and local hour:
// the Sun's right ascension grows ~2h per month from the March equinox,
// and at local noon LST equals the Sun's RA.
func LocalSidereal(month int, hour float64) float64 {
	sunRA := math.Mod(float64(month-3)*2, 24)
	lst := math.Mod(sunRA+(hour-12), 24)
	if lst < 0 {
		lst += 24
	}
	return lst
}

func altitudeDeg(lat, dec, hourAngleHours float64) float64 {
	la, de := lat*math.Pi/180, dec*math.Pi/180
	ha := hourAngleHours * 15 * math.Pi / 180
	sinAlt := math.Sin(de)*math.Sin(la) + math.Cos(de)*math.Cos(la)*math.Cos(ha)
	return math.Asin(math.Max(-1, math.Min(1, sinAlt))) * 180 / math.Pi
}

func Find(req SkyRequest) (SkyResult, error) {
	if req.Hemisphere != "north" && req.Hemisphere != "south" {
		return SkyResult{}, errors.New("hemisphere must be north or south")
	}
	if req.Month < 1 || req.Month > 12 {
		return SkyResult{}, errors.New("month must be 1-12")
	}
	if req.Hour < 0 || req.Hour > 24 {
		return SkyResult{}, errors.New("hour must be 0-24")
	}
	if req.Latitude < -66 || req.Latitude > 66 {
		return SkyResult{}, errors.New("latitude must be -66..66")
	}
	lat := req.Latitude
	if lat == 0 {
		if req.Hemisphere == "south" {
			lat = -35
		} else {
			lat = 40
		}
	}
	lst := LocalSidereal(req.Month, req.Hour)
	out := []Constellation{}
	for _, c := range catalog {
		ha := lst - c.RAHours
		for ha > 12 {
			ha -= 24
		}
		for ha < -12 {
			ha += 24
		}
		alt := altitudeDeg(lat, c.DecDeg, ha)
		if alt < 12 {
			continue
		}
		c.Altitude = math.Round(alt*10) / 10
		score := math.Min(alt, 75)/75*78 + math.Max(0, 3-c.Magnitude)*7
		c.Score = math.Round(math.Min(100, score)*10) / 10
		switch {
		case ha < -1.5:
			c.Direction = "rising"
		case ha > 1.5:
			c.Direction = "setting"
		default:
			c.Direction = "culminating"
		}
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Score > out[j].Score })
	res := SkyResult{LSTHours: math.Round(lst*100) / 100, VisibleCount: len(out), Constellations: out}
	if len(out) > 0 {
		res.Best = out[0].Name
	}
	if res.Constellations == nil {
		res.Constellations = []Constellation{}
	}
	return res, nil
}

func DemoSky() SkyRequest {
	return SkyRequest{Hemisphere: "south", Month: 12, Hour: 22, Latitude: -23.5}
}
