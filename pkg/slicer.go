package wgs84tiler

import (
    "context"
    "fmt"
    "image"
    "image/color"
    "log/slog"
    "math"
    "os"
    "path/filepath"
    "strconv"
    "sync"
    "time"

    "github.com/disintegration/imaging"
)

const (
    TileSize = 256
    MaxZoom  = 21
    MinZoom  = 12
)

var (
    virginTile = imaging.New(TileSize, TileSize, color.NRGBA{128, 128, 128, 255})
)

// Slicer gère le découpage des images
type Slicer struct {
    logger *slog.Logger
}

// NewSlicer crée une nouvelle instance de Slicer
func NewSlicer(logger *slog.Logger) *Slicer {
    if logger == nil {
        logger = slog.Default()
    }
    return &Slicer{logger: logger}
}

// ValidateConfig valide la configuration
func (s *Slicer) ValidateConfig(config SliceConfig) error {
    if config.Zoom < MinZoom || config.Zoom > MaxZoom {
        return fmt.Errorf("zoom must be between %d and %d", MinZoom, MaxZoom)
    }
    
    if config.Bounds.Top <= config.Bounds.Bottom {
        return fmt.Errorf("top must be greater than bottom")
    }
    
    if config.Bounds.Right <= config.Bounds.Left {
        return fmt.Errorf("right must be greater than left")
    }
    
    if config.InputFile == "" {
        return fmt.Errorf("input file is required")
    }
    
    if config.OutputDir == "" {
        return fmt.Errorf("output directory is required")
    }
    
    return nil
}

// SliceImage découpe une image en tuiles
func (s *Slicer) SliceImage(ctx context.Context, config SliceConfig) (*SliceResult, error) {
    if err := s.ValidateConfig(config); err != nil {
        return nil, fmt.Errorf("invalid config: %w", err)
    }

    start := time.Now()
    
    // Ouvrir l'image source
    src, err := imaging.Open(config.InputFile)
    if err != nil {
        return nil, fmt.Errorf("failed to open image: %w", err)
    }

    // Calculer les dimensions cibles
    targetSize := s.calculateTargetSize(src, config.Bounds, config.Zoom)
    s.logger.Info("Calculated target size", 
        "original", src.Bounds().Size(),
        "target", targetSize,
        "zoom", config.Zoom)

    // Redimensionner l'image
    resized := imaging.Resize(src, targetSize.Width, targetSize.Height, imaging.Lanczos)
    
    // Obtenir les limites des tuiles
    tileBounds, tileShift := s.getTileBounds(config.Bounds, config.Zoom)
    
    // Créer le répertoire de sortie
    if err := os.MkdirAll(config.OutputDir, 0755); err != nil {
        return nil, fmt.Errorf("failed to create output directory: %w", err)
    }

    result := &SliceResult{}
    var wg sync.WaitGroup
    var mu sync.Mutex
    
    // Limiter la concurrence
    concurrent := config.Concurrent
    if concurrent <= 0 {
        concurrent = 10
    }
    semaphore := make(chan struct{}, concurrent)

    // Parcourir toutes les tuiles
    for x := tileBounds.Left; x <= tileBounds.Right; x++ {
        for y := tileBounds.Top; y <= tileBounds.Bottom; y++ {
            select {
            case <-ctx.Done():
                return result, ctx.Err()
            case semaphore <- struct{}{}:
                wg.Add(1)
                
                go func(tileX, tileY int) {
                    defer wg.Done()
                    defer func() { <-semaphore }()
                    
                    if err := s.createTile(resized, tileX, tileY, config.Zoom, 
                        tileBounds, tileShift, targetSize, config.OutputDir); err != nil {
                        s.logger.Error("Failed to create tile", 
                            "x", tileX, "y", tileY, "error", err)
                        mu.Lock()
                        result.ErrorCount++
                        mu.Unlock()
                    } else {
                        mu.Lock()
                        result.SuccessCount++
                        mu.Unlock()
                    }
                }(x, y)
                
                result.TotalTiles++
            }
        }
    }

    wg.Wait()
    result.Duration = time.Since(start)
    
    s.logger.Info("Slicing completed",
        "total", result.TotalTiles,
        "success", result.SuccessCount,
        "errors", result.ErrorCount,
        "duration", result.Duration)
    
    return result, nil
}

// calculateTargetSize calcule les dimensions de l'image redimensionnée
func (s *Slicer) calculateTargetSize(imageSource image.Image, wgs84Bounds WGS84Bounds, zoom int) Dimension {
    imageSourceBounds := imageSource.Bounds()
    
    // Calculer la résolution en longitude par pixel
    x1 := TileToLong(LongToTile(wgs84Bounds.Left, zoom), zoom)
    x2 := TileToLong(LongToTile(wgs84Bounds.Left, zoom)+1, zoom)
    lngPerPx := (x2 - x1) / float64(TileSize)
    
    // Calculer les nouvelles dimensions
    fileSizeInLng := wgs84Bounds.Right - wgs84Bounds.Left
    newWidth := math.Ceil(fileSizeInLng / lngPerPx)
    newHeight := math.Ceil(newWidth * float64(imageSourceBounds.Dy()) / float64(imageSourceBounds.Dx()))
    
    return Dimension{Width: int(newWidth), Height: int(newHeight)}
}

// getTileBounds calcule les limites en tuiles et le décalage
func (s *Slicer) getTileBounds(wgs84Bounds WGS84Bounds, zoom int) (TileBounds, Shift) {
    var tileBounds TileBounds
    tileBounds.Top = LatToTile(wgs84Bounds.Top, zoom)
    tileBounds.Bottom = LatToTile(wgs84Bounds.Bottom, zoom)
    tileBounds.Left = LongToTile(wgs84Bounds.Left, zoom)
    tileBounds.Right = LongToTile(wgs84Bounds.Right, zoom)

    // Calculer le décalage dans la première tuile
    tileTopLat := TileToLat(tileBounds.Top, zoom)
    tileTopLatNext := TileToLat(tileBounds.Top+1, zoom)
    tileLeftLng := TileToLong(tileBounds.Left, zoom)
    tileLeftLngNext := TileToLong(tileBounds.Left+1, zoom)

    var tileShift Shift
    tileShift.Top = int(((wgs84Bounds.Top - tileTopLat) / (tileTopLatNext - tileTopLat)) * float64(TileSize))
    tileShift.Left = int(((wgs84Bounds.Left - tileLeftLng) / (tileLeftLngNext - tileLeftLng)) * float64(TileSize))

    return tileBounds, tileShift
}

// createTile crée une tuile individuelle
func (s *Slicer) createTile(imageSource image.Image, tileX, tileY, zoom int, 
    tileBounds TileBounds, tileShift Shift, targetSize Dimension, outputDir string) error {
    
    // Calculer la zone à extraire
    extract, shift := s.calculateTileExtract(tileX, tileY, tileBounds, tileShift, targetSize)
    
    // Extraire la portion d'image
    part := imaging.Crop(imageSource, extract)
    
    // Préparer le chemin de sortie
    path := filepath.Join(outputDir, strconv.Itoa(zoom), strconv.Itoa(tileX))
    file := strconv.Itoa(tileY) + ".png"
    fullPath := filepath.Join(path, file)
    
    // Créer le répertoire
    if err := os.MkdirAll(path, 0755); err != nil {
        return fmt.Errorf("failed to create directory %s: %w", path, err)
    }
    
    // Charger ou créer l'image de destination
    var dst image.Image
    if existing, err := imaging.Open(fullPath); err == nil {
        dst = imaging.Paste(existing, part, shift)
    } else {
        dst = imaging.Paste(virginTile, part, shift)
    }
    
    // Sauvegarder la tuile
    if err := imaging.Save(dst, fullPath); err != nil {
        return fmt.Errorf("failed to save tile %s: %w", fullPath, err)
    }
    
    return nil
}

// calculateTileExtract calcule la zone à extraire pour une tuile
func (s *Slicer) calculateTileExtract(tileX, tileY int, tileBounds TileBounds, 
    tileShift Shift, targetSize Dimension) (image.Rectangle, image.Point) {
    
    var extract image.Rectangle
    var shift image.Point
    
    // Calculer les coordonnées dans l'image redimensionnée
    tileCol := tileX - tileBounds.Left
    tileRow := tileY - tileBounds.Top
    
    // Calculer la position horizontale
    if tileX == tileBounds.Left {
        extract.Min.X = 0
        extract.Max.X = TileSize - tileShift.Left
        shift.X = tileShift.Left
    } else {
        extract.Min.X = tileCol*TileSize - tileShift.Left
        extract.Max.X = extract.Min.X + TileSize
        shift.X = 0
    }
    
    // Calculer la position verticale
    if tileY == tileBounds.Top {
        extract.Min.Y = 0
        extract.Max.Y = TileSize - tileShift.Top
        shift.Y = tileShift.Top
    } else {
        extract.Min.Y = tileRow*TileSize - tileShift.Top
        extract.Max.Y = extract.Min.Y + TileSize
        shift.Y = 0
    }
    
    // Ajuster les limites pour la dernière tuile
    if tileX == tileBounds.Right {
        extract.Max.X = targetSize.Width
    }
    if tileY == tileBounds.Bottom {
        extract.Max.Y = targetSize.Height
    }
    
    return extract, shift
}