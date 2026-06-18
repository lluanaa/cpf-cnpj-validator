package cpf_test

import (
	"testing"

	"github.com/lluanaa/cpf-cnpj-validator/cpf"
)

func TestValidate(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"529.982.247-25", true},
		{"52998224725", true},
		{"000.000.000-00", false},
		{"111.111.111-11", false},
		{"529.982.247-99", false},
		{"1234567890", false},
		{"", false},
		{"529.982.247-2!", false},
	}
	for _, tt := range tests {
		if got := cpf.Validate(tt.input); got != tt.want {
			t.Errorf("Validate(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}
