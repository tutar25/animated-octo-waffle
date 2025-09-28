package main

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"math"
	"math/rand"
	"time"
)

type Ship struct{ X, Y, A, VX, VY float64 }
type Asteroid struct{ X, Y, R, VX, VY float64 }
type Bullet struct{ X, Y, VX, VY float64 }

var (
	ship    = Ship{320, 240, 0, 0, 0}
	asteroids []Asteroid
	bullets []Bullet
	score  int
)

type Game struct{}

func (g *Game) Update() error {
	if ebiten.IsKeyPressed(ebiten.KeyLeft) { ship.A -= 0.08 }
	if ebiten.IsKeyPressed(ebiten.KeyRight) { ship.A += 0.08 }
	if ebiten.IsKeyPressed(ebiten.KeyUp) {
		ship.VX += math.Cos(ship.A) * 0.3
		ship.VY += math.Sin(ship.A) * 0.3
	}
	ship.X += ship.VX; ship.Y += ship.VY
	ship.X = math.Mod(ship.X+640,640); ship.Y = math.Mod(ship.Y+480,480)
	if ebiten.IsKeyPressed(ebiten.KeySpace) && len(bullets)<5 {
		bullets = append(bullets, Bullet{ship.X, ship.Y, math.Cos(ship.A)*8, math.Sin(ship.A)*8})
	}
	for i:=0;i<len(bullets);i++ {
		bullets[i].X += bullets[i].VX; bullets[i].Y += bullets[i].VY
	}
	for i:=0;i<len(asteroids);i++ {
		asteroids[i].X += asteroids[i].VX; asteroids[i].Y += asteroids[i].VY
		asteroids[i].X = math.Mod(asteroids[i].X+640,640)
		asteroids[i].Y = math.Mod(asteroids[i].Y+480,480)
	}
	// Collision
	for bi:=0;bi<len(bullets);bi++ {
		for ai:=0;ai<len(asteroids);ai++ {
			dx:=bullets[bi].X-asteroids[ai].X; dy:=bullets[bi].Y-asteroids[ai].Y
			if dx*dx+dy*dy < asteroids[ai].R*asteroids[ai].R {
				asteroids = append(asteroids[:ai], asteroids[ai+1:]...)
				bullets = append(bullets[:bi], bullets[bi+1:]...)
				score+=10
				break
			}
		}
	}
	if rand.Float64()<0.02 && len(asteroids)<8 {
		a := Asteroid{
			X: rand.Float64()*640, Y: rand.Float64()*480,
			R: 30+rand.Float64()*20,
			VX: rand.Float64()*4-2, VY: rand.Float64()*4-2,
		}
		asteroids = append(asteroids, a)
	}
	return nil
}
func (g *Game) Draw(screen *ebiten.Image) {
	// Ship
	x := ship.X; y := ship.Y; a := ship.A
	ebitenutil.DrawLine(screen, x+math.Cos(a)*20, y+math.Sin(a)*20, x+math.Cos(a+2.5)*20, y+math.Sin(a+2.5)*20, ebitenutil.White)
	ebitenutil.DrawLine(screen, x+math.Cos(a)*20, y+math.Sin(a)*20, x+math.Cos(a-2.5)*20, y+math.Sin(a-2.5)*20, ebitenutil.White)
	ebitenutil.DrawLine(screen, x+math.Cos(a+2.5)*20, y+math.Sin(a+2.5)*20, x+math.Cos(a-2.5)*20, y+math.Sin(a-2.5)*20, ebitenutil.White)
	// Asteroids
	for _,a := range asteroids {
		ebitenutil.DrawCircle(screen, a.X, a.Y, a.R, ebitenutil.ColorM{1,1,1,1})
	}
	// Bullets
	for _,b := range bullets {
		ebitenutil.DrawRect(screen, b.X-2, b.Y-2, 4, 4, ebitenutil.White)
	}
	ebitenutil.DebugPrint(screen, "Score: "+strconv.Itoa(score))
}
func (g *Game) Layout(outw, outh int) (int,int) { return 640, 480 }

func main() {
	rand.Seed(time.Now().UnixNano())
	ebiten.SetWindowSize(640, 480)
	ebiten.SetWindowTitle("Asteroids Game")
	ebiten.RunGame(&Game{})
}