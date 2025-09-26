package main

import (
	"fmt"
	baseImage "image"
	_ "image/png"
	"log"
	"os"

	// "github.com/hajimehoshi/ebiten/examples/resources/images"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	KNIGHT0 = iota
	KNIGHT1
	KNIGHT2
	KNIGHT3
	TILE
)

var (
	knight0 *ebiten.Image
	knight1 *ebiten.Image
	knight2 *ebiten.Image
	knight3 *ebiten.Image
	tile    *ebiten.Image
)

func createImages(paths []string) error {
	for i, img := range paths {
		f, err := os.Open(img)
		if err != nil {
			err = fmt.Errorf("open image %s: %w", img, err)
			return err
		}

		defer f.Close()
		image, _, err := baseImage.Decode(f)
		if err != nil {
			err = fmt.Errorf("decode image %s: %w", img, err)
			return err
		}

		switch i {
		case 0:
			knight0 = ebiten.NewImageFromImage(image)
		case 1:
			knight1 = ebiten.NewImageFromImage(image)
		case 2:
			knight2 = ebiten.NewImageFromImage(image)
		case 3:
			knight3 = ebiten.NewImageFromImage(image)
		case 4:
			tile = ebiten.NewImageFromImage(image)
		}
	}
	return nil
}

func init() {
	paths := []string{
		"./sprites/0.png",
		"./sprites/1.png",
		"./sprites/2.png",
		"./sprites/3.png",
		"./sprites/00_world_tileset.png",
	}

	err := createImages(paths)
	if err != nil {
		fmt.Println("err creating images: ", err)
		os.Exit(1)
	}
	// f, err := os.Open("./sprites/world_tileset.png")
	// if err != nil {
	// 	return
	// }

	// defer f.Close()
	// image, _, err := baseImage.Decode(f)
	// if err != nil {
	// 	fmt.Println(err)
	// 	return
	// }
	// fmt.Println(image)

	// Decode an image from the image file's byte slice.
	// img, _, err := baseImage.Decode(bytes.NewReader(image))
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// origEbitenImage := ebiten.NewImageFromImage(image)

	// s := origEbitenImage.Bounds().Size()
	// ebitenImage = ebiten.NewImage(s.X, s.Y)

	// op := &ebiten.DrawImageOptions{}
	// // op.ColorScale.ScaleAlpha(0.9)
	// ebitenImage.DrawImage(origEbitenImage, op)
}

type Player struct {
	PosX     float64
	PosY     float64
	VelX     float64
	VelY     float64
	Grounded bool
}
type Game struct {
	player1 Player
	player2 Player
}

func (g *Game) Update() error {
	vx, vy, spacePressed := processInput(g.player1)
	grav := calculateGravity(spacePressed, g.player1)
	fmt.Println(vy, " += grav: ", grav)
	vy += grav

	g.player1.PosX += vx
	g.player1.PosY += vy
	return nil
}

// var XP = 0.0
// var YP = 0.0

var tileLocation = 200.0

func drawTiles(screen *ebiten.Image) {
	for i := screen.Bounds().Min.X; i < screen.Bounds().Max.X-15; i += 15 {
		// fmt.Println("x: ", screen.Bounds().Max.X)
		tileOptions := &ebiten.DrawImageOptions{}
		tileOptions.GeoM.Translate(float64(i), 200.0)
		screen.DrawImage(tile, tileOptions)
	}
}

func (g *Game) Draw(screen *ebiten.Image) {
	// origEbitenImage := ebiten.NewImageFromImage(ebitenImage)

	drawTiles(screen)

	// tl := *tile
	// t := &ebiten.DrawImageOptions{}
	// t.GeoM.Translate(0.0, 200.0)
	// screen.DrawImage(tile, t)
	// vx, vy, spacePressed := processInput()

	knightOptions := &ebiten.DrawImageOptions{}
	// grav := calculateGravity(spacePressed, g.player1)
	// fmt.Println(vy, " += grav: ", grav)
	// vy += grav

	// g.player1.PosX += vx
	// g.player1.PosY += vy
	knightOptions.GeoM.Translate(g.player1.PosX, g.player1.PosY)

	screen.DrawImage(knight0, knightOptions)

}

const downwardForce = 1.0
const impulse = 3.0

var upwardForce = 0.0

var divideBy = 1.0

func calculateGravity(spacePressed bool, player Player) float64 {
	grounded := isGrounded(player)
	fmt.Println("grounded: ", grounded, spacePressed)
	if grounded && !spacePressed {
		return 0.0
	}

	if grounded {
		upwardForce -= impulse / float64(divideBy)

		divideBy += 1.0
		fmt.Println("upwardforce when grounded: ", upwardForce)
		return upwardForce
	}

	if divideBy == 3 {
		divideBy = 1.0
		upwardForce = -4.0

		fmt.Println("upwardforce when coming down: ", upwardForce)
		return upwardForce
	}

	upwardForce += impulse / float64(divideBy)
	divideBy += 1.0

	return upwardForce
}

func isGrounded(player Player) bool {
	fmt.Println(player.PosX, " | ", tileLocation+15)
	return player.PosY > tileLocation-15
}

func processInput(player Player) (float64, float64, bool) {
	// if ebiten.IsKeyPressed(ebiten.KeyW) {
	// 	return 0.0, 0.5
	// }
	if ebiten.IsKeyPressed(ebiten.KeyD) && ebiten.IsKeyPressed(ebiten.KeySpace) && (player.PosY > tileLocation-15) {
		return 0.5, 0.0, true
	}
	if ebiten.IsKeyPressed(ebiten.KeyD) {
		return 0.5, 0.0, false
	}
	// if ebiten.IsKeyPressed(ebiten.KeyS) {
	// 	return 0.0, -0.5
	// }
	if ebiten.IsKeyPressed(ebiten.KeyA) && ebiten.IsKeyPressed(ebiten.KeySpace) && (player.PosY > tileLocation-15) {
		return -0.5, 0.0, true
	}
	if ebiten.IsKeyPressed(ebiten.KeyA) {
		return -0.5, 0.0, false
	}

	if ebiten.IsKeyPressed(ebiten.KeySpace) {
		fmt.Println("space pressed")
		return 0.0, 0.0, true
	}

	return 0.0, 0.0, false
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return 320, 240
}

func main() {
	ebiten.SetWindowSize(640, 480)
	ebiten.SetWindowTitle("Hello, World!")
	game := &Game{
		player1: Player{
			PosX: 0.0,
			PosY: 0.0,
			VelX: 0.0,
			VelY: 0.0,
		},
		player2: Player{
			PosX: 0.0,
			PosY: 0.0,
			VelX: 0.0,
			VelY: 0.0,
		},
	}
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
