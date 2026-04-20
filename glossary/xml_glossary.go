package glossary

import (
	"encoding/csv"
	"encoding/xml"
	"fmt"
	"log"
	"os"
	"regexp"
	"strconv"
)

type Article struct {
	XMLName xml.Name      `xml:"article"`
	Table   Informaltable `xml:"informaltable"`
}

type Informaltable struct {
	Tgroup Tgroup `xml:"tgroup"`
}

type Tgroup struct {
	Tbody Tbody `xml:"tbody"`
}

type Tbody struct {
	Rows []Row `xml:"row"`
}

type Row struct {
	Entries []Entry `xml:"entry"`
}

type Entry struct {
	Text string `xml:",chardata"` // captures the inner text of <entry>
}

const (
	fileCSV     = "data/Kanji-list.csv"
	lastKanjiNo = "0450"
)

var (
	headers = []string{
		"key", "ji", "on", "kun", "number", "book", "translation", "tags", "samples",
	}
)

func readXML(fileName string) []Row {
	xmlFile, err := kanjiDir.Open(fileName)
//	xmlFile, err := os.Open(fileName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening input XML file: %v\n", err)
		os.Exit(1)
	}
	defer xmlFile.Close()

	var article Article
	decoder := xml.NewDecoder(xmlFile)
	if err := decoder.Decode(&article); err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing XML: %v\n", err)
		os.Exit(1)
	}

	rows := article.Table.Tgroup.Tbody.Rows
	if len(rows) == 0 {
		fmt.Fprintln(os.Stderr, "No rows found in the table")
		os.Exit(1)
	}
	return rows
}


func convert2CSV() {
	rows := readXML(FILE_NAME_XML)
	csvFile, err := os.Create(fileCSV)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating output CSV file: %v\n", err)
		os.Exit(1)
	}
	defer csvFile.Close()

	writer := csv.NewWriter(csvFile)
	writer.Comma = '|'
	defer writer.Flush()

	for r, row := range rows {
		record := make([]string, len(headers))
		if r == 0 {
			record = headers
		} else {
			var k = makeKanji(row.Entries)
			record = makeRecord(k)
			if k.Strokes == 0 {
				log.Printf("%d %#v\n", k.Number, k)
			}
		}
		if err := writer.Write(record); err != nil {
			fmt.Fprintf(os.Stderr, "Error writing CSV: %v\n", err)
			os.Exit(1)
		}
		if row.Entries[0].Text == lastKanjiNo {
			break
		}
	}
	fmt.Println("Successfully converted XML to CSV")
}

// 		"key", "ji", "on", "kun", "number", "book", "translation", "tags", "samples",
//               0      1     2     3      4         5       6              7       8
func makeRecord(k Kanji) []string {
	record := make([]string, len(headers))
	record[0] = fmt.Sprintf("%d.%d,+%d", k.RadicalNo, k.Strokes, k.Extra) // 72.4,+0
	record[1] = k.Ji
	record[2] = k.On
	record[3] = k.Kun 
	record[4] = fmt.Sprintf("%d", k.Number)
	record[5] = k.Book
	record[6] = k.Translation
	record[7] = k.Tags
	record[8] = k.Samples
	return record
}

func (g *Glossary) loadFromXML() (err error) {
	list := []Kanji{}
	rows := readXML(FILE_NAME_XML)
	if len(rows) == 0 {
		return fmt.Errorf("error reading XML: %v", FILE_NAME_XML)
	}
	for r, row := range rows {
		if r > 0 {
			k := makeKanji(row.Entries)
			list = append(list, k)
		}
		if row.Entries[0].Text == lastKanjiNo {
			break
		}

	}
	g.List = list
	return err
}

/*
 <row>
  <entry number="0">Card#</entry>
  <entry number="1">漢字</entry>
  <entry number="2">Kanji</entry>
  <entry number="3">Radical</entry>
  <entry number="4">ON 音</entry>
  <entry number="5">kun 訓</entry>
  <entry number="6">Translation 訳</entry>
  <entry number="7">Examples 例</entry>
  <entry number="8">Tags</entry>
  <entry number="9">Book</entry></row>
*/
func makeKanji(entries []Entry) (k Kanji) {
	k.Number, _ = strconv.Atoi(entries[0].Text)
	k.Ji = entries[1].Text
	splitCell(entries[3].Text, &k)
	k.On = entries[4].Text
	k.Kun = entries[5].Text
	k.Translation = entries[6].Text
	k.Samples = entries[7].Text
	k.Tags = entries[8].Text
	k.Book = entries[9].Text
	return k
}

func splitCell(cell string, k *Kanji) { // 139 (色)=6+0
	if len(cell) == 0 {
		return
	} //                       1             2         3      4
	re := regexp.MustCompile(`^(\d+)\p{Zs}+\(([^)]+)\)=(\d+)\+(\d+)$`)
	// \p{Zs} matches any Unicode space separator (including regular space and non-breaking space)
	matches := re.FindStringSubmatch(cell)
	if len(matches) == 5 {
		k.RadicalNo, _ = strconv.Atoi(matches[1])
//		k.Radical = matches[2]
		k.Strokes, _ = strconv.Atoi(matches[3])
		k.Extra, _ = strconv.Atoi(matches[4])
	}
}
