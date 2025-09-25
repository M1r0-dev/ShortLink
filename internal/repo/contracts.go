package repo

import (
	"context"

	"github.com/M1r0-dev/ShortLink/internal/entity"
)

type LinkRepo interface {
	StoreLink(ctx context.Context, link *entity.Link) (error) // store new link  
	GetOriginalLink(ctx context.Context, hash string) (string, error) // gives original link if link aready exist in db
	IsHashUnique(ctx context.Context, hash string) (bool, error) // checks if hash in table or not(needs for solving collisions)
}
