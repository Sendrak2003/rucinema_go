package domain

import "time"

type Favorite struct {
	ID      string    `json:"id"`
	MovieID string    `json:"movie_id"`
	UserID  string    `json:"user_id"`
	AddedAt time.Time `json:"added_at"`

	MovieTitle string `json:"movie_title,omitempty"`
	MovieCover string `json:"movie_cover,omitempty"`
}

type Download struct {
	ID           string    `json:"id"`
	MovieID      string    `json:"movie_id"`
	UserID       string    `json:"user_id"`
	DownloadDate time.Time `json:"download_date"`

	MovieTitle string `json:"movie_title,omitempty"`
	MovieCover string `json:"movie_cover,omitempty"`
}

type UserStats struct {
	UserID           string    `json:"user_id"`
	FavoriteCount    int       `json:"favorite_count"`
	DownloadCount    int       `json:"download_count"`
	LastActivity     time.Time `json:"last_activity"`
	MostWatchedGenre string    `json:"most_watched_genre,omitempty"`
}

type UserDataExport struct {
	UserID     string      `json:"user_id"`
	Favorites  []*Favorite `json:"favorites"`
	Downloads  []*Download `json:"downloads"`
	ExportedAt time.Time   `json:"exported_at"`
}

type MovieInfo struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Cover string `json:"cover,omitempty"`
}
