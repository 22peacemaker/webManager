package validator

import "regexp"

type PasswordValidator struct{}

func NewPasswordValidator() *PasswordValidator {
	return &PasswordValidator{}
}

func (v *PasswordValidator) Validate(password string) error {
	if len(password) < 8 {
		return &ValidationError{
			Message: "Password must be at least 8 characters long",
			Field:   "password",
			Tag:     "min",
		}
	}

	done, err := regexp.MatchString("([a-z])+", password)
	if err != nil {
		return err
	}
	if !done {
		return &ValidationError{
			Message: "Password should contain atleast one lower case character",
			Field:   "password",
			Tag:     "strong_password",
		}
	}
	done, err = regexp.MatchString("([A-Z])+", password)
	if err != nil {
		return err
	}
	if !done {
		return &ValidationError{
			Message: "Password should contain atleast one upper case character",
			Field:   "password",
			Tag:     "strong_password",
		}
	}
	done, err = regexp.MatchString("([0-9])+", password)
	if err != nil {
		return err
	}
	if !done {
		return &ValidationError{
			Message: "Password should contain atleast one digit",
			Field:   "password",
			Tag:     "strong_password",
		}
	}

	done, err = regexp.MatchString("([!@#$%^&*.?-])+", password)
	if err != nil {
		return err
	}
	if !done {
		return &ValidationError{
			Message: "Password should contain atleast one special character",
			Field:   "password",
			Tag:     "strong_password",
		}
	}
	return nil
}
