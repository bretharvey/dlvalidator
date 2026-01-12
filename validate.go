package dlvalidator

import (
	"errors"
	"regexp"
	"strings"
)

var (
	ErrInvalidState = errors.New("invalid state for driver's license number validation")

	stateFormats = map[State]*regexp.Regexp{
		"AL": regexp.MustCompile(`^[0-9]{7}$|^[a-z0-9]{6}$`),
		"AK": regexp.MustCompile(`^[0-9]{1,7}$`),
		"AZ": regexp.MustCompile(`^[abdy][0-9]{8}$|^[0-9]{9}$`),
		"AR": regexp.MustCompile(`^[0-9]{8,9}$`),
		"CA": regexp.MustCompile(`^[a-z][0-9]{7}$`),
		"CO": regexp.MustCompile(`^[0-9]{9}$|^[a-z][0-9]{1,6}$`),
		"CT": regexp.MustCompile(`^[0-9]{9}$`),
		"DE": regexp.MustCompile(`^[0-9]{1,7}$`),
		"DC": regexp.MustCompile(`^[0-9]{7}$|^[0-9]{9}$`),
		"FL": regexp.MustCompile(`^[a-zA-Z]{1}\d{12}$`),
		"GA": regexp.MustCompile(`^[0-9]{7,9}$`),
		"HI": regexp.MustCompile(`^[0-9]{9}$|^H[0-9]{8}$`),
		"ID": regexp.MustCompile(`^[0-9]{9}$|^[a-z]{2}[0-9]{6}[a-z]$`),
		"IL": regexp.MustCompile(`^[a-z0-9]{12}$`),
		"IN": regexp.MustCompile(`^[a-z0-9]{10,11}$`),
		"IA": regexp.MustCompile(`^[0-9]{9}$|^[0-9]{3}[a-z]{2}[0-9]{4}$`),
		"KS": regexp.MustCompile(`^k[0-9]{8}$|^[0-9]{9}$`),
		"KY": regexp.MustCompile(`^[a-z][0-9]{8}$`),
		"LA": regexp.MustCompile(`^[0-9]{9}$`),
		"ME": regexp.MustCompile(`^[0-9]{7}$`),
		"MD": regexp.MustCompile(`^[a-z][0-9]{12}$`),
		"MA": regexp.MustCompile(`^s[0-9]{8}$|^[0-9]{9}$`),
		"MI": regexp.MustCompile(`^[a-z][0-9]{12}$`),
		"MN": regexp.MustCompile(`^[a-z][0-9]{12}$`),
		"MS": regexp.MustCompile(`^[0-9]{9}$`),
		"MO": regexp.MustCompile(`^[a-z][0-9]{5,9}$|^[0-9]{9}$`),
		"MT": regexp.MustCompile(`^[0-9]{13}$|^[a-z]{9}$`),
		"NE": regexp.MustCompile(`^[abceghv][0-9]{3,8}$`),
		"NV": regexp.MustCompile(`^[0-9]{10}$|^[0-9]{12}$|^x[0-9]{8}$`),
		"NH": regexp.MustCompile(`^[0-9]{2}[a-z]{3}[0-9]{5}$`),
		"NJ": regexp.MustCompile(`^[a-z][0-9]{14}$`),
		"NM": regexp.MustCompile(`^[0-9]{9}$`),
		"NY": regexp.MustCompile(`^[a-z][0-9]{18}$|^[0-9]{9}$`),
		"NC": regexp.MustCompile(`^[0-9]{1,12}$`),
		"ND": regexp.MustCompile(`^[a-z]{3}[0-9]{6}$|^[0-9]{9}$`),
		"OH": regexp.MustCompile(`^[a-z]{2}[0-9]{6}$`),
		"OK": regexp.MustCompile(`^[a-z][0-9]{9}$|^[0-9]{9}$`),
		"OR": regexp.MustCompile(`^[0-9]{1,9}$|^[a-z0-9]{7}$`),
		"PA": regexp.MustCompile(`^[0-9]{8}$`),
		"RI": regexp.MustCompile(`^[0-9]{7}$|^v[0-9]{6}$`),
		"SC": regexp.MustCompile(`^[0-9]{1,10}$`),
		"SD": regexp.MustCompile(`^[0-9]{6,9}$`),
		"TN": regexp.MustCompile(`^[0-9]{7,9}$`),
		"TX": regexp.MustCompile(`^[0-9]{8}$`),
		"UT": regexp.MustCompile(`^[0-9]{4,10}$`),
		"VT": regexp.MustCompile(`^[0-9]{8}$|^[0-9]{7}[a-z]$`),
		"VA": regexp.MustCompile(`^[a-z][0-9]{8}$|^[0-9]{9}$`),
		"WA": regexp.MustCompile(`^[a-z*]{7}[0-9]{3}[0-9a-z]{2}$|^wdl[0-9a-z]{9}$`),
		"WV": regexp.MustCompile(`^[0-9]{7}$|^[a-z]{1,2}[0-9]{5,6}$`),
		"WI": regexp.MustCompile(`^[a-z][0-9]{13}$`),
		"WY": regexp.MustCompile(`^[0-9]{9}$`),
	}

	otherStates = map[State]struct{}{
		"AS": {}, "GU": {}, "MP": {}, "PR": {}, "VI": {}, "UM": {},
		"FM": {}, "MH": {}, "PW": {},
		"AA": {}, "AE": {}, "AP": {},
	}
)

// IsValid validates a driver's license number against a state-specific format.
//
// dlNumber is the driver's license number.
// dlState is the two-letter state abbreviation.
// allowTerritories controls whether territories and military states are accepted.
//
// Returns true if valid, false if invalid, or an error if the state is unsupported.
func IsValid(dlNumber string, state State, allowTerritories bool) (bool, error) {
	if dlNumber == "" {
		return false, nil
	}

	if re, ok := stateFormats[state]; ok {
		return re.MatchString(dlNumber), nil
	}

	if allowTerritories {
		if _, ok := otherStates[state]; ok {
			return true, nil
		}
	}

	return false, ErrInvalidState
}

// MatchingStates returns all U.S. states whose driver's license format
// matches the provided license number.
//
// If allowTerritories is true and no U.S. state matches, all supported
// territory states are returned.
//
// The returned slice may be empty if no matches are found.
func MatchingStates(dlNumber string, allowTerritories bool) []State {
	if dlNumber == "" {
		return nil
	}

	var matches []State

	for state, re := range stateFormats {
		if re.MatchString(dlNumber) {
			matches = append(matches, state)
		}
	}

	if len(matches) == 0 && allowTerritories {
		for state := range territoryStates {
			matches = append(matches, state)
		}
	}

	return matches
}

// IsValidForAnyState reports whether the provided driver's license number
// matches at least one known U.S. state format.
//
// If allowTerritories is true, territory states are considered valid when
// no U.S. state formats match.
func IsValidForAnyState(dlNumber string, allowTerritories bool) bool {
	if dlNumber == "" {
		return false
	}

	for _, re := range stateFormats {
		if re.MatchString(dlNumber) {
			return true
		}
	}

	if allowTerritories {
		return true
	}

	return false
}

func ParseState(s string) (State, error) {
	state := State(strings.ToUpper(strings.TrimSpace(s)))

	// Known state?
	if _, ok := stateFormats[state]; ok {
		return state, nil
	}

	// Known territory?
	if _, ok := otherStates[state]; ok {
		return state, nil
	}

	return "", ErrInvalidState
}
