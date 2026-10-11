package handlers

import "testing"

func TestSlugify(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"João's Barber Shop", "joao-s-barber-shop"},
		{"  Maria  ", "maria"},
		{"Café & Pães!!!", "cafe-paes"},
		{"São Paulo - Centro", "sao-paulo-centro"},
		{"", "loja"},
		{"   ", "loja"},
		{"---", "loja"},
		{"LOWERCASE", "lowercase"},
		{"Ação Beleza", "acao-beleza"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := slugify(tt.input)
			if got != tt.want {
				t.Errorf("slugify(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
