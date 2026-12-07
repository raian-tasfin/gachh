package utils

import (
	"regexp"

	"github.com/jeftadlvw/go-pathlib"
)

func Alternate[T any](cond bool, trueVal, falseVal T) T {
	if cond {
		return trueVal
	}
	return falseVal
}


// Returns the first matching regex the given string matches
func MatchingRegex(str string, regexes []*regexp.Regexp) (*regexp.Regexp, bool) {
	for _, regex := range regexes {
		if regex.MatchString(str) {
			return regex, true
		}
	}
	return nil, false
}

// Returns the first matching regex the given path matches
func MatchingRegexPath(path *pathlib.Path, regexes []*regexp.Regexp) (*regexp.Regexp, bool) {
	for _, regex := range regexes {
		if regex.MatchString(path.Base()) {
			return regex, true
		}
	}
	return nil, false
}

// Compile list of regex patterns strings into regexes
func CompileRegexes(patterns []string) ([]*regexp.Regexp, error) {
	regexes := make([]*regexp.Regexp, 0, len(patterns))
	for _, pattern := range patterns {
		regex, err := regexp.Compile(pattern)
		if err != nil {
			return nil, err
		}
		regexes = append(regexes, regex)
	}

	return regexes, nil
}
