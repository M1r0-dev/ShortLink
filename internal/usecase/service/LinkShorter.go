package service

import (
	"context"

	"github.com/M1r0-dev/ShortLink/internal/entity"
	"github.com/M1r0-dev/ShortLink/internal/repo"
)

type LinkShorter struct {
	repo repo.LinkRepo
	baseURL string
}

func New(r repo.LinkRepo, base string) *LinkShorter {
	return &LinkShorter{
		r,
		base,
	}
}

func (ls *LinkShorter) CreateShortLink(ctx context.Context, original string) (*entity.Link, error) {
	link := entity.NewLink(
		original,
	)
	link.Shortlink = ls.baseURL
	err := ls.repo.StoreLink(ctx, link)
	if err != nil {
		return nil, err
	}
	return link, nil
}

func (ls *LinkShorter) GetLinkForRedir(ctx context.Context, hash string) (string, error) {
	originalURL, err := ls.repo.GetOriginalLink(ctx, hash)
	if err != nil {
		return "", err
	}
	return originalURL, nil
}
