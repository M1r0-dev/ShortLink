package persistent

import (
	"context"
	"fmt"

	"github.com/M1r0-dev/ShortLink/internal/entity"
	"github.com/M1r0-dev/ShortLink/pkg/postgres"
	"github.com/Masterminds/squirrel"
)

// Link repo
type LinkRepo struct {
	*postgres.Postgres
}

// Constructor
func New(pg *postgres.Postgres) *LinkRepo {
	return &LinkRepo{
		pg,
	}
}

func (r *LinkRepo) StoreLink(ctx context.Context, link *entity.Link) error {
	existingLink, err := r.findExistingLink(ctx, link.OriginalURL)
	if err != nil {
		return fmt.Errorf("failed to check existing link: %w", err)
	}

	if existingLink != nil {
		*link = *existingLink
		return nil
	}

	baseHash := link.Hash
	actualHash := baseHash

	for i := 0; i < 10; i++ {
		if i > 0 {
			actualHash = fmt.Sprintf("%s%d", baseHash, i)
		}

		isUnique, err := r.IsHashUnique(ctx, actualHash)
		if err != nil {
			return err
		}
		if isUnique {
			link.Hash = actualHash
			break
		}
	}

	if link.Hash == "" {
		return fmt.Errorf("failed to generate unique hash")
	}
	link.Shortlink = link.Shortlink + "/" + link.Hash
	sql, args, err := r.Builder.
		Insert("links").
		Columns("hash", "original_url", "short_link", "created_at", "clicks").
		Values(link.Hash, link.OriginalURL, link.Shortlink, link.CreatedAt, link.Clicks).
		Suffix("RETURNING id").
		ToSql()

	if err != nil {
		return fmt.Errorf("failed to build insert query: %w", err)
	}

	err = r.Pool.QueryRow(ctx, sql, args...).Scan(&link.Id)
	if err != nil {
		return fmt.Errorf("failed to insert link: %w", err)
	}

	return nil
}

func (r *LinkRepo) findExistingLink(ctx context.Context, originalURL string) (*entity.Link, error) {
	sql, args, err := r.Builder.
		Select("id", "hash", "original_url", "created_at", "clicks").
		From("links").
		Where(squirrel.Eq{"original_url": originalURL}).
		ToSql()

	if err != nil {
		return nil, fmt.Errorf("failed to build query: %w", err)
	}

	var link entity.Link
	err = r.Pool.QueryRow(ctx, sql, args...).Scan(
		&link.Id, &link.Hash, &link.OriginalURL, &link.CreatedAt, &link.Clicks,
	)

	if err != nil {
		if err.Error() == "no rows in result set" {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find existing link: %w", err)
	}

	return &link, nil
}

func (r *LinkRepo) GetOriginalLink(ctx context.Context, hash string) (string, error) {
	sql, args, err := r.Builder.
		Select("original_url").
		From("links").
		Where(squirrel.Eq{"hash": hash}).
		ToSql()

	if err != nil {
		return "", fmt.Errorf("failed to build query: %w", err)
	}

	var originalURL string
	err = r.Pool.QueryRow(ctx, sql, args...).Scan(&originalURL)
	if err != nil {
		if err.Error() == "no rows in result set" {
			return "", fmt.Errorf("link not found for hash: %s", hash)
		}
		return "", fmt.Errorf("failed to get original link: %w", err)
	}

	return originalURL, nil
}

func (r *LinkRepo) IsHashUnique(ctx context.Context, hash string) (bool, error) {
	sql, args, err := r.Builder.
		Select("COUNT(*)").
		From("links").
		Where(squirrel.Eq{"hash": hash}).
		ToSql()

	if err != nil {
		return false, fmt.Errorf("failed to build query: %w", err)
	}

	var count int
	err = r.Pool.QueryRow(ctx, sql, args...).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("failed to check hash uniqueness: %w", err)
	}

	return count == 0, nil
}
