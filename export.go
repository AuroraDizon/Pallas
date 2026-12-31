package main

// Notes as files in Documents\Pallas: text, Word or PDF, one at a time or many at once.

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"
)

type exported struct {
	Title, Text string
	Who         []string // the names that stand before what each speaker says
}

//go:embed print/literata.ttf
var printFont []byte

//go:embed print/literata-bold.ttf
var printBold []byte

//go:embed print/night.jpg
var printNight []byte // behind the pages of a dark PDF

var badName = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f]+`)
var reserved = regexp.MustCompile(`(?i)^(con|prn|aux|nul|com\d|lpt\d)(\.|$)`)

// save writes one file into the folder, beside an older one rather than over it.
func cleanName(title string) string {
	name := strings.Trim(badName.ReplaceAllString(title, " "), " .")
	if r := []rune(name); len(r) > 80 {
		name = strings.TrimSpace(string(r[:80]))
	}
	if name == "" || reserved.MatchString(name) {
		name = strings.TrimSpace("Dictation " + name)
	}
	return name
}

func save(folder, title, kind string, dark bool, l []exported) (string, error) {
	var b []byte
	var err error
	switch kind {
	case "txt":
		b = asText(l)
	case "docx":
		b, err = asWord(l)
	case "pdf":
		b, err = asPDF(title, dark, l)
	default:
		err = errors.New("unknown kind of file")
	}
	if err != nil {
		return "", err
	}
	name := cleanName(title)
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return "", err
	}
	for i := 1; ; i++ {
		at := filepath.Join(folder, name+"."+kind)
		if i > 1 {
			at = filepath.Join(folder, fmt.Sprintf("%s (%d).%s", name, i, kind))
		}
		f, err := os.OpenFile(at, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if os.IsExist(err) {
			if old, e := os.ReadFile(at); e == nil && bytes.Equal(old, b) {
				return at, nil
			}
			continue
		}
		if err != nil {
			return "", err
		}
		_, err = f.Write(b)
		if e := f.Close(); err == nil {
			err = e
		}
		return at, err
	}
}

// export writes several notes at once: each its own file in a new folder, or all in a single file.
func (n notes) export(l []exported, kind string, one, dark bool) (string, error) {
	if len(l) == 1 {
		return save(n.docs, l[0].Title, kind, dark, l)
	}
	name := "Pallas export " + time.Now().Format("2006-01-02 15.04")
	if one {
		return save(n.docs, name, kind, dark, l)
	}
	if err := os.MkdirAll(n.docs, 0o755); err != nil {
		return "", err
	}
	at := filepath.Join(n.docs, name)
	for i := 2; ; i++ {
		err := os.Mkdir(at, 0o755)
		if err == nil {
			break
		}
		if !os.IsExist(err) {
			return "", err
		}
		at = filepath.Join(n.docs, fmt.Sprintf("%s (%d)", name, i))
	}
	for _, v := range l {
		if _, err := save(at, v.Title, kind, dark, []exported{v}); err != nil {
			return at, err
		}
	}
	return at, nil
}

func asText(l []exported) []byte {
	if len(l) == 1 {
		return []byte(strings.ReplaceAll(strings.TrimSpace(l[0].Text)+"\n", "\n", "\r\n"))
	}
	var b strings.Builder
	for i, v := range l {
		if i > 0 {
			b.WriteString("\n\n\n")
		}
		b.WriteString(v.Title + "\n" + strings.Repeat("-", min(len([]rune(v.Title)), 60)) + "\n\n" + strings.TrimSpace(v.Text) + "\n")
	}
	return []byte(strings.ReplaceAll(b.String(), "\n", "\r\n"))
}

type paragraph struct {
	who   string   // set in bold
	lines []string // of one paragraph
}

func (v exported) parts() (out []paragraph) {
	for _, p := range regexp.MustCompile(`\n[ \t]*\n\s*`).Split(strings.TrimSpace(v.Text), -1) {
		var q paragraph
		for _, w := range v.Who {
			if w != "" && strings.HasPrefix(p, w+": ") {
				q.who, p = w+":", p[len(w)+1:]
				break
			}
		}
		if q.lines = strings.Split(p, "\n"); p != "" {
			out = append(out, q)
		}
	}
	return
}

func esc(s string) string {
	var b bytes.Buffer
	xml.EscapeText(&b, []byte(s)) // also replaces what XML can't hold
	return b.String()
}

func asWord(l []exported) ([]byte, error) {
	run := func(s, how string) string {
		return `<w:r>` + how + `<w:t xml:space="preserve">` + esc(s) + `</w:t></w:r>`
	}
	var d strings.Builder
	for i, v := range l {
		page := ""
		if i > 0 {
			page = "<w:pageBreakBefore/>"
		}
		d.WriteString(`<w:p><w:pPr><w:pStyle w:val="Heading1"/>` + page + `</w:pPr>` + run(v.Title, "") + `</w:p>`)
		for _, p := range v.parts() {
			d.WriteString(`<w:p>`)
			if p.who != "" {
				d.WriteString(run(p.who, "<w:rPr><w:b/></w:rPr>"))
			}
			for k, s := range p.lines {
				if k > 0 {
					d.WriteString(`<w:r><w:br/></w:r>`)
				}
				d.WriteString(run(s, ""))
			}
			d.WriteString(`</w:p>`)
		}
	}
	const head = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n"
	const w = ` xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"`
	files := [][2]string{
		{"[Content_Types].xml", head + `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/><Override PartName="/word/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml"/></Types>`},
		{"_rels/.rels", head + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/></Relationships>`},
		{"word/_rels/document.xml.rels", head + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/></Relationships>`},
		{"word/styles.xml", head + `<w:styles` + w + `><w:docDefaults><w:rPrDefault><w:rPr><w:rFonts w:ascii="Georgia" w:hAnsi="Georgia" w:cs="Georgia" w:eastAsia="Georgia"/><w:sz w:val="23"/><w:szCs w:val="23"/><w:lang w:val="en-US"/></w:rPr></w:rPrDefault><w:pPrDefault><w:pPr><w:spacing w:after="180" w:line="324" w:lineRule="auto"/></w:pPr></w:pPrDefault></w:docDefaults><w:style w:type="paragraph" w:default="1" w:styleId="Normal"><w:name w:val="Normal"/></w:style><w:style w:type="paragraph" w:styleId="Heading1"><w:name w:val="heading 1"/><w:basedOn w:val="Normal"/><w:next w:val="Normal"/><w:pPr><w:keepNext/><w:spacing w:before="0" w:after="280" w:line="264" w:lineRule="auto"/><w:outlineLvl w:val="0"/></w:pPr><w:rPr><w:b/><w:sz w:val="38"/><w:szCs w:val="38"/></w:rPr></w:style></w:styles>`},
		{"word/document.xml", head + `<w:document` + w + `><w:body>` + d.String() + `<w:sectPr><w:pgSz w:w="12240" w:h="15840"/><w:pgMar w:top="1440" w:right="1440" w:bottom="1440" w:left="1440" w:header="720" w:footer="720" w:gutter="0"/></w:sectPr></w:body></w:document>`},
	}
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for _, f := range files {
		o, err := z.Create(f[0])
		if err != nil {
			return nil, err
		}
		o.Write([]byte(f[1]))
	}
	err := z.Close()
	return b.Bytes(), err
}

func asPDF(title string, dark bool, l []exported) (out []byte, err error) {
	defer func() { // the library gives up loudly on a damaged font
		if r := recover(); r != nil {
			out, err = nil, fmt.Errorf("the PDF couldn't be made (%v)", r)
		}
	}()
	p := fpdf.New("P", "pt", "Letter", "")
	p.SetCreationDate(time.Unix(0, 0)) // the same text gives the same file
	p.SetModificationDate(time.Unix(0, 0))
	p.SetCatalogSort(true)
	p.SetTitle(title, true)
	p.SetCreator("Pallas "+appVersion, true)
	regular, bold := printFont, printBold
	if !covered(l) { // letters Literata doesn't have: Windows' own font has many more
		if f, e := os.ReadFile(filepath.Join(os.Getenv("SystemRoot"), "Fonts", "segoeui.ttf")); e == nil {
			regular, bold = f, f
			if f, e := os.ReadFile(filepath.Join(os.Getenv("SystemRoot"), "Fonts", "segoeuib.ttf")); e == nil {
				bold = f
			}
		}
	}
	p.AddUTF8FontFromBytes("text", "", regular)
	p.AddUTF8FontFromBytes("text", "B", bold)
	p.SetMargins(76, 72, 76)
	p.SetAutoPageBreak(true, 76)
	ink, names, faint := [3]int{20, 24, 30}, [3]int{20, 24, 30}, [3]int{130, 130, 130}
	if dark {
		ink, names, faint = [3]int{238, 244, 251}, [3]int{255, 214, 153}, [3]int{160, 174, 192}
		o := fpdf.ImageOptions{ImageType: "JPG"}
		p.RegisterImageOptionsReader("night", o, bytes.NewReader(printNight))
		p.SetHeaderFunc(func() { // before anything else on every page
			w, h := p.GetPageSize()
			p.ImageOptions("night", 0, 0, w, h, false, o, 0, "")
		})
	}
	color := func(c [3]int) { p.SetTextColor(c[0], c[1], c[2]) }
	p.SetFooterFunc(func() {
		p.SetY(-48)
		p.SetFont("text", "", 9)
		color(faint)
		p.CellFormat(0, 12, fmt.Sprint(p.PageNo()), "", 0, "C", false, 0, "")
	})
	flat := func(s string) string {
		return strings.Map(func(r rune) rune {
			if r > 0xffff || r < ' ' {
				return -1 // the library can't write these
			}
			return r
		}, strings.ReplaceAll(s, "\t", "    "))
	}
	for _, v := range l {
		p.AddPage()
		p.Bookmark(flat(v.Title), 0, -1)
		color(ink)
		p.SetFont("text", "B", 20)
		p.MultiCell(0, 27, flat(v.Title), "", "L", false)
		p.Ln(14)
		for _, q := range v.parts() {
			if q.who != "" {
				p.SetFont("text", "B", 11.5)
				color(names)
				p.Write(18.5, flat(q.who))
				color(ink)
			}
			p.SetFont("text", "", 11.5)
			for _, s := range q.lines {
				p.Write(18.5, flat(s))
				p.Ln(18.5)
			}
			p.Ln(9)
		}
	}
	var b bytes.Buffer
	err = p.Output(&b)
	return b.Bytes(), err
}

// covered tells whether Literata, as it is kept here, has all the letters.
func covered(l []exported) bool {
	for _, v := range l {
		for _, r := range v.Title + v.Text {
			if r >= 0x250 && (r < 0x370 || r >= 0x530) && (r < 0x2000 || r >= 0x2200) && r <= 0xffff {
				return false
			}
		}
	}
	return true
}
