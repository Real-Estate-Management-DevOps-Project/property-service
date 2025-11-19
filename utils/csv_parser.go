package utils

import (
	"encoding/csv"
	"io"
)

type CSVParser struct {
	reader *csv.Reader
}

func NewCSVParser(reader io.Reader) *CSVParser {
	csvReader := csv.NewReader(reader)
	csvReader.TrimLeadingSpace = true
	return &CSVParser{reader: csvReader}
}

func (p *CSVParser) ParseAll() ([][]string, error) {
	return p.reader.ReadAll()
}

func (p *CSVParser) ParseHeader() ([]string, error) {
	return p.reader.Read()
}

func (p *CSVParser) ParseRow() ([]string, error) {
	return p.reader.Read()
}
