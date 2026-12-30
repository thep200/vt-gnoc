// Package web embeds the static admin UI served by auth-svc.
package web

import "embed"

//go:embed admin
var Admin embed.FS
