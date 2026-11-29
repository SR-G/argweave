package argweave

// ChainHooks combines several PreValidate or PostValidate hooks into one.
// They run in order on the same configuration; nil entries are skipped and
// the first error aborts the chain.
func ChainHooks(funcs ...HookFunc) HookFunc {
	return func(config interface{}) error {
		for _, f := range funcs {
			if f == nil {
				continue
			}
			if err := f(config); err != nil {
				return err
			}
		}
		return nil
	}
}

// ChainValidators combines several AppConfig.Validate callbacks into one.
// All of them run and their errors are reported together, in order; nil
// entries are skipped.
func ChainValidators(funcs ...ValidateFunc) ValidateFunc {
	return func(config interface{}) []error {
		var errs []error
		for _, f := range funcs {
			if f != nil {
				errs = append(errs, f(config)...)
			}
		}
		return errs
	}
}

// ChainPreParse combines several PreParse functions into one. They run in
// order, each receiving the output of the previous one; nil entries are
// skipped and the first error aborts the chain.
func ChainPreParse(funcs ...PreParseFunc) PreParseFunc {
	return func(args []string) ([]string, error) {
		var err error
		for _, f := range funcs {
			if f == nil {
				continue
			}
			if args, err = f(args); err != nil {
				return nil, err
			}
		}
		return args, nil
	}
}
