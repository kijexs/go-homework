package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go-homework/internal/domain"
)

type MovieSearchRepository interface {
	GetByIDs(ctx context.Context, ids []int) ([]domain.Result, error)
	GetAll(ctx context.Context) ([]domain.Result, error)
}

type SearchIndex interface {
	Search(ctx context.Context, query []string) ([]int, error)
	Rebuild(ctx context.Context, movies map[string][]int) error
}

type SearchCache interface {
	Get(ctx context.Context, query string) ([]domain.Result, error)
	Set(ctx context.Context, query string, movies []domain.Result) error
	Clear(ctx context.Context) error
}

type MovieSearchService struct {
	repository MovieSearchRepository
	index      SearchIndex
	cache      SearchCache
}

func NewMovieSearchService(repository MovieSearchRepository, index SearchIndex, cache SearchCache) *MovieSearchService {
	return &MovieSearchService{
		repository: repository,
		index:      index,
		cache:      cache,
	}
}

func (s *MovieSearchService) RebuildIndex(ctx context.Context) error {
	movies, err := s.repository.GetAll(ctx)
	if err != nil {
		return fmt.Errorf("get movies from DB: %w", err)
	}

	if err = s.cache.Clear(ctx); err != nil {
		return fmt.Errorf("clear cache: %w", err)
	}

	indexMap := make(map[string][]int)
	for _, movie := range movies {
		keyWords := movie.Data.Title + " " + movie.Data.Director
		for _, word := range tokenize(keyWords) {
			indexMap[word] = append(indexMap[word], movie.Id)
		}
	}

	if err = s.index.Rebuild(ctx, indexMap); err != nil {
		return fmt.Errorf("rebuild index: %w", err)
	}

	return nil
}

func (s *MovieSearchService) SearchMovies(ctx context.Context, query string) ([]domain.Result, error) {
	keyWords := tokenize(query)
	if len(keyWords) == 0 {
		return nil, fmt.Errorf("incorrect query: %w", domain.ErrInvalidArgument)
	}

	query = strings.Join(keyWords, " ")
	movies, err := s.cache.Get(ctx, query)
	if err == nil {
		return movies, nil
	}
	if !errors.Is(err, domain.ErrCacheMiss) {
		return nil, fmt.Errorf("get movies from cache: %w", err)
	}

	ids, err := s.index.Search(ctx, keyWords)
	if err != nil {
		return nil, fmt.Errorf("search IDs: %w", err)
	}
	if len(ids) == 0 {
		if err = s.cache.Set(ctx, query, []domain.Result{}); err != nil {
			return nil, fmt.Errorf("save in cache: %w", err)
		}
		return []domain.Result{}, nil
	}

	movies, err = s.repository.GetByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("get movies from DB: %w", err)
	}

	if err = s.cache.Set(ctx, query, movies); err != nil {
		return nil, fmt.Errorf("save in cache: %w", err)
	}

	return movies, nil
}
