package main

import (
	"bufio"
	"flag"
	"fmt"
	"math"
	"math/rand"
	"os"
	"os/exec"
	"strings"
	"time"
)

var demoMode = flag.Int("demo", 0, "Run a specific demo (1-7) or 0 for interactive menu")
var maxFrames = flag.Int("frames", 50, "Max frames for demo mode")

const (
	Reset   = "\033[0m"
	Red     = "\033[31m"
	Green   = "\033[32m"
	Yellow  = "\033[33m"
	Blue    = "\033[34m"
	Magenta = "\033[35m"
	Cyan    = "\033[36m"
	White   = "\033[37m"
	Bold    = "\033[1m"
	BgBlack = "\033[40m"
)

var colors = []string{Red, Green, Yellow, Blue, Magenta, Cyan}

func main() {
	flag.Parse()
	rand.Seed(time.Now().UnixNano())
	clearScreen()

	// Demo mode - run a specific animation
	if *demoMode > 0 {
		switch *demoMode {
		case 1:
			matrixRainDemo()
		case 2:
			gameOfLifeDemo()
		case 3:
			spinningDonutDemo()
		case 4:
			fireworksDemo()
		case 5:
			bouncingDVDDemo()
		case 6:
			plasmaEffectDemo()
		case 7:
			randomArt()
		default:
			fmt.Println("Invalid demo number. Use 1-7.")
		}
		return
	}

	showMenu()
}

func clearScreen() {
	fmt.Print("\033[2J\033[H")
}

func hideCursor() {
	fmt.Print("\033[?25l")
}

func showCursor() {
	fmt.Print("\033[?25h")
}

func moveTo(x, y int) {
	fmt.Printf("\033[%d;%dH", y, x)
}

var banner = `
` + Cyan + Bold + `
   ╔═══════════════════════════════════════════════════════════════╗
   ║` + Yellow + `    ____  _                                             _ ` + Cyan + `   ║
   ║` + Yellow + `   |  _ \| | __ _ _   _  __ _ _ __ ___  _   _ _ __   __| |` + Cyan + `   ║
   ║` + Yellow + `   | |_) | |/ _` + "`" + ` | | | |/ _` + "`" + ` | '__/ _ \| | | | '_ \ / _` + "`" + ` |` + Cyan + `   ║
   ║` + Yellow + `   |  __/| | (_| | |_| | (_| | | | (_) | |_| | | | | (_| |` + Cyan + `   ║
   ║` + Yellow + `   |_|   |_|\__,_|\__, |\__, |_|  \___/ \__,_|_| |_|\__,_|` + Cyan + `   ║
   ║` + Yellow + `                  |___/ |___/                             ` + Cyan + `   ║
   ║` + Green + `           🎮 Claude's Terminal Playground 🎮              ` + Cyan + `   ║
   ╚═══════════════════════════════════════════════════════════════╝
` + Reset

func showMenu() {
	for {
		clearScreen()
		fmt.Println(banner)
		fmt.Println()
		fmt.Printf("   %s%s[1]%s %s🌧️  Matrix Rain%s\n", Bold, Green, Reset, White, Reset)
		fmt.Printf("   %s%s[2]%s %s🌍 Conway's Game of Life%s\n", Bold, Green, Reset, White, Reset)
		fmt.Printf("   %s%s[3]%s %s🍩 Spinning Donut%s\n", Bold, Green, Reset, White, Reset)
		fmt.Printf("   %s%s[4]%s %s🎆 Fireworks%s\n", Bold, Green, Reset, White, Reset)
		fmt.Printf("   %s%s[5]%s %s📺 Bouncing DVD Logo%s\n", Bold, Green, Reset, White, Reset)
		fmt.Printf("   %s%s[6]%s %s🌀 Plasma Effect%s\n", Bold, Green, Reset, White, Reset)
		fmt.Printf("   %s%s[7]%s %s🎲 Random ASCII Art%s\n", Bold, Green, Reset, White, Reset)
		fmt.Printf("   %s%s[Q]%s %s🚪 Quit%s\n", Bold, Red, Reset, White, Reset)
		fmt.Println()
		fmt.Printf("   %s%sSelect an option: %s", Bold, Cyan, Reset)

		reader := bufio.NewReader(os.Stdin)
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(strings.ToLower(input))

		switch input {
		case "1":
			matrixRain()
		case "2":
			gameOfLife()
		case "3":
			spinningDonut()
		case "4":
			fireworks()
		case "5":
			bouncingDVD()
		case "6":
			plasmaEffect()
		case "7":
			randomArt()
		case "q":
			clearScreen()
			fmt.Println(Cyan + Bold + "\n   Thanks for playing! 👋\n" + Reset)
			return
		}
	}
}

// Matrix Rain Effect
func matrixRain() {
	hideCursor()
	defer showCursor()
	clearScreen()

	width, height := 80, 24
	drops := make([]int, width)
	chars := "ｱｲｳｴｵｶｷｸｹｺｻｼｽｾｿﾀﾁﾂﾃﾄﾅﾆﾇﾈﾉﾊﾋﾌﾍﾎﾏﾐﾑﾒﾓﾔﾕﾖﾗﾘﾙﾚﾛﾜﾝ01234567890"
	charRunes := []rune(chars)

	for i := range drops {
		drops[i] = rand.Intn(height)
	}

	fmt.Print(BgBlack)
	for frame := 0; frame < 500; frame++ {
		for i := 0; i < width; i++ {
			y := drops[i]
			char := string(charRunes[rand.Intn(len(charRunes))])

			moveTo(i+1, y+1)
			fmt.Printf("%s%s%s%s", Bold, White, char, Reset)

			if y > 0 {
				moveTo(i+1, y)
				fmt.Printf("%s%s", Green, char)
			}
			if y > 1 {
				moveTo(i+1, y-1)
				fmt.Printf("%s%s", "\033[32;2m", char) // Dim green
			}

			drops[i]++
			if drops[i] > height+rand.Intn(10) {
				drops[i] = 0
			}
		}

		time.Sleep(50 * time.Millisecond)

		// Check for keypress (non-blocking)
		if checkKey() {
			break
		}
	}
	fmt.Print(Reset)
}

// Conway's Game of Life
func gameOfLife() {
	hideCursor()
	defer showCursor()
	clearScreen()

	width, height := 60, 20
	grid := make([][]bool, height)
	newGrid := make([][]bool, height)

	for i := range grid {
		grid[i] = make([]bool, width)
		newGrid[i] = make([]bool, width)
		for j := range grid[i] {
			grid[i][j] = rand.Float32() < 0.3
		}
	}

	for gen := 0; gen < 200; gen++ {
		moveTo(1, 1)
		fmt.Printf("%s╔════════════════════════════════════════════════════════════╗%s\n", Cyan, Reset)

		for y := 0; y < height; y++ {
			fmt.Printf("%s║%s", Cyan, Reset)
			for x := 0; x < width; x++ {
				if grid[y][x] {
					color := colors[rand.Intn(len(colors))]
					fmt.Printf("%s█%s", color, Reset)
				} else {
					fmt.Print(" ")
				}
			}
			fmt.Printf("%s║%s\n", Cyan, Reset)
		}

		fmt.Printf("%s╚════════════════════════════════════════════════════════════╝%s\n", Cyan, Reset)
		fmt.Printf("%sGeneration: %d%s | Press any key to exit", Yellow, gen, Reset)

		// Calculate next generation
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				neighbors := 0
				for dy := -1; dy <= 1; dy++ {
					for dx := -1; dx <= 1; dx++ {
						if dy == 0 && dx == 0 {
							continue
						}
						ny, nx := (y+dy+height)%height, (x+dx+width)%width
						if grid[ny][nx] {
							neighbors++
						}
					}
				}

				if grid[y][x] {
					newGrid[y][x] = neighbors == 2 || neighbors == 3
				} else {
					newGrid[y][x] = neighbors == 3
				}
			}
		}

		grid, newGrid = newGrid, grid
		time.Sleep(100 * time.Millisecond)

		if checkKey() {
			break
		}
	}
}

// Spinning Donut (based on donut.c by Andy Sloane)
func spinningDonut() {
	hideCursor()
	defer showCursor()
	clearScreen()

	A, B := 0.0, 0.0

	for frame := 0; frame < 1000; frame++ {
		z := make([]float64, 1760)
		b := make([]byte, 1760)
		for i := range b {
			b[i] = ' '
		}

		for j := 0.0; j < 6.28; j += 0.07 {
			for i := 0.0; i < 6.28; i += 0.02 {
				c := math.Sin(i)
				d := math.Cos(j)
				e := math.Sin(A)
				f := math.Sin(j)
				g := math.Cos(A)
				h := d + 2
				D := 1 / (c*h*e + f*g + 5)
				l := math.Cos(i)
				m := math.Cos(B)
				n := math.Sin(B)
				t := c*h*g - f*e

				x := int(40 + 30*D*(l*h*m-t*n))
				y := int(12 + 15*D*(l*h*n+t*m))
				o := x + 80*y
				N := int(8 * ((f*e-c*d*g)*m - c*d*e - f*g - l*d*n))

				if y > 0 && y < 22 && x > 0 && x < 80 && o >= 0 && o < 1760 && D > z[o] {
					z[o] = D
					chars := ".,-~:;=!*#$@"
					if N > 0 && N < 12 {
						b[o] = chars[N]
					} else {
						b[o] = '.'
					}
				}
			}
		}

		moveTo(1, 1)
		for k := 0; k < 1760; k++ {
			if k%80 == 0 {
				fmt.Println()
			} else {
				color := colors[k%len(colors)]
				fmt.Printf("%s%c%s", color, b[k], Reset)
			}
		}

		A += 0.04
		B += 0.02
		time.Sleep(30 * time.Millisecond)

		if checkKey() {
			break
		}
	}
}

// Fireworks
func fireworks() {
	hideCursor()
	defer showCursor()
	clearScreen()

	type Particle struct {
		x, y   float64
		vx, vy float64
		color  string
		life   int
	}

	particles := make([]Particle, 0)

	for frame := 0; frame < 300; frame++ {
		clearScreen()

		// Launch new firework occasionally
		if rand.Float32() < 0.1 {
			x := float64(rand.Intn(70) + 5)
			color := colors[rand.Intn(len(colors))]

			// Create explosion
			for i := 0; i < 30; i++ {
				angle := float64(i) * (2 * math.Pi / 30)
				speed := 0.5 + rand.Float64()*0.5
				particles = append(particles, Particle{
					x:     x,
					y:     5,
					vx:    math.Cos(angle) * speed,
					vy:    math.Sin(angle) * speed,
					color: color,
					life:  30 + rand.Intn(20),
				})
			}
		}

		// Update and draw particles
		newParticles := make([]Particle, 0)
		for _, p := range particles {
			if p.life > 0 {
				p.x += p.vx
				p.y += p.vy
				p.vy += 0.05 // gravity
				p.life--

				if p.x > 0 && p.x < 80 && p.y > 0 && p.y < 24 {
					moveTo(int(p.x), int(p.y))
					char := "*"
					if p.life < 10 {
						char = "."
					} else if p.life < 20 {
						char = "o"
					}
					fmt.Printf("%s%s%s", p.color, char, Reset)
				}

				newParticles = append(newParticles, p)
			}
		}
		particles = newParticles

		moveTo(1, 24)
		fmt.Printf("%s🎆 Fireworks! Press any key to exit 🎆%s", Yellow, Reset)

		time.Sleep(50 * time.Millisecond)

		if checkKey() {
			break
		}
	}
}

// Bouncing DVD Logo
func bouncingDVD() {
	hideCursor()
	defer showCursor()
	clearScreen()

	logo := []string{
		"╔═══════════╗",
		"║  D V D    ║",
		"║    VIDEO  ║",
		"╚═══════════╝",
	}

	x, y := 10.0, 5.0
	vx, vy := 0.5, 0.3
	colorIdx := 0
	width, height := 80, 24
	logoW, logoH := 13, 4

	cornerHits := 0

	for frame := 0; frame < 1000; frame++ {
		clearScreen()

		// Draw border
		for i := 0; i < width; i++ {
			moveTo(i+1, 1)
			fmt.Printf("%s─%s", Cyan, Reset)
			moveTo(i+1, height)
			fmt.Printf("%s─%s", Cyan, Reset)
		}
		for i := 0; i < height; i++ {
			moveTo(1, i+1)
			fmt.Printf("%s│%s", Cyan, Reset)
			moveTo(width, i+1)
			fmt.Printf("%s│%s", Cyan, Reset)
		}

		// Draw logo
		for i, line := range logo {
			moveTo(int(x), int(y)+i)
			fmt.Printf("%s%s%s%s", Bold, colors[colorIdx], line, Reset)
		}

		// Update position
		x += vx
		y += vy

		hitCorner := false
		if x <= 2 || x+float64(logoW) >= float64(width)-1 {
			vx = -vx
			colorIdx = (colorIdx + 1) % len(colors)
			if y <= 2 || y+float64(logoH) >= float64(height)-1 {
				hitCorner = true
				cornerHits++
			}
		}
		if y <= 2 || y+float64(logoH) >= float64(height)-1 {
			vy = -vy
			colorIdx = (colorIdx + 1) % len(colors)
		}

		moveTo(2, height)
		msg := fmt.Sprintf(" Corner hits: %d | Press any key to exit ", cornerHits)
		if hitCorner {
			fmt.Printf("%s%s🎉 CORNER HIT! 🎉%s", Bold, Yellow, Reset)
		} else {
			fmt.Printf("%s%s%s", Magenta, msg, Reset)
		}

		time.Sleep(30 * time.Millisecond)

		if checkKey() {
			break
		}
	}
}

// Plasma Effect
func plasmaEffect() {
	hideCursor()
	defer showCursor()

	width, height := 80, 24
	chars := " .:-=+*#%@"

	for t := 0.0; t < 100; t += 0.1 {
		moveTo(1, 1)

		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				// Plasma formula
				fx := float64(x) / float64(width) * 3
				fy := float64(y) / float64(height) * 3

				v1 := math.Sin(fx + t)
				v2 := math.Sin(fy + t/2)
				v3 := math.Sin(fx + fy + t)
				v4 := math.Sin(math.Sqrt(fx*fx+fy*fy) + t)

				v := (v1 + v2 + v3 + v4) / 4
				v = (v + 1) / 2 // Normalize to 0-1

				charIdx := int(v * float64(len(chars)-1))
				colorIdx := int(v*5) % len(colors)

				fmt.Printf("%s%c%s", colors[colorIdx], chars[charIdx], Reset)
			}
			fmt.Println()
		}

		fmt.Printf("%s🌀 Plasma Effect | Press any key to exit 🌀%s", Magenta, Reset)

		time.Sleep(50 * time.Millisecond)

		if checkKey() {
			break
		}
	}
}

// Random ASCII Art
func randomArt() {
	clearScreen()

	arts := []string{
		`
` + Cyan + `
         /\_/\
        ( o.o )
         > ^ <
        /|   |\
       (_|   |_)
` + Yellow + `
      "Meow! I'm a cat!"
` + Reset,

		`
` + Green + `
           ___
          /   \
     /\  | o o |  /\
    /  \_|  ^  |_/  \
   |     \___/      |
   |    ___   ___   |
    \__/   \_/   \__/
` + Yellow + `
      "Ribbit! Ribbit!"
` + Reset,

		`
` + Magenta + `
    .  *  .   . *       *    .        .        .   *   ..
 .    *        .   .  *     .     *      .  . *
        *   .    ╔═══════════╗    .  *     .    *
  .  *     .   . ║ SPACE! 🚀 ║  *   .   *  .  .   .
    .   *   .    ╚═══════════╝     *    .      *
  *    .    *  .    .   *    . *    .    *  .   . *
` + Reset,

		`
` + Red + `
    🔥🔥🔥🔥🔥🔥🔥🔥🔥🔥
    🔥                🔥
    🔥   THIS IS     🔥
    🔥    FINE!      🔥
    🔥   ☕ 🐕       🔥
    🔥                🔥
    🔥🔥🔥🔥🔥🔥🔥🔥🔥🔥
` + Reset,

		`
` + Blue + `
     ┌──────────────────────┐
     │  ╭─────────────────╮ │
     │  │  HELLO WORLD!   │ │
     │  │                 │ │
     │  │   Made with ♥   │ │
     │  │   by Claude     │ │
     │  ╰─────────────────╯ │
     └──┬────────────┬─────┘
        │  ████████  │
        └────────────┘
` + Reset,

		`
` + Yellow + `
         🌈 Rainbow Time! 🌈

` + Red + `    ███████████████████████
` + "\033[38;5;208m" + `   █████████████████████████
` + Yellow + `  ███████████████████████████
` + Green + ` █████████████████████████████
` + Blue + `  ███████████████████████████
` + Magenta + `   █████████████████████████
` + "\033[38;5;129m" + `    ███████████████████████
` + Reset,
	}

	art := arts[rand.Intn(len(arts))]
	fmt.Println(art)
	fmt.Println()
	fmt.Printf("%sPress Enter to return to menu...%s", Cyan, Reset)

	reader := bufio.NewReader(os.Stdin)
	reader.ReadString('\n')
}

// Non-blocking key check (simplified - uses stty)
func checkKey() bool {
	// Set terminal to raw mode temporarily
	exec.Command("stty", "-F", "/dev/tty", "cbreak", "min", "1").Run()
	exec.Command("stty", "-F", "/dev/tty", "-echo").Run()

	// Check if there's input available
	ch := make([]byte, 1)
	os.Stdin.SetReadDeadline(time.Now())
	_, err := os.Stdin.Read(ch)

	// Restore terminal
	exec.Command("stty", "-F", "/dev/tty", "echo").Run()
	exec.Command("stty", "-F", "/dev/tty", "icanon").Run()

	return err == nil && len(ch) > 0
}

// ============ DEMO VERSIONS (fixed frame count) ============

func matrixRainDemo() {
	hideCursor()
	defer showCursor()
	clearScreen()

	width, height := 80, 24
	drops := make([]int, width)
	chars := "ｱｲｳｴｵｶｷｸｹｺｻｼｽｾｿﾀﾁﾂﾃﾄﾅﾆﾇﾈﾉﾊﾋﾌﾍﾎﾏﾐﾑﾒﾓﾔﾕﾖﾗﾘﾙﾚﾛﾜﾝ01234567890"
	charRunes := []rune(chars)

	for i := range drops {
		drops[i] = rand.Intn(height)
	}

	fmt.Print(BgBlack)
	for frame := 0; frame < *maxFrames; frame++ {
		for i := 0; i < width; i++ {
			y := drops[i]
			char := string(charRunes[rand.Intn(len(charRunes))])

			moveTo(i+1, y+1)
			fmt.Printf("%s%s%s%s", Bold, White, char, Reset)

			if y > 0 {
				moveTo(i+1, y)
				fmt.Printf("%s%s", Green, char)
			}

			drops[i]++
			if drops[i] > height+rand.Intn(10) {
				drops[i] = 0
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	fmt.Print(Reset)
	showCursor()
	fmt.Println("\n\n🌧️  Matrix Rain Demo Complete!")
}

func gameOfLifeDemo() {
	hideCursor()
	defer showCursor()
	clearScreen()

	width, height := 60, 20
	grid := make([][]bool, height)
	newGrid := make([][]bool, height)

	for i := range grid {
		grid[i] = make([]bool, width)
		newGrid[i] = make([]bool, width)
		for j := range grid[i] {
			grid[i][j] = rand.Float32() < 0.3
		}
	}

	for gen := 0; gen < *maxFrames; gen++ {
		moveTo(1, 1)
		fmt.Printf("%s╔════════════════════════════════════════════════════════════╗%s\n", Cyan, Reset)

		for y := 0; y < height; y++ {
			fmt.Printf("%s║%s", Cyan, Reset)
			for x := 0; x < width; x++ {
				if grid[y][x] {
					color := colors[rand.Intn(len(colors))]
					fmt.Printf("%s█%s", color, Reset)
				} else {
					fmt.Print(" ")
				}
			}
			fmt.Printf("%s║%s\n", Cyan, Reset)
		}

		fmt.Printf("%s╚════════════════════════════════════════════════════════════╝%s\n", Cyan, Reset)
		fmt.Printf("%sGeneration: %d%s", Yellow, gen, Reset)

		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				neighbors := 0
				for dy := -1; dy <= 1; dy++ {
					for dx := -1; dx <= 1; dx++ {
						if dy == 0 && dx == 0 {
							continue
						}
						ny, nx := (y+dy+height)%height, (x+dx+width)%width
						if grid[ny][nx] {
							neighbors++
						}
					}
				}
				if grid[y][x] {
					newGrid[y][x] = neighbors == 2 || neighbors == 3
				} else {
					newGrid[y][x] = neighbors == 3
				}
			}
		}
		grid, newGrid = newGrid, grid
		time.Sleep(100 * time.Millisecond)
	}
	showCursor()
	fmt.Println("\n🌍 Game of Life Demo Complete!")
}

func spinningDonutDemo() {
	hideCursor()
	defer showCursor()
	clearScreen()

	A, B := 0.0, 0.0

	for frame := 0; frame < *maxFrames; frame++ {
		z := make([]float64, 1760)
		b := make([]byte, 1760)
		for i := range b {
			b[i] = ' '
		}

		for j := 0.0; j < 6.28; j += 0.07 {
			for i := 0.0; i < 6.28; i += 0.02 {
				c := math.Sin(i)
				d := math.Cos(j)
				e := math.Sin(A)
				f := math.Sin(j)
				g := math.Cos(A)
				h := d + 2
				D := 1 / (c*h*e + f*g + 5)
				l := math.Cos(i)
				m := math.Cos(B)
				n := math.Sin(B)
				t := c*h*g - f*e

				x := int(40 + 30*D*(l*h*m-t*n))
				y := int(12 + 15*D*(l*h*n+t*m))
				o := x + 80*y
				N := int(8 * ((f*e-c*d*g)*m - c*d*e - f*g - l*d*n))

				if y > 0 && y < 22 && x > 0 && x < 80 && o >= 0 && o < 1760 && D > z[o] {
					z[o] = D
					chars := ".,-~:;=!*#$@"
					if N > 0 && N < 12 {
						b[o] = chars[N]
					} else {
						b[o] = '.'
					}
				}
			}
		}

		moveTo(1, 1)
		for k := 0; k < 1760; k++ {
			if k%80 == 0 {
				fmt.Println()
			} else {
				color := colors[k%len(colors)]
				fmt.Printf("%s%c%s", color, b[k], Reset)
			}
		}

		A += 0.04
		B += 0.02
		time.Sleep(30 * time.Millisecond)
	}
	showCursor()
	fmt.Println("\n🍩 Spinning Donut Demo Complete!")
}

func fireworksDemo() {
	hideCursor()
	defer showCursor()
	clearScreen()

	type Particle struct {
		x, y   float64
		vx, vy float64
		color  string
		life   int
	}

	particles := make([]Particle, 0)

	for frame := 0; frame < *maxFrames; frame++ {
		clearScreen()

		if rand.Float32() < 0.15 {
			x := float64(rand.Intn(70) + 5)
			color := colors[rand.Intn(len(colors))]

			for i := 0; i < 30; i++ {
				angle := float64(i) * (2 * math.Pi / 30)
				speed := 0.5 + rand.Float64()*0.5
				particles = append(particles, Particle{
					x:     x,
					y:     5,
					vx:    math.Cos(angle) * speed,
					vy:    math.Sin(angle) * speed,
					color: color,
					life:  30 + rand.Intn(20),
				})
			}
		}

		newParticles := make([]Particle, 0)
		for _, p := range particles {
			if p.life > 0 {
				p.x += p.vx
				p.y += p.vy
				p.vy += 0.05
				p.life--

				if p.x > 0 && p.x < 80 && p.y > 0 && p.y < 24 {
					moveTo(int(p.x), int(p.y))
					char := "*"
					if p.life < 10 {
						char = "."
					} else if p.life < 20 {
						char = "o"
					}
					fmt.Printf("%s%s%s", p.color, char, Reset)
				}
				newParticles = append(newParticles, p)
			}
		}
		particles = newParticles

		moveTo(1, 24)
		fmt.Printf("%s🎆 Fireworks! Frame %d/%d 🎆%s", Yellow, frame+1, *maxFrames, Reset)

		time.Sleep(50 * time.Millisecond)
	}
	showCursor()
	fmt.Println("\n🎆 Fireworks Demo Complete!")
}

func bouncingDVDDemo() {
	hideCursor()
	defer showCursor()
	clearScreen()

	logo := []string{
		"╔═══════════╗",
		"║  D V D    ║",
		"║    VIDEO  ║",
		"╚═══════════╝",
	}

	x, y := 10.0, 5.0
	vx, vy := 0.5, 0.3
	colorIdx := 0
	width, height := 80, 24
	logoW, logoH := 13, 4
	cornerHits := 0

	for frame := 0; frame < *maxFrames; frame++ {
		clearScreen()

		for i := 0; i < width; i++ {
			moveTo(i+1, 1)
			fmt.Printf("%s─%s", Cyan, Reset)
			moveTo(i+1, height)
			fmt.Printf("%s─%s", Cyan, Reset)
		}
		for i := 0; i < height; i++ {
			moveTo(1, i+1)
			fmt.Printf("%s│%s", Cyan, Reset)
			moveTo(width, i+1)
			fmt.Printf("%s│%s", Cyan, Reset)
		}

		for i, line := range logo {
			moveTo(int(x), int(y)+i)
			fmt.Printf("%s%s%s%s", Bold, colors[colorIdx], line, Reset)
		}

		x += vx
		y += vy

		hitCorner := false
		if x <= 2 || x+float64(logoW) >= float64(width)-1 {
			vx = -vx
			colorIdx = (colorIdx + 1) % len(colors)
			if y <= 2 || y+float64(logoH) >= float64(height)-1 {
				hitCorner = true
				cornerHits++
			}
		}
		if y <= 2 || y+float64(logoH) >= float64(height)-1 {
			vy = -vy
			colorIdx = (colorIdx + 1) % len(colors)
		}

		moveTo(2, height)
		if hitCorner {
			fmt.Printf("%s%s🎉 CORNER HIT #%d! 🎉%s", Bold, Yellow, cornerHits, Reset)
		} else {
			fmt.Printf("%sCorner hits: %d | Frame %d/%d%s", Magenta, cornerHits, frame+1, *maxFrames, Reset)
		}

		time.Sleep(30 * time.Millisecond)
	}
	showCursor()
	fmt.Printf("\n📺 Bouncing DVD Demo Complete! Corner hits: %d\n", cornerHits)
}

func plasmaEffectDemo() {
	hideCursor()
	defer showCursor()

	width, height := 80, 24
	chars := " .:-=+*#%@"

	for frame := 0; frame < *maxFrames; frame++ {
		t := float64(frame) * 0.1
		moveTo(1, 1)

		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				fx := float64(x) / float64(width) * 3
				fy := float64(y) / float64(height) * 3

				v1 := math.Sin(fx + t)
				v2 := math.Sin(fy + t/2)
				v3 := math.Sin(fx + fy + t)
				v4 := math.Sin(math.Sqrt(fx*fx+fy*fy) + t)

				v := (v1 + v2 + v3 + v4) / 4
				v = (v + 1) / 2

				charIdx := int(v * float64(len(chars)-1))
				colorIdx := int(v*5) % len(colors)

				fmt.Printf("%s%c%s", colors[colorIdx], chars[charIdx], Reset)
			}
			fmt.Println()
		}

		fmt.Printf("%s🌀 Plasma Effect | Frame %d/%d 🌀%s", Magenta, frame+1, *maxFrames, Reset)
		time.Sleep(50 * time.Millisecond)
	}
	showCursor()
	fmt.Println("\n🌀 Plasma Effect Demo Complete!")
}
