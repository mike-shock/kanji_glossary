package main

import (
	"kanji-list/glossary"
	"testing"
)

const (
	dataFormat = "XML" // "CSV"
)

func TestOneAPI(t *testing.T) {
	kanjiList = glossary.New(dataFormat)
	params := Parameters{action: "one"}
	parameters := map[string]string{"number": "1"}
	data := api(params, parameters)
	// {"Key":"9.4,+2","Ji":"今","On":"kon コン,kin キン","Kun":"ima いま","Number":1,"Book":"I","Translation":"сейчас,теперь;текущий;скоро,всё ещё","Tags":"time","RadicalNo":9,"Strokes":4,"Extra":2}
	if len(data) == 0 {
		t.Fatalf("empty data")
	}
	kanji := glossary.Kanji{}
	err := kanji.FromJSON(data)
	if err != nil {
		t.Errorf("kanji initialization from JSON failed: %v", err)
	}
	want := "今"
	if kanji.Ji != want {
		t.Errorf("want: %s, got: %s", want, kanji.Ji)
	}
}

func TestListAPI(t *testing.T) {
	kanjiList = glossary.New(dataFormat)
	params := Parameters{action: "list"}
	parameters := map[string]string{"sort": "number"}
	data := api(params, parameters)
	if len(data) == 0 {
		t.Fatalf("empty data")
	}
}

func TestFilterAPI(t *testing.T) {
	kanjiList = glossary.New(dataFormat)
	params := Parameters{action: "filter"}
	parameters := map[string]string{"radical_no": "1"}
	data := api(params, parameters)
	if len(data) == 0 {
		t.Fatalf("empty data")
	}
}
