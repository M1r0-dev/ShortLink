package usecase

import (
	"context"

	"github.com/M1r0-dev/ShortLink/internal/entity"
)

type LinkShorter interface {
	CreateShortLink(ctx context.Context, original string) (*entity.Link, error)
	GetLinkForRedir(ctx context.Context, hash string) (string, error)
}
