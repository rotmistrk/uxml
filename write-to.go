package uxml

import (
	"bytes"
	"fmt"
	"io"
	"sort"
	"strings"
)

func (doc *doc) WriteTo(out io.Writer) (int64, error) {
	return doc.RootElem().WriteTo(out)
}

func (t *text) WriteTo(out io.Writer) (int64, error) {
	enc := XmlEncode(t.contents)
	n, err := out.Write([]byte(enc))
	return int64(n), err
}

func (c *comment) WriteTo(out io.Writer) (int64, error) {
	n, err := fmt.Fprintf(out, "<!--%s-->", c.contents)
	return int64(n), err
}

func (c *cdata) WriteTo(out io.Writer) (int64, error) {
	n, err := fmt.Fprintf(out, "<![CDATA[%s]]>", c.contents)
	return int64(n), err
}

func (p *pi) WriteTo(out io.Writer) (int64, error) {
	n, err := fmt.Fprintf(out, "<?%s %s?>", p.target, p.data)
	return int64(n), err
}

func XmlEncode(enc string) string {
	enc = strings.ReplaceAll(enc, "&", "&amp;")
	enc = strings.ReplaceAll(enc, "<", "&lt;")
	enc = strings.ReplaceAll(enc, ">", "&gt;")
	enc = strings.ReplaceAll(enc, "'", "&apos;")
	enc = strings.ReplaceAll(enc, "\"", "&quot;")
	out := ""
	off := 0
	for pos, ch := range enc {
		if ch < ' ' {
			if off < pos {
				out += enc[off:pos]
			}
			out += fmt.Sprintf("&#x%02x;", ch)
			off = pos + 1
		}
	}
	if len(enc) > off {
		out += enc[off:]
	}
	return out
}

func (elem *elem) WriteTo(out io.Writer) (count int64, err error) {
	n, e := fmt.Fprintf(out, "<%s", elem.tag)
	if count += int64(n); e != nil {
		return count, e
	}
	keys := make([]string, 0)
	for k := range elem.attrib {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := fmt.Sprintf("%v", elem.attrib[k])
		n, e = fmt.Fprintf(out, " %s=\"%s\"", k, XmlEncode(v))
		if count += int64(n); e != nil {
			return count, e
		}
	}
	if len(elem.children) == 0 {
		n, e = fmt.Fprint(out, "/>")
	} else {
		n, e = fmt.Fprint(out, ">")
		if count += int64(n); e != nil {
			return count, e
		}
		for _, node := range elem.children {
			n64, e := node.WriteTo(out)
			if count += n64; e != nil {
				return count, e
			}
		}
		n, e = fmt.Fprintf(out, "</%s>", elem.tag)
	}
	count += int64(n)
	err = e
	return
}

func (elem *elem) WriteIndentedTo(
	out io.Writer,
	prefix string,
	indent string,
) (count int64, err error) {
	return writeIndented(out, elem, prefix, indent, 0)
}

func writeIndented(
	out io.Writer,
	e *elem,
	prefix string,
	indent string,
	level int,
) (count int64, err error) {
	pad := prefix + strings.Repeat(indent, level)
	n, er := fmt.Fprintf(out, "%s<%s", pad, e.tag)
	if count += int64(n); er != nil {
		return count, er
	}
	keys := make([]string, 0)
	for k := range e.attrib {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := fmt.Sprintf("%v", e.attrib[k])
		n, er = fmt.Fprintf(out, " %s=\"%s\"", k, XmlEncode(v))
		if count += int64(n); er != nil {
			return count, er
		}
	}
	if len(e.children) == 0 {
		n, er = fmt.Fprintf(out, "/>\n")
		count += int64(n)
		return count, er
	}
	// Check if children are all text-like (no elem children)
	hasElemChild := false
	for _, child := range e.children {
		if child.Type() == NodeElem {
			hasElemChild = true
			break
		}
	}
	if !hasElemChild {
		n, er = fmt.Fprint(out, ">")
		if count += int64(n); er != nil {
			return count, er
		}
		for _, child := range e.children {
			n64, er := child.WriteTo(out)
			if count += n64; er != nil {
				return count, er
			}
		}
		n, er = fmt.Fprintf(out, "</%s>\n", e.tag)
		count += int64(n)
		return count, er
	}
	n, er = fmt.Fprintf(out, ">\n")
	if count += int64(n); er != nil {
		return count, er
	}
	childPad := prefix + strings.Repeat(indent, level+1)
	for _, child := range e.children {
		switch c := child.(type) {
		case *elem:
			n64, er := writeIndented(out, c, prefix, indent, level+1)
			if count += n64; er != nil {
				return count, er
			}
		case *text:
			n, er = fmt.Fprintf(out, "%s%s\n", childPad, XmlEncode(c.contents))
			if count += int64(n); er != nil {
				return count, er
			}
		case *comment:
			n, er = fmt.Fprintf(out, "%s<!--%s-->\n", childPad, c.contents)
			if count += int64(n); er != nil {
				return count, er
			}
		case *cdata:
			n, er = fmt.Fprintf(out, "%s<![CDATA[%s]]>\n", childPad, c.contents)
			if count += int64(n); er != nil {
				return count, er
			}
		case *pi:
			n, er = fmt.Fprintf(out, "%s<?%s %s?>\n", childPad, c.target, c.data)
			if count += int64(n); er != nil {
				return count, er
			}
		}
	}
	n, er = fmt.Fprintf(out, "%s</%s>\n", pad, e.tag)
	count += int64(n)
	return count, er
}

func nodeToString(node Node) string {
	var buf bytes.Buffer
	_, _ = node.WriteTo(&buf)
	return buf.String()
}
