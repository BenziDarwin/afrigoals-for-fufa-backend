package services

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"path"
	"strconv"
	"strings"
	"time"
)

const importMaxRows = 500
const importMaxBytes = 2 * 1024 * 1024

// Imports read values only: formulas, macros, external relationships and large
// archives are rejected. No spreadsheet expressions or remote links execute.
func readPlayerImport(filename string, body []byte) ([][]string, error) {
	if len(body) == 0 || len(body) > importMaxBytes {
		return nil, errors.New("Choose a non-empty CSV or XLSX file no larger than 2 MB")
	}
	switch strings.ToLower(path.Ext(filename)) {
	case ".csv":
		reader := csv.NewReader(strings.NewReader(strings.TrimPrefix(string(body), "\ufeff")))
		reader.FieldsPerRecord = -1
		rows := [][]string{}
		for {
			row, err := reader.Read()
			if err == io.EOF {
				break
			}
			if err != nil {
				return nil, errors.New("The CSV file could not be parsed")
			}
			rows = append(rows, row)
			if len(rows) > importMaxRows+1 {
				return nil, errors.New("Import at most 500 players at a time")
			}
		}
		return rows, nil
	case ".xlsx":
		return readPlayerXLSX(body)
	default:
		return nil, errors.New("Choose a CSV or XLSX file")
	}
}

type sheetText struct {
	Text string `xml:"t"`
	Runs []struct {
		Text string `xml:"t"`
	} `xml:"r"`
}

func (t sheetText) value() string {
	value := t.Text
	for _, run := range t.Runs {
		value += run.Text
	}
	return value
}

func readPlayerXLSX(body []byte) ([][]string, error) {
	archive, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		return nil, errors.New("Invalid XLSX archive")
	}
	if len(archive.File) > 128 {
		return nil, errors.New("The workbook has too many embedded objects")
	}
	files := map[string]*zip.File{}
	var total uint64
	for _, file := range archive.File {
		if file.UncompressedSize64 > 16*1024*1024 {
			return nil, errors.New("The expanded workbook is too large")
		}
		total += file.UncompressedSize64
		if total > 16*1024*1024 {
			return nil, errors.New("The expanded workbook is too large")
		}
		if strings.Contains(strings.ToLower(file.Name), "vbaproject") {
			return nil, errors.New("Macro workbooks are not accepted")
		}
		files[file.Name] = file
	}
	readXML := func(name string, destination any) error {
		file, ok := files[name]
		if !ok {
			return fmt.Errorf("Workbook component %s is missing", name)
		}
		stream, err := file.Open()
		if err != nil {
			return err
		}
		defer stream.Close()
		return xml.NewDecoder(io.LimitReader(stream, 16*1024*1024)).Decode(destination)
	}
	var workbook struct {
		Properties struct {
			Date1904 string `xml:"date1904,attr"`
		} `xml:"workbookPr"`
		Sheets []struct {
			ID string `xml:"id,attr"`
		} `xml:"sheets>sheet"`
	}
	if err := readXML("xl/workbook.xml", &workbook); err != nil || len(workbook.Sheets) == 0 {
		return nil, errors.New("The workbook has no readable worksheets")
	}
	var relationships struct {
		Items []struct {
			ID     string `xml:"Id,attr"`
			Target string `xml:"Target,attr"`
			Mode   string `xml:"TargetMode,attr"`
		} `xml:"Relationship"`
	}
	if err := readXML("xl/_rels/workbook.xml.rels", &relationships); err != nil {
		return nil, errors.New("Workbook relationships are invalid")
	}
	sheetPath := ""
	for _, relation := range relationships.Items {
		if relation.Mode == "External" {
			return nil, errors.New("External workbook relationships are not accepted")
		}
		if relation.ID == workbook.Sheets[0].ID {
			if strings.HasPrefix(relation.Target, "/") {
				sheetPath = strings.TrimPrefix(path.Clean(relation.Target), "/")
			} else {
				sheetPath = path.Join("xl", relation.Target)
			}
		}
	}
	if !strings.HasPrefix(sheetPath, "xl/worksheets/") {
		return nil, errors.New("Invalid worksheet relationship")
	}
	shared := []sheetText{}
	if _, ok := files["xl/sharedStrings.xml"]; ok {
		var stringsFile struct {
			Items []sheetText `xml:"si"`
		}
		if err := readXML("xl/sharedStrings.xml", &stringsFile); err != nil {
			return nil, errors.New("Workbook text is invalid")
		}
		shared = stringsFile.Items
		if len(shared) > 20000 {
			return nil, errors.New("The workbook contains too much shared text")
		}
	}
	var sheet struct {
		Rows []struct {
			Cells []struct {
				Reference string    `xml:"r,attr"`
				Type      string    `xml:"t,attr"`
				Value     string    `xml:"v"`
				Formula   *string   `xml:"f"`
				Inline    sheetText `xml:"is"`
			} `xml:"c"`
		} `xml:"sheetData>row"`
	}
	if err := readXML(sheetPath, &sheet); err != nil {
		return nil, errors.New("The worksheet could not be read")
	}
	if len(sheet.Rows) > importMaxRows+1 {
		return nil, errors.New("Import at most 500 players at a time")
	}
	rows := [][]string{}
	dateColumn := -1
	for rowIndex, row := range sheet.Rows {
		values := []string{}
		for sequential, cell := range row.Cells {
			if cell.Formula != nil {
				return nil, errors.New("Replace spreadsheet formulas with values before importing")
			}
			column := sequential
			if cell.Reference != "" {
				column = 0
				for _, letter := range cell.Reference {
					if letter < 'A' || letter > 'Z' {
						break
					}
					column = column*26 + int(letter-'A'+1)
				}
				column--
			}
			if column < 0 || column >= 20 {
				return nil, errors.New("The worksheet contains unsupported columns")
			}
			for len(values) <= column {
				values = append(values, "")
			}
			value := cell.Value
			switch cell.Type {
			case "s":
				index, e := strconv.Atoi(value)
				if e != nil || index < 0 || index >= len(shared) {
					return nil, errors.New("Invalid shared text reference")
				}
				value = shared[index].value()
			case "inlineStr":
				value = cell.Inline.value()
			case "", "n", "str", "d":
			default:
				return nil, errors.New("Only text, numbers and dates are accepted")
			}
			if rowIndex > 0 && column == dateColumn && (cell.Type == "" || cell.Type == "n") && value != "" {
				serial, e := strconv.ParseFloat(value, 64)
				if e != nil || serial < 61 || serial > 100000 {
					return nil, errors.New("Invalid spreadsheet birth date")
				}
				origin := time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)
				if workbook.Properties.Date1904 == "1" || workbook.Properties.Date1904 == "true" {
					origin = time.Date(1904, 1, 1, 0, 0, 0, 0, time.UTC)
				}
				value = origin.AddDate(0, 0, int(serial)).Format("2006-01-02")
			}
			values[column] = value
		}
		if rowIndex == 0 {
			for column, header := range values {
				if strings.TrimSpace(header) == "date_of_birth" {
					dateColumn = column
				}
			}
		}
		rows = append(rows, values)
	}
	return rows, nil
}
