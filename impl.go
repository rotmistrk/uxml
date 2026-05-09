package uxml

import "fmt"

type text struct {
	parent   Elem
	contents string
}

type comment struct {
	parent   Elem
	contents string
}

type cdata struct {
	parent   Elem
	contents string
}

type pi struct {
	parent Elem
	target string
	data   string
}

type elem struct {
	parent   *elem
	tag      string
	attrib   Attrib
	children []Node
}

type doc struct {
	rootElem *elem
}

func (t *text) Parent() Elem    { return t.parent }
func (t *text) Type() NodeType  { return NodeText }
func (t *text) Text() string    { return t.contents }

func (c *comment) Parent() Elem   { return c.parent }
func (c *comment) Type() NodeType { return NodeComment }

func (c *cdata) Parent() Elem   { return c.parent }
func (c *cdata) Type() NodeType { return NodeCDATA }

func (p *pi) Parent() Elem   { return p.parent }
func (p *pi) Type() NodeType { return NodePI }

func (e *elem) Parent() Elem {
	if e.parent == nil {
		return nil
	}
	return e.parent
}
func (e *elem) Type() NodeType { return NodeElem }
func (e *elem) Tag() string    { return e.tag }
func (e *elem) Attrib() Attrib { return e.attrib }

func (e *elem) Children() []Node {
	return e.children
}

func (e *elem) AddElem(tag string, attr ...Attrib) Elem {
	child := &elem{
		parent:   e,
		tag:      tag,
		attrib:   make(Attrib),
		children: make([]Node, 0),
	}
	copyAttr(attr, child)
	e.children = append(e.children, child)
	return child
}

func copyAttr(attr []Attrib, e *elem) {
	for _, a := range attr {
		for k, v := range a {
			e.attrib[k] = v
		}
	}
}

func (e *elem) AddText(contents ...any) Text {
	child := &text{
		parent:   e,
		contents: fmt.Sprint(contents...),
	}
	e.children = append(e.children, child)
	return child
}

func (e *elem) AddTextf(format string, contents ...any) Text {
	child := &text{
		parent:   e,
		contents: fmt.Sprintf(format, contents...),
	}
	e.children = append(e.children, child)
	return child
}

func (e *elem) AddTextElem(tag string, content string, attr ...Attrib) Elem {
	child := e.AddElem(tag, attr...)
	child.AddText(content)
	return child
}

func (e *elem) AddComment(content string) Node {
	child := &comment{parent: e, contents: content}
	e.children = append(e.children, child)
	return child
}

func (e *elem) AddCDATA(content string) Node {
	child := &cdata{parent: e, contents: content}
	e.children = append(e.children, child)
	return child
}

func (e *elem) AddPI(target string, data string) Node {
	child := &pi{parent: e, target: target, data: data}
	e.children = append(e.children, child)
	return child
}

func (e *elem) Add(children ...any) Elem {
	for _, child := range children {
		switch v := child.(type) {
		case string:
			e.AddText(v)
		case Node:
			e.children = append(e.children, v)
		default:
			e.AddText(fmt.Sprint(v))
		}
	}
	return e
}

func (e *elem) RemoveChild(node Node) bool {
	for i, child := range e.children {
		if child == node {
			e.children = append(e.children[:i], e.children[i+1:]...)
			return true
		}
	}
	return false
}

func (e *elem) RemoveAttr(key string) {
	delete(e.attrib, key)
}

func (e *elem) FindElem(tag string) []Elem {
	var result []Elem
	for _, child := range e.children {
		if child.Type() == NodeElem {
			if el, ok := child.(Elem); ok && el.Tag() == tag {
				result = append(result, el)
			}
		}
	}
	return result
}

func (e *elem) Clone() Elem {
	clone := &elem{
		parent:   nil,
		tag:      e.tag,
		attrib:   make(Attrib),
		children: make([]Node, 0, len(e.children)),
	}
	for k, v := range e.attrib {
		clone.attrib[k] = v
	}
	for _, child := range e.children {
		switch c := child.(type) {
		case *elem:
			clonedChild := c.Clone().(*elem)
			clonedChild.parent = clone
			clone.children = append(clone.children, clonedChild)
		case *text:
			clone.children = append(clone.children, &text{parent: clone, contents: c.contents})
		case *comment:
			clone.children = append(clone.children, &comment{parent: clone, contents: c.contents})
		case *cdata:
			clone.children = append(clone.children, &cdata{parent: clone, contents: c.contents})
		case *pi:
			clone.children = append(clone.children, &pi{parent: clone, target: c.target, data: c.data})
		}
	}
	return clone
}

func (e *elem) String() string {
	return nodeToString(e)
}

func (doc *doc) RootElem() Elem {
	return doc.rootElem
}

func (doc *doc) String() string {
	return nodeToString(doc.rootElem)
}

func NewDoc(rootTag string, attr ...Attrib) Doc {
	out := &doc{
		rootElem: &elem{
			parent:   nil,
			tag:      rootTag,
			attrib:   make(Attrib),
			children: make([]Node, 0),
		},
	}
	copyAttr(attr, out.rootElem)
	return out
}

func Wrap(tag string, content string, attr ...Attrib) Doc {
	d := NewDoc(tag, attr...)
	d.RootElem().AddText(content)
	return d
}

// Attr creates a chainable Attrib map.
func Attr(key string, value any) Attrib {
	return Attrib{key: value}
}

// Set adds a key-value pair to the Attrib and returns it for chaining.
func (a Attrib) Set(key string, value any) Attrib {
	a[key] = value
	return a
}
