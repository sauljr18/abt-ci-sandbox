package main

import (
	"bytes"
	"testing"
)

func TestRunHello(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStdout string
		wantStderr string
	}{
		{
			name:       "sem opcoes",
			args:       []string{"hello"},
			wantCode:   0,
			wantStdout: "Ola, mundo QUEBRADO!\n",
		},
		{
			name:       "com --name",
			args:       []string{"hello", "--name", "Ana"},
			wantCode:   0,
			wantStdout: "Olá, Ana!\n",
		},
		{
			name:       "--name com espacos nas pontas",
			args:       []string{"hello", "--name", "  Ana  "},
			wantCode:   0,
			wantStdout: "Olá, Ana!\n",
		},
		{
			name:       "--name so com espacos",
			args:       []string{"hello", "--name", "  "},
			wantCode:   2,
			wantStderr: "erro: --name não pode ser vazio\n",
		},
		{
			name:       "opcao desconhecida",
			args:       []string{"hello", "--foo"},
			wantCode:   2,
			wantStderr: helloUsage + "\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, errb bytes.Buffer
			if code := run(tt.args, &out, &errb); code != tt.wantCode {
				t.Errorf("exit = %d, want %d", code, tt.wantCode)
			}
			if got := out.String(); got != tt.wantStdout {
				t.Errorf("stdout = %q, want %q", got, tt.wantStdout)
			}
			if got := errb.String(); got != tt.wantStderr {
				t.Errorf("stderr = %q, want %q", got, tt.wantStderr)
			}
		})
	}
}
