package cnpj_test

import (
	"testing"

	"github.com/lluanaa/cpf-cnpj-validator/cnpj"
)

func TestValidate(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"12.ABC.345/01DE-35", true},
		{"12ABC34501DE35", true},
		{"11.222.333/0001-81", true},
		{"12.ABC.345/01DE-A3", false},
		{"00.000.000/0000-00", false},
		{"12ABC34501DE3A", false},
		{"12ABC34501DE3AF", false},
		{"12.ABC.345/01DE-99", false},
		{"", false},
		{"11.111.111/1111-11", false},
		{"12.ABC.345/01DE-35!", false},
		{"12.@BC.345/01DE-35", false},
	}
	for _, tt := range tests {
		if got := cnpj.Validate(tt.input); got != tt.want {
			t.Errorf("Validate(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}
