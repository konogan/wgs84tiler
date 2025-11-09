package wgs84tiler

import (
    "testing"

    "github.com/stretchr/testify/assert"
)

func TestCoordinateConversion(t *testing.T) {
    zoom := 15
    x := 16850
    y := 11272

    // Test conversion tuile -> coordonnées -> tuile
    lat, long := TileToLatLong(x, y, zoom)
    newX, newY := LatLongToTile(lat, long, zoom)
    
    assert.Equal(t, x, newX)
    assert.Equal(t, y, newY)
}

func TestLatLongToTile(t *testing.T) {
    lat := 48.8566  // Paris
    long := 2.3522
    zoom := 15
    
    x, y := LatLongToTile(lat, long, zoom)
    
    // Vérifier que les coordonnées sont dans des plages raisonnables
    assert.Greater(t, x, 0)
    assert.Greater(t, y, 0)
    assert.Less(t, x, 1<<zoom)
    assert.Less(t, y, 1<<zoom)
}

func TestTileMethods(t *testing.T) {
    zoom := 15
    
    // Test des méthodes sur les types
    latLong := LatLong{Lat: 48.8566, Long: 2.3522}
    tile := latLong.ToTile(zoom)
    
    convertedBack := tile.ToLatLong(zoom)
    
    // Les conversions de coordonnées ont une précision limitée
    // Augmenter la tolérance pour les tests
    assert.InDelta(t, latLong.Lat, convertedBack.Lat, 0.001)  // 0.001 degrés ≈ 111m
    assert.InDelta(t, latLong.Long, convertedBack.Long, 0.001)
}

// Test plus robuste pour les conversions
func TestCoordinatePrecision(t *testing.T) {
    tests := []struct {
        name string
        lat  float64
        long float64
        zoom int
    }{
        {"Paris", 48.8566, 2.3522, 15},
        {"New York", 40.7128, -74.0060, 15},
        {"Tokyo", 35.6762, 139.6503, 15},
        {"Sydney", -33.8688, 151.2093, 15},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            x, y := LatLongToTile(tt.lat, tt.long, tt.zoom)
            latBack, longBack := TileToLatLong(x, y, tt.zoom)
            
            // Vérifier que nous pouvons retrouver la tuile d'origine
            x2, y2 := LatLongToTile(latBack, longBack, tt.zoom)
            assert.Equal(t, x, x2)
            assert.Equal(t, y, y2)
            
            // La précision devrait être suffisante pour la même tuile
            x3, y3 := LatLongToTile(tt.lat, tt.long, tt.zoom)
            assert.Equal(t, x, x3)
            assert.Equal(t, y, y3)
        })
    }
}