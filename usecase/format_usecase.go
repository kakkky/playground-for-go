package usecase

import (
	"context"

	"github.com/kakkky/playground-for-go-with-golinux/domain"
)

type FormatUsecase struct{}

func (us *UseCase) NewFormatUsecase() *FormatUsecase {
	return &FormatUsecase{}
}

type FormatUsecaseInput struct {
	Code string
}

type FormatUsecaseOutput struct {
	Code string
}

func (us *FormatUsecase) Exec(_ context.Context, input FormatUsecaseInput) (FormatUsecaseOutput, error) {
	src, err := domain.NewSource(input.Code)
	if err != nil {
		return FormatUsecaseOutput{}, err
	}
	formatted, err := src.Format()
	if err != nil {
		return FormatUsecaseOutput{}, err
	}
	return FormatUsecaseOutput{Code: formatted.String()}, nil
}
