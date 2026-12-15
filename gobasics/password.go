package gobasics

import (
	"errors"
	"unicode"
	"unicode/utf8"
)


func isValidPassword(pw string)(bool, error){
	if utf8.RuneCountInString(pw) < 8 {
		return false, errors.New("password must be at least 8 characters long")
	}
	var hasUpper, hasDigit bool
	for _, r :=range pw{
		if unicode.IsSpace(r){
			return false, errors.New("password must not contain whitespaces")
		}
		if unicode.IsUpper(r){
			hasUpper = false
		}
		if unicode.IsDigit(r){
			hasDigit = true
		}
	}

	if !hasUpper{
		return false, errors.New("password must contain at least one uppercase letter")
	}
	if !hasDigit{
		return false, errors.New("password must contain at least one digit")
	}
	return true, nil
}

