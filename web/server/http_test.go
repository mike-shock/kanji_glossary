package main

import (
	"fmt"
	"strconv"
	"testing"

	"kanji-list/glossary"

	"github.com/verdverm/frisby"
)

const (
	browserURL = "http://localhost:2525"
	apiURL     = "http://localhost:2525/api/v1/"
)

func TestHTTPGetList(t *testing.T) {
	requests := map[string]string{
		"GET /":                             browserURL + "/",
		"GET /kanji":                        browserURL + "/kanji",
		"GET /kanji?sort=number&order=ASC":  browserURL + "/kanji?sort=number&order=ASC",
		"GET /kanji?sort=number&order=DESC": browserURL + "/kanji?sort=number&order=DESC",
		"GET /kanji?sort=radical_no":        browserURL + "/kanji?sort=radical_no",
		"GET /kanji?sort=strokes":           browserURL + "/kanji?sort=strokes",
		"GET /kanji?sort=?order=":           browserURL + "/kanji?sort=?order=",
		"GET /kanji?find=number&value=1":    browserURL + "/kanji?find=number&value=1",
	}
	for title, url := range requests {
		f := frisby.Create(title).Get(url)
		f.Send()
		f.ExpectStatus(200)
		err := f.Error()
		if err != nil {
			t.Error(err)
		}
	}
}

func TestHTTPGetPage(t *testing.T) {
	requests := map[string]string{
		"GET /kanji?sort=number&order=ASC&page=0": browserURL + "/kanji?sort=number&order=ASC&page=0",
		"GET /kanji?sort=number&order=ASC&page=1": browserURL + "/kanji?sort=number&order=ASC&page=1",
		"GET /kanji?sort=number&order=ASC&page=2": browserURL + "/kanji?sort=number&order=ASC&page=2",
		//	"GET /kanji?sort=number&order=ASC&page=20": browserURL + "/kanji?sort=number&order=ASC&page=20",
		//	"GET /kanji?sort=number&order=ASC&page=99": browserURL + "/kanji?sort=number&order=ASC&page=99",
	}
	for title, url := range requests {
		f := frisby.Create(title).Get(url)
		f.Send()
		if f == nil {
			t.Errorf("Error getting %v\n", url)
		}
		err := f.Error()
		if err != nil {
			t.Error(err)
		}
		f.ExpectStatus(200)
	}
}

func TestHTTPGetOne(t *testing.T) {
	requests := map[string]string{
		"GET /kanji/1": browserURL + "/kanji/1",
	}
	for title, url := range requests {
		f := frisby.Create(title).Get(url)
		f.Send()
		f.ExpectStatus(200)
		err := f.Error()
		if err != nil {
			t.Error(err)
		}
	}
}

func TestHTTPPost(t *testing.T) {
	url := browserURL + "/kanji"

	data := map[string]string{
		"text": "Hello **world**!",
	}
	f := frisby.Create("POST ").Post(url).SetJson(data)
	f.Send()
	f.ExpectStatus(200)
	errs := f.Errors()
	for _, e := range errs {
		fmt.Println("Error: ", e)
	}
}

func TestAPIlist(t *testing.T) {
	requests := map[string][4]string{
		"API /list":                        [...]string{apiURL + "/list", "", "-1", ""},
		"API /list?sort=number&order=ASC":  [...]string{apiURL + "/list", "?sort=number&order=ASC", "-1", ""},
		"API /list?sort=number&order=DESC": [...]string{apiURL + "/list", "?sort=number&order=DESC", "-1", ""},
		"API /filter?tag=":                 [...]string{apiURL + "/filter", "?tag=nature", "-1", ""},
		"API /filter?meaning=":             [...]string{apiURL + "/filter", "?meaning=день", "-1", ""},
		"API /filter?on=hi":                [...]string{apiURL + "/filter", "?on=hi", "-1", ""},
		"API /filter?on=ヒ":                 [...]string{apiURL + "/filter", "?on=ヒ", "-1", ""},
		"API /filter?kun=hi":               [...]string{apiURL + "/filter", "?kun=hi", "-1", ""},
		"API /filter?kun=ひ":                [...]string{apiURL + "/filter", "?kun=ひ", "-1", ""},
		"API /filter?romaji=hi":            [...]string{apiURL + "/filter", "?romaji=hi", "-1", ""},
		"API /filter?radical_no=1":         [...]string{apiURL + "/filter", "?radical_no=1", "-1", ""},
		"API /filter?book=I":               [...]string{apiURL + "/filter", "?book=I", "95", ""},
		"API /filter?book=II":               [...]string{apiURL + "/filter", "?book=II", "95", ""},
		"API /filter?book=III":               [...]string{apiURL + "/filter", "?book=III", "116", ""},
		"API /filter?book=IV":               [...]string{apiURL + "/filter", "?book=IV", "117", ""},
		"API /filter?book=V":               [...]string{apiURL + "/filter", "?book=V", "28", ""},
		"API /filter?number=1":             [...]string{apiURL + "/filter", "?number=1", "1", ""},
		"API filter?tags=?":                [...]string{apiURL + "/filter", "?tags=?", "0", ""},
		"API filter?page_of=42":             [...]string{apiURL + "/filter", "?page_of=42", "20", ""},
	}

	for title, req := range requests {
		action, params, qty := req[0], req[1], req[2]
		f := frisby.Create(title).Get(action + params)
		f.SetHeader("Accept", "application/json")
		f.Send()
		f.ExpectStatus(200)
		f.ExpectHeader("Content-Type", "application/json")
		err := f.Error()
		if err != nil {
			t.Error(err)
		}
		f.AfterContent(func(F *frisby.Frisby, body []byte, err error) {
			responseBody := string(body)
			if []rune(responseBody)[0] == '{' {
				t.Error("list expected, 1 object received")
			}
			if []rune(responseBody)[0] == '[' {
				g := glossary.New("CSV")
				err := g.FromJSON(responseBody)
				if err != nil {
					t.Error(err)
				}
				size, _ := strconv.Atoi(qty)
				if size != -1 && len(g.List) != size {
					t.Errorf("Length: %d != %d Request: %v\n", len(g.List), size, title)
				}
			}
		})
	}
}

func TestAPIone(t *testing.T) {
	requests := map[string][4]string{
		"API /one?number=1": [...]string{apiURL + "/one", "?number=1", "1", ""},
	}

	for title, req := range requests {
		action, params := req[0], req[1]
		f := frisby.Create(title).Get(action + params)
		f.SetHeader("Accept", "application/json")
		f.Send()
		f.ExpectStatus(200)
		f.ExpectHeader("Content-Type", "application/json")
		err := f.Error()
		if err != nil {
			t.Error(err)
		}
		f.AfterContent(func(F *frisby.Frisby, body []byte, err error) {
			responseBody := string(body)
			if []rune(responseBody)[0] == '[' {
				t.Error("list received instead of 1 object")
			}
			if []rune(responseBody)[0] == '{' {
				k := glossary.Kanji{}
				err := k.FromJSON(responseBody)
				if err != nil {
					t.Error(err)
				}
				if k.Ji != "今" {
					t.Errorf("invalid data extracted from JSON: %v", k.Ji)
				}
			}
		})
	}
}
