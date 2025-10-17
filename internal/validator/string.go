// Package validator provides utilities for validating string input according to customizable rules.
//
// StringValidator allows chaining multiple validation rules, such as non-empty, minimum/maximum length,
// and substring containment. Each rule returns a ValidationError with a message, field, and tag if validation fails.
//
// Usage Example:
//   v := validator.NewStringValidator().NotEmpty().MinLength(3).MaxLength(10).Contains("foo")
//   err := v.Validate("foobar")
//
// Methods:
//   - NotEmpty: Ensures the string is not empty or whitespace.
//   - MinLength: Ensures the string has at least the specified number of characters.
//   - MaxLength: Ensures the string does not exceed the specified number of characters.
//   - Contains: Ensures the string contains a given substring.
//   - Validate: Runs all rules and returns the first error encountered, or nil if valid.
//   - NewStringValidator: Creates a new StringValidator instance.
//	 - Regex: Ensures the string matches the provided regular expression pattern.

package validator

import (
	"fmt"
	"regexp"
	"strings"
)

type StringValidator struct {
	rules []func(string) error
}

func (v *StringValidator) Validate(input string) error {
	for _, rule := range v.rules {
		if err := rule(input); err != nil {
			return err
		}
	}
	return nil
}

func NewStringValidator() *StringValidator {
	return &StringValidator{
		rules: []func(string) error{},
	}
}

func (v *StringValidator) NotEmpty() *StringValidator {
	v.rules = append(v.rules, func(input string) error {
		if len(strings.TrimSpace(input)) == 0 {
			return &ValidationError{
				Message: "String must not be empty",
				Field:   "string",
				Tag:     "not_empty",
			}
		}
		return nil
	})
	return v
}

func (v *StringValidator) MinLength(min int) *StringValidator {
	v.rules = append(v.rules, func(input string) error {
		if len(input) < min {
			return &ValidationError{
				Message: fmt.Sprintf("String must be at least %v characters long", min),
				Field:   "string",
				Tag:     "min_length",
			}
		}
		return nil
	})
	return v
}

func (v *StringValidator) MaxLength(max int) *StringValidator {
	v.rules = append(v.rules, func(input string) error {
		if len(input) > max {
			return &ValidationError{
				Message: fmt.Sprintf("String must be at most %v characters long", max),
				Field:   "string",
				Tag:     "max_length",
			}
		}
		return nil
	})
	return v
}

/*
 */
func (v *StringValidator) Contains(substr string) *StringValidator {
	v.rules = append(v.rules, func(input string) error {
		if !strings.Contains(input, substr) {
			return &ValidationError{
				Message: fmt.Sprintf("String must contain '%v'", substr),
				Field:   "string",
				Tag:     "contains",
			}
		}
		return nil
	})
	return v
}

func (v *StringValidator) Regex(pattern string) *StringValidator {
	v.rules = append(v.rules, func(input string) error {
		matched, err := regexp.MatchString(pattern, input)
		if err != nil {
			return &ValidationError{
				Message: fmt.Sprintf("Invalid regex pattern: %v", err),
				Field:   "string",
				Tag:     "regex",
			}
		}
		if !matched {
			return &ValidationError{
				Message: "String does not match the required pattern",
				Field:   "string",
				Tag:     "regex",
			}
		}
		return nil
	})
	return v
}
