package dlvalidator

import (
	"errors"
	"testing"
)

func TestIsValid(t *testing.T) {
	tests := []struct {
		name             string
		dlNumber         string
		state            State
		allowTerritories bool
		wantValid        bool
		wantErr          error
	}{
		// Empty DL number
		{
			name:      "empty DL number",
			dlNumber:  "",
			state:     CA,
			wantValid: false,
			wantErr:   nil,
		},
		// Alabama (AL) - ^[0-9]{7}$|^[a-z0-9]{6}$
		{
			name:      "AL valid 7 digits",
			dlNumber:  "1234567",
			state:     AL,
			wantValid: true,
			wantErr:   nil,
		},
		{
			name:      "AL valid 6 alphanumeric",
			dlNumber:  "abc123",
			state:     AL,
			wantValid: true,
			wantErr:   nil,
		},
		{
			name:      "AL valid 6 digits",
			dlNumber:  "123456",
			state:     AL,
			wantValid: true,
			wantErr:   nil,
		},
		{
			name:      "AL invalid 8 digits",
			dlNumber:  "12345678",
			state:     AL,
			wantValid: false,
			wantErr:   nil,
		},
		// Alaska (AK) - ^[0-9]{1,7}$
		{
			name:      "AK valid 1 digit",
			dlNumber:  "1",
			state:     AK,
			wantValid: true,
			wantErr:   nil,
		},
		{
			name:      "AK valid 7 digits",
			dlNumber:  "1234567",
			state:     AK,
			wantValid: true,
			wantErr:   nil,
		},
		{
			name:      "AK valid 6 digits",
			dlNumber:  "123456",
			state:     AK,
			wantValid: true,
			wantErr:   nil,
		},
		{
			name:      "AK invalid 8 digits",
			dlNumber:  "12345678",
			state:     AK,
			wantValid: false,
			wantErr:   nil,
		},
		// Arizona (AZ) - ^[abdy][0-9]{8}$|^[0-9]{9}$
		{
			name:      "AZ valid lowercase a prefix",
			dlNumber:  "a12345678",
			state:     AZ,
			wantValid: true,
			wantErr:   nil,
		},
		{
			name:      "AZ valid 9 digits",
			dlNumber:  "123456789",
			state:     AZ,
			wantValid: true,
			wantErr:   nil,
		},
		{
			name:      "AZ invalid uppercase",
			dlNumber:  "A12345678",
			state:     AZ,
			wantValid: false,
			wantErr:   nil,
		},
		// California (CA) - ^[a-z][0-9]{7}$
		{
			name:      "CA valid lowercase",
			dlNumber:  "a1234567",
			state:     CA,
			wantValid: true,
			wantErr:   nil,
		},
		{
			name:      "CA invalid uppercase",
			dlNumber:  "A1234567",
			state:     CA,
			wantValid: false,
			wantErr:   nil,
		},
		{
			name:      "CA invalid no letter",
			dlNumber:  "12345678",
			state:     CA,
			wantValid: false,
			wantErr:   nil,
		},
		// Florida (FL) - ^[a-zA-Z]{1}\d{12}$
		{
			name:      "FL valid uppercase",
			dlNumber:  "A123456789012",
			state:     FL,
			wantValid: true,
			wantErr:   nil,
		},
		{
			name:      "FL valid lowercase",
			dlNumber:  "a123456789012",
			state:     FL,
			wantValid: true,
			wantErr:   nil,
		},
		{
			name:      "FL invalid too short",
			dlNumber:  "A12345678901",
			state:     FL,
			wantValid: false,
			wantErr:   nil,
		},
		// Texas (TX) - ^[0-9]{8}$
		{
			name:      "TX valid",
			dlNumber:  "12345678",
			state:     TX,
			wantValid: true,
			wantErr:   nil,
		},
		{
			name:      "TX invalid 7 digits",
			dlNumber:  "1234567",
			state:     TX,
			wantValid: false,
			wantErr:   nil,
		},
		{
			name:      "TX invalid 9 digits",
			dlNumber:  "123456789",
			state:     TX,
			wantValid: false,
			wantErr:   nil,
		},
		// New York (NY) - ^[0-9]{9}$
		{
			name:      "NY valid 9 digits",
			dlNumber:  "123456789",
			state:     NY,
			wantValid: true,
			wantErr:   nil,
		},
		{
			name:      "NY invalid 8 digits",
			dlNumber:  "12345678",
			state:     NY,
			wantValid: false,
			wantErr:   nil,
		},
		{
			name:      "NY invalid 10 digits",
			dlNumber:  "1234567890",
			state:     NY,
			wantValid: false,
			wantErr:   nil,
		},
		// Territories - should return error if allowTerritories is false
		{
			name:             "territory PR not allowed",
			dlNumber:         "123456",
			state:            PR,
			allowTerritories: false,
			wantValid:        false,
			wantErr:          ErrInvalidState,
		},
		{
			name:             "territory PR allowed",
			dlNumber:         "123456",
			state:            PR,
			allowTerritories: true,
			wantValid:        true,
			wantErr:          nil,
		},
		{
			name:             "territory GU allowed",
			dlNumber:         "anyvalue",
			state:            GU,
			allowTerritories: true,
			wantValid:        true,
			wantErr:          nil,
		},
		// Invalid state
		{
			name:      "invalid state XX",
			dlNumber:  "123456",
			state:     State("XX"),
			wantValid: false,
			wantErr:   ErrInvalidState,
		},
		{
			name:             "invalid state XX with territories",
			dlNumber:         "123456",
			state:            State("XX"),
			allowTerritories: true,
			wantValid:        false,
			wantErr:          ErrInvalidState,
		},
		// Additional state tests
		{
			name:      "IL valid 12 alphanumeric lowercase",
			dlNumber:  "abc123def456",
			state:     IL,
			wantValid: true,
			wantErr:   nil,
		},
		{
			name:      "IL invalid uppercase",
			dlNumber:  "ABC123DEF456",
			state:     IL,
			wantValid: false,
			wantErr:   nil,
		},
		{
			name:      "IL invalid 11 chars",
			dlNumber:  "abc123def45",
			state:     IL,
			wantValid: false,
			wantErr:   nil,
		},
		{
			name:      "WA valid format 1 wdl prefix",
			dlNumber:  "wdl123456789",
			state:     WA,
			wantValid: true,
			wantErr:   nil,
		},
		{
			name:      "WA valid format 1 wdl with letters",
			dlNumber:  "wdl12345abcd",
			state:     WA,
			wantValid: true,
			wantErr:   nil,
		},
		{
			name:      "WA valid format 2",
			dlNumber:  "abcdefg12345",
			state:     WA,
			wantValid: true,
			wantErr:   nil,
		},
		{
			name:      "WA invalid uppercase WDL",
			dlNumber:  "WDL123456789",
			state:     WA,
			wantValid: false,
			wantErr:   nil,
		},
		{
			name:      "AR valid 8 digits",
			dlNumber:  "12345678",
			state:     AR,
			wantValid: true,
			wantErr:   nil,
		},
		{
			name:      "AR valid 9 digits",
			dlNumber:  "123456789",
			state:     AR,
			wantValid: true,
			wantErr:   nil,
		},
		{
			name:      "AR invalid with dashes",
			dlNumber:  "123-45-6789",
			state:     AR,
			wantValid: false,
			wantErr:   nil,
		},
		{
			name:      "HI valid H prefix",
			dlNumber:  "H12345678",
			state:     HI,
			wantValid: true,
			wantErr:   nil,
		},
		{
			name:      "HI valid 9 digits",
			dlNumber:  "123456789",
			state:     HI,
			wantValid: true,
			wantErr:   nil,
		},
		{
			name:      "HI invalid lowercase h",
			dlNumber:  "h12345678",
			state:     HI,
			wantValid: false,
			wantErr:   nil,
		},
		{
			name:      "LA valid 9 digits",
			dlNumber:  "012345678",
			state:     LA,
			wantValid: true,
			wantErr:   nil,
		},
		{
			name:      "LA valid starts with 1",
			dlNumber:  "112345678",
			state:     LA,
			wantValid: true,
			wantErr:   nil,
		},
		{
			name:      "MA valid s prefix",
			dlNumber:  "s12345678",
			state:     MA,
			wantValid: true,
			wantErr:   nil,
		},
		{
			name:      "MA valid 9 digits",
			dlNumber:  "123456789",
			state:     MA,
			wantValid: true,
			wantErr:   nil,
		},
		{
			name:      "MA invalid uppercase S",
			dlNumber:  "S12345678",
			state:     MA,
			wantValid: false,
			wantErr:   nil,
		},
		{
			name:      "KS valid k prefix",
			dlNumber:  "k12345678",
			state:     KS,
			wantValid: true,
			wantErr:   nil,
		},
		{
			name:      "KS valid 9 digits",
			dlNumber:  "123456789",
			state:     KS,
			wantValid: true,
			wantErr:   nil,
		},
		{
			name:      "KS invalid uppercase K",
			dlNumber:  "K12345678",
			state:     KS,
			wantValid: false,
			wantErr:   nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotValid, gotErr := IsValid(tt.dlNumber, tt.state, tt.allowTerritories)
			if gotValid != tt.wantValid {
				t.Errorf("IsValid() gotValid = %v, want %v", gotValid, tt.wantValid)
			}
			if !errors.Is(gotErr, tt.wantErr) {
				t.Errorf("IsValid() gotErr = %v, want %v", gotErr, tt.wantErr)
			}
		})
	}
}

func TestParseState(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    State
		wantErr error
	}{
		{
			name:    "valid state CA",
			input:   "CA",
			want:    CA,
			wantErr: nil,
		},
		{
			name:    "valid state lowercase",
			input:   "ca",
			want:    CA,
			wantErr: nil,
		},
		{
			name:    "valid state with spaces",
			input:   "  TX  ",
			want:    TX,
			wantErr: nil,
		},
		{
			name:    "valid state mixed case",
			input:   "Ny",
			want:    NY,
			wantErr: nil,
		},
		{
			name:    "valid territory PR",
			input:   "PR",
			want:    PR,
			wantErr: nil,
		},
		{
			name:    "valid territory GU",
			input:   "gu",
			want:    GU,
			wantErr: nil,
		},
		{
			name:    "invalid state XX",
			input:   "XX",
			want:    "",
			wantErr: ErrInvalidState,
		},
		{
			name:    "invalid empty string",
			input:   "",
			want:    "",
			wantErr: ErrInvalidState,
		},
		{
			name:    "invalid too long",
			input:   "CAL",
			want:    "",
			wantErr: ErrInvalidState,
		},
		{
			name:    "valid all states",
			input:   "AL",
			want:    AL,
			wantErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := ParseState(tt.input)
			if got != tt.want {
				t.Errorf("ParseState() got = %v, want %v", got, tt.want)
			}
			if !errors.Is(gotErr, tt.wantErr) {
				t.Errorf("ParseState() gotErr = %v, want %v", gotErr, tt.wantErr)
			}
		})
	}
}

func TestState_IsUSState(t *testing.T) {
	tests := []struct {
		name  string
		state State
		want  bool
	}{
		{
			name:  "CA is US state",
			state: CA,
			want:  true,
		},
		{
			name:  "TX is US state",
			state: TX,
			want:  true,
		},
		{
			name:  "NY is US state",
			state: NY,
			want:  true,
		},
		{
			name:  "PR is not US state",
			state: PR,
			want:  false,
		},
		{
			name:  "GU is not US state",
			state: GU,
			want:  false,
		},
		{
			name:  "invalid state is not US state",
			state: State("XX"),
			want:  false,
		},
		{
			name:  "empty state is not US state",
			state: State(""),
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.state.IsUSState(); got != tt.want {
				t.Errorf("State.IsUSState() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestState_IsTerritory(t *testing.T) {
	tests := []struct {
		name  string
		state State
		want  bool
	}{
		{
			name:  "PR is territory",
			state: PR,
			want:  true,
		},
		{
			name:  "GU is territory",
			state: GU,
			want:  true,
		},
		{
			name:  "AS is territory",
			state: AS,
			want:  true,
		},
		{
			name:  "MP is territory",
			state: MP,
			want:  true,
		},
		{
			name:  "VI is territory",
			state: VI,
			want:  true,
		},
		{
			name:  "AA is territory",
			state: AA,
			want:  true,
		},
		{
			name:  "AE is territory",
			state: AE,
			want:  true,
		},
		{
			name:  "AP is territory",
			state: AP,
			want:  true,
		},
		{
			name:  "CA is not territory",
			state: CA,
			want:  false,
		},
		{
			name:  "TX is not territory",
			state: TX,
			want:  false,
		},
		{
			name:  "invalid state is not territory",
			state: State("XX"),
			want:  false,
		},
		{
			name:  "empty state is not territory",
			state: State(""),
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.state.IsTerritory(); got != tt.want {
				t.Errorf("State.IsTerritory() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestState_UnmarshalText(t *testing.T) {
	tests := []struct {
		name    string
		text    []byte
		want    State
		wantErr error
	}{
		{
			name:    "valid state CA",
			text:    []byte("CA"),
			want:    CA,
			wantErr: nil,
		},
		{
			name:    "valid state lowercase",
			text:    []byte("tx"),
			want:    TX,
			wantErr: nil,
		},
		{
			name:    "valid state with spaces",
			text:    []byte("  NY  "),
			want:    NY,
			wantErr: nil,
		},
		{
			name:    "valid territory PR",
			text:    []byte("PR"),
			want:    PR,
			wantErr: nil,
		},
		{
			name:    "invalid state XX",
			text:    []byte("XX"),
			want:    State(""),
			wantErr: ErrInvalidState,
		},
		{
			name:    "empty text",
			text:    []byte(""),
			want:    State(""),
			wantErr: ErrInvalidState,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var s State
			gotErr := s.UnmarshalText(tt.text)
			if s != tt.want {
				t.Errorf("State.UnmarshalText() got = %v, want %v", s, tt.want)
			}
			if !errors.Is(gotErr, tt.wantErr) {
				t.Errorf("State.UnmarshalText() gotErr = %v, want %v", gotErr, tt.wantErr)
			}
		})
	}
}

func TestState_MarshalText(t *testing.T) {
	tests := []struct {
		name    string
		state   State
		want    []byte
		wantErr error
	}{
		{
			name:    "valid state CA",
			state:   CA,
			want:    []byte("CA"),
			wantErr: nil,
		},
		{
			name:    "valid state TX",
			state:   TX,
			want:    []byte("TX"),
			wantErr: nil,
		},
		{
			name:    "valid territory PR",
			state:   PR,
			want:    []byte("PR"),
			wantErr: nil,
		},
		{
			name:    "valid territory GU",
			state:   GU,
			want:    []byte("GU"),
			wantErr: nil,
		},
		{
			name:    "invalid state XX",
			state:   State("XX"),
			want:    nil,
			wantErr: nil, // Check error message instead
		},
		{
			name:    "empty state",
			state:   State(""),
			want:    nil,
			wantErr: nil, // Check error message instead
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := tt.state.MarshalText()
			if tt.wantErr == nil && tt.want != nil {
				// Valid states should marshal correctly
				if string(got) != string(tt.want) {
					t.Errorf("State.MarshalText() got = %v, want %v", got, tt.want)
				}
				if gotErr != nil {
					t.Errorf("State.MarshalText() gotErr = %v, want nil", gotErr)
				}
			} else {
				// Invalid states should return error
				if gotErr == nil {
					t.Errorf("State.MarshalText() gotErr = nil, want error")
				}
			}
		})
	}
}

// Test all 50 states have valid formats
func TestAllStatesHaveFormats(t *testing.T) {
	allStates := []State{
		AL, AK, AZ, AR, CA, CO, CT, DE, DC, FL,
		GA, HI, ID, IL, IN, IA, KS, KY, LA, ME,
		MD, MA, MI, MN, MS, MO, MT, NE, NV, NH,
		NJ, NM, NY, NC, ND, OH, OK, OR, PA, RI,
		SC, SD, TN, TX, UT, VT, VA, WA, WV, WI, WY,
	}

	for _, state := range allStates {
		t.Run(string(state), func(t *testing.T) {
			if !state.IsUSState() {
				t.Errorf("State %s should be a US state", state)
			}
			// Test that we can validate at least one format
			// (we'll use a simple test - just check the format exists)
			_, err := IsValid("test", state, false)
			if err == ErrInvalidState {
				t.Errorf("State %s should have a format but got ErrInvalidState", state)
			}
			// valid might be false, but err should be nil
			if err != nil && !errors.Is(err, ErrInvalidState) {
				t.Errorf("State %s returned unexpected error: %v", state, err)
			}
		})
	}
}

// Test edge cases for various state formats
func TestStateFormatEdgeCases(t *testing.T) {
	tests := []struct {
		name    string
		state   State
		valid   []string
		invalid []string
	}{
		{
			name:    "AR 8-9 digits",
			state:   AR,
			valid:   []string{"12345678", "123456789"},
			invalid: []string{"1234567", "1234567890"},
		},
		{
			name:    "CO multiple formats",
			state:   CO,
			valid:   []string{"123456789", "a123456", "a1"},
			invalid: []string{"12345678", "a1234567"},
		},
		{
			name:    "DC multiple formats",
			state:   DC,
			valid:   []string{"1234567", "123456789"},
			invalid: []string{"123456", "12345678", "1234567890"},
		},
		{
			name:    "HI multiple formats",
			state:   HI,
			valid:   []string{"123456789", "H12345678"},
			invalid: []string{"12345678", "h12345678", "H1234567"},
		},
		{
			name:    "KS multiple formats",
			state:   KS,
			valid:   []string{"k12345678", "123456789"},
			invalid: []string{"K12345678", "k1234567", "12345678"},
		},
		{
			name:    "MA multiple formats",
			state:   MA,
			valid:   []string{"s12345678", "123456789"},
			invalid: []string{"S12345678", "s1234567", "12345678"},
		},
		{
			name:    "MO multiple formats",
			state:   MO,
			valid:   []string{"a12345", "a123456789", "123456789"},
			invalid: []string{"a1234", "a1234567890", "12345678"},
		},
		{
			name:    "MT multiple formats",
			state:   MT,
			valid:   []string{"1234567890123", "abcdefghi"},
			invalid: []string{"123456789012", "abcdefgh"},
		},
		{
			name:    "NE letter prefix range",
			state:   NE,
			valid:   []string{"a123", "a12345678", "b123", "c123", "e123", "g123", "h123", "v123"},
			invalid: []string{"d123", "f123", "i123", "a12", "a123456789"},
		},
		{
			name:    "NH specific format",
			state:   NH,
			valid:   []string{"12abc12345"},
			invalid: []string{"1abc12345", "123abc12345", "12ABC12345", "12ab12345"},
		},
		{
			name:    "NV multiple formats",
			state:   NV,
			valid:   []string{"1234567890", "123456789012", "x12345678"},
			invalid: []string{"123456789", "12345678901", "X12345678"},
		},
		{
			name:    "ND multiple formats",
			state:   ND,
			valid:   []string{"abc123456", "123456789"},
			invalid: []string{"ab123456", "abcd123456", "12345678"},
		},
		{
			name:    "OK multiple formats",
			state:   OK,
			valid:   []string{"a123456789", "123456789"},
			invalid: []string{"A123456789", "a12345678", "12345678"},
		},
		{
			name:    "OR multiple formats",
			state:   OR,
			valid:   []string{"1", "123456789", "abc1234"},
			invalid: []string{"", "1234567890"},
		},
		{
			name:    "RI multiple formats",
			state:   RI,
			valid:   []string{"1234567", "v123456"},
			invalid: []string{"123456", "V123456", "v12345"},
		},
		{
			name:    "SC range 1-10 digits",
			state:   SC,
			valid:   []string{"1", "1234567890"},
			invalid: []string{"", "12345678901"},
		},
		{
			name:    "SD range 6-9 digits",
			state:   SD,
			valid:   []string{"123456", "123456789"},
			invalid: []string{"12345", "1234567890"},
		},
		{
			name:    "TN range 7-9 digits",
			state:   TN,
			valid:   []string{"1234567", "123456789"},
			invalid: []string{"123456", "1234567890"},
		},
		{
			name:    "UT range 4-10 digits",
			state:   UT,
			valid:   []string{"1234", "1234567890"},
			invalid: []string{"123", "12345678901"},
		},
		{
			name:    "VT multiple formats",
			state:   VT,
			valid:   []string{"12345678", "1234567a"},
			invalid: []string{"1234567", "12345678a", "1234567A"},
		},
		{
			name:    "VA multiple formats",
			state:   VA,
			valid:   []string{"a12345678", "123456789"},
			invalid: []string{"A12345678", "a1234567", "12345678"},
		},
		{
			name:    "GA range 7-9 digits",
			state:   GA,
			valid:   []string{"1234567", "123456789"},
			invalid: []string{"123456", "1234567890"},
		},
		{
			name:    "WV multiple formats",
			state:   WV,
			valid:   []string{"1234567", "a123456", "ab123456", "a12345"},
			invalid: []string{"123456", "abc123456", "a1234"},
		},
		{
			name:    "ID multiple formats",
			state:   ID,
			valid:   []string{"123456789", "ab123456c"},
			invalid: []string{"12345678", "AB123456C", "a123456c"},
		},
		{
			name:    "IN range 10-11 alphanumeric",
			state:   IN,
			valid:   []string{"abc123def4", "abc123def45"},
			invalid: []string{"abc123def", "abc123def456"},
		},
		{
			name:    "IA multiple formats",
			state:   IA,
			valid:   []string{"123456789", "123ab1234"},
			invalid: []string{"12345678", "123AB1234", "12ab1234"},
		},
		{
			name:    "KY letter + 8 digits",
			state:   KY,
			valid:   []string{"a12345678"},
			invalid: []string{"123456789", "A12345678", "a1234567"},
		},
		{
			name:    "MD letter + 12 digits",
			state:   MD,
			valid:   []string{"a123456789012"},
			invalid: []string{"1234567890123", "A123456789012", "a12345678901"},
		},
		{
			name:    "MI letter + 12 digits",
			state:   MI,
			valid:   []string{"a123456789012"},
			invalid: []string{"1234567890123", "A123456789012", "a12345678901"},
		},
		{
			name:    "MN letter + 12 digits",
			state:   MN,
			valid:   []string{"a123456789012"},
			invalid: []string{"1234567890123", "A123456789012", "a12345678901"},
		},
		{
			name:    "NJ letter + 14 digits",
			state:   NJ,
			valid:   []string{"a12345678901234"},
			invalid: []string{"123456789012345", "A12345678901234", "a1234567890123"},
		},
		{
			name:    "NC range 1-12 digits",
			state:   NC,
			valid:   []string{"1", "123456789012"},
			invalid: []string{"", "1234567890123"},
		},
		{
			name:    "OH 2 letters + 6 digits",
			state:   OH,
			valid:   []string{"ab123456"},
			invalid: []string{"a123456", "abc123456", "AB123456"},
		},
		{
			name:    "WI letter + 13 digits",
			state:   WI,
			valid:   []string{"a1234567890123"},
			invalid: []string{"12345678901234", "A1234567890123", "a123456789012"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, valid := range tt.valid {
				got, err := IsValid(valid, tt.state, false)
				if err != nil {
					t.Errorf("IsValid(%q, %s) returned error: %v", valid, tt.state, err)
				}
				if !got {
					t.Errorf("IsValid(%q, %s) = false, want true", valid, tt.state)
				}
			}
			for _, invalid := range tt.invalid {
				got, err := IsValid(invalid, tt.state, false)
				if err != nil {
					t.Errorf("IsValid(%q, %s) returned error: %v", invalid, tt.state, err)
				}
				if got {
					t.Errorf("IsValid(%q, %s) = true, want false", invalid, tt.state)
				}
			}
		})
	}
}

func TestIsValidForAnyState(t *testing.T) {
	tests := []struct {
		name             string
		dlNumber         string
		allowTerritories bool
		wantValid        bool
	}{
		{
			name:             "empty DL number",
			dlNumber:         "",
			allowTerritories: false,
			wantValid:        false,
		},
		{
			name:             "empty DL number with territories",
			dlNumber:         "",
			allowTerritories: true,
			wantValid:        false,
		},
		{
			name:             "TX format matches",
			dlNumber:         "12345678",
			allowTerritories: false,
			wantValid:        true,
		},
		{
			name:             "CA format matches",
			dlNumber:         "a1234567",
			allowTerritories: false,
			wantValid:        true,
		},
		{
			name:             "FL format matches",
			dlNumber:         "A123456789012",
			allowTerritories: false,
			wantValid:        true,
		},
		{
			name:             "NY 9 digits matches",
			dlNumber:         "123456789",
			allowTerritories: false,
			wantValid:        true,
		},
		{
			name:             "invalid format no matches",
			dlNumber:         "xyz999invalid",
			allowTerritories: false,
			wantValid:        false,
		},
		{
			name:             "invalid format with territories allowed",
			dlNumber:         "xyz999invalid",
			allowTerritories: true,
			wantValid:        true,
		},
		{
			name:             "AK 7 digits matches",
			dlNumber:         "1234567",
			allowTerritories: false,
			wantValid:        true,
		},
		{
			name:             "IL format matches",
			dlNumber:         "abc123def456",
			allowTerritories: false,
			wantValid:        true,
		},
		{
			name:             "WA format matches",
			dlNumber:         "wdl123456789",
			allowTerritories: false,
			wantValid:        true,
		},
		{
			name:             "HI H prefix matches",
			dlNumber:         "H12345678",
			allowTerritories: false,
			wantValid:        true,
		},
		{
			name:             "KS k prefix matches",
			dlNumber:         "k12345678",
			allowTerritories: false,
			wantValid:        true,
		},
		{
			name:             "MA s prefix matches",
			dlNumber:         "s12345678",
			allowTerritories: false,
			wantValid:        true,
		},
		{
			name:             "valid format with territories allowed",
			dlNumber:         "12345678",
			allowTerritories: true,
			wantValid:        true,
		},
		{
			name:             "NC accepts 1-12 digits",
			dlNumber:         "1",
			allowTerritories: false,
			wantValid:        true,
		},
		{
			name:             "OR accepts 7 alphanumeric",
			dlNumber:         "abc1234",
			allowTerritories: false,
			wantValid:        true,
		},
		{
			name:             "ID accepts 2 letters 6 digits 1 letter",
			dlNumber:         "ab123456c",
			allowTerritories: false,
			wantValid:        true,
		},
		{
			name:             "NH specific format",
			dlNumber:         "12abc12345",
			allowTerritories: false,
			wantValid:        true,
		},
		{
			name:             "RI v prefix format",
			dlNumber:         "v123456",
			allowTerritories: false,
			wantValid:        true,
		},
		{
			name:             "MT 13 digits",
			dlNumber:         "1234567890123",
			allowTerritories: false,
			wantValid:        true,
		},
		{
			name:             "MT 9 lowercase letters",
			dlNumber:         "abcdefghi",
			allowTerritories: false,
			wantValid:        true,
		},
		{
			name:             "WI format",
			dlNumber:         "a1234567890123",
			allowTerritories: false,
			wantValid:        true,
		},
		{
			name:             "NJ format",
			dlNumber:         "a12345678901234",
			allowTerritories: false,
			wantValid:        true,
		},
		{
			name:             "NY 18 digits format",
			dlNumber:         "a123456789012345678",
			allowTerritories: false,
			wantValid:        true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotValid := IsValidForAnyState(tt.dlNumber, tt.allowTerritories)
			if gotValid != tt.wantValid {
				t.Errorf("IsValidForAnyState() gotValid = %v, want %v", gotValid, tt.wantValid)
			}
		})
	}
}

func TestMatchingStates(t *testing.T) {
	tests := []struct {
		name             string
		dlNumber         string
		allowTerritories bool
		wantMatches      []State
	}{
		{
			name:             "empty DL number",
			dlNumber:         "",
			allowTerritories: false,
			wantMatches:      nil,
		},
		{
			name:             "empty DL number with territories",
			dlNumber:         "",
			allowTerritories: true,
			wantMatches:      nil,
		},
		{
			name:             "TX format matches multiple states",
			dlNumber:         "12345678",
			allowTerritories: false,
			wantMatches:      []State{TX, PA, VT, AR, NC, SD, TN, GA, OR, SC, UT}, // States that accept 8 digits
		},
		{
			name:             "CA format matches multiple states",
			dlNumber:         "a1234567",
			allowTerritories: false,
			wantMatches:      []State{CA, NE, MO}, // States that match lowercase letter + digits pattern
		},
		{
			name:             "FL format matches FL",
			dlNumber:         "A123456789012",
			allowTerritories: false,
			wantMatches:      []State{FL},
		},
		{
			name:             "NY 9 digits matches multiple states",
			dlNumber:         "123456789",
			allowTerritories: false,
			wantMatches:      []State{CT, CO, HI, IA, KS, LA, MA, MS, NM, NY, OK, WY, AZ, VA, ND, ID, AR, DC, GA, SD, TN, MO, OR, SC, UT, NC}, // States that accept 9 digits
		},
		{
			name:             "invalid format no matches",
			dlNumber:         "xyz999invalid",
			allowTerritories: false,
			wantMatches:      nil,
		},
		{
			name:             "invalid format with territories allowed",
			dlNumber:         "xyz999invalid",
			allowTerritories: true,
			wantMatches:      []State{AS, GU, MP, PR, VI, UM, FM, MH, PW, AA, AE, AP},
		},
		{
			name:             "AK 7 digits matches multiple states",
			dlNumber:         "1234567",
			allowTerritories: false,
			wantMatches:      []State{AL, AK, ME, DC, RI, NC, WV, SD, TN, DE, GA, OR, SC, UT}, // States that accept 7 digits
		},
		{
			name:             "IL format matches IL",
			dlNumber:         "abc123def456",
			allowTerritories: false,
			wantMatches:      []State{IL},
		},
		{
			name:             "WA format matches WA and IL",
			dlNumber:         "wdl123456789",
			allowTerritories: false,
			wantMatches:      []State{WA, IL}, // Both match 12 lowercase alphanumeric
		},
		{
			name:             "HI H prefix matches HI",
			dlNumber:         "H12345678",
			allowTerritories: false,
			wantMatches:      []State{HI},
		},
		{
			name:             "KS k prefix matches multiple states",
			dlNumber:         "k12345678",
			allowTerritories: false,
			wantMatches:      []State{KS, KY, VA, MO}, // States that match lowercase letter + 8 digits
		},
		{
			name:             "MA s prefix matches multiple states",
			dlNumber:         "s12345678",
			allowTerritories: false,
			wantMatches:      []State{MA, KY, VA, MO}, // States that match lowercase letter + 8 digits
		},
		{
			name:             "valid format with territories allowed still returns state matches",
			dlNumber:         "12345678",
			allowTerritories: true,
			wantMatches:      []State{TX, PA, VT, AR, NC, SD, TN, GA, OR, SC, UT}, // Should return state matches, not territories
		},
		{
			name:             "NC accepts 1-12 digits",
			dlNumber:         "1",
			allowTerritories: false,
			wantMatches:      []State{NC, AK, DE, OR, SC}, // States that accept single digit or short numbers
		},
		{
			name:             "OR accepts 7 alphanumeric",
			dlNumber:         "abc1234",
			allowTerritories: false,
			wantMatches:      []State{OR},
		},
		{
			name:             "ID accepts 2 letters 6 digits 1 letter",
			dlNumber:         "ab123456c",
			allowTerritories: false,
			wantMatches:      []State{ID},
		},
		{
			name:             "NH specific format",
			dlNumber:         "12abc12345",
			allowTerritories: false,
			wantMatches:      []State{NH, IN}, // Both match 10 lowercase alphanumeric
		},
		{
			name:             "RI v prefix format",
			dlNumber:         "v123456",
			allowTerritories: false,
			wantMatches:      []State{RI, CO, OR, NE, MO, WV}, // States that match this pattern
		},
		{
			name:             "MT 13 digits",
			dlNumber:         "1234567890123",
			allowTerritories: false,
			wantMatches:      []State{MT},
		},
		{
			name:             "MT 9 lowercase letters",
			dlNumber:         "abcdefghi",
			allowTerritories: false,
			wantMatches:      []State{MT},
		},
		{
			name:             "WI format",
			dlNumber:         "a1234567890123",
			allowTerritories: false,
			wantMatches:      []State{WI},
		},
		{
			name:             "NJ format",
			dlNumber:         "a12345678901234",
			allowTerritories: false,
			wantMatches:      []State{NJ},
		},
		{
			name:             "NY 18 digits format",
			dlNumber:         "a123456789012345678",
			allowTerritories: false,
			wantMatches:      []State{NY},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotMatches := MatchingStates(tt.dlNumber, tt.allowTerritories)

			// Check that we got the expected number of matches
			if len(gotMatches) != len(tt.wantMatches) {
				t.Errorf("MatchingStates() gotMatches length = %d, want %d. Got: %v, Want: %v",
					len(gotMatches), len(tt.wantMatches), gotMatches, tt.wantMatches)
			}

			// Check that all expected matches are present
			matchMap := make(map[State]bool)
			for _, state := range gotMatches {
				matchMap[state] = true
			}

			for _, wantState := range tt.wantMatches {
				if !matchMap[wantState] {
					t.Errorf("MatchingStates() missing expected state %v in matches %v", wantState, gotMatches)
				}
			}

			// If we expect specific matches, verify we didn't get extra ones
			if len(tt.wantMatches) > 0 {
				for _, gotState := range gotMatches {
					found := false
					for _, wantState := range tt.wantMatches {
						if gotState == wantState {
							found = true
							break
						}
					}
					if !found {
						t.Errorf("MatchingStates() got unexpected state %v in matches %v, want only %v",
							gotState, gotMatches, tt.wantMatches)
					}
				}
			}
		})
	}
}

// Test that MatchingStates finds all states that match a given pattern
func TestMatchingStates_FindsAllMatches(t *testing.T) {
	// Test a pattern that should match multiple states
	dlNumber := "123456789"
	matches := MatchingStates(dlNumber, false)

	if len(matches) == 0 {
		t.Error("MatchingStates() should return at least one matching state for 123456789")
	}

	// Verify each returned state actually matches
	for _, state := range matches {
		stateValid, err := IsValid(dlNumber, state, false)
		if err != nil {
			t.Errorf("MatchingStates() returned state %v that causes error: %v", state, err)
		}
		if !stateValid {
			t.Errorf("MatchingStates() returned state %v that doesn't actually match", state)
		}
	}
}

// Test territories behavior
func TestMatchingStates_Territories(t *testing.T) {
	// Test with a number that doesn't match any state
	dlNumber := "xyz999invalid"

	// Without territories
	matches := MatchingStates(dlNumber, false)
	if len(matches) != 0 {
		t.Errorf("MatchingStates() with allowTerritories=false should return no matches, got %v", matches)
	}

	// With territories
	matches = MatchingStates(dlNumber, true)
	// Should return all territory states
	expectedTerritories := []State{AS, GU, MP, PR, VI, UM, FM, MH, PW, AA, AE, AP}
	if len(matches) != len(expectedTerritories) {
		t.Errorf("MatchingStates() with allowTerritories=true should return %d territory states, got %d",
			len(expectedTerritories), len(matches))
	}

	// Verify all territories are present
	territoryMap := make(map[State]bool)
	for _, state := range matches {
		territoryMap[state] = true
	}

	for _, expected := range expectedTerritories {
		if !territoryMap[expected] {
			t.Errorf("MatchingStates() missing expected territory %v in matches %v", expected, matches)
		}
	}
}

// Test that valid numbers don't trigger territory fallback
func TestMatchingStates_NoTerritoryFallbackForValidNumbers(t *testing.T) {
	// Use a number that matches a real state
	dlNumber := "12345678" // Matches TX and PA

	matches := MatchingStates(dlNumber, true)
	if len(matches) == 0 {
		t.Error("MatchingStates() should return at least one matching state for valid number")
	}

	// Should NOT include territories when a real state matches
	for _, state := range matches {
		if state.IsTerritory() {
			t.Errorf("MatchingStates() should not return territories when real states match, got %v", state)
		}
	}
}
