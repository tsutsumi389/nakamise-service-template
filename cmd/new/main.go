// new は、ひな型から新しいサービスを作る。
package main

import (
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	template "github.com/tsutsumi389/nakamise-service-template"
)

const (
	owner      = "github.com/tsutsumi389/"
	rootModule = owner + "nakamise-service-template"
)

var validName = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)

func main() {
	kind := flag.String("type", "", "rich（業務ルール分離型）か simple（簡易型）")
	name := flag.String("name", "", "nakamise- を除いたサービス名（例: order）")
	out := flag.String("out", "", "出力先（空か、まだないディレクトリ）")
	flag.Parse()
	if err := generate(*kind, *name, *out); err != nil {
		fmt.Fprintln(os.Stderr, "エラー:", err)
		os.Exit(1)
	}
	fmt.Printf("nakamise-%s を %s に作りました\n", *name, *out)
}

func generate(kind, name, out string) error {
	if kind != "rich" && kind != "simple" {
		return errors.New("-type は rich か simple です")
	}
	if !validName.MatchString(name) || strings.HasPrefix(name, "nakamise") {
		return errors.New("-name は nakamise- を除いた、英小文字と数字とハイフンの名前です")
	}
	if out == "" {
		return errors.New("-out が必要です")
	}
	if err := requireEmpty(out); err != nil {
		return err
	}

	module := owner + "nakamise-" + name
	replace := strings.NewReplacer(
		rootModule+"/templates/"+kind, module,
		"template-"+kind, name,
		"__SERVICE__", name,
	)
	for _, dir := range []string{"templates/common", "templates/" + kind} {
		if err := copyTree(dir, out, replace); err != nil {
			return err
		}
	}
	goMod := strings.NewReplacer("module "+rootModule+"\n", "module "+module+"\n")
	for _, file := range []string{"go.mod", "go.sum"} {
		if err := copyFile(file, filepath.Join(out, file), goMod); err != nil {
			return err
		}
	}
	// モジュール名の長さで import の並びや余分な依存が変わるため、整えてから渡す。
	for _, args := range [][]string{{"mod", "tidy"}, {"fmt", "./..."}} {
		cmd := exec.Command("go", args...)
		cmd.Dir, cmd.Stderr = out, os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("go %s: %w", strings.Join(args, " "), err)
		}
	}
	return nil
}

// requireEmpty は、既にあるファイルを上書きしないことを確かめる。
func requireEmpty(dir string) error {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.Name() != ".git" { // 作ったばかりのリポジトリには出力できる
			return fmt.Errorf("%s は空ではありません", dir)
		}
	}
	return nil
}

func copyTree(dir, out string, replace *strings.Replacer) error {
	return fs.WalkDir(template.Files, dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		return copyFile(p, filepath.Join(out, filepath.FromSlash(strings.TrimPrefix(p, dir+"/"))), replace)
	})
}

func copyFile(src, dst string, replace *strings.Replacer) error {
	b, err := template.Files.ReadFile(path.Clean(src))
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	return os.WriteFile(dst, []byte(replace.Replace(string(b))), 0o644)
}
