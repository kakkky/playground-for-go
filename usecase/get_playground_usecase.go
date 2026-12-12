package usecase

import (
	"context"

	"github.com/kakkky/playground-for-go-with-golinux/domain"
)

type GetPlaygroundUsecase struct {
	compiler domain.Compiler
}

func (us *UseCase) NewGetPlaygroundUsecase() *GetPlaygroundUsecase {
	return &GetPlaygroundUsecase{compiler: us.compiler}
}

type GetPlaygroundUsecaseOutput struct {
	GoVersion string
}

func (us *GetPlaygroundUsecase) Exec(ctx context.Context) (GetPlaygroundUsecaseOutput, error) {
	version, err := us.compiler.Version(ctx)
	if err != nil {
		return GetPlaygroundUsecaseOutput{}, err
	}
	return GetPlaygroundUsecaseOutput{GoVersion: version}, nil
}
