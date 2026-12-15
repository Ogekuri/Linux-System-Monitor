package cli

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/rivo/uniseg"
)

// @brief Measure terminal cells and draw a rectangular table.
// @satisfies DES-013 DES-053 DES-054 DES-055 DES-056 DES-102
func table(headers []string, rows [][]string) []string {
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = uniseg.StringWidth(h)
		for _, row := range rows {
			widths[i] = max(widths[i], uniseg.StringWidth(row[i]))
		}
	}
	border := func(left, bar, junction, right string) string {
		parts := make([]string, len(widths))
		for i, w := range widths {
			parts[i] = strings.Repeat(bar, w+2)
		}
		return left + strings.Join(parts, junction) + right
	}
	line := func(row []string) string {
		parts := make([]string, len(widths))
		for i, cell := range row {
			parts[i] = cell + strings.Repeat(" ", widths[i]-uniseg.StringWidth(cell))
		}
		return "│ " + strings.Join(parts, " │ ") + " │"
	}
	lines := []string{border("╭", "─", "┬", "╮"), line(headers), border("╞", "═", "╪", "╡")}
	for i, row := range rows {
		if i > 0 {
			lines = append(lines, border("├", "─", "┼", "┤"))
		}
		lines = append(lines, line(row))
	}
	return append(lines, border("╰", "─", "┴", "╯"))
}

type node struct {
	heading  string
	details  []string
	children []node
}

// @brief Emit node details and descendants with the owning prefix.
// @satisfies DES-012
func (n node) write(b *strings.Builder, prefix string) {
	for _, line := range n.details {
		fmt.Fprintln(b, prefix+line)
	}
	for i, child := range n.children {
		edge, indent := "├── ", "│   "
		if i == len(n.children)-1 {
			edge, indent = "└── ", "    "
		}
		fmt.Fprintln(b, prefix+edge+child.heading)
		child.write(b, prefix+indent)
	}
}

// @brief Mark the current value and default state for any schema parameter kind.
// @satisfies DES-109 REQ-019
func (p parameter) printNode(value any) node {
	status := "(default)"
	if !p.isDefault(value) {
		status = "(custom | default: " + compact(p.def) + ")"
	}
	heading := p.name + " = " + compact(value) + " " + status
	switch p.kind {
	case kindSelection:
		valStr := value.(string)
		var rows [][]string
		for _, choice := range p.choices {
			marker := "[ ]"
			if choice == valStr {
				marker = "[*]"
			}
			rows = append(rows, []string{marker, compact(choice)})
		}
		return node{heading: heading, details: table([]string{"Sel", "Value"}, rows)}
	case kindInteger:
		rows := [][]string{
			{"Type", "Integer"},
			{"Range", fmt.Sprintf("%d..%d", p.min, p.max)},
			{"Current", compact(value)},
			{"Default", compact(p.def)},
		}
		return node{heading: heading, details: table([]string{"Property", "Value"}, rows)}
	default:
		rows := [][]string{
			{"Type", "String"},
			{"Current", compact(value)},
			{"Default", compact(p.def)},
		}
		return node{heading: heading, details: table([]string{"Property", "Value"}, rows)}
	}
}

// @brief Describe constraints and shell examples for one parameter.
// @satisfies DES-109 REQ-020
func (p parameter) infoNode(sectionName string) node {
	path := sectionName + ":" + p.name
	switch p.kind {
	case kindSelection:
		defStr := p.def.(string)
		details := []string{
			"Default : " + compact(defStr) + " (restored via: --unset " + path + ")",
			"Set cmd : --set " + path + " " + defStr,
			"Allowed Values:",
		}
		var rows [][]string
		for _, choice := range p.choices {
			marker, meaning := "", "-"
			if choice == defStr {
				marker = "default"
			}
			if code, ok := colors.Palette[choice]; ok {
				meaning = fmt.Sprintf("ANSI SGR %s (%s)", code[2:len(code)-1], strings.ReplaceAll(choice, "_", " "))
			}
			rows = append(rows, []string{choice, marker, meaning})
		}
		return node{
			heading: fmt.Sprintf("%s - [Selection: %d allowed values] %s", p.name, len(p.choices), p.description),
			details: append(details, table([]string{"Value", "Default", "Meaning"}, rows)...),
		}
	case kindInteger:
		defInt := p.def.(int)
		details := []string{
			"Default : " + compact(defInt) + " (restored via: --unset " + path + ")",
			"Set cmd : --set " + path + " " + strconv.Itoa(defInt),
		}
		rows := [][]string{
			{"Type", "Integer"},
			{"Minimum", strconv.Itoa(p.min)},
			{"Maximum", strconv.Itoa(p.max)},
			{"Default", compact(defInt)},
		}
		return node{
			heading: fmt.Sprintf("%s - [Integer: %d..%d] %s", p.name, p.min, p.max, p.description),
			details: append(details, table([]string{"Constraint", "Value"}, rows)...),
		}
	default:
		defStr := p.def.(string)
		example := defStr
		if example == "" || strings.ContainsAny(example, " \t'\"") {
			example = compact(defStr)
		}
		details := []string{
			"Default : " + compact(defStr) + " (restored via: --unset " + path + ")",
			"Set cmd : --set " + path + " " + example,
		}
		rows := [][]string{
			{"Type", "String"},
			{"Default", compact(defStr)},
		}
		return node{
			heading: fmt.Sprintf("%s - [String] %s", p.name, p.description),
			details: append(details, table([]string{"Constraint", "Value"}, rows)...),
		}
	}
}

// @brief Build the requested configuration subtree.
// @satisfies DES-012 DES-109 REQ-019 REQ-020
func render(payload object, selected *section, param *parameter, info bool) string {
	root := node{heading: "Application_Configuration - Current configuration"}
	if info {
		root.heading = "Application_Configuration - Configuration schema and command reference"
	}
	for _, s := range schema {
		if selected != nil && selected.name != s.name {
			continue
		}
		branch := node{heading: fmt.Sprintf("%s - [Path: %s] %s", s.name, s.name, s.description)}
		if info {
			branch.details = []string{"Full overwrite : --set " + s.name + " '" + compact(s.effective(nil)) + "'", "Reset block : --unset " + s.name}
		}
		values := s.effective(payload)
		for _, p := range s.params {
			if param != nil && p.name != param.name {
				continue
			}
			var child node
			if info {
				child = p.infoNode(s.name)
			} else {
				child = p.printNode(values[p.name])
			}
			branch.children = append(branch.children, child)
		}
		root.children = append(root.children, branch)
	}
	if selected != nil {
		root = root.children[0]
	}
	if param != nil {
		root = root.children[0]
	}
	var b strings.Builder
	fmt.Fprintln(&b, root.heading)
	for _, line := range root.details {
		fmt.Fprintln(&b, "    "+line)
	}
	root.details = nil
	root.write(&b, "")
	return b.String()
}
