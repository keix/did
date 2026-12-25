package profile

import (
	"math"
	"strings"
)

// earthRadiusKM is the mean radius. Distances here are used for a "within N
// kilometres" limit, so the spherical approximation is far below the error
// already introduced by rounding coordinates for privacy.
const earthRadiusKM = 6371.0

// DistanceKM is the great-circle distance between two locations. An unset
// location (both coordinates zero) is treated as infinitely far, so a
// distance limit excludes people who have not said where they are rather than
// silently including them.
func DistanceKM(a, b Location) float64 {
	if a.unset() || b.unset() {
		return math.Inf(1)
	}

	lat1, lat2 := rad(a.Lat), rad(b.Lat)
	dLat := lat2 - lat1
	dLon := rad(b.Lon - a.Lon)

	h := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1)*math.Cos(lat2)*math.Sin(dLon/2)*math.Sin(dLon/2)

	return 2 * earthRadiusKM * math.Asin(math.Sqrt(h))
}

// Round drops a location to roughly a kilometre of precision. The service
// calls this on the way in; the fine coordinates are never stored.
func (l Location) Round() Location {
	if l.unset() {
		return Location{Label: l.Label}
	}
	l.Lat = math.Round(l.Lat*100) / 100
	l.Lon = math.Round(l.Lon*100) / 100
	return l
}

func (l Location) unset() bool { return l.Lat == 0 && l.Lon == 0 }

func rad(deg float64) float64 { return deg * math.Pi / 180 }

func containsFold(haystack []string, needle string) bool {
	for _, s := range haystack {
		if strings.EqualFold(s, needle) {
			return true
		}
	}
	return false
}
