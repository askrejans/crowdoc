package layout

import (
	"context"
	"math"
	"strings"
	"testing"

	"github.com/askrejans/crowdoc/v2/ast"
)

// tilted turns the page by deg degrees around its centre and reports upright
// boxes around the turned words, as OCR engines do.
func tilted(p Page, deg float64) Page {
	sin, cos := math.Sincos(deg * math.Pi / 180)
	runs := make([]Run, len(p.Runs))
	for i, r := range p.Runs {
		dx, dy := r.X+r.W/2-p.Width/2, r.Y+r.H/2-p.Height/2
		cx, cy := p.Width/2+dx*cos-dy*sin, p.Height/2+dx*sin+dy*cos
		w, h := r.W*cos+r.H*math.Abs(sin), r.W*math.Abs(sin)+r.H*cos
		r.X, r.Y, r.W, r.H = cx-w/2, cy-h/2, w, h
		runs[i] = r
	}
	p.Runs = runs
	return p
}

func reconstruct(t *testing.T, p Page) *ast.Document {
	t.Helper()
	doc, _ := Document(context.Background(), []Page{p}, Options{})
	return doc
}

func TestOCRTiltedPage(t *testing.T) {
	p := newOCRPage()
	p.line(72, 80, 22, "Field Survey")
	y := p.para(72, 540, 130, 11, 15, loremA+" "+loremB+" "+loremC)
	p.para(72, 540, y+12, 11, 15, loremC+" "+loremA)
	want := ast.Dump(reconstruct(t, p.Page).Blocks)
	for _, deg := range []float64{-5, -2.5, -0.7, 0.4, 1.5, 3, 5} {
		doc := reconstruct(t, tilted(p.Page, deg))
		if doc.Meta.Title != "Field Survey" {
			t.Errorf("%v°: title %q", deg, doc.Meta.Title)
		}
		if got := ast.Dump(doc.Blocks); got != want {
			t.Errorf("%v°: got\n%s\nwant\n%s", deg, got, want)
		}
	}
}

func TestStraightPageIsNotTurned(t *testing.T) {
	p := newOCRPage()
	p.jitter = 0.6
	p.para(72, 540, 130, 11, 15, loremA+" "+loremB+" "+loremC)
	if a := straighten(makeWords(p.Page), nil); math.Abs(a) > 0.15*math.Pi/180 {
		t.Errorf("a straight page was turned by %.2f°", a*180/math.Pi)
	}
}

// mirrored lays lines out from the right edge, first word rightmost.
func mirrored(lines [][]string) Page {
	p := Page{Width: 595, Height: 842}
	for i, words := range lines {
		x := 523.0
		for _, w := range words {
			ww := 6.5 * float64(len([]rune(w)))
			p.Runs = append(p.Runs, Run{Text: w, X: x - ww, Y: 100 + 20*float64(i), W: ww, H: 11})
			x -= ww + 4
		}
	}
	return p
}

func TestOCRRightToLeft(t *testing.T) {
	// "Galaxy Ultra 15" stands on the page in left-to-right order.
	p := mirrored([][]string{
		{"اشتريت", "هاتف", "15", "Ultra", "Galaxy", "من", "المتجر", "الكبير", "في", "وسط", "المدينة"},
		{"ثم", "عدت", "إلى", "البيت", "في", "المساء"},
	})
	if got := strings.Join(strings.Fields(ast.BlocksText(reconstruct(t, p).Blocks)), " "); !strings.Contains(got, "اشتريت هاتف Galaxy Ultra 15 من المتجر الكبير في وسط المدينة ثم عدت إلى البيت في المساء") {
		t.Errorf("wrong order: %s", got)
	}
}

func TestOCRTextWithoutCapitalsIsNoTitle(t *testing.T) {
	p := mirrored([][]string{{"تحدد", "رطوبة", "التربة", "سرعة", "النمو"}})
	q := mirrored([][]string{{"أجريت", "القياسات", "كل", "ساعة"}})
	for _, r := range q.Runs {
		r.Y += 40
		p.Runs = append(p.Runs, r)
	}
	doc := reconstruct(t, p)
	if got := ast.BlocksText(doc.Blocks); !strings.Contains(got, "تحدد رطوبة") {
		t.Errorf("the first line became the title %q", doc.Meta.Title)
	}
}

// Engines that cannot place a word report the box of its whole line.
func TestOCRLooseBoxes(t *testing.T) {
	p := Page{Width: 595, Height: 842}
	for row, text := range []string{"土壤湿度决定种子发芽的速度以及幼苗", "在春季的生长情况我们在十二块田地中", "每小时进行一次测量每次大雨之后都会"} {
		for i, r := range []rune(text) {
			run := Run{Text: string(r), X: 72 + 13*float64(i), Y: 100 + 20*float64(row), W: 11.5, H: 11}
			if (i+row)%4 == 2 {
				run.Y, run.H = run.Y-7, 25
			}
			p.Runs = append(p.Runs, run)
		}
	}
	got := ast.BlocksText(reconstruct(t, p).Blocks)
	if want := "土壤湿度决定种子发芽的速度以及幼苗在春季的生长情况我们在十二块田地中每小时进行一次测量每次大雨之后都会"; strings.ReplaceAll(strings.ReplaceAll(got, "\n", ""), " ", "") != want {
		t.Errorf("got %s", got)
	}
	if strings.Contains(strings.SplitN(got, "幼", 2)[0], " ") {
		t.Errorf("spaces between characters: %s", got)
	}
}

func TestOCRMisreadBullets(t *testing.T) {
	p := newOCRPage()
	y := p.para(72, 540, 100, 11, 15, loremA)
	for i, item := range []string{"¢ Four capacitive sensors", "« One data logger", "e Two metal probes"} {
		mark, text, _ := strings.Cut(item, " ")
		p.line(80, y+10+15*float64(i), 11, mark)
		p.line(98, y+10+15*float64(i), 11, text)
	}
	if got := ast.Dump(reconstruct(t, p.Page).Blocks); strings.Count(got, "Item") != 3 || strings.Contains(got, "¢") {
		t.Errorf("bullets not recognised:\n%s", got)
	}
}

// lineHigh gives every word the height of its line, as Apple Vision and
// ML Kit do, varying from line to line.
func lineHigh(p Page) Page {
	rows := map[int][]int{}
	for i, r := range p.Runs {
		k := int(math.Round((r.Y + r.H) / 5))
		rows[k] = append(rows[k], i)
	}
	runs := append([]Run(nil), p.Runs...)
	for k, idx := range rows {
		y0, y1 := math.Inf(1), math.Inf(-1)
		for _, i := range idx {
			y0, y1 = min(y0, p.Runs[i].Y), max(y1, p.Runs[i].Y+p.Runs[i].H)
		}
		pad := 0.12 * (y1 - y0) * float64(k%3)
		for _, i := range idx {
			runs[i].Y, runs[i].H = y0-pad/2, y1-y0+pad
		}
	}
	p.Runs = runs
	return p
}

func TestOCRLineHighBoxes(t *testing.T) {
	p := newOCRPage()
	y := p.para(72, 540, 100, 11, 15, loremA+" "+loremB+" "+loremC)
	for i, item := range []string{"• Four capacitive sensors", "• One data logger", "• Two metal probes"} {
		p.line(80, y+10+15*float64(i), 11, item)
	}
	y = p.para(72, 540, y+70, 11, 15, loremB+" "+loremA)
	for i, item := range []string{"1. Clean the probe", "2. Insert it slowly", "3. Wait ten seconds"} {
		p.line(80, y+10+15*float64(i), 11, item)
	}
	got := ast.Dump(reconstruct(t, lineHigh(p.Page)).Blocks)
	if strings.Contains(got, "Heading") || strings.Count(got, "Item") != 6 {
		t.Errorf("want two paragraphs and two lists of three items, got\n%s", got)
	}
}

// A run may be a whole line; right-to-left ones are in reading order.
func TestOCRWholeLineRightToLeft(t *testing.T) {
	const a, b = "اشتريت هاتف Galaxy Ultra 15 من المتجر الكبير", "ثم عدت إلى البيت في المساء مع أصدقائي القدامى"
	p := Page{Width: 595, Height: 842, Runs: []Run{
		{Text: a, X: 150, Y: 100, W: 373, H: 18},
		{Text: b, X: 150, Y: 122, W: 373, H: 18},
	}}
	if got := strings.Join(strings.Fields(ast.BlocksText(reconstruct(t, p).Blocks)), " "); got != a+" "+b {
		t.Errorf("got %s", got)
	}
}
