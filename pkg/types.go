package wgs84tiler

import "time"

// LatLong représente une coordonnée géographique
type LatLong struct {
    Lat  float64
    Long float64
}

// Tile représente une coordonnée de tuile
type Tile struct {
    X int
    Y int
}

// WGS84Bounds représente les limites géographiques
type WGS84Bounds struct {
    Top    float64
    Right  float64
    Left   float64
    Bottom float64
}

// Dimension représente les dimensions en pixels
type Dimension struct {
    Width  int
    Height int
}

// TileBounds représente les limites en tuiles
type TileBounds struct {
    Top    int
    Bottom int
    Left   int
    Right  int
}

// Shift représente le décalage en pixels
type Shift struct {
    Left int
    Top  int
}

// SliceConfig contient la configuration de découpage
type SliceConfig struct {
    InputFile  string
    OutputDir  string
    Bounds     WGS84Bounds
    Zoom       int
    Concurrent int
}

// SliceResult contient les résultats du découpage
type SliceResult struct {
    TotalTiles   int
    Duration     time.Duration
    SuccessCount int
    ErrorCount   int
}