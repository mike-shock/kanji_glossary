// 字典
package glossary

import (
	"embed"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
)

const (
	FILE_NAME_CSV = "data/Kanji-list.csv"
	FILE_NAME_XML = "data/Kanji-list.xml"
	PAGE_SIZE     = 20
)

type Kanji struct {
	Ji          string
	On          string
	Kun         string
	Number      int
	Book        string
	Translation string
	Tags        string
	RadicalNo   int
	Strokes     int
	Extra       int
	Samples     string
}

func (k Kanji) allStrokes() int {
	return k.Strokes
}

func (k Kanji) AsJSON() (j string) {
	b, err := json.Marshal(k)
	if err == nil {
		return string(b)
	}
	return j
}

func (k *Kanji) FromJSON(j string) (err error) {
	err = json.Unmarshal([]byte(j), k)
	return err
}

type Glossary struct {
	FileName string
	Headers  []string
	Fields   []string
	List     []Kanji
	PageSize int
	Pages    int
}

//go:embed data
var kanjiDir embed.FS

func New(dataFormat string) *Glossary {
	glossary := initialize()
	switch dataFormat {
	case "CSV":
		glossary.FileName = FILE_NAME_CSV
		if err := glossary.loadFromCSV(); err != nil {
			log.Println(err)
		}
	case "XML":
		glossary.FileName = FILE_NAME_XML
		if err := glossary.loadFromXML(); err != nil {
			log.Println(err)
		}
	}
	glossary.calculatePages()
	return glossary
}

func initialize() *Glossary {
	headers := []string{"key", "ji", "on", "kun", "number", "book", "translation", "tags", "samples"}
	fields := []string{"Ji", "On", "Kun", "Number", "Book", "Translation", "Tags", "Samples", "RadicalNo", "Strokes", "Extra", "Lines"}
	glossary := Glossary{List: []Kanji{}, Headers: headers, Fields: fields}
	glossary.PageSize = PAGE_SIZE
	glossary.calculatePages()
	return &glossary
}

func (g *Glossary) Info() (info string) {
	size := len(g.List)
	first := g.List[0]
	last := g.List[size-1]
	info = fmt.Sprintf("Records: %d\nFirst: %v\nLast: %v",
		size, OneKanji(first), OneKanji(last))
	return info
}

func OneKanji(k Kanji) (info string) {
	info = fmt.Sprintf(`	
	 Kanji: %s
	 RadicalNo: %d, Strokes: %d, Extra strokes: %d
	 On: %s
	 Kun: %s
	 Number: %d, Book: %s
	 Samples: %s
	`, k.Ji, k.RadicalNo, k.Strokes, k.Extra, k.On, k.Kun, k.Number, k.Book, k.Samples)
	return info
}

func (g *Glossary) Sort(field, order string) {
	switch field {
	case "Number", "number":
		sort.Slice(g.List, func(i, j int) bool { return g.List[i].Number < g.List[j].Number })
	case "Radical", "radical", "RadicalNo", "radical_no":
		sort.Slice(g.List, func(i, j int) (result bool) {
			if g.List[i].RadicalNo < g.List[j].RadicalNo {
				return true
			}
			if g.List[i].RadicalNo == g.List[j].RadicalNo {
				return g.List[i].Strokes < g.List[j].Strokes
			}
			return result
		})
	case "Strokes", "strokes", "Lines", "lines":
		sort.Slice(g.List, func(i, j int) bool { return g.List[i].Strokes < g.List[j].Strokes })
	}
	if order == "DESC" {
		slices.Reverse(g.List)
	}
}

func (g *Glossary) Find(f, v string) (k Kanji, err error) {
	for i := 0; i < len(g.List); i++ {
		ok, err := suitable(g.List[i], f, v)
		if err != nil {
			return k, err
		}
		if ok {
			return g.List[i], nil
		}
	}
	return k, errors.New("kanji not found")
}

func (g *Glossary) PageNoByKanjiNo(kanjiNo int) (pageNo int) {
	pageNo = int(math.Ceil(float64(kanjiNo) / float64(g.PageSize)))
	if pageNo <= 0 {
		return 1
	}
	if pageNo > g.Pages {
		return g.Pages
	}
	return pageNo
}

func (g *Glossary) Page(n int) *Glossary {
	p := initialize()
	n--
	if n < 0 {
		return p
	}
	if n > g.Pages {
		n = g.Pages - 1
	}
	first := min(n*g.PageSize, len(g.List)-1)
	last := min(first+g.PageSize, len(g.List))
	p.List = g.List[first:last]
	p.calculatePages()
	p.Pages = g.Pages
	return p
}

func (g *Glossary) Select(f, v string) *Glossary {
	s := initialize()
	for i := 0; i < len(g.List); i++ {
		ok, _ := suitable(g.List[i], f, v)
		if ok {
			s.List = append(s.List, g.List[i])
		}
	}
	s.calculatePages()
	return s
}

func suitable(k Kanji, f, v string) (ok bool, err error) {
	switch f {
	case "Ji", "ji", "Kanji", "kanji":
		if k.Ji == v {
			return true, nil
		}
	case "Number", "number":
		n, err := strconv.Atoi(v)
		if err != nil {
			return false, errors.New("number is not numeric")
		}
		if k.Number == n {
			return true, nil
		}
	case "radical", "Radical", "radical_no", "RadicalNo":
		r, err := strconv.Atoi(v)
		if err != nil {
			return false, errors.New("radical number is not numeric")
		}
		if k.RadicalNo == r {
			return true, nil
		}
	case "tag", "Tag", "tags", "Tags":
		if strings.Contains(k.Tags, v) {
			return true, nil
		}
	case "on", "On":
		if strings.Contains(k.On, v) {
			return true, nil
		}
	case "kun", "Kun":
		if strings.Contains(k.Kun, v) {
			return true, nil
		}
	case "book", "Book":
		if k.Book == v {
			return true, nil
		}
	case "romaji", "Romaji":
		if strings.Contains(k.On, v) || strings.Contains(k.Kun, v) {
			return true, nil
		}
	case "meaning", "Meaning", "translation", "Translation":
		if strings.Contains(k.Translation, v) {
			return true, nil
		}
	case "strokes", "Strokes", "lines", "Lines":
		l, err := strconv.Atoi(v)
		if err != nil {
			return false, errors.New("line number is not numeric")
		}
		if k.Strokes == l {
			return true, nil
		}
	default:
		return false, errors.New("attribute is invalid")
	}
	return false, nil
}

func (g Glossary) AsJSON() (j string) {
	list, err := json.Marshal(g.List)
	if err == nil {
		return string(list)
	}
	return j
}

func (g *Glossary) FromJSON(j string) (err error) {
	err = json.Unmarshal([]byte(j), &g.List)
	return err
}

func (g *Glossary) loadFrom(format string) (err error) {
	switch format {
	case "CSV":
		return g.loadFromCSV()
	case "XML":
		return g.loadFromXML()
	}
	return fmt.Errorf("unsupported file format: %s", format)
}

func (g *Glossary) loadFromCSV() (err error) {
	file, err := kanjiDir.Open(g.FileName)
	if err != nil {
		return fmt.Errorf("error opening file: %w", err)
	}
	defer file.Close()
	//log.Printf("file opened: %v", g.FileName)
	reader := csv.NewReader(file)
	reader.Comma = '|'

	headers, err := reader.Read()
	if err != nil {
		return fmt.Errorf("error reading headers: %w", err)
	}
	if !equalSlices(headers, g.Headers) {
		return fmt.Errorf("invalid headers: %v instead of %v", headers, g.Headers)
	}
	list := []Kanji{}
	r := 0
	for {
		record, err := reader.Read()
		if err != nil {
			if err.Error() == "EOF" {
				break
			}
			return fmt.Errorf("error reading record: %w", err)
		}
		r++
		for i := 0; i <= len(g.Headers)-2; i++ {
			if len(record[i]) == 0 {
				log.Printf("Field No %d for %v (%d) is empty\n", i, record[1], r)
			}
		}
		k := Kanji{
			//-			Key:         record[0],
			Ji:          record[1],
			On:          record[2],
			Kun:         record[3],
			Book:        record[5],
			Translation: record[6],
			Tags:        record[7],
			Samples:     record[8],
		}
		k.Number, err = strconv.Atoi(record[4])
		if err != nil {
			log.Printf("Number conversion failed: %v", err)
		}
		rs_e := strings.Split(record[0], ",")
		r_s := strings.Split(rs_e[0], ".")
		k.RadicalNo, err = strconv.Atoi(r_s[0])
		if err != nil {
			log.Printf("Radical No conversion failed: %v", err)
		}
		k.Strokes, err = strconv.Atoi(r_s[1])
		if err != nil {
			log.Printf("Strokes conversion failed: %v", err)
		}
		if len(rs_e) < 2 {
			log.Printf("invalid Extra strokes number: %v", err)
		} else {
			k.Extra, err = strconv.Atoi(rs_e[1])
			if err != nil {
				log.Printf("Extra strokes conversion failed: %v", err)
			}
		}
		//-		k.Lines = k.allStrokes()
		list = append(list, k)
	}
	g.List = list
	g.calculatePages()
	return nil
}

func (g *Glossary) calculatePages() {
	n := math.Ceil(float64(len(g.List)) / float64(g.PageSize))
	g.Pages = int(n)
	if g.Pages < 0 {
		panic("!!!")
	}
}

func equalSlices(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
