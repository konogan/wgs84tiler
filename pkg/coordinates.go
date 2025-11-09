package wgs84tiler

import (
    "math"
)

// LongToTile convertit une longitude en coordonnée X de tuile
func LongToTile(lon float64, zoom int) int {
    return int(math.Floor(((lon + 180) / 360) * math.Exp2(float64(zoom))))
}

// LatToTile convertit une latitude en coordonnée Y de tuile
func LatToTile(lat float64, zoom int) int {
    latRad := lat * math.Pi / 180
    return int(math.Exp2(float64(zoom)) * (1 - math.Log(math.Tan(latRad)+1/math.Cos(latRad))/math.Pi) / 2)
}

// TileToLong convertit une coordonnée X de tuile en longitude
func TileToLong(x, zoom int) float64 {
    return (float64(x)/math.Exp2(float64(zoom)))*360 - 180
}

// TileToLat convertit une coordonnée Y de tuile en latitude
func TileToLat(y, zoom int) float64 {
    n := math.Pi - (2*math.Pi*float64(y))/math.Exp2(float64(zoom))
    return 180 / math.Pi * math.Atan(math.Sinh(n))
}

// LatLongToTile convertit des coordonnées géographiques en coordonnées de tuile
func LatLongToTile(lat, long float64, zoom int) (int, int) {
    return LongToTile(long, zoom), LatToTile(lat, zoom)
}

// TileToLatLong convertit des coordonnées de tuile en coordonnées géographiques
func TileToLatLong(x, y, zoom int) (float64, float64) {
    return TileToLat(y, zoom), TileToLong(x, zoom)
}

// ToTile convertit une coordonnée géographique en Tile
func (ll *LatLong) ToTile(zoom int) Tile {
    return Tile{
        X: LongToTile(ll.Long, zoom),
        Y: LatToTile(ll.Lat, zoom),
    }
}

// ToLatLong convertit une Tile en coordonnée géographique
func (t *Tile) ToLatLong(zoom int) LatLong {
    return LatLong{
        Lat:  TileToLat(t.Y, zoom),
        Long: TileToLong(t.X, zoom),
    }
}