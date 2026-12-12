package usecase

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kakkky/playground-for-go-with-golinux/domain"
)

func TestFormatUsecase_Exec(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name          string
		input         FormatUsecaseInput
		want          FormatUsecaseOutput
		wantErr       error
		wantFormatErr bool
	}{
		{
			name:  "success: returns the formatted code",
			input: FormatUsecaseInput{Code: "package main\nfunc main(){}\n"},
			want:  FormatUsecaseOutput{Code: "package main\n\nfunc main() {}\n"},
		},
		{
			name:    "error: empty code",
			input:   FormatUsecaseInput{Code: ""},
			wantErr: domain.ErrEmptySource,
		},
		{
			name:          "error: syntax error",
			input:         FormatUsecaseInput{Code: "package main\nfunc main( {\n"},
			wantFormatErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := NewUseCase(nil, nil).NewFormatUsecase().Exec(t.Context(), tt.input)
			switch {
			case tt.wantErr != nil:
				assert.ErrorIs(t, err, tt.wantErr)
			case tt.wantFormatErr:
				var fe *domain.FormatError
				assert.ErrorAs(t, err, &fe)
			default:
				require.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}
