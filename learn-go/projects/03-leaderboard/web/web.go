// Package web holds the leaderboard page. The embed line below makes the compiler
// put index.html inside the program, so there's no file to ship next to it.
package web

import _ "embed"

// Page is the HTML of the leaderboard.
//
//go:embed index.html
var Page []byte
