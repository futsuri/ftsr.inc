package ui

import (
	"complex/internal/client"
	"fmt"
	"github.com/lxn/walk"
)

type nodeTable struct {
	walk.TableModelBase
	rows    []client.Node
	checked map[string]bool
	changed func()
}

func (m *nodeTable) RowCount() int { return len(m.rows) }
func (m *nodeTable) Value(row, col int) any {
	if row < 0 || row >= len(m.rows) {
		return ""
	}
	n := m.rows[row]
	switch col {
	case 0:
		return n.Name
	case 1:
		return n.Address
	case 2:
		if n.Online {
			return "Доступен"
		}
		return "Нет связи"
	case 3:
		return fmt.Sprintf("%.1f мс", n.LatencyMS)
	}
	return ""
}
func (m *nodeTable) Checked(row int) bool { return m.checked[m.rows[row].Address] }
func (m *nodeTable) SetChecked(row int, value bool) error {
	m.checked[m.rows[row].Address] = value
	if m.changed != nil {
		m.changed()
	}
	return nil
}
func (m *nodeTable) targets(current int) []client.Node {
	out := []client.Node{}
	for _, n := range m.rows {
		if m.checked[n.Address] {
			out = append(out, n)
		}
	}
	if len(out) == 0 && current >= 0 && current < len(m.rows) {
		out = append(out, m.rows[current])
	}
	return out
}

type rowsTable struct {
	walk.TableModelBase
	rows [][]string
}

func (m *rowsTable) RowCount() int { return len(m.rows) }
func (m *rowsTable) Value(row, col int) any {
	if row < 0 || row >= len(m.rows) || col < 0 || col >= len(m.rows[row]) {
		return ""
	}
	return m.rows[row][col]
}

type treeItem struct {
	node     *ValueNode
	parent   *treeItem
	children []*treeItem
}

func (n *treeItem) Text() string { return n.node.Text }
func (n *treeItem) Parent() walk.TreeItem {
	if n.parent == nil {
		return nil
	}
	return n.parent
}
func (n *treeItem) ChildCount() int             { return len(n.children) }
func (n *treeItem) ChildAt(i int) walk.TreeItem { return n.children[i] }
func convertNode(n *ValueNode, parent *treeItem) *treeItem {
	item := &treeItem{node: n, parent: parent}
	for _, child := range n.Children {
		item.children = append(item.children, convertNode(child, item))
	}
	return item
}

type resultTree struct {
	walk.TreeModelBase
	roots []*treeItem
}

func (m *resultTree) RootCount() int             { return len(m.roots) }
func (m *resultTree) RootAt(i int) walk.TreeItem { return m.roots[i] }
func (m *resultTree) reset(nodes []*ValueNode) {
	m.roots = nil
	for _, n := range nodes {
		m.roots = append(m.roots, convertNode(n, nil))
	}
	m.PublishItemsReset(nil)
}
