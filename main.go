package main

import (
	"fmt"
	"image/color"
	"log"
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	screenWidth  = 320
	screenHeight = 480
	roadWidth    = 200
	grassWidth   = 40
	uiWidth      = 80 // Right side panel
	carWidth     = 20
	carHeight    = 35
)

// Car represents both the player and the enemy vehicles
type Car struct {
	x, y  float32
	speed float32
	col   color.RGBA
}

type Game struct {
	player     Car
	enemies    []Car
	score      int
	level      int
	roadSpeed  float32
	roadOffset float32 // Used to animate the dashed lines
	gameOver   bool
	frames     int // Frame counter to handle spawning and score
}

func init() {
	// Seed the random number generator so enemy spawns are random every time
	rand.Seed(time.Now().UnixNano())
}

// Reset Game sets the game back to the starting state
func (g *Game) Reset() {
	g.player = Car{
		x:   grassWidth + (roadWidth / 2) - (carWidth / 2),
		y:   screenHeight - carHeight - 20,
		col: color.RGBA{255, 200, 0, 255}, // Yellow player car
	}
	g.enemies = []Car{}
	g.score = 0
	g.level = 1
	g.roadSpeed = 4.0
	g.roadOffset = 0
	g.gameOver = false
	g.frames = 0
}

func (g *Game) Update() error {
	// If the game is over, wait for the user to press Enter to restart
	if g.gameOver {
		if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeySpace) {
			g.Reset()
		}
		return nil
	}

	g.frames++

	// 1. Move Player Left/Right
	moveSpeed := float32(4.0)
	if ebiten.IsKeyPressed(ebiten.KeyLeft) {
		g.player.x -= moveSpeed
	}
	if ebiten.IsKeyPressed(ebiten.KeyRight) {
		g.player.x += moveSpeed
	}

	// Keep player on the road (Boundary checks)
	if g.player.x < grassWidth {
		g.player.x = grassWidth
	}
	if g.player.x > grassWidth+roadWidth-carWidth {
		g.player.x = grassWidth + roadWidth - carWidth
	}

	// 2. Scroll the road
	g.roadOffset += g.roadSpeed
	if g.roadOffset > 40 { // Reset offset to loop the dashed line animation
		g.roadOffset -= 40
	}

	// 3. Spawn Enemies randomly
	// Spawn rate gets faster as level increases
	spawnRate := 60 - (g.level * 2)
	if spawnRate < 20 {
		spawnRate = 20
	}
	if g.frames%spawnRate == 0 {
		// Pick a random X position on the road
		randomX := grassWidth + rand.Float32()*(roadWidth-carWidth)
		enemyColors := []color.RGBA{
			{0, 200, 100, 255}, // Green
			{0, 100, 255, 255}, // Blue
			{255, 50, 50, 255}, // Red
		}
		g.enemies = append(g.enemies, Car{
			x:     randomX,
			y:     -carHeight,               // Spawn just above the screen
			speed: 1.0 + rand.Float32()*2.0, // Random extra speed
			col:   enemyColors[rand.Intn(len(enemyColors))],
		})
	}

	// 4. Update Enemies and check collisions
	for i := len(g.enemies) - 1; i >= 0; i-- {
		// Move enemy down by road speed + their own engine speed
		g.enemies[i].y += g.roadSpeed + g.enemies[i].speed

		// Collision Detection (AABB)
		enemy := g.enemies[i]
		if g.player.x < enemy.x+carWidth &&
			g.player.x+carWidth > enemy.x &&
			g.player.y < enemy.y+carHeight &&
			g.player.y+carHeight > enemy.y {
			g.gameOver = true // CRASH!
		}

		// Remove enemies that went off the bottom of the screen
		if g.enemies[i].y > screenHeight {
			g.enemies = append(g.enemies[:i], g.enemies[i+1:]...)
			g.score += 10 // Get points for passing a car

			// Increase level/speed every 100 points
			if g.score%100 == 0 {
				g.level++
				g.roadSpeed += 0.5
			}
		}
	}

	return nil
}

// Helper function to draw cars
func drawCar(screen *ebiten.Image, car Car) {
	// Draw main body
	vector.DrawFilledRect(screen, car.x, car.y, carWidth, carHeight, car.col, false)
	// Draw a little windshield (cyan)
	vector.DrawFilledRect(screen, car.x+4, car.y+6, carWidth-8, 8, color.RGBA{100, 200, 255, 255}, false)
	// Draw tires (black)
	vector.DrawFilledRect(screen, car.x-2, car.y+4, 2, 8, color.Black, false)
	vector.DrawFilledRect(screen, car.x+carWidth, car.y+4, 2, 8, color.Black, false)
	vector.DrawFilledRect(screen, car.x-2, car.y+24, 2, 8, color.Black, false)
	vector.DrawFilledRect(screen, car.x+carWidth, car.y+24, 2, 8, color.Black, false)
}

func (g *Game) Draw(screen *ebiten.Image) {
	// 1. Draw Grass Borders
	vector.DrawFilledRect(screen, 0, 0, grassWidth, screenHeight, color.RGBA{100, 200, 50, 255}, false)
	vector.DrawFilledRect(screen, grassWidth+roadWidth, 0, grassWidth, screenHeight, color.RGBA{100, 200, 50, 255}, false)

	// 2. Draw the Asphalt Road
	vector.DrawFilledRect(screen, grassWidth, 0, roadWidth, screenHeight, color.RGBA{120, 120, 120, 255}, false)

	// 3. Draw Road Lines (Scrolling animation)
	lineColor := color.RGBA{255, 255, 255, 255}
	// Left lane divider
	for y := g.roadOffset - 40; y < screenHeight; y += 40 {
		vector.DrawFilledRect(screen, grassWidth+(roadWidth/3), y, 4, 20, lineColor, false)
	}
	// Right lane divider
	for y := g.roadOffset - 40; y < screenHeight; y += 40 {
		vector.DrawFilledRect(screen, grassWidth+(roadWidth/3)*2, y, 4, 20, lineColor, false)
	}

	// 4. Draw Enemies
	for _, enemy := range g.enemies {
		drawCar(screen, enemy)
	}

	// 5. Draw Player
	drawCar(screen, g.player)

	// 6. Draw UI Panel on the Right
	uiStartX := float32(screenWidth - uiWidth)
	vector.DrawFilledRect(screen, uiStartX, 0, uiWidth, screenHeight, color.Black, false)

	ebitenutil.DebugPrintAt(screen, "SCORE", int(uiStartX)+10, 50)
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("%d", g.score), int(uiStartX)+10, 70)

	ebitenutil.DebugPrintAt(screen, "LEVEL", int(uiStartX)+10, 120)
	ebitenutil.DebugPrintAt(screen, fmt.Sprintf("%d", g.level), int(uiStartX)+10, 140)

	if g.gameOver {
		ebitenutil.DebugPrintAt(screen, "CRASH!", int(uiStartX)+10, 200)
		ebitenutil.DebugPrintAt(screen, "Press\nENTER", int(uiStartX)+10, 240)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	game := &Game{}
	game.Reset() // Initialize the game state

	ebiten.SetWindowSize(screenWidth*2, screenHeight*2) // Scaled up 2x for visibility
	ebiten.SetWindowTitle("Endless Highway")

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
