package uxml

import (
	"bytes"
	"testing"
)

func Test(t *testing.T) {
	tests := []struct {
		name     string
		generate func() Doc
		wantStr  string
	}{
		{
			name: "single tag",
			generate: func() Doc {
				return NewDoc("single")
			},
			wantStr: "<single/>",
		},
		{
			name: "single tag with attrs",
			generate: func() Doc {
				return NewDoc("single", Attrib{
					"one":   "une",
					"two":   "deux",
					"three": "trois",
				})
			},
			wantStr: "<single one=\"une\" three=\"trois\" two=\"deux\"/>",
		},
		{
			name: "single tag with text",
			generate: func() Doc {
				doc := NewDoc("single", Attrib{
					"attrib": "<whisper>\"don't let chip & dail sing\"",
				})
				doc.RootElem().AddText("some very \"fancy\" text")
				return doc
			},
			wantStr: "<single attrib=\"&lt;whisper&gt;&quot;don&apos;t let chip &amp; dail sing&quot;\">some very &quot;fancy&quot; text</single>",
		},
		{
			name: "with child elements",
			generate: func() Doc {
				doc := NewDoc("root", Attrib{
					"type": "root",
				})
				lst := doc.RootElem().AddElem("list")
				lst.AddElem("li", Attrib{"ord": 1}).AddText("une")
				lst.AddElem("li", Attrib{"ord": "2"}).AddText("deux")
				lst.AddElem("li", Attrib{"ord": 3.5}).AddText("trois")
				par := doc.RootElem().AddElem("par", Attrib{"type": "regular"})
				par.AddText("This is ")
				par.AddElem("b").AddText("formatted")
				par.AddText(" text")
				return doc
			},
			wantStr: "<root type=\"root\"><list><li ord=\"1\">une</li><li ord=\"2\">deux</li><li ord=\"3.5\">trois</li></list><par type=\"regular\">This is <b>formatted</b> text</par></root>",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			buf := bytes.Buffer{}
			doc := test.generate()
			_, _ = doc.WriteTo(&buf)
			if got := buf.String(); got != test.wantStr {
				t.Errorf("%v: got = %v, want %v", test.name, got, test.wantStr)
			}
		})
	}
}

func TestIterating(t *testing.T) {
	doc := NewDoc("root")
	root := doc.RootElem()
	root.AddElem("first").AddText("une")
	root.AddText("some text")
	root.AddElem("second", Attrib{"class": "someclass"})

	t.Run("iterating", func(t *testing.T) {
		for _, child := range root.Children() {
			if child.Type() == NodeElem {
				child.(Elem).Attrib()["visible"] = "true"
			}
		}
		wantStr := `<root><first visible="true">une</first>some text<second class="someclass" visible="true"/></root>`
		buf := bytes.Buffer{}
		written, err := doc.WriteTo(&buf)
		if err != nil {
			t.Errorf("iterating: unexpected error %v", err)
		}
		if got := buf.String(); got != wantStr {
			t.Errorf("iterating: got = %v, want %v", got, wantStr)
		}
		if written != int64(len(wantStr)) {
			t.Errorf("iterating: unexpected length: %v <> %v", written, len(wantStr))
		}
	})
}

func TestAddTextf(t *testing.T) {
	doc := NewDoc("root")
	doc.RootElem().AddTextf("hello %s, count=%d", "world", 42)
	want := "<root>hello world, count=42</root>"
	if got := doc.String(); got != want {
		t.Errorf("AddTextf: got = %v, want %v", got, want)
	}
}

func TestAddTextElem(t *testing.T) {
	doc := NewDoc("ul")
	doc.RootElem().AddTextElem("li", "item1", Attrib{"class": "a"})
	doc.RootElem().AddTextElem("li", "item2")
	want := `<ul><li class="a">item1</li><li>item2</li></ul>`
	if got := doc.String(); got != want {
		t.Errorf("AddTextElem: got = %v, want %v", got, want)
	}
}

func TestComment(t *testing.T) {
	doc := NewDoc("root")
	doc.RootElem().AddComment(" a comment ")
	want := "<root><!-- a comment --></root>"
	if got := doc.String(); got != want {
		t.Errorf("Comment: got = %v, want %v", got, want)
	}
}

func TestCDATA(t *testing.T) {
	doc := NewDoc("root")
	doc.RootElem().AddCDATA("some <raw> & data")
	want := "<root><![CDATA[some <raw> & data]]></root>"
	if got := doc.String(); got != want {
		t.Errorf("CDATA: got = %v, want %v", got, want)
	}
}

func TestPI(t *testing.T) {
	doc := NewDoc("root")
	doc.RootElem().AddPI("xml-stylesheet", `type="text/xsl" href="style.xsl"`)
	want := `<root><?xml-stylesheet type="text/xsl" href="style.xsl"?></root>`
	if got := doc.String(); got != want {
		t.Errorf("PI: got = %v, want %v", got, want)
	}
}

func TestAdd(t *testing.T) {
	doc := NewDoc("p")
	doc.RootElem().Add("Click ", "here", " now: ", 42)
	want := "<p>Click here now: 42</p>"
	if got := doc.String(); got != want {
		t.Errorf("Add: got = %v, want %v", got, want)
	}
}

func TestRemoveChild(t *testing.T) {
	doc := NewDoc("root")
	root := doc.RootElem()
	child := root.AddElem("remove-me")
	root.AddElem("keep-me")

	if !root.RemoveChild(child) {
		t.Error("RemoveChild: expected true")
	}
	want := "<root><keep-me/></root>"
	if got := doc.String(); got != want {
		t.Errorf("RemoveChild: got = %v, want %v", got, want)
	}

	// Removing non-existent child returns false
	if root.RemoveChild(child) {
		t.Error("RemoveChild: expected false for already-removed child")
	}
}

func TestRemoveAttr(t *testing.T) {
	doc := NewDoc("root", Attrib{"a": "1", "b": "2"})
	doc.RootElem().RemoveAttr("a")
	want := `<root b="2"/>`
	if got := doc.String(); got != want {
		t.Errorf("RemoveAttr: got = %v, want %v", got, want)
	}
}

func TestFindElem(t *testing.T) {
	doc := NewDoc("root")
	root := doc.RootElem()
	root.AddElem("item", Attrib{"id": "1"})
	root.AddText("text")
	root.AddElem("item", Attrib{"id": "2"})
	root.AddElem("other")

	items := root.FindElem("item")
	if len(items) != 2 {
		t.Fatalf("FindElem: expected 2 items, got %d", len(items))
	}
	if items[0].Attrib()["id"] != "1" || items[1].Attrib()["id"] != "2" {
		t.Errorf("FindElem: wrong items returned")
	}

	empty := root.FindElem("nonexistent")
	if len(empty) != 0 {
		t.Errorf("FindElem: expected 0 for nonexistent, got %d", len(empty))
	}
}

func TestClone(t *testing.T) {
	doc := NewDoc("root")
	root := doc.RootElem()
	child := root.AddElem("child", Attrib{"x": "1"})
	child.AddText("hello")
	child.AddComment("note")
	child.AddCDATA("raw")
	child.AddPI("target", "data")

	clone := child.Clone()

	// Clone should produce same output
	if got, want := clone.String(), child.String(); got != want {
		t.Errorf("Clone: got = %v, want %v", got, want)
	}

	// Modifying clone should not affect original
	clone.Attrib()["x"] = "2"
	if child.Attrib()["x"] != "1" {
		t.Error("Clone: modifying clone affected original")
	}

	// Clone parent should be nil
	if clone.Parent() != nil {
		t.Error("Clone: expected nil parent")
	}
}

func TestString(t *testing.T) {
	doc := NewDoc("root")
	doc.RootElem().AddText("hi")

	if got, want := doc.String(), "<root>hi</root>"; got != want {
		t.Errorf("Doc.String: got = %v, want %v", got, want)
	}
	if got, want := doc.RootElem().String(), "<root>hi</root>"; got != want {
		t.Errorf("Elem.String: got = %v, want %v", got, want)
	}
}

func TestWrap(t *testing.T) {
	doc := Wrap("error", "something went wrong")
	want := "<error>something went wrong</error>"
	if got := doc.String(); got != want {
		t.Errorf("Wrap: got = %v, want %v", got, want)
	}
}

func TestWrapWithAttrib(t *testing.T) {
	doc := Wrap("msg", "hello", Attrib{"type": "info"})
	want := `<msg type="info">hello</msg>`
	if got := doc.String(); got != want {
		t.Errorf("WrapWithAttrib: got = %v, want %v", got, want)
	}
}

func TestAttrBuilder(t *testing.T) {
	doc := NewDoc("root", Attr("one", 1).Set("two", "2").Set("three", true))
	want := `<root one="1" three="true" two="2"/>`
	if got := doc.String(); got != want {
		t.Errorf("AttrBuilder: got = %v, want %v", got, want)
	}
}

func TestParentAccessors(t *testing.T) {
	doc := NewDoc("root")
	root := doc.RootElem()
	child := root.AddElem("child")
	txt := child.AddText("hello")

	if txt.Parent() != child {
		t.Error("text.Parent: wrong parent")
	}
	if child.Parent() != root {
		t.Error("elem.Parent: wrong parent")
	}
	if root.Parent() != nil {
		t.Error("root.Parent: expected nil")
	}
}

func TestNodeTypes(t *testing.T) {
	doc := NewDoc("root")
	root := doc.RootElem()
	txt := root.AddText("t")
	cmt := root.AddComment("c")
	cd := root.AddCDATA("d")
	p := root.AddPI("t", "d")

	if root.Type() != NodeElem {
		t.Error("elem type wrong")
	}
	if txt.Type() != NodeText {
		t.Error("text type wrong")
	}
	if cmt.Type() != NodeComment {
		t.Error("comment type wrong")
	}
	if cd.Type() != NodeCDATA {
		t.Error("cdata type wrong")
	}
	if p.Type() != NodePI {
		t.Error("pi type wrong")
	}
}

func TestCommentParent(t *testing.T) {
	doc := NewDoc("root")
	root := doc.RootElem()
	cmt := root.AddComment("x")
	if cmt.Parent() != root {
		t.Error("comment.Parent: wrong parent")
	}
}

func TestCDATAParent(t *testing.T) {
	doc := NewDoc("root")
	root := doc.RootElem()
	cd := root.AddCDATA("x")
	if cd.Parent() != root {
		t.Error("cdata.Parent: wrong parent")
	}
}

func TestPIParent(t *testing.T) {
	doc := NewDoc("root")
	root := doc.RootElem()
	p := root.AddPI("t", "d")
	if p.Parent() != root {
		t.Error("pi.Parent: wrong parent")
	}
}

func TestTextAccessor(t *testing.T) {
	doc := NewDoc("root")
	txt := doc.RootElem().AddText("content")
	if txt.Text() != "content" {
		t.Errorf("Text(): got %v, want content", txt.Text())
	}
}

func TestTagAccessor(t *testing.T) {
	doc := NewDoc("myTag")
	if doc.RootElem().Tag() != "myTag" {
		t.Errorf("Tag(): got %v, want myTag", doc.RootElem().Tag())
	}
}

func TestAddWithNode(t *testing.T) {
	doc := NewDoc("root")
	root := doc.RootElem()

	// Create a standalone node via another elem
	tmp := NewDoc("tmp")
	node := tmp.RootElem().AddElem("injected")
	node.AddText("inside")

	root.Add("before ", node, " after")
	want := "<root>before <injected>inside</injected> after</root>"
	if got := doc.String(); got != want {
		t.Errorf("AddWithNode: got = %v, want %v", got, want)
	}
}

func TestCloneWithAllNodeTypes(t *testing.T) {
	doc := NewDoc("root")
	root := doc.RootElem()
	root.AddComment("c1")
	root.AddCDATA("d1")
	root.AddPI("p", "d")
	sub := root.AddElem("sub")
	sub.AddText("txt")

	clone := root.Clone()
	if got, want := clone.String(), root.String(); got != want {
		t.Errorf("CloneAll: got = %v, want %v", got, want)
	}
}
