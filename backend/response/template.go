package response

import (
	"fmt"
	"reflect"

	"github.com/vologzhan/maker-common/strcase"
	"github.com/vologzhan/maker/template"
)

// TemplateTree — дерево шаблонов в том виде, в каком его распарсил движок maker.
type TemplateTree struct {
	Items []TemplateFs `json:"items"`
}

// TemplateFs — директория или файл шаблона. Имя тоже шаблон, поэтому это список узлов.
type TemplateFs struct {
	Name []TemplateNode `json:"name"`
	// KeyPath — имя начиналось с `{!}`: движок вырезает этот узел из имени
	// и вместо него связывает директории цепочкой Dir.NextInKeyPath
	KeyPath  bool           `json:"key_path,omitempty"`
	IsDir    bool           `json:"is_dir"`
	Children []TemplateFs   `json:"children,omitempty"`
	Content  []TemplateNode `json:"content,omitempty"`
}

// TemplateNode — узел шаблона, тип задаётся полем Type.
type TemplateNode struct {
	Type string `json:"type"`

	// text
	Value string `json:"value,omitempty"`

	// line_feed
	Count int `json:"count,omitempty"`

	// insert
	Namespace  string `json:"namespace,omitempty"`
	InsertName string `json:"name,omitempty"`
	IsKey      bool   `json:"key,omitempty"`
	Case       string `json:"case,omitempty"`

	// template, insert (литерал условия)
	Entry bool           `json:"entry,omitempty"`
	Items []TemplateNode `json:"items,omitempty"`

	// imports
	Imports []TemplateImport `json:"imports,omitempty"`
}

type TemplateImport struct {
	Name  []TemplateNode `json:"name"`
	Alias []TemplateNode `json:"alias,omitempty"`
	Entry bool           `json:"entry,omitempty"`
}

const (
	NodeText     = "text"
	NodeLineFeed = "line_feed"
	NodeInsert   = "insert"
	NodeTemplate = "template"
	NodeImports  = "imports"
	NodeKey      = "key"
)

// NewTemplateTree строит ответ из корневой директории шаблона.
// Корень (его имя — служебная вставка path) не выводится, отдаются его элементы.
func NewTemplateTree(root *template.Dir) (*TemplateTree, error) {
	items, err := newTemplateFsSlice(root, root.Items)
	if err != nil {
		return nil, err
	}

	return &TemplateTree{items}, nil
}

func newTemplateFsSlice(parent *template.Dir, nodes []template.Node) ([]TemplateFs, error) {
	items := make([]TemplateFs, 0, len(nodes))
	for _, node := range nodes {
		item, err := newTemplateFs(node)
		if err != nil {
			return nil, err
		}
		item.KeyPath = isKeyPathEnd(parent, node)
		items = append(items, item)
	}

	return items, nil
}

func newTemplateFs(node template.Node) (TemplateFs, error) {
	switch n := node.(type) {
	case *template.Dir:
		children, err := newTemplateFsSlice(n, n.Items)
		if err != nil {
			return TemplateFs{}, err
		}

		return TemplateFs{
			Name:     newTemplateNodes(n.Name),
			IsDir:    true,
			Children: children,
		}, nil
	case *template.File:
		return TemplateFs{
			Name:    newTemplateNodes(n.Name),
			Content: newTemplateNodes(n.Content),
		}, nil
	default:
		return TemplateFs{}, fmt.Errorf("response: unexpected fs node type '%T'", node)
	}
}

// isKeyPathEnd — узел последний в цепочке NextInKeyPath, то есть именно у него был `{!}`.
func isKeyPathEnd(parent *template.Dir, node template.Node) bool {
	if parent.NextInKeyPath == nil || parent.NextInKeyPath.(template.Node) != node {
		return false
	}

	dir, ok := node.(*template.Dir)

	return !ok || dir.NextInKeyPath == nil
}

func newTemplateNodes(nodes []template.Node) []TemplateNode {
	out := make([]TemplateNode, 0, len(nodes))
	for _, node := range nodes {
		out = append(out, newTemplateNode(node))
	}

	return out
}

func newTemplateNode(node template.Node) TemplateNode {
	switch n := node.(type) {
	case *template.Word:
		return TemplateNode{Type: NodeText, Value: n.Value}
	case *template.Separator:
		return TemplateNode{Type: NodeText, Value: n.Value}
	case *template.LineFeed:
		return TemplateNode{Type: NodeLineFeed, Count: n.Value}
	case *template.Insert:
		return TemplateNode{
			Type:       NodeInsert,
			Namespace:  n.Namespace,
			InsertName: n.Name,
			IsKey:      n.IsKey,
			Case:       caseName(n.Func),
			Items:      newTemplateNodes(n.Items),
		}
	case *template.Template:
		return TemplateNode{
			Type:  NodeTemplate,
			Entry: n.Entry,
			Items: newTemplateNodes(n.Items),
		}
	case *template.Imports:
		imports := make([]TemplateImport, 0, len(n.Items))
		for _, imp := range n.Items {
			imports = append(imports, TemplateImport{
				Name:  newTemplateNodes(imp.Name),
				Alias: newTemplateNodes(imp.Alias),
				Entry: imp.Entry,
			})
		}

		return TemplateNode{Type: NodeImports, Imports: imports}
	default:
		// единственный неэкспортируемый тип узла движка — key (`▶⬇◀`, `{!}`)
		return TemplateNode{Type: NodeKey}
	}
}

var caseNames = map[uintptr]string{
	funcPointer(strcase.ToCamel):         "camel",
	funcPointer(strcase.ToKebab):         "kebab",
	funcPointer(strcase.ToPascal):        "pascal",
	funcPointer(strcase.ToSnake):         "snake",
	funcPointer(strcase.ToScreamerSnake): "screamer_snake",
	funcPointer(strcase.ToSentence):      "sentence",
}

// caseName — имя регистра, в котором вставка выводит значение (Insert.Func).
func caseName(f func(string) string) string {
	if f == nil {
		return ""
	}

	return caseNames[funcPointer(f)]
}

func funcPointer(f func(string) string) uintptr {
	return reflect.ValueOf(f).Pointer()
}
