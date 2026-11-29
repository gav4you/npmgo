// Copyright (c) Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Translated to Go by the npmgo contributors from micromark-util-types 2.0.2 (index.d.ts).

package micromarkutiltypes

// ParseOptions is the configuration of micromark's parse (index.d.ts's `ParseOptions`).
type ParseOptions struct {
	// Extensions are the syntax extensions, combined after the default constructs (none when nil).
	Extensions []*Extension
}

// CompileOptions is the configuration of micromark's HTML compiler (index.d.ts's `CompileOptions`).
type CompileOptions struct {
	// AllowDangerousHtml reports whether to allow (dangerous) HTML (default: false). The default still parses the HTML
	// according to CommonMark but shows it as text instead of as elements. Pass true for trusted content to get
	// actual HTML elements.
	AllowDangerousHtml bool
	// AllowDangerousProtocol reports whether to allow dangerous protocols in links and images (default: false). The
	// default drops URLs in links and images that use dangerous protocols. Pass true for trusted content to support
	// all protocols. URLs that have no protocol (which means it’s relative to the current page, such as
	// ./some/page.html) and URLs that have a safe protocol (for images: http, https; for links: http, https, irc,
	// ircs, mailto, xmpp), are safe. All other URLs are dangerous and dropped.
	AllowDangerousProtocol bool
	// DefaultLineEnding is the line ending to use when compiling to HTML, for line endings not in the value ("\r",
	// "\n" or "\r\n"; "" for undefined). Generally, micromark copies line endings in the markdown document over to the
	// compiled HTML. In some cases, such as `> a`, CommonMark requires that extra line endings are added:
	// <blockquote>\n<p>a</p>\n</blockquote>. To create that line ending, the document is checked for the first line
	// ending that is used. If there is no line ending, DefaultLineEnding is used. If that isn’t configured, "\n" is
	// used.
	DefaultLineEnding string
	// HtmlExtensions are the HTML extensions, combined after the default handlers (none when nil).
	HtmlExtensions []*HtmlExtension
}

// Options is the configuration of micromark (index.d.ts's `Options`, CompileOptions & ParseOptions).
type Options struct {
	CompileOptions
	ParseOptions
}

// CompileContext is the HTML compiler's context (index.d.ts's `CompileContext`): what a handler gets as self. A
// token's handler gets a copy of the compiler's own, with SliceSerialize of the event's tokenizer (the original calls
// it with a new object, `{sliceSerialize, ...context}`), so what it changes there is gone after it; a document handle
// gets the compiler's own, which has no SliceSerialize (calling it throws the original's TypeError), so what it
// changes there, the handlers after it get. That goes for SliceSerialize too: one that a document handle sets is
// every later handler's, in place of its event's (the context's own keys come after it in the original's object), and
// nil there is undefined, which throws the TypeError when a later handler calls it.
type CompileContext struct {
	// Options is the configuration passed by the user.
	Options *CompileOptions
	// Buffer captures some of the output data.
	Buffer func()
	// Encode makes a value safe for injection in HTML (except with the data ignoreEncode).
	Encode func(value string) string
	// GetData gets data from the key-value store (CompileData): Undefined{} when the key is undefined (nil is null).
	GetData func(key string) any
	// LineEndingIfNeeded outputs an extra line ending if the previous value wasn’t EOF/EOL.
	LineEndingIfNeeded func()
	// Raw outputs raw data.
	Raw func(value string)
	// Resume stops capturing and gives the output data captured since the matching Buffer.
	Resume func() string
	// SetData sets data into the key-value store: value, or undefined (Undefined{}) when no value is given.
	SetData func(key string, value ...any)
	// SliceSerialize gets the string value of a token (its start and end in the stream).
	SliceSerialize func(token *Token, expandTabs bool) string
	// Tag outputs (parts of) HTML tags.
	Tag func(value string)
}

// Compile serializes micromark events as HTML (index.d.ts's `Compile`).
type Compile func(events []*Event) string

// Handle handles one token (index.d.ts's `Handle`).
type Handle func(self *CompileContext, token *Token)

// DocumentHandle handles the whole document (index.d.ts's `DocumentHandle`): the null handle of an HtmlExtension's
// enter (at the start) or exit (at the end).
type DocumentHandle func(self *CompileContext)

// Definition is a definition (index.d.ts's `Definition`): its destination and title, nil when undefined.
type Definition struct {
	Destination *string
	Title       *string
}
