package domain

import "context"

type FavoriteReader interface {
	GetByUser(ctx context.Context, userID string) ([]*Favorite, error)
	GetByUserAndMovie(ctx context.Context, userID, movieID string) (*Favorite, error)
	CheckFavoriteExists(ctx context.Context, userID, movieID string) (bool, error)
	GetFavoriteCount(ctx context.Context, userID string) (int, error)
}

type FavoriteWriter interface {
	Create(ctx context.Context, favorite *Favorite) error
	Delete(ctx context.Context, userID, movieID string) error
	DeleteByUser(ctx context.Context, userID string) error
	DeleteByMovie(ctx context.Context, movieID string) error
}

type DownloadReader interface {
	GetByUser(ctx context.Context, userID string) ([]*Download, error)
	GetByUserAndMovie(ctx context.Context, userID, movieID string) (*Download, error)
	GetDownloadCount(ctx context.Context, userID string) (int, error)
	GetDownloadHistory(ctx context.Context, userID string, limit, offset int) ([]*Download, error)
}

type DownloadWriter interface {
	Create(ctx context.Context, download *Download) error
	Delete(ctx context.Context, downloadID string) error
	DeleteByUser(ctx context.Context, userID string) error
	DeleteByMovie(ctx context.Context, movieID string) error
}

type MovieValidator interface {
	MovieExists(ctx context.Context, movieID string) (bool, error)
	GetMovieInfo(ctx context.Context, movieID string) (*MovieInfo, error)
}

type UserValidator interface {
	UserExists(ctx context.Context, userID string) (bool, error)
}
