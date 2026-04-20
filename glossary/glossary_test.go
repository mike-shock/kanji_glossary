package glossary

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"
)

const (
	dataFormatXML    = "XML"
	dataFormatCSV    = "CSV"
	lastRecordNumber = 451
	maximumNumber    = 1300
)

var dataFormat = dataFormatXML

func TestNewGlossary(t *testing.T) {
	for _, format := range []string{dataFormatCSV, dataFormatXML} {
		g := New(format)
		if g == nil {
			t.Fatalf("glossary is not created from %s", format)
		}
	}
}

func TestGlossaryInfo(t *testing.T) {
	for _, format := range []string{dataFormatCSV, dataFormatXML} {
		g := New(format)
		info := g.Info()
		if len(info) == 0 {
			t.Errorf("Info() returns empty string with %s", format)
		}
		fmt.Println(info)
	}
}

func TestLoadGlossaryFromFile(t *testing.T) {
	for _, format := range []string{dataFormatCSV, dataFormatXML} {
		g := New(format)
		if g != nil && len(g.List) == 0 {
			t.Fatalf("list is not loaded from %s", format)
		}
		if err := g.loadFrom(format); err != nil {
			t.Fatalf("can't load the kanji list from a %s file", format)
		}
	}
}

func TestGlossaryLength(t *testing.T) {
	g := New(dataFormat)

	size := len(g.List)
	if size == 0 {
		t.Fatalf("list is empty")
	}

	if size != lastRecordNumber {
		t.Errorf("not all the kanji in the list (numeration error): %d != %d\n", size, lastRecordNumber)
	}

	g.Sort("Number", "ASC")
	last := g.List[size-1]
	if last.Number != maximumNumber {
		t.Errorf("last record number error: %d != %d\n", last.Number, maximumNumber)
	}
}

func TestKanjiAsJSON(t *testing.T) {
	g := New(dataFormat)

	empty := Kanji{}
	j0 := empty.AsJSON()
	k := g.List[0]
	j := k.AsJSON()
	if len(j) == len(j0) {
		t.Errorf("kanji not converted to JSON")
	}
}
func TestListAsJSON(t *testing.T) {
	g := New(dataFormat)

	empty := New("")
	j0 := empty.AsJSON()
	j := g.AsJSON()
	if len(j) == len(j0) {
		t.Errorf("kanji list not converted to JSON")
	}
}

func TestFindByJi(t *testing.T) {
	g := New(dataFormat)
	var err error
	for _, ji := range []string{"日", "本"} {
		if _, err = g.Find("Ji", ji); err != nil {
			t.Errorf("kanji should be found")
		}
	}
	for _, ji := range []string{"妛", "彁", "暃"} { // иероглифы-призраки
		if _, err = g.Find("Ji", ji); err == nil {
			t.Errorf("spooky kanji found!")
		}
	}
}

func TestFindByNumber(t *testing.T) {
	g := New(dataFormat)
	var err error
	for _, n := range []string{"9", "25"} {
		if _, err = g.Find("number", n); err != nil {
			t.Errorf("kanji should be found")
		}
	}
	for _, n := range []string{"0", "1000000"} {
		if _, err = g.Find("Number", n); err == nil {
			t.Errorf("kanji shouldn't be found!")
		}
	}
}

func TestFindByRadical(t *testing.T) {
	g := New(dataFormat)
	var err error
	for _, r := range []string{"37", "102"} {
		if _, err = g.Find("radical", r); err != nil {
			t.Errorf("kanji should be found")
		}
	}
	if _, err = g.Find("Radical", "215"); err == nil {
		t.Errorf("illegal radical shouldn't be found!")
	}
}

func TestKanjiFromJSON(t *testing.T) {
	JSON := `{"Key":"9.4,+2","Ji":"今","On":"kon コン,kin キン","Kun":"ima いま","Number":1,"Book":"I","Translation":"сейчас,теперь;текущий;скоро,всё ещё","Tags":"time","Radical":9,"Strokes":4,"Extra":2}`
	kanji := Kanji{}
	err := kanji.FromJSON(JSON)
	if err != nil {
		t.Errorf("kanji initialization from JSON failed: %v", err)
	}
	want := "今"
	if kanji.Ji != want {
		t.Errorf("want: %s, got: %s", want, kanji.Ji)
	}
}

func TestListFromJSON(t *testing.T) {
	JSON := `[{"Key":"9.4,+2","Ji":"今","On":"kon コン,kin キン","Kun":"ima いま","Number":1,"Book":"I","Translation":"сейчас,теперь;текущий;скоро,всё ещё","Tags":"time","Radical":9,"Strokes":4,"Extra":2,"Samples":"今日は=こんにちは~добрый день;今月=こんげつ~текущий месяц;今夕=こんせき/こんゆう~сегодня вечером;今は=いまは~сейчас"},{"Key":"72.4,+0","Ji":"日","On":"ni ニ,nichi ニチ,jitsu ジツ","Kun":"hi ひ","Number":2,"Book":"I","Translation":"солнце;день;Япония","Tags":"time,nature","Radical":72,"Strokes":4,"Extra":0,"Samples":"日本人=にほんじん~японец;日光=にっこう~солнечный свет;日の丸=ひのまる~флаг Японии;日回り=ひまわり~подсолнух;日の本=ひのもと~Япония;日々=ひび~ежедневно"}]`
	glossary := New("")
	err := glossary.FromJSON(JSON)
	if err != nil {
		t.Errorf("glossary initialization from JSON failed: %v", err)
	}
	if len(glossary.List) != 2 {
		t.Errorf("glossary length is invalid: %d", len(glossary.List))
	}
	want := "今"
	got := glossary.List[0].Ji
	if got != want {
		t.Errorf("want: %s, got: %s", want, got)
	}
}

func TestKanjiCorrectness(t *testing.T) {
	g := New(dataFormat)
	for _, k := range g.List {
		if k.RadicalNo == 0 {
			t.Errorf("Radical is invalid")
		}
		if k.Strokes == 0 {
			t.Errorf("Strokes quantity is invalid")
		}
		if utf8.RuneCountInString(k.Ji) != 1 {
			t.Errorf("Ji is empty")
		}
		re := regexp.MustCompile("[^IVX]")
		matches := re.FindStringSubmatch(k.Book)
		if len(matches) != 0 {
			t.Errorf("Book number is invalid")
		}
		if !strings.Contains(k.On, " ") {
			t.Errorf("On should have blank(s): %v", k.Ji)
		}
		if !strings.Contains(k.Kun, " ") {
			t.Errorf("Kun should have blank(s): %v", k.Ji)
		}
	}
}

func TestOne(t *testing.T) {
	g := New(dataFormat)
	k := g.List[0]
	info := OneKanji(k)
	if len(info) == 0 {
		t.Errorf("invalid Info string length for OneKanji: %d", len(info))
	}
}

func TestGlossarySort(t *testing.T) {
	g := New(dataFormat)
	sort, order := "number", "ASC"
	g.Sort(sort, order)
	if g.List[0].Number != 1 {
		t.Errorf("%s sorting on %s failed, 1st Number: %d", order, sort, g.List[0].Number)
	}
	last := len(g.List) - 1
	order = "DESC"
	g.Sort(sort, order)
	if g.List[last].Number != 1 {
		t.Errorf("%s sorting on %s failed, last Number: %d", order, sort, g.List[0].Number)
	}

	sort, order = "Radical", "ASC"
	g.Sort(sort, order)
	if g.List[0].RadicalNo != 1 {
		t.Errorf("%s sorting on %s failed, 1st Radical: %d", order, sort, g.List[0].RadicalNo)
	}
	order = "DESC"
	g.Sort(sort, order)
	if g.List[last].RadicalNo != 1 {
		t.Errorf("%s sorting on %s failed, last Radical: %d", order, sort, g.List[0].RadicalNo)
	}

	sort, order = "strokes", "ASC"
	g.Sort(sort, order)
	if g.List[0].Strokes != 1 {
		t.Errorf("%s sorting on %s failed, 1st Kanji's radical strokes: %d", order, sort, g.List[0].Strokes)
	}
	order = "DESC"
	g.Sort(sort, order)
	if g.List[last].RadicalNo != 1 {
		t.Errorf("%s sorting on %s failed, last Kanji's radical strokes: %d", order, sort, g.List[0].Strokes)
	}

	sort, order = "lines", "ASC"
	g.Sort(sort, order)
	if g.List[0].Strokes != 1 {
		t.Errorf("%s sorting on %s failed, 1st Kanji's total lines: %d", order, sort, g.List[0].Strokes)
	}
	order = "DESC"
	g.Sort(sort, order)
	if g.List[last].RadicalNo != 1 {
		t.Errorf("%s sorting on %s failed, last Kanji's total lines: %d", order, sort, g.List[0].Strokes)
	}
}

func TestGlossarySelect(t *testing.T) {
	g := New(dataFormat)
	selected := g.Select("kun", "kuroi")
	if selected.List[0].Number != 165 {
		t.Errorf("%#v\n", selected.List[0])
	}
}

func TestGlossaryPage(t *testing.T) {
	g := New(dataFormat)
	// 1st page
	p := g.Page(1)
	if len(p.List) != g.PageSize {
		t.Errorf("page size %d instead of %d", len(p.List), g.PageSize)
	}
	if p.List[0].Ji != g.List[0].Ji {
		t.Errorf("invalid 1st element of the page %v", p.List[0].Ji)
	}
	if p.List[0].Number != 1 {
		t.Errorf("invalid last element of the page %v", p.List[0].Ji)
	}
	last := g.PageSize - 1
	if p.List[last].Ji != g.List[g.PageSize-1].Ji {
		t.Errorf("invalid last element of the page %v", p.List[last].Ji)
	}
	if p.List[last].Number != g.PageSize {
		t.Errorf("invalid last element of the page %v", p.List[last].Ji)
	}

	// 2nd page
	p = g.Page(2)
	if len(p.List) != g.PageSize {
		t.Errorf("page size %d instead of %d", len(p.List), g.PageSize)
	}
	if p.List[0].Number != g.PageSize+1 {
		t.Errorf("invalid last element of the page %v", p.List[0].Ji)
	}
	if p.List[last].Number != g.PageSize*2 {
		t.Errorf("invalid last element of the page %v", p.List[last].Ji)
	}

	// Last page, probably less than all the others
	n := g.Pages
	p = g.Page(n)
	last = len(p.List) - 1
	if p.List[last].Number != g.List[len(g.List)-1].Number {
		t.Errorf("invalid last element of the last page %v", p.List[last].Ji)
	}

	// Empty page with nonexistent page number
	p = g.Page(0)
	if len(p.List) != 0 {
		t.Errorf("page size (of empty list) is %d instead of %d", len(p.List), g.PageSize)
	}
}

func TestPageByKanjiNumber(t *testing.T) {
	g := New(dataFormat)
	numbers := map[int]int{0: 1, 1: 1, g.PageSize + 1: 2, len(g.List) / 2: 12, 42: 3, len(g.List): g.Pages, len(g.List) + 1: g.Pages}
	for kanjiNo, pageNo := range numbers {
		p := g.PageNoByKanjiNo(kanjiNo)
		if p != pageNo {
			t.Errorf("page number %d != %d", p, pageNo)
		}
	}
}
