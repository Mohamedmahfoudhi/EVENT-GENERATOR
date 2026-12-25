package xlsx

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"reflect"
	"strings"
	"testing"
)

func TestSheet(t *testing.T) {
	rows := [][]string{{"Name", "الاسم"}, {`=cmd|"x"!A1`, " <Amira> & é "}, {"", "+216 71 123 456"}}
	var file bytes.Buffer
	s, err := New(&file, true, 2)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		if err := s.Row(r...); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(file.Bytes()), int64(file.Len()))
	if err != nil {
		t.Fatal(err)
	}
	var sheet struct {
		Rows []struct {
			Cells []struct {
				Type string `xml:"t,attr"`
				Text string `xml:"is>t"`
			} `xml:"c"`
		} `xml:"sheetData>row"`
	}
	for _, f := range z.File {
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(r)
		if err := xml.Unmarshal(body, new(struct{ XMLName xml.Name })); err != nil {
			t.Errorf("%s: %v", f.Name, err)
		}
		if strings.HasSuffix(f.Name, "sheet1.xml") {
			if err := xml.Unmarshal(body, &sheet); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(body), `rightToLeft="1"`) || strings.Contains(string(body), "<f>") {
				t.Error("wrong direction, or a formula")
			}
		}
	}
	var got [][]string
	for _, r := range sheet.Rows {
		var row []string
		for _, c := range r.Cells {
			if c.Type != "inlineStr" {
				t.Errorf("a cell is not text: %q", c.Type)
			}
			row = append(row, c.Text)
		}
		got = append(got, row)
	}
	if !reflect.DeepEqual(got, rows) {
		t.Errorf("got %q", got)
	}
}
