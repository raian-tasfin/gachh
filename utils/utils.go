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

/* Check if string matches any regex */
func MatchingRegex(str string, regexes []string) (string, bool) {
	for _, regex := range regexes {
		match, err := regexp.MatchString(regex, str)
		if err != nil {
			panic(err)
		}
		if match {
			return regex, true
		}
	}
	return "", false
}

func MatchingRegexPath(path *pathlib.Path, regexes []string) (string, bool) {
	for _, regex := range regexes {
		match, err := regexp.MatchString(regex, path.Base())
		if err != nil {
			panic(err)
		}
		if match {
			return regex, true
		}
		// match, err = regexp.MatchString(regex, path.String())
		// if err != nil { panic(err) }
		// if match { return regex, true }
	}
	return "", false
}

func CompileRegexes(patterns []string) ([]*regexp.Regexp, error) {
	regexes := make([]*regexp.Regexp, 0, len(patterns))
	var regex *regexp.Regexp
	var err error
	for _, pattern := range patterns {
		if regex, err = regexp.Compile(pattern); err != nil {
			return nil, err
		}
		regexes = append(regexes, regex)
	}
	return regexes, nil
}
