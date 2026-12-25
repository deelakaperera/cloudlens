package details

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strings"
)

// object is a JSON object that keeps its keys in document order, so the
// details read in the same order as the JSON.
type object struct {
	keys []string
	vals map[string]any
}

// get returns the value of key, or nil.
func (o *object) get(key string) any {
	if o == nil {
		return nil
	}
	return o.vals[key]
}

// errTrailing reports text after the first JSON value.
var errTrailing = errors.New("trailing data after JSON value")

// parse decodes one JSON document. Objects become *object, arrays []any,
// numbers json.Number; strings, bools and null decode as usual.
func parse(raw string) (any, error) {
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.UseNumber()
	v, err := decodeValue(dec)
	if err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, errTrailing
	}
	return v, nil
}

func decodeValue(dec *json.Decoder) (any, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch t := tok.(type) {
	case json.Delim:
		switch t {
		case '{':
			o := &object{vals: map[string]any{}}
			for dec.More() {
				kt, err := dec.Token()
				if err != nil {
					return nil, err
				}
				k, ok := kt.(string)
				if !ok {
					return nil, errors.New("object key is not a string")
				}
				v, err := decodeValue(dec)
				if err != nil {
					return nil, err
				}
				if _, seen := o.vals[k]; !seen {
					o.keys = append(o.keys, k)
				}
				o.vals[k] = v
			}
			if _, err := dec.Token(); err != nil {
				return nil, err
			}
			return o, nil
		case '[':
			a := []any{}
			for dec.More() {
				v, err := decodeValue(dec)
				if err != nil {
					return nil, err
				}
				a = append(a, v)
			}
			if _, err := dec.Token(); err != nil {
				return nil, err
			}
			return a, nil
		}
		return nil, errors.New("unexpected delimiter")
	default:
		return tok, nil
	}
}

// Accessors. Each one tolerates any input, so renderers can walk JSON of an
// unexpected shape without checks at every step.

// obj returns v as an object, or nil.
func obj(v any) *object {
	o, _ := v.(*object)
	return o
}

// arr returns v as an array, or nil.
func arr(v any) []any {
	a, _ := v.([]any)
	return a
}

// at follows a path of object keys from v.
func at(v any, path ...string) any {
	for _, k := range path {
		v = obj(v).get(k)
	}
	return v
}

// str formats a scalar for display. null and containers give "".
func str(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case json.Number:
		return t.String()
	case bool:
		if t {
			return "true"
		}
		return "false"
	}
	return ""
}

// strAt is str(at(v, path...)).
func strAt(v any, path ...string) string {
	return str(at(v, path...))
}

// isScalar reports whether v is a string, number or bool.
func isScalar(v any) bool {
	switch v.(type) {
	case string, json.Number, bool:
		return true
	}
	return false
}

// isEmpty reports values not worth showing: null, "", {} and [].
func isEmpty(v any) bool {
	switch t := v.(type) {
	case nil:
		return true
	case string:
		return t == ""
	case *object:
		return t == nil || len(t.keys) == 0
	case []any:
		return len(t) == 0
	}
	return false
}

// compact formats any value on one line: scalars as text, containers as
// compact JSON.
func compact(v any) string {
	if isScalar(v) || v == nil {
		return str(v)
	}
	var b bytes.Buffer
	writeJSON(&b, v)
	return b.String()
}

func writeJSON(b *bytes.Buffer, v any) {
	switch t := v.(type) {
	case *object:
		b.WriteByte('{')
		if t != nil {
			for i, k := range t.keys {
				if i > 0 {
					b.WriteByte(',')
				}
				kb, _ := json.Marshal(k)
				b.Write(kb)
				b.WriteByte(':')
				writeJSON(b, t.vals[k])
			}
		}
		b.WriteByte('}')
	case []any:
		b.WriteByte('[')
		for i, e := range t {
			if i > 0 {
				b.WriteByte(',')
			}
			writeJSON(b, e)
		}
		b.WriteByte(']')
	case json.Number:
		b.WriteString(t.String())
	default:
		vb, err := json.Marshal(t)
		if err != nil {
			b.WriteString("null")
			return
		}
		b.Write(vb)
	}
}

// tagsOf returns the Key/Value pairs of an AWS tag list ([{"Key","Value"}]),
// or ok=false when v is not one.
func tagsOf(v any) (rows [][]string, ok bool) {
	a := arr(v)
	if len(a) == 0 {
		return nil, false
	}
	for _, e := range a {
		o := obj(e)
		if o == nil {
			return nil, false
		}
		k, kok := o.vals["Key"]
		if !kok {
			return nil, false
		}
		for _, name := range o.keys {
			if name != "Key" && name != "Value" {
				return nil, false
			}
		}
		rows = append(rows, []string{str(k), str(o.get("Value"))})
	}
	return rows, true
}

// nameTag returns the value of the "Name" tag in an AWS tag list, the JSON
// counterpart of aws.NameTag.
func nameTag(v any) string {
	rows, _ := tagsOf(v)
	for _, r := range rows {
		if r[0] == "Name" {
			return r[1]
		}
	}
	return ""
}
