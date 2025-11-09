package wgs84tiler

import (
    "context"
    "image"
    "image/color"
    "os"
    "path/filepath"
    "testing"

    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

// getTestDataPath retourne le chemin absolu vers le fichier de test
func getTestDataPath(filename string) string {
    // Remonter d'un niveau depuis pkg pour atteindre testdata
    return filepath.Join("..", "testdata", filename)
}

// createTestImage crée une image de test en mémoire
func createTestImage(width, height int) image.Image {
    img := image.NewRGBA(image.Rect(0, 0, width, height))
    
    // Remplir avec un dégradé simple
    for y := 0; y < height; y++ {
        for x := 0; x < width; x++ {
            r := uint8(x * 255 / width)
            g := uint8(y * 255 / height)
            b := uint8((x + y) * 255 / (width + height))
            img.Set(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
        }
    }
    
    return img
}

func TestSlicer(t *testing.T) {
    // Nettoyer après le test
    outputDir := "./testdata/out/"
    t.Cleanup(func() {
        os.RemoveAll(outputDir)
    })

    slicer := NewSlicer(nil)
    
    // Utiliser le chemin absolu vers le fichier de test
    testImagePath := getTestDataPath("imagein.jpg")
    
    // Vérifier si le fichier existe
    if _, err := os.Stat(testImagePath); os.IsNotExist(err) {
        t.Skipf("Skipping test: image file %s does not exist", testImagePath)
        return
    }
    
    config := SliceConfig{
        InputFile: testImagePath,
        OutputDir: outputDir,
        Zoom:      18,
        Concurrent: 2,
        Bounds: WGS84Bounds{
            Top:    48.8687073004617,
            Bottom: 48.8651234503015,
            Left:   2.14840505163567,
            Right:  2.15657022586739,
        },
    }

    result, err := slicer.SliceImage(context.Background(), config)
    
    require.NoError(t, err)
    assert.Greater(t, result.TotalTiles, 0)
    assert.Equal(t, result.TotalTiles, result.SuccessCount)
    assert.Equal(t, 0, result.ErrorCount)
}

func TestValidateConfig(t *testing.T) {
    slicer := NewSlicer(nil)
    
    validConfig := SliceConfig{
        InputFile: "test.jpg",
        OutputDir: "./out/",
        Zoom:      15,
        Bounds: WGS84Bounds{
            Top:    50.0,
            Bottom: 49.0,
            Left:   2.0,
            Right:  3.0,
        },
    }
    
    // Test config valide
    err := slicer.ValidateConfig(validConfig)
    assert.NoError(t, err)
    
    // Test zoom invalide
    invalidZoom := validConfig
    invalidZoom.Zoom = 10
    err = slicer.ValidateConfig(invalidZoom)
    assert.Error(t, err)
    
    // Test bounds invalides
    invalidBounds := validConfig
    invalidBounds.Bounds.Top = 49.0
    invalidBounds.Bounds.Bottom = 50.0
    err = slicer.ValidateConfig(invalidBounds)
    assert.Error(t, err)
    
    // Test fichier manquant
    noFile := validConfig
    noFile.InputFile = ""
    err = slicer.ValidateConfig(noFile)
    assert.Error(t, err)
    
    // Test répertoire de sortie manquant
    noOutput := validConfig
    noOutput.OutputDir = ""
    err = slicer.ValidateConfig(noOutput)
    assert.Error(t, err)
}

// Test avec image en mémoire pour les calculs
func TestSlicerCalculations(t *testing.T) {
    slicer := NewSlicer(nil)
    
    // Créer une image de test en mémoire
    testImage := createTestImage(800, 600)
    
    bounds := WGS84Bounds{
        Top:    48.8687073004617,
        Bottom: 48.8651234503015,
        Left:   2.14840505163567,
        Right:  2.15657022586739,
    }
    zoom := 18
    
    // Tester les calculs de dimensions
    targetSize := slicer.calculateTargetSize(testImage, bounds, zoom)
    assert.Greater(t, targetSize.Width, 0)
    assert.Greater(t, targetSize.Height, 0)
    
    // Tester les calculs de limites de tuiles
    tileBounds, tileShift := slicer.getTileBounds(bounds, zoom)
    assert.GreaterOrEqual(t, tileBounds.Right, tileBounds.Left)
    assert.GreaterOrEqual(t, tileBounds.Bottom, tileBounds.Top)
    assert.GreaterOrEqual(t, tileShift.Left, 0)
    assert.GreaterOrEqual(t, tileShift.Top, 0)
    assert.LessOrEqual(t, tileShift.Left, TileSize)
    assert.LessOrEqual(t, tileShift.Top, TileSize)
    
    // Vérifier que les calculs d'extraction fonctionnent
    extract, shift := slicer.calculateTileExtract(
        tileBounds.Left, tileBounds.Top, 
        tileBounds, tileShift, targetSize,
    )
    assert.GreaterOrEqual(t, extract.Dx(), 0)
    assert.GreaterOrEqual(t, extract.Dy(), 0)
    assert.GreaterOrEqual(t, shift.X, 0)
    assert.GreaterOrEqual(t, shift.Y, 0)
}