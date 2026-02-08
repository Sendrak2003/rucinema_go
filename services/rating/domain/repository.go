package domain

import "context"

type RatingReader interface {
	GetByMovie(ctx context.Context, movieID string) ([]*Rating, error)
	GetByUser(ctx context.Context, userID string) ([]*Rating, error)
	GetByUserAndMovie(ctx context.Context, userID, movieID string) (*Rating, error)
	GetAverageRating(ctx context.Context, movieID string) (*AverageRating, error)
	CheckDuplicateRating(ctx context.Context, movieID, userID string) (bool, error)
}

type RatingWriter interface {
	Create(ctx context.Context, rating *Rating) error
	Update(ctx context.Context, userID, movieID string, ratingCount int) error
	Delete(ctx context.Context, userID, movieID string) error
	RecalculateAverageRating(ctx context.Context, movieID string) error
}

type ReviewReader interface {
	GetByMovie(ctx context.Context, movieID string) ([]*Review, error)
	GetByUser(ctx context.Context, userID string) ([]*Review, error)
	GetByID(ctx context.Context, reviewID string) (*Review, error)
}

type ReviewWriter interface {
	Create(ctx context.Context, review *Review) error
	Update(ctx context.Context, reviewID, userID, reviewText string) error
	Delete(ctx context.Context, reviewID, userID string) error
}

type CommentReader interface {
	GetByMovie(ctx context.Context, movieID string) ([]*Comment, error)
	GetByUser(ctx context.Context, userID string) ([]*Comment, error)
	GetByID(ctx context.Context, commentID string) (*Comment, error)
}

type CommentWriter interface {
	Create(ctx context.Context, comment *Comment) error
	Update(ctx context.Context, commentID, userID, commentText string) error
	Delete(ctx context.Context, commentID, userID string) error
}

type MovieValidator interface {
	MovieExists(ctx context.Context, movieID string) (bool, error)
}

type UserValidator interface {
	UserExists(ctx context.Context, userID string) (bool, error)
}
