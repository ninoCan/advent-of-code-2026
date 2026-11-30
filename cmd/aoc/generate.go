package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/ninoCan/advent-of-code-2026/templates"
)

// generate renders the selected language's templates into the day folder. Existing files
// are never overwritten unless -force is given, so solutions are safe.
func generate(cfg config) error {
	ext := "go"
	switch cfg.language {
	case "", "go":
	case "python":
		ext = "py"
	default:
		return fmt.Errorf("unsupported language %q: use go or python", cfg.language)
	}
	pattern := "*." + ext + ".tmpl"
	tmpl, err := template.ParseFS(templates.FS, pattern)
	if err != nil {
		return err
	}
	names, err := fs.Glob(templates.FS, pattern)
	if err != nil {
		return err
	}
	params := map[string]int{"Year": cfg.year, "Day": cfg.day}

	for _, name := range names {
		dest := filepath.Join(cfg.dir(), strings.TrimSuffix(name, ".tmpl"))
		if exists(dest) && !cfg.force {
			fmt.Printf("%s already exists, skipping\n", dest)
			continue
		}
		f, err := os.Create(dest)
		if err != nil {
			return err
		}
		err = tmpl.ExecuteTemplate(f, name, params)
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return err
		}
		fmt.Printf("Created %s\n", dest)
	}
	return nil
}
