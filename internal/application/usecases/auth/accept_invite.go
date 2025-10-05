package auth

import (
	"context"
	"enliter-backend/internal/application/dtos"
	"enliter-backend/internal/pkg/logger"
	"enliter-backend/internal/pkg/types"
)

type AcceptInviteUseCase struct {
	logger logger.Logger
}

func NewAcceptInviteUseCase(logger logger.Logger) *AcceptInviteUseCase {
	return &AcceptInviteUseCase{
		logger: logger.With("component", "accept_invite"),
	}
}

func (u *AcceptInviteUseCase) Execute(_ context.Context, _ *dtos.AcceptInviteBody) (types.None, error) {
	return types.Empty, nil
}
