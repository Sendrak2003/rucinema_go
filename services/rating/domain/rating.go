package domain

import "time"

type Rating struct {
	ID          string    `json:"id"`
	MovieID     string    `json:"movie_id"`
	UserID      string    `json:"user_id"`
	RatingCount int       `json:"rating_count"`
	RatingDate  time.Time `json:"rating_date"`
}

type Review struct {
	ID         string    `json:"id"`
	MovieID    string    `json:"movie_id"`
	UserID     string    `json:"user_id"`
	ReviewText string    `json:"review_text"`
	ReviewDate time.Time `json:"review_date"`

	UserName   string `json:"user_name,omitempty"`
	MovieTitle string `json:"movie_title,omitempty"`
}

type Comment struct {
	ID          string    `json:"id"`
	MovieID     string    `json:"movie_id"`
	UserID      string    `json:"user_id"`
	CommentText string    `json:"comment_text"`
	CommentDate time.Time `json:"comment_date"`

	UserName   string `json:"user_name,omitempty"`
	MovieTitle string `json:"movie_title,omitempty"`
}

type AverageRating struct {
	MovieID       string    `json:"movie_id"`
	AverageRating float64   `json:"average_rating"`
	TotalRatings  int       `json:"total_ratings"`
	LastUpdated   time.Time `json:"last_updated"`
}

type AddRatingRequest struct {
	MovieID     string `json:"movie_id" validate:"required,uuid"`
	UserID      string `json:"user_id" validate:"required,uuid"`
	RatingCount int    `json:"rating_count" validate:"required,min=1,max=10"`
}

type AddReviewRequest struct {
	MovieID    string `json:"movie_id" validate:"required,uuid"`
	UserID     string `json:"user_id" validate:"required,uuid"`
	ReviewText string `json:"review_text" validate:"required,min=10,max=5000"`
}

type AddCommentRequest struct {
	MovieID     string `json:"movie_id" validate:"required,uuid"`
	UserID      string `json:"user_id" validate:"required,uuid"`
	CommentText string `json:"comment_text" validate:"required,min=1,max=1000"`
}
