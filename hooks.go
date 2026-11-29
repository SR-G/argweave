package argweave

// PreParseFunc is the signature of AppConfig.PreParse hooks. Ready-made
// implementations live in the preparse sub-package.
type PreParseFunc = func(args []string) ([]string, error)

// HookFunc is the signature of AppConfig.PreValidate and
// AppConfig.PostValidate hooks.
type HookFunc = func(config interface{}) error

// ValidateFunc is the signature of AppConfig.Validate callbacks.
type ValidateFunc = func(config interface{}) []error
