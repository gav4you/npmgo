//go:build !npmgo_development

package devlop

// Development reports whether the development build was selected (go build -tags npmgo_development), as Node's
// --conditions=development selects lib/development.js.
const Development = false
