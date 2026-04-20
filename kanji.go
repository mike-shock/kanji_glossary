/*
KanjiList ~ a program for finding Japanese hieroglyphs that I study,
which are distributed among several note-books.
So the search will be performed by^
-- key number;
-- on and kun writing (katakana and hiragana);
-- romaji reading;
-- Russian translation;
-- my sequential number.
*/
package main

import (
	"kanji-list/glossary"
	"fmt"
)

func main() {
	g := glossary.New(true)
	fmt.Println(g.Info())
}
