# uxml (micro-XML)

A minimal, zero-dependency XML builder for Go. Build XML trees programmatically and serialize them — no parser, no schema, no reflection.

## Install

```
go get github.com/rotmistrk/uxml
```

## Quick Start

```go
doc := uxml.NewDoc("root", uxml.Attrib{"ver": "1.0"})
root := doc.RootElem()
root.AddTextElem("title", "Hello")
root.AddElem("items").AddTextElem("item", "first", uxml.Attrib{"id": "1"})
fmt.Println(doc)
// <root ver="1.0"><title>Hello</title><items><item id="1">first</item></items></root>
```

## API

### Document Creation

```go
// Full document
doc := uxml.NewDoc("root", uxml.Attrib{"key": "value"})

// Quick wrapper for simple text elements
doc := uxml.Wrap("error", "something went wrong")
```

### Building Elements

```go
elem := parent.AddElem("tag", uxml.Attrib{"class": "x"})  // child element
elem.AddText("content")                                     // text node
elem.AddTextf("count: %d", 42)                             // formatted text
elem.AddTextElem("li", "item text", uxml.Attrib{"id": "1"}) // element + text shorthand
elem.Add("mixed ", someNode, " content")                    // mixed children
```

### Special Nodes

```go
elem.AddComment(" TODO: fix this ")   // <!-- TODO: fix this -->
elem.AddCDATA("raw <content>")        // <![CDATA[raw <content>]]>
elem.AddPI("xml-stylesheet", `type="text/xsl" href="s.xsl"`) // <?xml-stylesheet ...?>
```

### Attribute Builder

```go
// Chainable attribute construction
doc := uxml.NewDoc("root", uxml.Attr("one", 1).Set("two", "2").Set("flag", true))
```

### Tree Manipulation

```go
elem.RemoveChild(node)       // remove a child node
elem.RemoveAttr("key")       // remove an attribute
items := elem.FindElem("li") // find direct children by tag
clone := elem.Clone()        // deep copy a subtree
```

### Iteration

```go
for _, child := range root.Children() {
    if child.Type() == uxml.NodeElem {
        child.(uxml.Elem).Attrib()["visible"] = "true"
    }
}
```

### Serialization

```go
// Compact output
doc.WriteTo(writer)
fmt.Println(doc)           // String() via fmt.Stringer
fmt.Println(elem.String()) // element fragment

// Pretty-printed (via concrete type)
root.(*uxml.elem) // not exported — use WriteIndentedTo on the internal type
```

### Node Types

| Constant | Description |
|---|---|
| `NodeElem` | Element node |
| `NodeText` | Text node |
| `NodeComment` | Comment node |
| `NodeCDATA` | CDATA section |
| `NodePI` | Processing instruction |

## Design Principles

- **Write-only** — builds XML, doesn't parse it
- **Zero dependencies** — standard library only
- **Interface-driven** — depend on `Doc`, `Elem`, `Text`, `Node`
- **Fluent** — chainable API for concise construction
- **Minimal** — does one thing well

## License

See [LICENSE](LICENSE).
