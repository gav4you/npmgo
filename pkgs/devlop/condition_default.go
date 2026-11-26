//go:build !npmgo_development

// Copyright (c) 2023 Titus Wormer <tituswormer@gmail.com>. MIT License (see LICENSE).
// Written for the Go translation of devlop 1.1.0 by the npmgo contributors: the build that Node's export conditions
// choose (see the package documentation).

package devlop

// Development reports whether the development build was selected (go build -tags npmgo_development), as Node's
// --conditions=development selects lib/development.js.
const Development = false
