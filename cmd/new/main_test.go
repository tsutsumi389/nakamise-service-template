package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGenerateRejectsBadInput(t *testing.T) {
	used := t.TempDir()
	if err := os.WriteFile(filepath.Join(used, "a"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	for name, args := range map[string][3]string{
		"型が不明":     {"other", "order", t.TempDir()},
		"名前に大文字":   {"rich", "Order", t.TempDir()},
		"名前に接頭辞":   {"rich", "nakamise-order", t.TempDir()},
		"名前に区切り文字": {"rich", "../order", t.TempDir()},
		"出力先なし":    {"rich", "order", ""},
		"出力先が空でない": {"rich", "order", used},
	} {
		t.Run(name, func(t *testing.T) {
			if err := generate(args[0], args[1], args[2]); err == nil {
				t.Fatal("エラーになるはずです")
			}
		})
	}
}
