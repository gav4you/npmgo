package mdastutilphrasing

import (
	"sync"
	"testing"

	"github.com/gav4you/npmgo/internal/jsvalue"
)

func TestTypes(t *testing.T) {
	for _, typ := range []string{"break", "delete", "emphasis", "footnote", "footnoteReference", "image",
		"imageReference", "inlineCode", "inlineMath", "link", "linkReference", "mdxJsxTextElement", "mdxTextExpression",
		"strong", "text", "textDirective"} {
		if !Phrasing.Call(jsvalue.NewObject("type", typ), jsvalue.Undefined{}, jsvalue.Undefined{}) {
			t.Errorf("%s is no phrasing", typ)
		}
	}
	for _, v := range []any{jsvalue.NewObject("type", "html"), jsvalue.NewObject("type", "paragraph"),
		jsvalue.NewObject(), "text", nil, jsvalue.Undefined{}} {
		if Phrasing.Call(v, jsvalue.Undefined{}, jsvalue.Undefined{}) {
			t.Errorf("%#v is phrasing", v)
		}
	}
	if Phrasing.JSTypeOf() != "function" {
		t.Error("typeof")
	}
}

func TestConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				if !Phrasing.Call(jsvalue.NewObject("type", "text"), jsvalue.Undefined{}, jsvalue.Undefined{}) {
					t.Error("text is no phrasing")
					return
				}
			}
		}()
	}
	wg.Wait()
}
