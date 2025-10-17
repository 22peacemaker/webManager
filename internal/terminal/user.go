package terminal

import (
	"bufio"
	"fmt"
	"os"
	"syscall"

	"github.com/22peacemaker/wm/internal/user"
	"github.com/22peacemaker/wm/internal/validator"
	"golang.org/x/term"
)

func CreateUser() (*user.User, error) {
	user := &user.User{}

	NameValidator := validator.NewStringValidator().NotEmpty().MinLength(3).MaxLength(50)
	EmailValidator := validator.NewStringValidator().NotEmpty().MinLength(5).MaxLength(100).Regex(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	PasswordValidator := validator.NewPasswordValidator()

	reader := bufio.NewReader(os.Stdin)
	fmt.Println("[*] Create a new user")

	fmt.Print("Name: ")
	name, err := reader.ReadString('\n')
	if err != nil {
		return nil, err
	}
	if err := NameValidator.Validate(name); err != nil {
		return nil, err
	}
	user.Name = name[:len(name)-1] // Remove newline character

	fmt.Print("Email: ")
	email, err := reader.ReadString('\n')
	if err != nil {
		return nil, err
	}
	if err := EmailValidator.Validate(email); err != nil {
		return nil, err
	}
	user.Email = email[:len(email)-1] // Remove newline character

	fmt.Print("Password: ")
	passwordBytes, err := term.ReadPassword(syscall.Stdin)
	if err != nil {
		return nil, err
	}
	fmt.Print("\n")
	fmt.Print("Confirm Password: ")
	confirmPasswordBytes, err := term.ReadPassword(syscall.Stdin)
	if err != nil {
		return nil, err
	}
	fmt.Print("\n")

	if string(passwordBytes) != string(confirmPasswordBytes) {
		return nil, fmt.Errorf("passwords do not match")
	}

	if err := PasswordValidator.Validate(string(passwordBytes)); err != nil {
		return nil, err
	}
	user.Password = string(passwordBytes)

	return user, nil
}

func CreateAdminUser() (*user.User, error) {
	fmt.Println("[*] Create admin user")
	usr, err := CreateUser()
	if err != nil {
		return nil, err
	}
	return usr, nil
}
