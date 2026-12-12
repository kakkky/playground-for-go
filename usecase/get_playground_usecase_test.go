package usecase

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/kakkky/playground-for-go-with-golinux/pkg/testhelper/mock"
)

func TestGetPlaygroundUsecase_Exec(t *testing.T) {
	t.Parallel()
	errVersion := errors.New("go not found")

	tests := []struct {
		name    string
		mock    func(c *mock.MockCompiler)
		want    GetPlaygroundUsecaseOutput
		wantErr error
	}{
		{
			name: "success: returns the go version",
			mock: func(c *mock.MockCompiler) {
				c.EXPECT().Version(gomock.Any()).Return("go1.27.1", nil)
			},
			want: GetPlaygroundUsecaseOutput{GoVersion: "go1.27.1"},
		},
		{
			name: "error: compiler error is returned",
			mock: func(c *mock.MockCompiler) {
				c.EXPECT().Version(gomock.Any()).Return("", errVersion)
			},
			wantErr: errVersion,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			c := mock.NewMockCompiler(ctrl)
			tt.mock(c)

			got, err := NewUseCase(c, nil).NewGetPlaygroundUsecase().Exec(t.Context())
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
