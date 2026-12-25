package details

import (
	"fmt"
	"strings"
)

const (
	// maxDepth stops nesting sections; deeper values are shown as compact JSON.
	maxDepth = 12
	// maxTableColumns is the widest array of objects drawn as a table. Wider
	// ones are drawn as one section per element.
	maxTableColumns = 8
	// maxInlineList is the longest scalar list joined on one line.
	maxInlineList = 100
)

// generic renders any JSON value: scalar fields as an aligned key/value
// block, nested objects as indented sections, arrays of flat objects as
// tables and AWS tag lists as a Key/Value table.
func generic(p *page, v any) {
	writeValue(p, 0, "", v, 0)
}

func writeValue(p *page, indent int, title string, v any, depth int) {
	if depth > maxDepth {
		v = compact(v)
	}
	switch t := v.(type) {
	case *object:
		if title != "" {
			p.heading(indent, title)
			indent += 2
		}
		writeObject(p, indent, t, depth)
	case []any:
		writeArray(p, indent, title, t, depth)
	default:
		if title != "" {
			p.fields(indent, []field{{title, str(t)}})
			return
		}
		p.line(indent, str(t))
	}
}

// writeObject writes the scalar fields of o first, then one section per
// nested value, in document order.
func writeObject(p *page, indent int, o *object, depth int) {
	if o == nil {
		return
	}
	var ff []field
	var nested []string
	for _, k := range o.keys {
		v := o.vals[k]
		switch {
		case isEmpty(v):
		case isScalar(v):
			ff = append(ff, field{k, str(v)})
		case depth >= maxDepth:
			ff = append(ff, field{k, compact(v)})
		case isScalarList(v):
			ff = append(ff, field{k, scalarList(arr(v))})
		default:
			nested = append(nested, k)
		}
	}
	if len(ff) > 0 {
		p.gap()
		p.fields(indent, ff)
	}
	for _, k := range nested {
		writeValue(p, indent, k, o.vals[k], depth+1)
	}
}

// writeArray writes an array: tag lists and arrays of flat objects as a
// table, anything else as one section per element.
func writeArray(p *page, indent int, title string, a []any, depth int) {
	label := title
	if label == "" {
		label = "Items"
	}
	if rows, ok := tagsOf(a); ok {
		p.tags(indent, fmt.Sprintf("%s (%d)", label, len(rows)), rows)
		return
	}
	if isScalarList(a) {
		if title == "" {
			for _, e := range a {
				p.line(indent, str(e))
			}
			return
		}
		p.gap()
		p.fields(indent, []field{{title, scalarList(a)}})
		return
	}
	if cols, ok := tableColumns(a); ok {
		p.heading(indent, fmt.Sprintf("%s (%d)", label, len(a)))
		rows := make([][]string, 0, len(a))
		for _, e := range a {
			o := obj(e)
			r := make([]string, len(cols))
			for i, c := range cols {
				r[i] = cell(o.get(c))
			}
			rows = append(rows, r)
		}
		p.table(indent, cols, rows)
		return
	}
	for i, e := range a {
		writeValue(p, indent, fmt.Sprintf("%s[%d]", label, i), e, depth+1)
	}
}

// tableColumns returns the union of keys when every element of a is an
// object holding only scalars or scalar lists, and the union is narrow
// enough for a table. Empty values do not count as columns.
func tableColumns(a []any) ([]string, bool) {
	var cols []string
	seen := map[string]bool{}
	for _, e := range a {
		o := obj(e)
		if o == nil {
			return nil, false
		}
		for _, k := range o.keys {
			v := o.vals[k]
			if isEmpty(v) {
				continue
			}
			if !isScalar(v) && !isScalarList(v) {
				return nil, false
			}
			if !seen[k] {
				seen[k] = true
				cols = append(cols, k)
			}
		}
	}
	if len(cols) == 0 || len(cols) > maxTableColumns {
		return nil, false
	}
	return cols, true
}

// cell formats a table cell value.
func cell(v any) string {
	if a, ok := v.([]any); ok {
		parts := make([]string, len(a))
		for i, e := range a {
			parts[i] = str(e)
		}
		return strings.Join(parts, ", ")
	}
	return str(v)
}

// isScalarList reports a non-empty array holding only scalars.
func isScalarList(v any) bool {
	a, ok := v.([]any)
	if !ok || len(a) == 0 {
		return false
	}
	for _, e := range a {
		if !isScalar(e) {
			return false
		}
	}
	return true
}

// scalarList joins a short list on one line, or puts a long one on one line
// per element.
func scalarList(a []any) string {
	parts := make([]string, len(a))
	n := 0
	for i, e := range a {
		parts[i] = str(e)
		n += len(parts[i]) + 2
	}
	if n <= maxInlineList {
		return strings.Join(parts, ", ")
	}
	return strings.Join(parts, "\n")
}
