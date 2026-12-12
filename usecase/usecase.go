package usecase

import "github.com/kakkky/playground-for-go-with-golinux/domain"

// go build and guest memory (256 MiB by default) add up, so limit concurrent runs per process to keep an out-of-memory from taking down other runs
const maxConcurrentRuns = 2

type UseCase struct {
	compiler domain.Compiler
	sandbox  domain.Sandbox
	runSlots chan struct{}
}

func NewUseCase(compiler domain.Compiler, sandbox domain.Sandbox) *UseCase {
	return &UseCase{compiler: compiler, sandbox: sandbox, runSlots: make(chan struct{}, maxConcurrentRuns)}
}
