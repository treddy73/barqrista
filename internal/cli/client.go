package cli

import (
	"fmt"
	"image/color"
	"io"
	"log"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
	"gocv.io/x/gocv"
)

func Run() error {
	a := app.New()
	w := a.NewWindow("QR Scanner")
	w.Resize(fyne.NewSize(600, 800))

	webcam, err := gocv.OpenVideoCapture(0)
	if err != nil {
		log.Fatalf("error opening webcam: %v", err)
	}

	defer closeIgnoreError(webcam)

	imgCanvas := canvas.NewImageFromImage(nil)
	imgCanvas.FillMode = canvas.ImageFillContain
	w.SetContent(container.NewBorder(nil, nil, nil, nil,
		canvas.NewRectangle(color.Black),
		imgCanvas))

	w.SetPadded(false)
	w.Show()

	go func() {
		mat := gocv.NewMat()
		defer closeIgnoreError(&mat)

		reader := qrcode.NewQRCodeReader()

		for {
			if ok := webcam.Read(&mat); !ok {
				log.Println("cannot read frame")
				continue
			}
			if mat.Empty() {
				continue
			}

			img, imgErr := mat.ToImage()
			if imgErr != nil {
				continue
			}

			bitmap, _ := gozxing.NewBinaryBitmapFromImage(img)
			result, _ := reader.Decode(bitmap, nil)
			if result != nil {
				fmt.Println("Decoded:", result.String())
			}

			fyne.Do(func() {
				imgCanvas.Image = img
				imgCanvas.Refresh()
			})

			time.Sleep(50 * time.Millisecond)
		}
	}()

	a.Run()

	return nil
}

func closeIgnoreError(c io.Closer) {
	_ = c.Close()
}
