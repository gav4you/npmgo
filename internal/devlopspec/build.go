// Package devlopspec builds Go values from the value specs of parity/devlop/cases.json, in npmgo's model of
// JavaScript values (internal/jsvalue), as parity/oracle_devlop.cjs builds JavaScript values from them: the cases'
// "comment" describes the specs.
//
// Written for the dequal and devlop ports (MIT, Copyright (c) 2026 npmgo contributors).
package devlopspec

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/big"
	"strconv"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

// Builder builds values from specs. The specs built by one Builder share their ids: the same symbol, function or
// object for the same id, as in one run of the oracle.
type Builder struct {
	refs map[string]any
	syms map[string]jsvalue.Symbol
	fns  map[string]any
}

// New returns a Builder with no ids yet.
func New() *Builder {
	return &Builder{refs: map[string]any{}, syms: map[string]jsvalue.Symbol{}, fns: map[string]any{}}
}

// None reports whether raw is the spec {"$": "none"}: no argument at all.
func None(raw json.RawMessage) bool {
	var s struct {
		Tag string `json:"$"`
	}
	return bytes.HasPrefix(bytes.TrimSpace(raw), []byte("{")) && json.Unmarshal(raw, &s) == nil && s.Tag == "none"
}

type spec struct {
	Tag     string               `json:"$"`
	V       string               `json:"v"`
	ID      string               `json:"id"`
	Props   [][2]json.RawMessage `json:"props"`
	Items   []json.RawMessage    `json:"items"`
	Entries [][2]json.RawMessage `json:"entries"`
	Depth   int                  `json:"depth"`
	Leaf    json.RawMessage      `json:"leaf"`
	Ms      json.RawMessage      `json:"ms"`
	Src     string               `json:"src"`
	Flags   string               `json:"flags"`
	Kind    string               `json:"kind"`
	Msg     string               `json:"msg"`
	ByteArr []int                `json:"bytes"`
	Off     int                  `json:"off"`
	Len     *int                 `json:"len"`
}

func kindOf(name string) jsvalue.TypedArrayKind {
	for k := jsvalue.Int8Array; k <= jsvalue.BigUint64Array; k++ {
		if k.String() == name {
			return k
		}
	}
	panic("devlopspec: unknown typed array " + name)
}

// Build returns the value of the spec raw.
func (b *Builder) Build(raw json.RawMessage) any {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		panic("devlopspec: empty spec")
	}
	if raw[0] != '{' {
		var v any
		if err := json.Unmarshal(raw, &v); err != nil {
			panic(err)
		}
		if _, isList := v.([]any); isList {
			panic("devlopspec: a JSON array is not a spec: " + string(raw))
		}
		return v // nil, a bool, a float64 or a string
	}
	var s spec
	if err := json.Unmarshal(raw, &s); err != nil {
		panic(err)
	}
	switch s.Tag {
	case "undef":
		return jsvalue.Undefined{}
	case "num":
		f, err := strconv.ParseFloat(s.V, 64)
		if err != nil {
			panic(err)
		}
		return f
	case "big":
		n, ok := new(big.Int).SetString(s.V, 10)
		if !ok {
			panic("devlopspec: bad BigInt " + s.V)
		}
		return n
	case "sym":
		if sym, ok := b.syms[s.ID]; ok {
			return sym
		}
		sym := jsvalue.NewSymbol(s.ID)
		b.syms[s.ID] = sym
		return sym
	case "fn":
		if f, ok := b.fns[s.ID]; ok {
			return f
		}
		id := s.ID
		f := func() string { return id } // a closure of its own (it captures id), so a function of its own
		b.fns[s.ID] = f
		return f
	case "ref":
		v, ok := b.refs[s.ID]
		if !ok {
			panic("devlopspec: unknown ref " + s.ID)
		}
		return v
	case "obj":
		o := &jsvalue.Object{}
		b.register(s.ID, o)
		for _, kv := range s.Props {
			var k string
			if err := json.Unmarshal(kv[0], &k); err != nil {
				panic(err)
			}
			o.Set(k, b.Build(kv[1])) // a data property of its own, like Object.defineProperty (__proto__ too)
		}
		return o
	case "arr":
		a := jsvalue.NewArray()
		b.register(s.ID, a)
		for _, it := range s.Items {
			a.Push(b.Build(it))
		}
		return a
	case "map":
		m := jsvalue.NewMap()
		b.register(s.ID, m)
		for _, kv := range s.Entries {
			m.Set(b.Build(kv[0]), b.Build(kv[1]))
		}
		return m
	case "set":
		set := jsvalue.NewSet()
		b.register(s.ID, set)
		for _, it := range s.Items {
			set.Add(b.Build(it))
		}
		return set
	case "nest":
		v := b.Build(s.Leaf)
		for i := 0; i < s.Depth; i++ {
			v = jsvalue.NewArray(v)
		}
		return v
	case "cyc":
		o := &jsvalue.Object{}
		o.Set("self", o)
		return o
	case "date":
		return jsvalue.NewDate(jsvalue.Float(b.Build(s.Ms)))
	case "re":
		return &jsvalue.RegExp{Source: s.Src, Flags: s.Flags}
	case "err":
		switch s.Kind {
		case "Error":
			return &jsvalue.Error{Message: s.Msg}
		case "TypeError":
			return &jsvalue.TypeError{Message: s.Msg}
		case "RangeError":
			return &jsvalue.RangeError{Message: s.Msg}
		}
		panic("devlopspec: unknown error kind " + s.Kind)
	case "buf":
		return jsvalue.NewArrayBuffer(byteList(s.ByteArr))
	case "ta":
		buf := jsvalue.NewArrayBuffer(byteList(s.ByteArr))
		if s.Len != nil {
			return jsvalue.NewTypedArray(kindOf(s.Kind), buf, s.Off, *s.Len)
		}
		return jsvalue.NewTypedArray(kindOf(s.Kind), buf, s.Off)
	case "dv":
		buf := jsvalue.NewArrayBuffer(byteList(s.ByteArr))
		if s.Len != nil {
			return jsvalue.NewDataView(buf, s.Off, *s.Len)
		}
		return jsvalue.NewDataView(buf, s.Off)
	}
	panic(fmt.Sprintf("devlopspec: unknown spec %s", raw))
}

func (b *Builder) register(id string, v any) {
	if id == "" {
		return
	}
	if _, dup := b.refs[id]; dup {
		panic("devlopspec: id used twice: " + id)
	}
	b.refs[id] = v
}

func byteList(list []int) []byte {
	out := make([]byte, len(list))
	for i, n := range list {
		if n < 0 || n > 255 {
			panic("devlopspec: not a byte: " + strconv.Itoa(n))
		}
		out[i] = byte(n)
	}
	return out
}
