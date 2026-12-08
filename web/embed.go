// Package web holds cactusdb's web UI: the page, the sign-in page and the
// scripts and styles they load. They are built into the binary.
package web

import "embed"

// FS is the UI's files, served at the root of cactusdb's web server.
//
//go:embed index.html login.html cactusdb.svg vendor
var FS embed.FS
