package layout

import (
	"math"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// ocrLevel is the height at which a word sits on its line: the middle of its
// small letters. Box centres will not do, as "paper" reaches below the
// baseline and "field" above the small letters; levels of both agree.
func ocrLevel(w *word, em float64) float64 {
	if w.flat || !measuredScript(w.text) {
		return w.cy()
	}
	top, bottom := inkExtent(w.text)
	return w.cy() + (top-bottom)/2*em - 0.25*em
}

// measuredScript reports whether inkExtent knows the letters of s. For other
// scripts engines report boxes of varying height around the same centre.
func measuredScript(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) && !unicode.In(r, unicode.Latin, unicode.Greek, unicode.Cyrillic) {
			return false
		}
	}
	return true
}

// chain is a line growing to the right.
type chain struct {
	words  []*word
	levels []float64
	em     float64
}

func (c *chain) tail() *word { return c.words[len(c.words)-1] }

// level is where the line runs at its right end. Following the last words
// rather than the whole line keeps to lines of curled pages.
func (c *chain) level() float64 {
	n := len(c.levels)
	return median(c.levels[max(0, n-3):])
}

// buildOCRLines groups the words of a straightened OCR page into visual
// lines. Reported boxes differ in height from word to word and may even span
// two lines, so words are chained left to right by level, not by overlap.
func buildOCRLines(ws []*word, page int) []*line {
	if len(ws) == 0 {
		return nil
	}
	ems := make([]float64, 0, len(ws))
	for _, w := range ws {
		if w.em > 0 {
			ems = append(ems, w.em)
		}
	}
	body := median(ems)
	if body <= 0 {
		body = 10
	}
	emOf := func(w *word) float64 {
		if w.em <= 0 || !measuredScript(w.text) && w.em < 1.6*body {
			return body
		}
		return w.em
	}
	sort.SliceStable(ws, func(i, j int) bool { return ws[i].x0 < ws[j].x0 })
	ws, loose := splitLoose(ws)
	var chains []*chain
	place := func(w *word) {
		em := emOf(w)
		var best *chain
		bestCost := math.Inf(1)
		for _, c := range chains {
			t := c.tail()
			gap := w.x0 - t.x1
			unit := min(em, c.em)
			if em < 0.75*c.em && w.em > 0 {
				// A small word beside larger ones may be a raised mark.
				unit = c.em
			}
			off := math.Abs(ocrLevel(w, unit) - c.level())
			tol := 0.45
			switch {
			case gap < -0.5*min(w.w(), t.w()) && gap < -0.3*c.em:
				tol = 0.3 // boxes of one line may overlap; stacked ones differ in level
			case w.em <= 0:
				tol = 0.6 // punctuation sits high or low
			case gap > 3*c.em:
				tol = 0.3
			}
			if off > tol*unit {
				continue
			}
			if cost := 2*off/unit + 0.02*min(max(gap, 0)/unit, 20); cost < bestCost {
				best, bestCost = c, cost
			}
		}
		if best == nil {
			chains = append(chains, &chain{words: []*word{w}, levels: []float64{ocrLevel(w, em)}, em: em})
			return
		}
		best.words = append(best.words, w)
		if w.em > 0 {
			best.levels = append(best.levels, ocrLevel(w, best.em))
			var es []float64
			for _, x := range best.words {
				if x.em > 0 {
					es = append(es, emOf(x))
				}
			}
			best.em = median(es)
		}
	}
	for _, w := range ws {
		place(w)
	}
	chains = joinChains(chains)
	for _, w := range loose {
		if !fitLoose(w, chains) {
			place(w)
		}
	}
	lines := make([]*line, 0, len(chains))
	for _, c := range chains {
		sort.SliceStable(c.words, func(i, j int) bool { return c.words[i].x0 < c.words[j].x0 })
		l := &line{words: c.words, page: page, ocr: true}
		l.markScripts()
		if !measuredScript(l.text()) && (l.size < 1.6*body || l.crowded(chains)) {
			// Box heights of these scripts hardly tell sizes apart.
			for _, w := range l.words {
				w.size = body
			}
			l.recompute()
		}
		if l.words[0].flat && l.size > 0.7*body && l.size < 1.4*body && !titleLike(l) {
			// Line-high boxes vary by a quarter within a paragraph.
			for _, w := range l.words {
				w.size = body
			}
			l.recompute()
		}
		lines = append(lines, l)
	}
	sortLines(lines)
	return lines
}

// titleLike reports whether the words of a line could be a heading: a short
// line that neither ends like a sentence nor starts within one or as an item
// of a list.
func titleLike(l *line) bool {
	t := l.text()
	if len(l.words) > 10 || l.chars() > 60 || startsLower(t) || endsSentence(t) {
		return false
	}
	switch lastRune(t) {
	case ',', ';', ':', '-':
		return false
	}
	first, _ := utf8.DecodeRuneInString(t)
	return unicode.IsLetter(first)
}

// splitLoose sets aside words of unmeasured scripts whose boxes are much
// taller than usual. Engines that cannot place a word report the box of its
// line, or of two: where it stands is known then, but not how high.
func splitLoose(ws []*word) (firm, loose []*word) {
	var hs []float64
	for _, w := range ws {
		if w.em > 0 && !measuredScript(w.text) {
			hs = append(hs, w.h())
		}
	}
	if len(hs) == 0 {
		return ws, nil
	}
	limit := 1.4 * median(hs)
	for _, w := range ws {
		if w.h() > limit && !measuredScript(w.text) || w.em <= 0 && w.h() > limit {
			loose = append(loose, w)
		} else {
			firm = append(firm, w)
		}
	}
	return firm, loose
}

// fitLoose puts w into the line that runs through its box and leaves room
// for it, and gives it the height of that line.
func fitLoose(w *word, chains []*chain) bool {
	var best *chain
	at, bestCost := 0, math.Inf(1)
	for _, c := range chains {
		k := sort.Search(len(c.words), func(i int) bool { return c.words[i].x0 > w.x0 })
		// The level beside the word, and how far its neighbours are.
		var level, gap, covered float64
		switch {
		case k == 0:
			level, gap = c.words[0].cy(), c.words[0].x0-w.x1
		case k == len(c.words):
			level, gap = c.words[k-1].cy(), w.x0-c.words[k-1].x1
		default:
			a, b := c.words[k-1], c.words[k]
			level = a.cy() + (b.cy()-a.cy())*(w.cx()-a.cx())/max(b.cx()-a.cx(), 0.01)
			gap = min(w.x0-a.x1, b.x0-w.x1)
		}
		for _, x := range c.words[max(0, k-1):min(len(c.words), k+1)] {
			covered += overlap(w.x0, w.x1, x.x0, x.x1)
		}
		off := math.Abs(level - w.cy())
		if off > 0.5*w.h()+0.2*c.em || gap > 6*c.em {
			continue
		}
		if cost := off/c.em + 2*covered/max(w.w(), 0.01) + 0.1*max(gap, 0)/c.em; cost < bestCost {
			best, at, bestCost = c, k, cost
		}
	}
	if best == nil {
		return false
	}
	level := best.words[min(at, len(best.words)-1)].cy()
	h := min(w.h(), 0.9*best.em)
	w.y0, w.y1, w.em, w.size = level-h/2, level+h/2, best.em, best.em
	best.words = append(best.words[:at], append([]*word{w}, best.words[at:]...)...)
	return true
}

// joinChains reunites rows cut at a wide gap (a table on a curled page),
// where the level at one side says less about the other. Two pieces belong
// together when each is clearly the other's closest: lines of two columns
// that merely run side by side at other heights are not.
func joinChains(chains []*chain) []*chain {
	for {
		sort.SliceStable(chains, func(i, j int) bool { return chains[i].words[0].x0 < chains[j].words[0].x0 })
		off := func(a, b *chain) float64 {
			if b.words[0].x0 < a.tail().x1 {
				return math.Inf(1)
			}
			return math.Abs(a.level()-median(b.levels[:min(3, len(b.levels))])) / min(a.em, b.em)
		}
		// closest returns the best partner and how much better it is.
		closest := func(n int, dist func(int) float64) (int, bool) {
			best, d1, d2 := -1, math.Inf(1), math.Inf(1)
			for i := range n {
				if d := dist(i); d < d1 {
					best, d1, d2 = i, d, d1
				} else if d < d2 {
					d2 = d
				}
			}
			return best, d1 < 0.7 && d2 > 1.8*d1 && d2-d1 > 0.4
		}
		joined := false
		for i, a := range chains {
			j, ok := closest(len(chains), func(j int) float64 { return off(a, chains[j]) })
			if !ok {
				continue
			}
			b := chains[j]
			if k, ok := closest(len(chains), func(k int) float64 { return off(chains[k], b) }); !ok || k != i {
				continue
			}
			a.words, a.levels = append(a.words, b.words...), append(a.levels, b.levels...)
			chains = append(chains[:j], chains[j+1:]...)
			joined = true
			break
		}
		if !joined {
			return chains
		}
	}
}

// crowded reports whether the boxes of a line are taller than its distance
// to the next one allows, so that their height cannot be that of the text.
func (l *line) crowded(chains []*chain) bool {
	var hs, levels []float64
	for _, w := range l.words {
		hs = append(hs, w.h())
		levels = append(levels, w.cy())
	}
	h, level := median(hs), median(levels)
	for _, c := range chains {
		if c.words[0] == l.words[0] || overlap(l.x0, l.x1, c.words[0].x0, c.tail().x1) <= 0 {
			continue
		}
		if math.Abs(median(c.levels)-level) < 1.1*h {
			return true
		}
	}
	return false
}

// misreadBullets are what OCR engines make of a bullet.
const misreadBullets = "¢©®°»«•·*eoO0.,¤§"

// repairBullets restores list bullets read as another character: at least two
// lines in a row that start with such a character, standing apart from
// texts that start at the same place.
func repairBullets(f *flow) {
	mark := func(it flowItem) *line {
		l := it.l
		if l == nil || len(l.words) < 2 || len([]rune(l.words[0].text)) != 1 {
			return nil
		}
		a, b := l.words[0], l.words[1]
		r := firstRune(a.text)
		if !isBullet(a.text) && !strings.ContainsRune(misreadBullets, r) || b.x0-a.x1 < 0.6*l.size {
			return nil
		}
		return l
	}
	for i := 0; i < len(f.items); {
		first := mark(f.items[i])
		if first == nil {
			i++
			continue
		}
		group := []*line{first}
		j := i + 1
	scan:
		for skipped := 0; j < len(f.items); j++ {
			l := mark(f.items[j])
			switch {
			case l != nil && math.Abs(l.words[0].cx()-first.words[0].cx()) < 0.4*first.size && math.Abs(l.words[1].x0-first.words[1].x0) < 0.4*first.size:
				group = append(group, l)
				skipped = 0
				continue
			case f.items[j].l != nil && skipped < 4 && math.Abs(f.items[j].l.x0-first.words[1].x0) < 0.4*first.size:
				skipped++ // a further line of the item
				continue
			}
			break scan
		}
		if len(group) >= 2 {
			for _, l := range group {
				if !isBullet(l.words[0].text) {
					l.words[0].text = "•"
				}
			}
		}
		i = max(j, i+1)
	}
}
