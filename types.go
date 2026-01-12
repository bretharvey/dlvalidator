package dlvalidator

import "fmt"

type State string

const (
	AL State = "AL"
	AK State = "AK"
	AZ State = "AZ"
	AR State = "AR"
	CA State = "CA"
	CO State = "CO"
	CT State = "CT"
	DE State = "DE"
	DC State = "DC"
	FL State = "FL"
	GA State = "GA"
	HI State = "HI"
	ID State = "ID"
	IL State = "IL"
	IN State = "IN"
	IA State = "IA"
	KS State = "KS"
	KY State = "KY"
	LA State = "LA"
	ME State = "ME"
	MD State = "MD"
	MA State = "MA"
	MI State = "MI"
	MN State = "MN"
	MS State = "MS"
	MO State = "MO"
	MT State = "MT"
	NE State = "NE"
	NV State = "NV"
	NH State = "NH"
	NJ State = "NJ"
	NM State = "NM"
	NY State = "NY"
	NC State = "NC"
	ND State = "ND"
	OH State = "OH"
	OK State = "OK"
	OR State = "OR"
	PA State = "PA"
	RI State = "RI"
	SC State = "SC"
	SD State = "SD"
	TN State = "TN"
	TX State = "TX"
	UT State = "UT"
	VT State = "VT"
	VA State = "VA"
	WA State = "WA"
	WV State = "WV"
	WI State = "WI"
	WY State = "WY"

	// Territories / others
	AS State = "AS"
	GU State = "GU"
	MP State = "MP"
	PR State = "PR"
	VI State = "VI"
	UM State = "UM"
	FM State = "FM"
	MH State = "MH"
	PW State = "PW"
	AA State = "AA"
	AE State = "AE"
	AP State = "AP"
)

var territoryStates = map[State]struct{}{
	AS: {}, GU: {}, MP: {}, PR: {}, VI: {}, UM: {},
	FM: {}, MH: {}, PW: {},
	AA: {}, AE: {}, AP: {},
}

func (s State) IsUSState() bool {
	_, ok := stateFormats[s]
	return ok
}

func (s State) IsTerritory() bool {
	_, ok := territoryStates[s]
	return ok
}

func (s *State) UnmarshalText(text []byte) error {
	parsed, err := ParseState(string(text))
	if err != nil {
		return err
	}
	*s = parsed
	return nil
}

func (s State) MarshalText() ([]byte, error) {
	if !s.IsUSState() && !s.IsTerritory() {
		return nil, fmt.Errorf("cannot marshal invalid state: %q", s)
	}
	return []byte(s), nil
}
