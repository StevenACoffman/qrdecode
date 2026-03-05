package main

import (
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
)

func main() {

	args := getArgs()
	if len(args) < 1 {
		fmt.Println("Please specify an image filename")
	}
	filename := args[0]

	ext := filepath.Ext(filename)
	fmt.Println(ext)
	switch ext {
	case ".jpeg", ".jpg":
		image.RegisterFormat("jpeg", "jpeg", jpeg.Decode, jpeg.DecodeConfig)
	case ".png":
		image.RegisterFormat("png", "png", png.Decode, png.DecodeConfig)
	default:
		panic(errors.New("unknown image type for file: " + filename))
	}

	// open and decode image file
	file, err := os.Open(filename)
	if err != nil {
		panic(err)
	}
	img, formatString, decodeErr := image.Decode(file)
	if decodeErr != nil {
		panic(decodeErr)
	}
	fmt.Println(formatString)
	// prepare BinaryBitmap
	bmp, err := gozxing.NewBinaryBitmapFromImage(img)
	if err != nil {
		panic(err)
	}

	// decode image
	qrReader := qrcode.NewQRCodeReader()
	result, _ := qrReader.Decode(bmp, nil)

	fmt.Println(result)
}

// no command, and no flags please.
func getArgs() []string {
	if len(os.Args) == 1 {
		return []string{}
	}
	argSkip := 2 // skip command if there was one
	if len(os.Args) == 2 && os.Args[1] != "list" {
		// the first was not a command, but a partial match to include
		argSkip = 1
	}
	var args []string
	for _, arg := range os.Args[argSkip:] {
		if strings.HasPrefix(arg, "--") || strings.HasPrefix(arg, "-") {
			continue
		}
		args = append(args, arg)
	}
	return args
}
