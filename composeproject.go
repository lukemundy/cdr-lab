// Package cdrlab holds the lab's compose project, so that cdrlab up in release mode can write it into a directory that
// has no checkout. The embed is at the root because the files are in four directories.
package cdrlab

import "embed"

//go:embed compose.yaml lab/certificates.json lab/postgres/*.sql services/register/seed/example.json
var ComposeProject embed.FS
