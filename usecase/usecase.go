package usecase

import "github.com/kakkky/playground-for-go-with-golinux/domain"

type UseCase struct {
	compiler domain.Compiler
	sandbox  domain.Sandbox
}

func NewUseCase(compiler domain.Compiler, sandbox domain.Sandbox) *UseCase {
	return &UseCase{compiler: compiler, sandbox: sandbox}
}
