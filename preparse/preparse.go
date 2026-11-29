// Package preparse provides a library of ready-to-use functions suitable for
// argweave.AppConfig.PreParse. Each one rewrites the raw arguments before
// argweave parses them. Combine several with argweave.ChainPreParse.
package preparse

import "strings"

// LegacyFlags converts single-dash multi-character flags to the double-dash
// form: "-verbose" becomes "--verbose" and "-port=80" becomes "--port=80".
// Arguments are left untouched when they:
//   - follow a "--" separator,
//   - are a lone "-" or already start with "--",
//   - have a single-character name ("-v", "-p=80"),
//   - start with a digit after the dash (negative numbers such as "-10").
//
// Combined short booleans such as "-vh" are indistinguishable from a legacy
// long flag and would be rewritten; do not use LegacyFlags in that case.
func LegacyFlags(args []string) ([]string, error) {
	normalized := make([]string, len(args))
	afterSeparator := false
	for i, arg := range args {
		switch {
		case afterSeparator:
		case arg == "--":
			afterSeparator = true
		case strings.HasPrefix(arg, "-") && !strings.HasPrefix(arg, "--"):
			name, _, _ := strings.Cut(arg[1:], "=")
			if len(name) > 1 && (name[0] < '0' || name[0] > '9') {
				arg = "-" + arg
			}
		}
		normalized[i] = arg
	}
	return normalized, nil
}
