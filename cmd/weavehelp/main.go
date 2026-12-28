// Command weavehelp generates the full --help page text for a struct
// annotated with `arg` tags, by statically parsing the Go source with
// go/ast (no reflection, no compilation of the target package is
// required) and rendering it with the exact same layout engine used by
// the runtime --help output (argweave.RenderHelpPage). It is meant to be
// invoked through `go generate`, so a README or man page can embed an
// always up-to-date --help listing without running the binary.
//
// It shares its struct introspection and marker-injection logic with
// cmd/weavedoc through the argweave/docgen package.
//
// Full page mode:
//
//	//go:generate go run argweave/cmd/weavehelp -type=Config -file=config.go -name=myapp -out=docs/HELP.txt
//
// Edit mode: injects the generated text into an existing file between the
// markers `<!-- weavehelp:start -->` and `<!-- weavehelp:end -->`:
//
//	//go:generate go run argweave/cmd/weavehelp -type=Config -file=config.go -name=myapp -edit=README.md
//
// -file accepts the same comma-separated file/directory list as weavedoc,
// and every -disable-help/-disable-version/-disable-print-config/-no-config-flag flag mirrors
// the corresponding argweave.AppConfig option, so the generated text
// matches what the real binary prints for --help.
//
// -markdown-bold renders section headers, group headers, and flag/argument
// names with Markdown `**bold**` syntax (mirroring the bold ANSI output of
// a real terminal --help) and implies -code-block=false, since bold
// markers have no effect inside a fenced code block.
//
// -max-width wraps the help text like the runtime AppConfig.HelpMaxWidth;
// the default (-1) auto-detects the terminal width, so pass an explicit
// width for reproducible generated files.
package main

import (
	"cmp"
	"flag"
	"fmt"
	"os"
	"strings"

	argweave "github.com/SR-G/argweave"
	"github.com/SR-G/argweave/docgen"
)

const (
	MARKER_TAG_LABEL_DEFAULT = "weavehelp"
	BLOCK_TEXT_STYLE         = "shell"
)

func main() {
	var (
		typeName           = flag.String("type", "", "name of the struct type to document (required)")
		file               = flag.String("file", os.Getenv("GOFILE"), "comma-separated Go source files and/or directories containing the struct (defaults to $GOFILE)")
		out                = flag.String("out", "", "write the full --help text to this path")
		edit               = flag.String("edit", "", "inject the generated --help text into this file, between weavehelp markers")
		marker             = flag.String("marker", "", "key used in the HTML marker in edit mode, defaults to 'weavehelp'")
		name               = flag.String("name", "", "program name shown in the help header (defaults to -type, lowercased)")
		version            = flag.String("app-version", "", "program version shown in the help header")
		description        = flag.String("description", "", "program description shown in the help header")
		disableHelp        = flag.Bool("disable-help", false, "omit the built-in -h/--help flag, mirroring AppConfig.DisableHelp")
		disableVersion     = flag.Bool("disable-version", false, "omit the built-in -V/--version flag, mirroring AppConfig.DisableVersion")
		disablePrintConfig = flag.Bool("disable-print-config", false, "omit the built-in --print-config flag, mirroring AppConfig.DisablePrintConfig")
		noConfigFlag       = flag.Bool("no-config-flag", false, "omit the -c/--config flag, set this when ProviderFile is disabled in AppConfig.Providers")
		codeBlock          = flag.Bool("code-block", true, "wrap the generated text in a fenced ``` code block")
		markdownBold       = flag.Bool("markdown-bold", false, "render headers and flag/argument names in Markdown **bold**; implies -code-block=false")
		maxWidth           = flag.Int("max-width", argweave.HELP_MAX_WIDTH_AUTO, "wrap the help text at this many columns; -1 auto-detects the terminal width ($COLUMNS, then stdout), without wrapping when undetectable")
	)
	flag.Parse()

	if err := run(*typeName, *file, *out, *edit, *marker, *name, *version, *description, *disableHelp, *disableVersion, *disablePrintConfig, *noConfigFlag, *codeBlock, *markdownBold, *maxWidth); err != nil {
		fmt.Fprintln(os.Stderr, "weavehelp:", err)
		os.Exit(1)
	}
}

func run(typeName, file, out, edit, marker, name, version, description string, disableHelp, disableVersion, disablePrintConfig, noConfigFlag, codeBlock, markdownBold bool, maxWidth int) error {
	if err := docgen.RequireSource(typeName, file); err != nil {
		return err
	}
	if err := docgen.RequireOneOf([]string{"-out", "-edit"}, out, edit); err != nil {
		return err
	}
	if name == "" {
		name = strings.ToLower(typeName)
	}

	fields, err := docgen.ExtractFields(file, typeName)
	if err != nil {
		return err
	}

	var positional, options []argweave.HelpEntry
	for _, field := range fields {
		if field.Positional {
			positional = append(positional, field.HelpEntry)
		} else {
			options = append(options, field.HelpEntry)
		}
	}

	markup := argweave.HELP_MARKUP_NONE
	if markdownBold {
		markup = argweave.HELP_MARKUP_MARKDOWN
		codeBlock = false
	}

	text := argweave.RenderHelpPage(argweave.HelpPageOptions{
		Name:                name,
		Version:             version,
		Description:         description,
		Positional:          positional,
		Options:             options,
		DisableHelp:         disableHelp,
		DisableVersion:      disableVersion,
		DisablePrintConfig:  disablePrintConfig,
		FileProviderEnabled: !noConfigFlag,
		Markup:              markup,
		MaxWidth:            maxWidth,
	})
	content := text
	if codeBlock {
		content = "```" + BLOCK_TEXT_STYLE + "\n" + text + "\n```"
	}

	if out != "" {
		if err := docgen.WriteFile(out, content+"\n"); err != nil {
			return err
		}
	}

	if edit != "" {
		if err := docgen.InjectIntoFile(edit, content, cmp.Or(marker, MARKER_TAG_LABEL_DEFAULT)); err != nil {
			return err
		}
	}

	return nil
}
