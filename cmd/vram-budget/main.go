package main

import (
	"flag"
	"fmt"
)

func main() {
	vram := flag.Int("vram", 8, "Discrete GPU VRAM in GB")
	flag.Parse()

	if *vram <= 8 {
		fmt.Printf("GPU %d GB -> use BC3 ASTC recompression (~6.6 GB peak) + atomic shader cache
", *vram)
	} else {
		fmt.Printf("GPU %d GB -> native ASTC textures enabled + FIFO Relaxed present mode
", *vram)
	}
}
