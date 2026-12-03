package ui

import (
	"complex/internal/client"
	"complex/internal/model"
	"strings"
	"testing"
)

func TestEveryFeatureHasPresentation(t *testing.T) {
	seen := map[string]bool{}
	for _, section := range Sections() {
		for _, id := range section.IDs {
			seen[id] = true
			s := Spec(id)
			if s.Feature.ID != id || s.Feature.Name == "" || s.Notice == "" {
				t.Fatal("missing action", id)
			}
			if strings.ContainsAny(s.Feature.Mode, "DU") && !strings.Contains(s.Notice, "Учебная имитация") {
				t.Fatal("unlabelled imitation", id)
			}
			keys := map[string]bool{}
			for _, f := range s.Fields {
				if keys[f.Key] || f.Label == "" {
					t.Fatal("bad form", id)
				}
				keys[f.Key] = true
			}
		}
	}
	for _, f := range model.Catalog() {
		if !seen[f.ID] {
			t.Fatal("inaccessible feature", f.ID)
		}
	}
}
func TestFormsAndGroupedTargets(t *testing.T) {
	for _, id := range []string{"F03", "F15", "F20", "F22", "A01", "A09", "A10", "A15", "F04", "A14", "F46"} {
		s := Spec(id)
		values := map[string]string{}
		for _, f := range s.Fields {
			values[f.Key] = f.Default
		}
		a := FormArgs(values)
		switch id {
		case "F03":
			if a.Name == "" || a.Path == "" {
				t.Fatal(id)
			}
		case "F15":
			if a.Text == "" {
				t.Fatal(id)
			}
		case "F20", "A01":
			if a.Path == "" {
				t.Fatal(id)
			}
		case "F22":
			if a.Path == "" || a.To == "" || a.Path == a.To {
				t.Fatal(id)
			}
		case "A09", "A10", "A15":
			if a.Value == "" {
				t.Fatal(id)
			}
		}
	}
	a := FormArgs(map[string]string{"enabled": "Остановить просмотр"})
	if a.Enabled == nil || *a.Enabled {
		t.Fatal("stop")
	}
	a = FormArgs(map[string]string{"enabled": "Начать просмотр"})
	if a.Enabled == nil || !*a.Enabled {
		t.Fatal("start")
	}
	m := &nodeTable{rows: []client.Node{{Name: "A", Address: "127.0.0.1:1"}, {Name: "B", Address: "127.0.0.1:2"}}, checked: map[string]bool{}}
	if len(m.targets(-1)) != 0 || m.targets(0)[0].Name != "A" {
		t.Fatal("single selection")
	}
	_ = m.SetChecked(0, true)
	_ = m.SetChecked(1, true)
	if len(m.targets(0)) != 2 {
		t.Fatal("group selection")
	}
	_ = m.SetChecked(0, false)
	if m.targets(0)[0].Name != "B" {
		t.Fatal("unchecked node leaked")
	}
}
func TestResultsUnicodeEmptyAndIndependentState(t *testing.T) {
	n := ResultsTree("Узел Юникод", map[string]any{"path": "samples/пример.txt", "empty": []any{}})
	if n.Text != "Узел Юникод" || len(n.Children) != 2 || !strings.Contains(n.Children[0].Text, "пусто") {
		t.Fatalf("%+v", n)
	}
	if !strings.Contains(Summary(nil), "Выберите") {
		t.Fatal("empty state")
	}
	a := model.New("A").Snapshot()
	b := model.New("B").Snapshot()
	if !strings.Contains(Summary(&a), "A") || !strings.Contains(Summary(&b), "B") {
		t.Fatal("wrong node summary")
	}
	tree := &resultTree{}
	tree.reset([]*ValueNode{n})
	if tree.RootCount() != 1 || tree.RootAt(0).ChildCount() != 2 || tree.RootAt(0).ChildAt(0).Parent() != tree.RootAt(0) {
		t.Fatal("tree binding")
	}
}

func TestFileHierarchy(t *testing.T) {
	tree := FileResults("Файлы", []map[string]any{{"Path": "samples", "Directory": true}, {"Path": "samples/пример.txt", "Size": 70}, {"Path": "empty", "Directory": true}})
	if len(tree.Children) != 2 || tree.Children[0].Text != "samples" || len(tree.Children[0].Children) != 1 || !strings.Contains(tree.Children[0].Children[0].Text, "пример.txt") {
		t.Fatal("wrong hierarchy", tree)
	}
}
