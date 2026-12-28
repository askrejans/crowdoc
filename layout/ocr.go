package layout

import (
	"math"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/bidi"

	"github.com/askrejans/crowdoc/v2/ast"
)

// Photographed and scanned pages are rarely straight. OCR engines read
// tilted text well but report upright boxes, so on a page tilted by two
// degrees the end of one line sits level with the start of the next. The
// analysis relies on level lines; straighten turns the boxes back first.

// lineBoxes finds pages whose engine reports boxes as tall as the line for
// every word (Apple Vision, ML Kit) instead of boxes around the ink
// (Tesseract), and corrects the sizes estimated from them.
func lineBoxes(ws []*word) {
	// "sun" and "play" differ in height only when boxes follow the ink. Compare
	// neighbours, as headings and text differ as well.
	var ratios []float64
	for i, a := range ws {
		if a.em <= 0 || !measuredScript(a.text) || inkRatio(a.text) > 0.55 {
			continue
		}
		for _, k := range []int{i - 1, i + 1} {
			if k < 0 || k >= len(ws) {
				continue
			}
			b := ws[k]
			if b.em > 0 && measuredScript(b.text) && inkRatio(b.text) >= 0.72 && overlap(a.y0, a.y1, b.y0, b.y1) > 0.5*a.h() {
				ratios = append(ratios, a.h()/b.h())
			}
		}
	}
	if len(ratios) < 3 || median(ratios) < 0.88 {
		return
	}
	for _, w := range ws {
		w.flat = true
		if w.em > 0 {
			w.em = w.h() / lineBoxRatio
			w.size = w.em
		}
	}
}

// lineBoxRatio is the height of a line-high box relative to the font size.
const lineBoxRatio = 1.2

const (
	maxTilt     = 8 * math.Pi / 180
	minTilt     = 0.1 * math.Pi / 180
	minTiltWord = 12 // fewer words say too little about the tilt
)

// straighten removes the tilt of an OCR page and returns the angle found
// (radians, positive when lines fall to the right).
func straighten(ws []*word, images []*pageImage) float64 {
	a := tilt(ws)
	if a == 0 {
		return 0
	}
	sin, cos := math.Sincos(a)
	abs := math.Abs(sin)
	turn := func(x0, y0, x1, y1 *float64, w, h float64) {
		cx, cy := (*x0+*x1)/2, (*y0+*y1)/2
		nx, ny := cx*cos+cy*sin, cy*cos-cx*sin
		*x0, *x1, *y0, *y1 = nx-w/2, nx+w/2, ny-h/2, ny+h/2
	}
	for _, w := range ws {
		// The upright box around a tilted word is taller and wider than the
		// word: undo that, too, as heights tell the font size.
		bw, bh := w.w(), w.h()
		det := cos*cos - sin*sin
		tw, th := (bw*cos-bh*abs)/det, (bh*cos-bw*abs)/det
		tw, th = min(max(tw, 0.5*bw), bw), min(max(th, 0.4*bh), bh)
		if w.em > 0 {
			w.em *= th / bh
		}
		w.size *= th / bh
		turn(&w.x0, &w.y0, &w.x1, &w.y1, tw, th)
	}
	for _, im := range images {
		turn(&im.x0, &im.y0, &im.x1, &im.y1, im.x1-im.x0, im.y1-im.y0)
	}
	return a
}

// tilt estimates the common slope of the text lines by projection: at the
// right angle the baselines of all words collapse onto few levels.
func tilt(ws []*word) float64 {
	type point struct{ x, y, n float64 }
	var hs []float64
	for _, w := range ws {
		if w.em > 0 {
			hs = append(hs, w.h())
		}
	}
	if len(hs) < minTiltWord {
		return 0
	}
	h := median(hs)
	em := h / 0.72
	if ws[0].flat {
		em = h / lineBoxRatio
	}
	pts := make([]point, 0, len(hs))
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, w := range ws {
		// Text of very different size (headlines, noise) shifts the levels.
		if w.em <= 0 || w.h() > 2*h || w.h() < 0.4*h {
			continue
		}
		pts = append(pts, point{w.cx(), ocrLevel(w, em), math.Sqrt(float64(utf8.RuneCountInString(w.text)))})
		lo, hi = min(lo, w.x0), max(hi, w.x1)
	}
	if len(pts) < minTiltWord || hi-lo < 8*h {
		return 0
	}
	bin := 0.18 * em
	levels := map[int]float64{}
	score := func(a float64) float64 {
		clear(levels)
		t := math.Tan(a)
		for _, p := range pts {
			// Linear weights keep the score smooth between bins.
			v := (p.y - p.x*t) / bin
			k := math.Floor(v)
			levels[int(k)] += p.n * (1 - (v - k))
			levels[int(k)+1] += p.n * (v - k)
		}
		s := 0.0
		for _, n := range levels {
			s += n * n
		}
		return s
	}
	level := score(0)
	best, bestS := 0.0, level
	search := func(centre, reach, step float64) {
		for a := centre - reach; a <= centre+reach+step/2; a += step {
			if s := score(a); s > bestS {
				best, bestS = a, s
			}
		}
	}
	// One bin over the width of the text is the finest visible step.
	step := max(min(bin/(hi-lo), 0.01), 0.001)
	search(0, maxTilt, step)
	search(best, step, step/6)
	if math.Abs(best) < minTilt || bestS < 1.04*level {
		return 0
	}
	return best
}

// ---------------------------------------------------------------------------
// Right-to-left pages
// ---------------------------------------------------------------------------

type direction int8

const (
	neutral direction = iota
	leftToRight
	rightToLeft
)

// wordDirection is the direction of the first strong character.
func wordDirection(s string) direction {
	for _, r := range s {
		p, _ := bidi.LookupRune(r)
		switch p.Class() {
		case bidi.L:
			return leftToRight
		case bidi.R, bidi.AL:
			return rightToLeft
		}
	}
	return neutral
}

// mostlyRTL reports whether most words of s run right to left.
func mostlyRTL(s string) bool {
	n := 0
	for _, f := range strings.Fields(s) {
		switch wordDirection(f) {
		case rightToLeft:
			n++
		case leftToRight:
			n--
		}
	}
	return n > 0
}

// mirrorRTL flips a page set mostly in a right-to-left script, so that the
// analysis meets its lines, indents, list markers and columns in reading
// order, from low to high x. It reports whether it did.
func mirrorRTL(ws []*word, images []*pageImage, width float64) bool {
	n := [3]int{}
	for _, w := range ws {
		n[wordDirection(w.text)] += utf8.RuneCountInString(w.text)
	}
	if n[rightToLeft] <= n[leftToRight] {
		return false
	}
	for _, w := range ws {
		w.x0, w.x1 = width-w.x1, width-w.x0
	}
	for _, im := range images {
		im.x0, im.x1 = width-im.x1, width-im.x0
	}
	return true
}

// restoreLTR puts phrases in a left-to-right script back in their own order
// on a mirrored line: "iPhone 15 Pro" is read from the left even there.
// Numbers belong to the phrase they follow.
func (l *line) restoreLTR() {
	for i := 0; i < len(l.words); {
		if l.words[i].inOrder {
			i++
			continue
		}
		j, last := i, -1
		for ; j < len(l.words) && wordDirection(l.words[j].text) != rightToLeft; j++ {
			if wordDirection(l.words[j].text) == leftToRight {
				last = j
			}
		}
		if last < 0 {
			i = max(j, i+1)
			continue
		}
		// Mirrored, the phrase starts at its last left-to-right word;
		// punctuation before its trailing numbers stays outside.
		from := i
		for from < last && wordDirection(l.words[from].text) == neutral && !hasDigit(l.words[from].text) {
			from++
		}
		run := l.words[from : last+1]
		x0, x1 := run[0].x0, run[len(run)-1].x1
		for _, w := range run {
			w.x0, w.x1 = x0+x1-w.x1, x0+x1-w.x0
		}
		for a, b := 0, len(run)-1; a < b; a, b = a+1, b-1 {
			run[a], run[b] = run[b], run[a]
		}
		i = j
	}
}

func hasDigit(s string) bool { return strings.IndexFunc(s, unicode.IsDigit) >= 0 }

// mirrorAlign turns the column alignments found on mirrored pages back.
func mirrorAlign(blocks []ast.Block) {
	flip := func(a *ast.Align) {
		switch *a {
		case ast.AlignLeft:
			*a = ast.AlignRight
		case ast.AlignRight:
			*a = ast.AlignLeft
		}
	}
	ast.WalkBlocks(blocks, func(b ast.Block) bool {
		t, ok := b.(*ast.Table)
		if !ok {
			return true
		}
		for i := range t.Cols {
			flip(&t.Cols[i].Align)
		}
		for _, rows := range [][]ast.Row{t.Head, t.Body, t.Foot} {
			for _, r := range rows {
				for i := range r.Cells {
					flip(&r.Cells[i].Align)
				}
			}
		}
		return true
	})
}
