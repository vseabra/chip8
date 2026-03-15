package window

import (
	"fmt"
	"image"
	"sync/atomic"

	"github.com/AllenDang/giu"
)

var Framebuffer atomic.Pointer[[64][32]bool]

var ShouldQuitChan chan bool = make(chan bool)

var win *giu.MasterWindow

func drawFrame() image.Image {
	current := Framebuffer.Load()
	rect := image.Rect(0, 0, 64, 32)
	rgba := image.NewRGBA(rect)

	for i, col := range current {
		for j, pixel := range col {
			color := image.Black
			if pixel {
				color = image.White
			}
			rgba.Set(i, j, color)
		}
	}

	return rgba
}

func loop() {
	frame := drawFrame()
	child := giu.Child()
	child.Size(500, 320)
	child.Flags(giu.WindowFlagsNone)

	leftCol := giu.Row(giu.ImageWithRgba(frame).Size(640, 320),
		giu.Label(fmt.Sprintf("hello world")),
		giu.Button("two").OnClick(func() {
			fmt.Println("button 2 clicked")
		}))

	giu.SingleWindowWithMenuBar().Layout(leftCol, child)

}

func Init(title string) {
	const (
		windowWidth  = 1280
		windowHeight = 720
		fps          = 60
	)

	win = giu.NewMasterWindow(title, windowWidth, windowHeight, 0)
	win.SetCloseCallback(func() bool { ShouldQuitChan <- true; return true })
	win.SetTargetFPS(fps)
	win.Run(loop)
}

func Refresh() {
	if win != nil {
		giu.Update()
	}
}
