// Command cactusdb is a small read-only database viewer and exporter,
// packaged as a single self-contained binary. The application itself is in
// internal/app; its web UI is in web/.
package main

import "github.com/albievan/cactusDB/internal/app"

func main() { app.Main() }
