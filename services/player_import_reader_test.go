package services

import (
	"archive/zip"
	"bytes"
	"fmt"
	"testing"
	"time"
)

func syntheticPlayerWorkbook(t *testing.T, formula bool) []byte {
	t.Helper()
	var body bytes.Buffer
	archive := zip.NewWriter(&body)
	serial := int(time.Date(2008, 1, 1, 0, 0, 0, 0, time.UTC).Sub(time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)).Hours() / 24)
	expression := ""
	if formula {
		expression = "<f>1+1</f>"
	}
	files := map[string]string{
		"xl/workbook.xml":            `<workbook xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="Players" r:id="rId1"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<Relationships><Relationship Id="rId1" Target="worksheets/sheet1.xml"/></Relationships>`,
		"xl/sharedStrings.xml":       `<sst><si><t>name</t></si><si><t>date_of_birth</t></si><si><t>Synthetic Player</t></si></sst>`,
		"xl/worksheets/sheet1.xml":   fmt.Sprintf(`<worksheet><sheetData><row><c r="A1" t="s"><v>0</v></c><c r="B1" t="s"><v>1</v></c></row><row><c r="A2" t="s"><v>2</v></c><c r="B2"><v>%d</v>%s</c></row></sheetData></worksheet>`, serial, expression),
	}
	for name, value := range files {
		stream, err := archive.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := stream.Write([]byte(value)); err != nil {
			t.Fatal(err)
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	return body.Bytes()
}

func TestPlayerImportReaders(t *testing.T) {
	rows, err := readPlayerImport("players.csv", []byte("\ufeffname,date_of_birth\n\"Synthetic, Player\",2008-01-01\n"))
	if err != nil || len(rows) != 2 || rows[1][0] != "Synthetic, Player" {
		t.Fatalf("CSV quoting or BOM failed: %v %+v", err, rows)
	}
	rows, err = readPlayerImport("players.xlsx", syntheticPlayerWorkbook(t, false))
	if err != nil || len(rows) != 2 || rows[1][0] != "Synthetic Player" || rows[1][1] != "2008-01-01" {
		t.Fatalf("XLSX date/shared text failed: %v %+v", err, rows)
	}
	if _, err := readPlayerImport("players.xlsx", syntheticPlayerWorkbook(t, true)); err == nil {
		t.Fatal("spreadsheet formula was accepted")
	}
	if _, err := readPlayerImport("players.xlsm", []byte("unsupported")); err == nil {
		t.Fatal("macro workbook extension accepted")
	}
	if _, err := readPlayerImport("players.xlsx", []byte("invalid archive")); err == nil {
		t.Fatal("invalid archive accepted")
	}
	var body bytes.Buffer
	archive := zip.NewWriter(&body)
	stream, err := archive.CreateRaw(&zip.FileHeader{Name: "oversized", Method: zip.Store, UncompressedSize64: 17 * 1024 * 1024})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = stream.Write([]byte("x"))
	_ = archive.Close()
	if _, err := readPlayerImport("oversized.xlsx", body.Bytes()); err == nil {
		t.Fatal("oversized expanded archive accepted")
	}
}
