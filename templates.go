// Package template は、サービスのひな型を持つ。
package template

import "embed"

// Files は、ひな型と、依存先の版を決める go.mod と go.sum。
//
//go:embed all:templates go.mod go.sum
var Files embed.FS
