// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark 4.0.2 (dev/lib/initialize/content.js, whose compiled form
// is lib/initialize/content.js).

package micromark

import (
	micromarkfactoryspace "github.com/gav4you/npmgo/pkgs/micromark-factory-space"
	micromarkutilcharacter "github.com/gav4you/npmgo/pkgs/micromark-util-character"
	symbol "github.com/gav4you/npmgo/pkgs/micromark-util-symbol"
)

// contentConstruct is the original's `content`: the initial construct of content (definitions, then a paragraph).
var contentConstruct = &InitialConstruct{Initialize: initializeContent}

func initializeContent(self *TokenizeContext, effects *Effects) State {
	var contentStart, afterContentStartConstruct, paragraphInitial, lineStart, data State
	var previous *Token

	afterContentStartConstruct = newState("afterContentStartConstruct", func(code Code) State {
		assert(code == symbol.Codes.Eof || micromarkutilcharacter.MarkdownLineEnding(code), "expected eol or eof")

		if code == symbol.Codes.Eof {
			effects.Consume(code)
			return nil
		}

		effects.Enter(symbol.Types.LineEnding, nil)
		effects.Consume(code)
		effects.Exit(symbol.Types.LineEnding)
		return micromarkfactoryspace.FactorySpace(effects, contentStart, symbol.Types.LinePrefix)
	})

	paragraphInitial = newState("paragraphInitial", func(code Code) State {
		assert(
			code != symbol.Codes.Eof && !micromarkutilcharacter.MarkdownLineEnding(code),
			"expected anything other than a line ending or EOF",
		)
		effects.Enter(symbol.Types.Paragraph, nil)
		return lineStart.Fn(code)
	})

	lineStart = newState("lineStart", func(code Code) State {
		token := effects.Enter(symbol.Types.ChunkText, &Token{
			ContentType: symbol.Constants.ContentTypeText,
			Previous:    previous,
		})

		if previous != nil {
			previous.Next = token
		}

		previous = token

		return data.Fn(code)
	})

	data = newState("data", func(code Code) State {
		if code == symbol.Codes.Eof {
			effects.Exit(symbol.Types.ChunkText)
			effects.Exit(symbol.Types.Paragraph)
			effects.Consume(code)
			return nil
		}

		if micromarkutilcharacter.MarkdownLineEnding(code) {
			effects.Consume(code)
			effects.Exit(symbol.Types.ChunkText)
			return lineStart
		}

		// Data.
		effects.Consume(code)
		return data
	})

	contentStart = effects.Attempt(
		self.Parser.Constructs.Get("contentInitial"),
		afterContentStartConstruct,
		paragraphInitial,
	)

	return contentStart
}
