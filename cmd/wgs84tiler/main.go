package main

import (
    "context"
    "flag"
    "log/slog"
    "os"
    "path/filepath"
    "runtime"
    "time"

    "github.com/konogan/wgs84tiler/pkg"
)

type Config struct {
    InputFile  string
    OutputDir  string
    Top        float64
    Bottom     float64
    Left       float64
    Right      float64
    Zoom       int
    Concurrent int
    Verbose    bool
}

func main() {
    var cfg Config
    
    flag.StringVar(&cfg.InputFile, "input", "", "Image file to slice (required)")
    flag.StringVar(&cfg.InputFile, "i", "", "Image file to slice (shorthand)")
    flag.StringVar(&cfg.OutputDir, "output", "", "Output directory (default: ./tiles/)")
    flag.StringVar(&cfg.OutputDir, "o", "", "Output directory (shorthand)")
    flag.Float64Var(&cfg.Top, "top", 0, "Top latitude (required)")
    flag.Float64Var(&cfg.Bottom, "bottom", 0, "Bottom latitude (required)")
    flag.Float64Var(&cfg.Left, "left", 0, "Left longitude (required)")
    flag.Float64Var(&cfg.Right, "right", 0, "Right longitude (required)")
    flag.IntVar(&cfg.Zoom, "zoom", 15, "Zoom level (12-21)")
    flag.IntVar(&cfg.Zoom, "z", 15, "Zoom level (shorthand)")
    flag.IntVar(&cfg.Concurrent, "concurrent", runtime.NumCPU(), "Number of concurrent workers")
    flag.BoolVar(&cfg.Verbose, "verbose", false, "Verbose output")
    flag.BoolVar(&cfg.Verbose, "v", false, "Verbose output (shorthand)")
    
    flag.Parse()

    // Validation
    if cfg.InputFile == "" || cfg.Top == 0 || cfg.Bottom == 0 || cfg.Left == 0 || cfg.Right == 0 {
        flag.PrintDefaults()
        os.Exit(1)
    }

    // Configuration du logger
    logLevel := slog.LevelInfo
    if cfg.Verbose {
        logLevel = slog.LevelDebug
    }
    
    logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
        Level: logLevel,
    }))
    slog.SetDefault(logger)

    // Répertoire de sortie par défaut
    if cfg.OutputDir == "" {
        cfg.OutputDir = "./tiles/"
    }

    // Créer le slicer
    slicer := wgs84tiler.NewSlicer(logger)
    
    // Préparer la configuration
    sliceConfig := wgs84tiler.SliceConfig{
        InputFile:  cfg.InputFile,
        OutputDir:  cfg.OutputDir,
        Zoom:       cfg.Zoom,
        Concurrent: cfg.Concurrent,
        Bounds: wgs84tiler.WGS84Bounds{
            Top:    cfg.Top,
            Bottom: cfg.Bottom,
            Left:   cfg.Left,
            Right:  cfg.Right,
        },
    }

    logger.Info("Starting tile generation",
        "input", cfg.InputFile,
        "output", cfg.OutputDir,
        "zoom", cfg.Zoom,
        "bounds", sliceConfig.Bounds,
        "concurrent", cfg.Concurrent)

    // Créer un contexte avec timeout
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
    defer cancel()

    // Lancer le découpage
    result, err := slicer.SliceImage(ctx, sliceConfig)
    if err != nil {
        logger.Error("Slicing failed", "error", err)
        os.Exit(1)
    }

    logger.Info("Tile generation completed",
        "total", result.TotalTiles,
        "success", result.SuccessCount,
        "errors", result.ErrorCount,
        "duration", result.Duration.Round(time.Second))
}