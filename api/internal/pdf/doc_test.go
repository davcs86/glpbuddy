package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/davcs86/glpbuddy/api/internal/pdf/pdftest"
)

var made = time.Date(2026, 12, 16, 9, 30, 0, 0, time.UTC)

const footer = "Recorded by the person named above"

func bytesOf(t *testing.T, d *Doc) []byte {
	t.Helper()
	b, err := d.Bytes(1 << 20)
	if err != nil {
		t.Fatalf("Bytes: %v", err)
	}
	return b
}

func manyRows(n int) [][]string {
	rows := make([][]string, n)
	for i := range rows {
		rows[i] = []string{fmt.Sprintf("row %03d", i), "0.25 mg"}
	}
	return rows
}

func TestTextsInOrder(t *testing.T) {
	d := New(made, "glpbuddy record", footer)
	d.Header("Ana", "1 Sep 2026 to 30 Sep 2026", "Made 16 Dec 2026")
	d.Heading("Dose history")
	d.Paragraph("Every dose in the range.")
	d.Table([]Col{{"Date", 40}, {"Amount", 40}}, [][]string{{"3 Sep 2026", "0.25 mg"}, {"10 Sep 2026", "0.5 mg"}})
	pages := pdftest.PageTexts(t, bytesOf(t, d))
	want := []string{"Ana", "1 Sep 2026 to 30 Sep 2026", "Made 16 Dec 2026", "Dose history", "Every dose in the range.",
		"Date", "Amount", "3 Sep 2026", "0.25 mg", "10 Sep 2026", "0.5 mg", footer + " · Page 1 of 1"}
	if len(pages) != 1 || !slices.Equal(pages[0], want) {
		t.Fatalf("texts = %q, want %q", pages, want)
	}
}

func TestTableRepeatsItsHeaderOnNewPages(t *testing.T) {
	d := New(made, "t", footer)
	d.Table([]Col{{"Date", 40}, {"Amount", 40}}, manyRows(300))
	pages := pdftest.PageTexts(t, bytesOf(t, d))
	if len(pages) < 2 {
		t.Fatalf("pages = %d, want several", len(pages))
	}
	seen := 0
	for n, p := range pages {
		if !slices.Equal(p[:2], []string{"Date", "Amount"}) {
			t.Fatalf("page %d starts with %q, want the header row", n+1, p[:2])
		}
		for _, s := range p {
			if strings.HasPrefix(s, "row ") {
				seen++
			}
		}
	}
	if seen != 300 {
		t.Fatalf("rows printed = %d, want 300 once each", seen)
	}
}

func TestFooterOnEveryPage(t *testing.T) {
	d := New(made, "t", footer)
	d.Table([]Col{{"Date", 40}, {"Amount", 40}}, manyRows(300))
	pages := pdftest.PageTexts(t, bytesOf(t, d))
	if len(pages) < 3 {
		t.Fatalf("pages = %d, want at least 3", len(pages))
	}
	for n, p := range pages {
		if want := fmt.Sprintf("%s · Page %d of %d", footer, n+1, len(pages)); p[len(p)-1] != want {
			t.Fatalf("page %d ends with %q, want %q", n+1, p[len(p)-1], want)
		}
	}
}

func TestPdfStructure(t *testing.T) {
	d := New(made, "t", footer)
	d.Table([]Col{{"Date", 40}}, manyRows(200))
	b := bytesOf(t, d)
	if !bytes.HasPrefix(b, []byte("%PDF-1.")) || !bytes.HasSuffix(b, []byte("%%EOF\n")) {
		t.Fatalf("starts %q, ends %q", b[:8], b[len(b)-6:])
	}
	m := regexp.MustCompile(`startxref\n(\d+)\n%%EOF\n$`).FindSubmatch(b)
	if m == nil {
		t.Fatal("no startxref")
	}
	at, _ := strconv.Atoi(string(m[1]))
	if !bytes.HasPrefix(b[at:], []byte("xref\n")) {
		t.Fatalf("startxref %d does not point at xref", at)
	}
	entries := regexp.MustCompile(`(\d{10}) (\d{5}) ([nf]) \n`).FindAllSubmatch(b[at:], -1)
	if len(entries) < 2 {
		t.Fatalf("%d xref entries", len(entries))
	}
	for i, e := range entries {
		if string(e[3]) != "n" {
			continue
		}
		off, _ := strconv.Atoi(string(e[1]))
		if want := fmt.Sprintf("%d 0 obj", i); !bytes.HasPrefix(b[off:], []byte(want)) {
			t.Errorf("xref entry %d offset %d does not start %q", i, off, want)
		}
	}
	pages := len(pdftest.PageTexts(t, b))
	count := regexp.MustCompile(`/Count (\d+)`).FindSubmatch(b)
	if count == nil || string(count[1]) != strconv.Itoa(pages) {
		t.Fatalf("/Count = %s, pages read = %d", count, pages)
	}
}

func TestDeterministic(t *testing.T) {
	build := func(at time.Time) []byte {
		d := New(at, "glpbuddy record", footer)
		d.Header("Ana", "range")
		d.Table([]Col{{"Date", 40}, {"Amount", 40}}, manyRows(120))
		d.Chart(Chart{Title: "c", XMax: 1, YMax: 1, Series: []Series{{Label: "s", Points: []Point{{0, 0}, {1, 1}}}}})
		return bytesOf(t, d)
	}
	a, b := build(made), build(made)
	if !bytes.Equal(a, b) {
		t.Fatal("same input gave different bytes")
	}
	c := build(made.Add(26*time.Hour + 3*time.Minute))
	if bytes.Equal(a, c) {
		t.Fatal("another instant gave the same bytes")
	}
	if !bytes.Contains(a, []byte("/CreationDate (D:20261216093000)")) {
		t.Fatal("creation date is not the given instant")
	}
	dates := regexp.MustCompile(`/(CreationDate|ModDate) \(D:\d{14}\)`)
	mask := func(p []byte) []byte { return dates.ReplaceAll(p, []byte("/$1 (D:0)")) }
	if !bytes.Equal(mask(a), mask(c)) {
		t.Fatal("another instant changed more than the dates")
	}
	if bytes.Contains(a[:bytes.Index(a, []byte("/Type /Font"))], []byte("/Filter")) {
		t.Fatal("a page stream is compressed")
	}
}

func TestBytesCap(t *testing.T) {
	d := New(made, "t", footer)
	d.Table([]Col{{"Date", 40}, {"Amount", 40}}, manyRows(300))
	b, err := d.Bytes(1000)
	if !errors.Is(err, ErrTooLarge) || b != nil {
		t.Fatalf("Bytes(1000) = %d bytes, %v; want ErrTooLarge", len(b), err)
	}
}

func TestAFailureIsKeptForBytes(t *testing.T) {
	d := New(made, "t", footer)
	d.Chart(Chart{Title: "empty range", XMin: 1, XMax: 1, YMax: 1})
	d.Paragraph("later calls do nothing")
	if _, err := d.Bytes(1 << 20); err == nil || errors.Is(err, ErrTooLarge) {
		t.Fatalf("Bytes after a bad chart = %v, want its failure", err)
	}
}

func TestPdfPrintsAnyText(t *testing.T) {
	d := New(made, "t", footer)
	d.Header("Zoë 王 😀")
	d.Table([]Col{{"Effect", 60}}, [][]string{{"Тошнота"}})
	d.Paragraph("a\x07b")
	pages := pdftest.PageTexts(t, bytesOf(t, d))
	want := []string{"Zoë ? ?", "Effect", "Тошнота", "a?b", footer + " · Page 1 of 1"}
	if len(pages) != 1 || !slices.Equal(pages[0], want) {
		t.Fatalf("texts = %q, want %q", pages, want)
	}
}

func TestEverythingIsInsideUSLetter(t *testing.T) {
	d := New(made, "t", footer)
	d.Table([]Col{{"Date", 40}}, manyRows(200))
	d.Chart(sampleChart())
	b := bytesOf(t, d)
	if !regexp.MustCompile(`/MediaBox \[0 0 595\.28 841\.89\]`).Match(b) {
		t.Fatal("pages are not A4")
	}
	lowest := (pageHeightMM - usableHeightMM) * 72 / 25.4
	ops := regexp.MustCompile(`([-\d.]+) ([-\d.]+) (?:Td|m|l)\b`).FindAllSubmatch(b, -1)
	if len(ops) < 100 {
		t.Fatalf("%d positioned operators found", len(ops))
	}
	for _, m := range ops {
		if y, _ := strconv.ParseFloat(string(m[2]), 64); y < lowest-0.01 {
			t.Fatalf("%s lies below the top %.1f mm", m[0], usableHeightMM)
		}
	}
}
