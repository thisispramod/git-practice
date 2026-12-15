package gobasics

import "testing"

func TestIsValidPassword(t *testing.T) {
	tests := []struct {
		name      string
		pw        string
		wantValid bool
		wantErr   bool
	}{
		{
			name:      "1. valid standard password",
			pw:        "Secret123",
			wantValid: true,
			wantErr:   false,
		},
		{
			name:      "2. valid exact minimum length (8 chars)",
			pw:        "Pass1234",
			wantValid: true,
			wantErr:   false,
		},
		{
			name:      "3. too short (7 chars)",
			pw:        "Pass123",
			wantValid: false,
			wantErr:   true,
		},
		{
			name:      "4. empty string",
			pw:        "",
			wantValid: false,
			wantErr:   true,
		},
		{
			name:      "5. missing uppercase letter",
			pw:        "secret123",
			wantValid: false,
			wantErr:   true,
		},
		{
			name:      "6. missing number",
			pw:        "SecretPass",
			wantValid: false,
			wantErr:   true,
		},
		{
			name:      "7. contains space",
			pw:        "Secret 123",
			wantValid: false,
			wantErr:   true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotValid, err := isValidPassword(tc.pw)

			if gotValid != tc.wantValid {
				t.Errorf("isValidPassword(%q) valid = %v, want %v", tc.pw, gotValid, tc.wantValid)
			}
			if (err != nil) != tc.wantErr {
				t.Errorf("isValidPassword(%q) err = %v, wantErr %v", tc.pw, err, tc.wantErr)
			}
		})
	}
}
