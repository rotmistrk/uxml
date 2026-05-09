package uxml

import "io"

type NodeType int

const (
	NodeDoc     = NodeType(0)
	NodeElem    = NodeType(1)
	NodeText    = NodeType(2)
	NodeComment = NodeType(3)
	NodeCDATA   = NodeType(4)
	NodePI      = NodeType(5)
)

type Node interface {
	Parent() Elem
	Type() NodeType
	WriteTo(writer io.Writer) (int64, error)
}

type Attrib map[string]any

type Elem interface {
	Node
	Tag() string
	Attrib() Attrib
	Children() []Node
	AddElem(string, ...Attrib) Elem
	AddText(...any) Text
	AddTextf(string, ...any) Text
	AddTextElem(tag string, text string, attr ...Attrib) Elem
	AddComment(string) Node
	AddCDATA(string) Node
	AddPI(target string, data string) Node
	Add(children ...any) Elem
	RemoveChild(Node) bool
	RemoveAttr(string)
	FindElem(tag string) []Elem
	Clone() Elem
	String() string
}

type Text interface {
	Node
	Text() string
}

type Doc interface {
	RootElem() Elem
	WriteTo(writer io.Writer) (int64, error)
	String() string
}
