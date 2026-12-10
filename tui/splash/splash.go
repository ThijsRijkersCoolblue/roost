package splash

import (
	"fmt"
	"math"
	"os"
	"strings"
	"time"
)

var feather = []string{
	"...........KKK..",
	".........KKRRRK.",
	"........KRRDRRK.",
	".......KRRDBRRRK",
	"......KPRRBRDRK.",
	".....KPPRBRRRRK.",
	".....KWPPBPRRK..",
	"....KWWWBPPPK...",
	"....KWWGWWPK....",
	"...KSWGWWWWK....",
	"...KWGSWWWK.....",
	"..KLLGWWWK......",
	"..KLMLTWK.......",
	".KLMLLLK........",
	".KLMLK..........",
	"..KGK...........",
	"..KGK...........",
	".KGK............",
	".KK.............",
}

const (
	tealDarkest = "\x1b[38;5;23m"
	tealDark    = "\x1b[38;5;30m"
	tealGrey    = "\x1b[38;5;66m"
	teal        = "\x1b[38;5;37m"
	tealSoft    = "\x1b[38;5;73m"
	tealMist    = "\x1b[38;5;109m"
	tealBright  = "\x1b[38;5;80m"
	tealLight   = "\x1b[38;5;116m"
	tealPale    = "\x1b[38;5;152m"
)

var palette = map[byte]struct{ glyph, color string }{
	'K': {"##", tealDarkest},
	'R': {"%%", teal},
	'D': {"@@", tealDark},
	'P': {"++", tealBright},
	'B': {"//", tealGrey},
	'W': {"::", tealPale},
	'S': {"..", tealMist},
	'G': {"//", tealGrey},
	'L': {"**", tealSoft},
	'M': {"@@", tealDark},
	'T': {"..", tealLight},
}

const (
	maxSway  = 3
	duration = time.Second
	frameDur = 40 * time.Millisecond
)

func renderFeather(sway float64) string {
	var b strings.Builder
	h := len(feather)
	for r, row := range feather {
		weight := float64(h-1-r) / float64(h-1)
		offset := maxSway + int(math.Round(sway*weight))
		b.WriteString(strings.Repeat("  ", offset))
		for i := 0; i < len(row); i++ {
			p, ok := palette[row[i]]
			if !ok {
				b.WriteString("  ")
				continue
			}
			if p.color != "" {
				b.WriteString(p.color + p.glyph + "\x1b[0m")
			} else {
				b.WriteString(p.glyph)
			}
		}
		b.WriteString("\x1b[0m\x1b[K\n")
	}
	return b.String()
}

func Splash() {
	if fi, err := os.Stderr.Stat(); err != nil || fi.Mode()&os.ModeCharDevice == 0 {
		return
	}
	out := os.Stderr
	fmt.Fprint(out, "\x1b[?25l")
	defer fmt.Fprint(out, "\x1b[?25h")

	start := time.Now()
	for first := true; ; first = false {
		t := time.Since(start).Seconds() / duration.Seconds()
		if t >= 1 {
			break
		}
		if !first {
			fmt.Fprintf(out, "\x1b[%dA", len(feather))
		}
		sway := maxSway * (1 - t) * math.Sin(2*math.Pi*2*t)
		fmt.Fprint(out, renderFeather(sway))
		time.Sleep(frameDur)
	}
	fmt.Fprintf(out, "\x1b[%dA", len(feather))
	fmt.Fprint(out, renderFeather(0))
}
