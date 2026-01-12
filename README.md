# dlvalidator

`dlvalidator` is a Go library for validating U.S. driver’s license numbers against state-specific formats. It supports all 50 U.S. states, U.S. territories, and armed forces license abbreviations.

It also provides a typed `State` enum, JSON/YAML marshalling support, and helpers for checking a license against one or multiple states.

---

## Features

* Validate driver’s license numbers for any U.S. state.
* Strongly-typed `State` enum to avoid magic strings.
* JSON and YAML (un)marshalling support for `State`.
* Check if a license is valid for **any state** or get a list of matching states.
* Include or exclude territories and armed forces.
* Precompiled regexes for performance.

---

## Installation

```bash
go get github.com/bretharvey/dlvalidator
```

---

## Usage

### Basic validation

```go
package main

import (
	"fmt"
	"log"

	"github.com/yourusername/dlvalidator"
)

func main() {
	state := dlvalidator.CA
	license := "A1234567"

	ok, err := dlvalidator.IsValid(license, state, false)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("License %s valid in %s? %v\n", license, state, ok)
}
```

---

### Check against any state

```go
license := "A1234567"

// Boolean check
isValid := dlvalidator.IsValidForAnyState(license, false)
fmt.Println("Valid for any state?", isValid)

// Get all matching states
matches := dlvalidator.MatchingStates(license, false)
fmt.Println("Matches:", matches)
```

---

### Parse a state from string

```go
state, err := dlvalidator.ParseState("ca")
if err != nil {
	log.Fatal(err)
}
fmt.Println("Parsed state:", state)
```

Supports JSON/YAML decoding directly:

```go
type Input struct {
	State  dlvalidator.State `json:"state"`
	Number string            `json:"number"`
}

var in Input
_ = json.Unmarshal([]byte(`{"state":"ca","number":"A1234567"}`), &in)
fmt.Println(in.State, in.Number)
```

---

### Check state type

```go
fmt.Println(dlvalidator.CA.IsUSState())     // true
fmt.Println(dlvalidator.AS.IsTerritory())   // true
```

---

## State Coverage

* All 50 U.S. states
* U.S. territories: AS, GU, MP, PR, VI, UM
* Freely Associated States: FM, MH, PW
* Armed Forces: AA, AE, AP

---

## Credits

The regex formats used in this library are adapted from:

[https://www.mvrdecoder.com/license-formats](https://www.mvrdecoder.com/license-formats)

---

## License

MIT License — see [LICENSE](LICENSE) for details.