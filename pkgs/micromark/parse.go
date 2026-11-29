// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark 4.0.2 (dev/lib/parse.js, whose compiled form is
// lib/parse.js).

package micromark

import (
	micromarkutilcombineextensions "github.com/gav4you/npmgo/pkgs/micromark-util-combine-extensions"
	micromarkutiltypes "github.com/gav4you/npmgo/pkgs/micromark-util-types"
)

// Parse makes a parser: the constructs (the default ones combined with options' extensions) and the creators of the
// tokenizers of each content type. options can be nil.
func Parse(options *ParseOptions) *ParseContext {
	settings := options
	if settings == nil {
		settings = &ParseOptions{}
	}
	extensions := append([]*Extension{defaultConstructs}, settings.Extensions...)
	constructs := micromarkutilcombineextensions.CombineExtensions(extensions)

	parser := &ParseContext{}

	// create makes the creator of tokenizers that start with initial.
	create := func(initial *InitialConstruct) micromarkutiltypes.Create {
		return func(from *Point) *TokenizeContext {
			return createTokenizer(parser, initial, from)
		}
	}

	parser.Constructs = constructs
	parser.Content = create(contentConstruct)
	parser.Defined = &[]string{}
	parser.Document = create(documentConstruct)
	parser.Flow = create(flowConstruct)
	parser.Lazy = map[int]bool{}
	parser.String = create(stringConstruct)
	parser.Text = create(textConstruct)

	return parser
}
