package domain

import (
	"context"
	"time"
)

type MovieReader interface {
	GetByID(ctx context.Context, movieID string) (*Movie, error)
	GetAll(ctx context.Context, filters *MovieFilters) ([]*Movie, error)
	GetByTitle(ctx context.Context, title string) (*Movie, error)
	SearchByTitle(ctx context.Context, title string) ([]*Movie, error)
	SearchByDescription(ctx context.Context, description string) ([]*Movie, error)
	GetByContentType(ctx context.Context, contentTypeName string) ([]*Movie, error)
}

type MovieWriter interface {
	Create(ctx context.Context, movie *Movie) error
	Update(ctx context.Context, movieID string, updates *UpdateMovieRequest) error
	Delete(ctx context.Context, movieID string) error
	AddGenre(ctx context.Context, movieID, genreID string) error
	RemoveGenre(ctx context.Context, movieID, genreID string) error
	AddActor(ctx context.Context, movieID, actorID, roleName string) error
	RemoveActor(ctx context.Context, movieID, actorID string) error
}

type GenreRepository interface {
	Create(ctx context.Context, genre *Genre) error
	GetByID(ctx context.Context, genreID string) (*Genre, error)
	GetAll(ctx context.Context) ([]*Genre, error)
	Update(ctx context.Context, genreID string, genreName string) error
	Delete(ctx context.Context, genreID string) error
	GetByMovie(ctx context.Context, movieID string) ([]*Genre, error)
}

type ActorRepository interface {
	Create(ctx context.Context, actor *Actor) error
	GetByID(ctx context.Context, actorID string) (*Actor, error)
	GetAll(ctx context.Context) ([]*Actor, error)
	Update(ctx context.Context, actorID string, fullName, countryID string) error
	Delete(ctx context.Context, actorID string) error
	GetByMovie(ctx context.Context, movieID string) ([]*ActorRole, error)
}

type DirectorRepository interface {
	Create(ctx context.Context, director *Director) error
	GetByID(ctx context.Context, directorID string) (*Director, error)
	GetAll(ctx context.Context) ([]*Director, error)
	Update(ctx context.Context, directorID string, fullName, countryID string) error
	Delete(ctx context.Context, directorID string) error
}

type EpisodeRepository interface {
	Create(ctx context.Context, episode *Episode) error
	GetByMovie(ctx context.Context, movieID string) ([]*Episode, error)
	GetByID(ctx context.Context, episodeID string) (*Episode, error)
	Update(ctx context.Context, episodeID string, episodeNumber *int, title, videoURL *string) error
	Delete(ctx context.Context, episodeID string) error
	DeleteByMovie(ctx context.Context, movieID string) error
}

type MovieCacheRepository interface {
	GetMovies(ctx context.Context, key string) ([]*Movie, error)
	SetMovies(ctx context.Context, key string, movies []*Movie, ttl time.Duration) error
	GetMovie(ctx context.Context, movieID string) (*Movie, error)
	SetMovie(ctx context.Context, movieID string, movie *Movie, ttl time.Duration) error
	InvalidateMovie(ctx context.Context, movieID string) error
	InvalidateMoviesList(ctx context.Context) error
}

type GenreCacheRepository interface {
	GetGenres(ctx context.Context) ([]*Genre, error)
	SetGenres(ctx context.Context, genres []*Genre, ttl time.Duration) error
	InvalidateGenres(ctx context.Context) error
}

type MovieEventPublisher interface {
	PublishMovieCreated(ctx context.Context, movie *Movie) error
	PublishMovieUpdated(ctx context.Context, movieID string, updates *UpdateMovieRequest) error
	PublishMovieDeleted(ctx context.Context, movieID string) error
	PublishGenreUpdated(ctx context.Context, genreID string) error
}
