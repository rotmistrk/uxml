package uxml

import (
	"bytes"
	"errors"
	"testing"
)

func TestXmlEncode(t *testing.T) {
	tests := []struct {
		name string
		args string
		want string
	}{
		{
			name: "no escaping",
			args: "Hello, world!",
			want: "Hello, world!",
		},
		{
			name: "amp escaping",
			args: "chip & dail",
			want: "chip &amp; dail",
		},
		{
			name: "less escaping",
			args: "15 < 25",
			want: "15 &lt; 25",
		},
		{
			name: "greater escaping",
			args: "35 > 25",
			want: "35 &gt; 25",
		},
		{
			name: "quote escaping",
			args: "the \"special\" case of \"\"string\"\"",
			want: "the &quot;special&quot; case of &quot;&quot;string&quot;&quot;",
		},
		{
			name: "apos escaping",
			args: "let's go",
			want: "let&apos;s go",
		},
		{
			name: "control chars in the middle",
			args: "here\twe\nare",
			want: "here&#x09;we&#x0a;are",
		},
		{
			name: "control chars in the ends",
			args: "\nthat is funny & more funny\n",
			want: "&#x0a;that is funny &amp; more funny&#x0a;",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := XmlEncode(tt.args); got != tt.want {
				t.Errorf("XmlEncode() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestWriteIndentedTo(t *testing.T) {
	doc := NewDoc("root", Attrib{"type": "test"})
	root := doc.RootElem()
	lst := root.AddElem("list")
	lst.AddElem("li").AddText("one")
	lst.AddElem("li").AddText("two")
	root.AddElem("leaf")

	want := `<root type="test">
  <list>
    <li>one</li>
    <li>two</li>
  </list>
  <leaf/>
</root>
`
	var buf bytes.Buffer
	_, err := root.(*elem).WriteIndentedTo(&buf, "", "  ")
	if err != nil {
		t.Fatalf("WriteIndentedTo: unexpected error: %v", err)
	}
	if got := buf.String(); got != want {
		t.Errorf("WriteIndentedTo:\ngot:\n%v\nwant:\n%v", got, want)
	}
}

func TestWriteIndentedWithMixedContent(t *testing.T) {
	doc := NewDoc("root")
	root := doc.RootElem()
	root.AddComment(" note ")
	root.AddElem("child").AddText("val")
	root.AddCDATA("raw data")
	root.AddPI("proc", "info")

	want := `<root>
  <!-- note -->
  <child>val</child>
  <![CDATA[raw data]]>
  <?proc info?>
</root>
`
	var buf bytes.Buffer
	_, err := root.(*elem).WriteIndentedTo(&buf, "", "  ")
	if err != nil {
		t.Fatalf("WriteIndentedTo mixed: unexpected error: %v", err)
	}
	if got := buf.String(); got != want {
		t.Errorf("WriteIndentedTo mixed:\ngot:\n%v\nwant:\n%v", got, want)
	}
}

type failWriter struct {
	allowBytes int
	written    int
}

func (f *failWriter) Write(p []byte) (int, error) {
	if f.written+len(p) > f.allowBytes {
		remaining := f.allowBytes - f.written
		if remaining > 0 {
			f.written += remaining
			return remaining, errors.New("write failed")
		}
		return 0, errors.New("write failed")
	}
	f.written += len(p)
	return len(p), nil
}

func TestWriteToErrorPropagation(t *testing.T) {
	doc := NewDoc("root", Attrib{"key": "val"})
	doc.RootElem().AddElem("child").AddText("content")

	// Fail at various byte counts to exercise error paths
	for _, limit := range []int{0, 3, 10, 20, 30, 40} {
		fw := &failWriter{allowBytes: limit}
		_, err := doc.WriteTo(fw)
		if err == nil {
			t.Errorf("expected error with limit=%d", limit)
		}
	}
}

func TestTextWriteToError(t *testing.T) {
	doc := NewDoc("root")
	doc.RootElem().AddText("hello")
	fw := &failWriter{allowBytes: 6} // enough for "<root>" but not text
	_, err := doc.WriteTo(fw)
	if err == nil {
		t.Error("expected error from text WriteTo")
	}
}
