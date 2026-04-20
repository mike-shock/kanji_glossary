package main

import (
	"bytes"
	"fmt"
	"html/template"
	"kanji-list/glossary"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	addr          = ":2525"
	multiPageDir  = "../client/mpa"
	staticDir     = "../client/static"
	singlePageDir = "../client/spa"
)

type MapOfParameters map[string][]string

type Parameters struct {
	method string
	path   string
	sort   string
	order  string
	number int
	value  string
	find   string
	action string
	page   int
}

var (
	kanjiList      *glossary.Glossary
	parameters4API = []string{
		"number", "radical_no", "on", "kun", "romaji", "meaning", "book", "tags",
		"kanji", "strokes", "translation", "page",
	}
)

func main() {
	kanjiList = glossary.New("XML")
	//	kanjiList = glossary.New("CSV")

	workDir, err := os.Getwd()
	templateList := template.Must(template.ParseFiles(filepath.Join(workDir, multiPageDir, "list.html")))
	templateOne := template.Must(template.ParseFiles(filepath.Join(workDir, multiPageDir, "one.html")))
	staticFiles := http.FileServer(http.Dir(staticDir))
	spaFiles := http.FileServer(http.Dir(singlePageDir))

	mux := http.NewServeMux()

	mux.Handle("/static/", http.StripPrefix("/static/", staticFiles))
	mux.Handle("/spa/", http.StripPrefix("/spa/", spaFiles))

	mux.HandleFunc("/api/v1/{action}", func(w http.ResponseWriter, req *http.Request) {
		params, q := parseRequest(req)
		parameters := map[string]string{}
		for _, p := range parameters4API {
			if v, ok := q[p]; ok {
				parameters[p] = v[0]
			}
		}
		data := api(params, parameters)
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "http://127.0.0.1:4000")
		fmt.Fprint(w, data)
	})

	mux.HandleFunc("/kanji/{number}", func(w http.ResponseWriter, req *http.Request) {
		params, _ := parseRequest(req)
		kanji := glossary.Kanji{}
		k, err := kanjiList.Find("number", strconv.Itoa(params.number))
		if err != nil {
			k := glossary.OneKanji(kanji) + "\nError: " + err.Error()
			fmt.Fprint(w, k)
		} else {
			err := templateOne.Execute(w, k)
			if err != nil {
				http.Error(w, "Error rendering template", http.StatusInternalServerError)
				log.Println("Template error:", err)
			}
		}
	})

	mux.HandleFunc("/kanji", func(w http.ResponseWriter, req *http.Request) {
		params, _ := parseRequest(req)
		kanjiList.Sort(params.sort, params.order)
		list := kanjiList.Page(params.page)

		if params.find != "" {
			list = kanjiList.Select(params.find, params.value)
		}

		renderTemplate(w, templateList, list)
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/kanji", http.StatusMovedPermanently)
	})

	log.Printf("Server running at %s", addr)
	err = http.ListenAndServe(addr, mux)
	if err != nil {
		log.Fatal("Server failed to start:", err)
	}
}

func api(params Parameters, parameters map[string]string) (data string) {
	data = "[]"
	action := params.action
	sort, order := params.sort, params.order
	switch action {
	case "list":
		kanjiList.Sort(sort, order)
		data = kanjiList.AsJSON()
	case "filter":
		kanjiList.Sort(sort, order)
		for _, p := range parameters4API {
			if v, ok := parameters[p]; ok {
				s := kanjiList.Select(p, v)
				data = s.AsJSON()
				break
			}
		}
	case "one":
		k := glossary.Kanji{}
		if v, ok := parameters["number"]; ok {
			k, _ = kanjiList.Find("number", v)
			data = k.AsJSON()
		}
	}
	return data
}

func parseRequest(req *http.Request) (p Parameters, q MapOfParameters) {
	p = Parameters{method: "", path: "", action: "", sort: "number", order: "ASC", number: 0, value: "", find: "", page: 0}
	p.action = req.PathValue("action")
	p.method = req.Method
	p.path = req.URL.Path
	n, err := strconv.Atoi(req.PathValue("number"))
	if err == nil {
		p.number = n
	}
	q = MapOfParameters{}
	for k, v := range req.URL.Query() {
		q[strings.ToLower(k)] = v
	}
	if s, ok := q["sort"]; ok {
		p.sort = s[0]
	}
	if o, ok := q["order"]; ok {
		p.order = o[0]
	}
	if f, ok := q["find"]; ok {
		p.find = f[0]
	}
	if v, ok := q["value"]; ok {
		p.value = v[0]
	}
	if page, ok := req.URL.Query()["page"]; ok {
		n, _ := strconv.Atoi(page[0])
		p.page = n
	}
	if p.page <= 0 {
		p.page = 1
	}
	log.Printf("query: %v, p: %#v\n", q, p)
	return p, q
}

func renderTemplate(w http.ResponseWriter, tmpl *template.Template, data interface{}) {
	buf := &bytes.Buffer{}
	err := tmpl.Execute(buf, data)
	if err != nil {
		http.Error(w, "Error rendering template", http.StatusInternalServerError)
		log.Println("Template error:", err)
		return
	}
	// Only write to the actual ResponseWriter if no errors occurred
	buf.WriteTo(w)
}
