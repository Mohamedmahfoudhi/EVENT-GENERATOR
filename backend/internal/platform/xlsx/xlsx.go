// Package xlsx writes simple Excel files with one sheet of text. Unlike CSV, a cell is always text, so a
// name such as "=1+1" is never run as a formula, and Excel needs no settings for accents or separators.
package xlsx

import (
	"archive/zip"
	"bufio"
	"encoding/xml"
	"fmt"
	"io"
	"strings"
)

const header = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n"

var parts = []struct{ name, body string }{
	{"[Content_Types].xml", `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/></Types>`},
	{"_rels/.rels", `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`},
	{"xl/_rels/workbook.xml.rels", `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/></Relationships>`},
	{"xl/workbook.xml", `<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="1" sheetId="1" r:id="rId1"/></sheets></workbook>`},
}

// Sheet receives rows one by one, so a large export does not stay in memory.
type Sheet struct {
	zip *zip.Writer
	out *bufio.Writer
}

func New(w io.Writer, rightToLeft bool, columns int) (*Sheet, error) {
	z := zip.NewWriter(w)
	for _, p := range parts {
		f, err := z.Create(p.name)
		if err != nil {
			return nil, err
		}
		if _, err := io.WriteString(f, header+p.body); err != nil {
			return nil, err
		}
	}
	f, err := z.Create("xl/worksheets/sheet1.xml")
	if err != nil {
		return nil, err
	}
	s := &Sheet{zip: z, out: bufio.NewWriter(f)}
	view := ""
	if rightToLeft {
		view = ` rightToLeft="1"`
	}
	_, err = fmt.Fprintf(s.out, `%s<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetViews><sheetView%s workbookViewId="0"><pane ySplit="1" topLeftCell="A2" activePane="bottomLeft" state="frozen"/></sheetView></sheetViews><cols><col min="1" max="%d" width="24" customWidth="1"/></cols><sheetData>`,
		header, view, columns)
	return s, err
}

func (s *Sheet) Row(cells ...string) error {
	s.out.WriteString("<row>")
	for _, c := range cells {
		s.out.WriteString(`<c t="inlineStr"><is><t xml:space="preserve">`)
		if err := xml.EscapeText(s.out, []byte(strings.ToValidUTF8(c, ""))); err != nil {
			return err
		}
		s.out.WriteString("</t></is></c>")
	}
	_, err := s.out.WriteString("</row>") // bufio keeps the first error
	return err
}

func (s *Sheet) Close() error {
	if _, err := s.out.WriteString("</sheetData></worksheet>"); err != nil {
		return err
	}
	if err := s.out.Flush(); err != nil {
		return err
	}
	return s.zip.Close()
}
