package usecase

import (
	"context"

	"github.com/kirvasik/go-homework/rok/domain"
)

type MovieRepository interface {
	GetMovie(ctx context.Context, id int) (domain.Movie, error)
	GetLastMovie(ctx context.Context) (domain.Movie, error)
	SaveMovie(ctx context.Context, m domain.Movie) error
	GetMaxID(ctx context.Context) (int, error)

	GetAllMovies(ctx context.Context) ([]domain.Movie, error)
	GetMoviesByIDs(ctx context.Context, ids []int) ([]domain.Movie, error)
}

type SearchStorage interface {
	Reset(ctx context.Context) error

	AddToIndex(
		ctx context.Context,
		word string,
		id int,
	) error

	FindIDs(
		ctx context.Context,
		words []string,
	) ([]int, error)

	GetCached(
		ctx context.Context,
		query string,
	) ([]byte, bool, error)

	SetCached(
		ctx context.Context,
		query string,
		data []byte,
	) error
}

type MovieUseCase interface {
	LoadMovies(
		ctx context.Context,
		from, to int,
	) (domain.LoadResult, error)

	GetLastMovie(ctx context.Context) (domain.Movie, error)

	BuildIndex(ctx context.Context) error

	SearchMovies(
		ctx context.Context,
		query string,
	) ([]byte, error)
}
