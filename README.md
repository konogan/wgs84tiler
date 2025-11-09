# WGS84 Tiler

Un package Go pour découper des images en tuiles de carte au format Slippy Map.

## Installation

```bash
go get github.com/konogan/wgs84tiler

```


### Utilisation en ligne de commande

```bash
go run cmd/wgs84tiler/main.go \
  -input image.jpg \
  -top 48.868 \
  -bottom 48.865 \
  -left 2.148 \
  -right 2.156 \
  -zoom 18 \
  -output ./tiles/

```


### Utilisation comme library

```go

import "github.com/konogan/wgs84tiler/pkg"

slicer := wgs84tiler.NewSlicer(nil)
config := wgs84tiler.SliceConfig{
    InputFile: "image.jpg",
    OutputDir: "./tiles/",
    Zoom: 18,
    Bounds: wgs84tiler.WGS84Bounds{
        Top:    48.868,
        Bottom: 48.865,
        Left:   2.148,
        Right:  2.156,
    },
}

result, err := slicer.SliceImage(context.Background(), config)
```