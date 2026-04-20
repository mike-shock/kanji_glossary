package glossary

import (
//	"fmt"
	"testing"
)

func TestSplitSell(t *testing.T) {
	inputs := []string{
		"139 (色)=6+0",
		"72 (日)=4+0",
		"46 (山)=3+0",
		"1 (一)=3+2",
	}

	for _, s := range inputs {
		k := Kanji{}
		splitCell(s, &k)
		if k.RadicalNo == 0 {
			t.Errorf("Radical No is empty")
		}
		if k.Strokes == 0 {
			t.Errorf("Strokes is empty")
		}
	}
}

func TestConvert2CSV(t *testing.T) {
	convert2CSV()
}

func TestLoadGlossaryFromXML(t *testing.T) {
	g := New("")
	if err := g.loadFromXML(); err != nil {
		t.Fatalf("can't load the kanji list from an XML file")
	}
	if g != nil && len(g.List) == 0 {
		t.Fatalf("list is not loaded")
	}
	if g.List[0].Number != 1 {
		t.Fatalf("invalid 1st Kanji in the loaded list: %v", g.List[0])
	}
	if g.List[0].Book != "I" {
		t.Fatalf("invalid book number of the 1st Kanji in the loaded list: %v", g.List[0])
	}


	last := len(g.List)-1
	if g.List[last].Number != 450 {
		t.Fatalf("invalid last Kanji in the loaded list: %v", g.List[last])
	}

//	fmt.Println(g.List)
}
