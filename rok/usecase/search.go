package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode"
)

var ErrEmptyQuery = errors.New("search query is empty")

type searchMovie struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	Year     int    `json:"year"`
	Director string `json:"director"`
}

func tokenize(text string) []string {
	text = strings.ToLower(text)

	words := strings.FieldsFunc(
		text,
		func(r rune) bool {
			return !unicode.IsLetter(r) &&
				!unicode.IsDigit(r)
		},
	)

	seen := make(map[string]struct{})
	result := make([]string, 0, len(words))

	for _, word := range words {
		if _, exists := seen[word]; exists {
			continue
		}

		seen[word] = struct{}{}
		result = append(result, word)
	}

	return result
}

func (u *movieUseCase) BuildIndex(
	ctx context.Context,
) error {
	movies, err := u.repo.GetAllMovies(ctx)
	if err != nil {
		return fmt.Errorf("get all movies: %w", err)
	}

	if err := u.search.Reset(ctx); err != nil {
		return fmt.Errorf("reset redis: %w", err)
	}

	for _, movie := range movies {
		words := tokenize(
			movie.Title + " " + movie.Director,
		)

		for _, word := range words {
			err := u.search.AddToIndex(
				ctx,
				word,
				movie.ID,
			)

			if err != nil {
				return fmt.Errorf(
					"index movie %d: %w",
					movie.ID,
					err,
				)
			}
		}
	}

	return nil
}

func (u *movieUseCase) SearchMovies(
	ctx context.Context,
	query string,
) ([]byte, error) {
	query = strings.TrimSpace(query)

	if query == "" {
		return nil, ErrEmptyQuery
	}

	cached, found, err := u.search.GetCached(
		ctx,
		query,
	)

	if err != nil {
		return nil, fmt.Errorf("read cache: %w", err)
	}

	if found {
		return cached, nil
	}

	words := tokenize(query)

	ids, err := u.search.FindIDs(ctx, words)
	if err != nil {
		return nil, fmt.Errorf("find ids: %w", err)
	}

	result := make([]searchMovie, 0, len(ids))

	if len(ids) > 0 {
		movies, err := u.repo.GetMoviesByIDs(ctx, ids)
		if err != nil {
			return nil, fmt.Errorf(
				"get movies by ids: %w", err,
			)
		}

		for _, movie := range movies {
			result = append(result, searchMovie{
				ID:       movie.ID,
				Title:    movie.Title,
				Year:     movie.Year,
				Director: movie.Director,
			})
		}
	}

	data, err := json.Marshal(result)
	if err != nil {
		return nil, err
	}

	if err := u.search.SetCached(
		ctx,
		query,
		data,
	); err != nil {
		return nil, fmt.Errorf("write cache: %w", err)
	}

	return data, nil
}
