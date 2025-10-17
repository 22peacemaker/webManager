package validator

type Validator interface {
	Validate(input string) error
}
