package domain

import "time"

type Movie struct {
	ID               string     `json:"id"`
	Title            string     `json:"title"`
	StartDate        time.Time  `json:"start_date"`
	EndDate          *time.Time `json:"end_date,omitempty"`
	DateAdded        time.Time  `json:"date_added"`
	Currency         string     `json:"currency"`
	Price            float64    `json:"price"`
	CoverImageURL    string     `json:"cover_image_url"`
	ShortDescription string     `json:"short_description"`
	ReleasedEpisodes int        `json:"released_episodes"`
	TotalEpisodes    int        `json:"total_episodes"`
	IsFinished       bool       `json:"is_finished"`
	ContentTypeID    string     `json:"content_type_id"`
	AverageRating    float64    `json:"average_rating"`

	Genres        []*Genre        `json:"genres,omitempty"`
	Actors        []*ActorRole    `json:"actors,omitempty"`
	Directors     []*Director     `json:"directors,omitempty"`
	Tags          []*Tag          `json:"tags,omitempty"`
	Episodes      []*Episode      `json:"episodes,omitempty"`
	Fragments     []*Fragment     `json:"fragments,omitempty"`
	Awards        []*Award        `json:"awards,omitempty"`
	Announcements []*Announcement `json:"announcements,omitempty"`
}

type Actor struct {
	ID        string `json:"id"`
	FullName  string `json:"full_name"`
	CountryID string `json:"country_id"`
}

type ActorRole struct {
	Actor    *Actor `json:"actor"`
	RoleName string `json:"role_name"`
}

type Director struct {
	ID        string `json:"id"`
	FullName  string `json:"full_name"`
	CountryID string `json:"country_id"`
}

type Genre struct {
	ID        string `json:"id"`
	GenreName string `json:"genre_name"`
}

type Tag struct {
	ID      string `json:"id"`
	TagName string `json:"tag_name"`
}

type ContentType struct {
	ID              string `json:"id"`
	ContentTypeName string `json:"content_type_name"`
}

type Country struct {
	ID          string `json:"id"`
	CountryName string `json:"country_name"`
}

type City struct {
	ID       string `json:"id"`
	CityName string `json:"city_name"`
}

type Episode struct {
	ID            string `json:"id"`
	MovieID       string `json:"movie_id"`
	EpisodeNumber int    `json:"episode_number"`
	Title         string `json:"title"`
	VideoURL      string `json:"video_url"`
}

type Fragment struct {
	ID          string `json:"id"`
	MovieID     string `json:"movie_id"`
	FragmentURL string `json:"fragment_url"`
}

type Announcement struct {
	ID               string    `json:"id"`
	MovieID          string    `json:"movie_id"`
	AnnouncementText string    `json:"announcement_text"`
	AnnouncementDate time.Time `json:"announcement_date"`
}

type Award struct {
	ID        string    `json:"id"`
	MovieID   string    `json:"movie_id"`
	AwardName string    `json:"award_name"`
	AwardDate time.Time `json:"award_date"`
}

type RoleActor struct {
	ID       string `json:"id"`
	ActorID  string `json:"actor_id"`
	MovieID  string `json:"movie_id"`
	RoleName string `json:"role_name"`
}

type MovieFilters struct {
	ContentTypeID *string `json:"content_type_id,omitempty"`
	Limit         int     `json:"limit"`
	Offset        int     `json:"offset"`
}

type CreateMovieRequest struct {
	Title            string     `json:"title" validate:"required,min=1,max=255"`
	StartDate        time.Time  `json:"start_date" validate:"required"`
	EndDate          *time.Time `json:"end_date,omitempty"`
	Currency         string     `json:"currency" validate:"required,oneof=USD EUR RUB"`
	Price            float64    `json:"price" validate:"required,min=0"`
	CoverImageURL    string     `json:"cover_image_url"`
	ShortDescription string     `json:"short_description" validate:"required,min=10,max=1000"`
	ReleasedEpisodes int        `json:"released_episodes" validate:"min=0"`
	TotalEpisodes    int        `json:"total_episodes" validate:"min=1,gtefield=ReleasedEpisodes"`
	IsFinished       bool       `json:"is_finished"`
	ContentTypeID    string     `json:"content_type_id" validate:"required,uuid"`
	GenreIDs         []string   `json:"genre_ids,omitempty"`
	ActorIDs         []string   `json:"actor_ids,omitempty"`
	DirectorIDs      []string   `json:"director_ids,omitempty"`
	TagIDs           []string   `json:"tag_ids,omitempty"`
}

type UpdateMovieRequest struct {
	Title            *string    `json:"title,omitempty"`
	StartDate        *time.Time `json:"start_date,omitempty"`
	EndDate          *time.Time `json:"end_date,omitempty"`
	Currency         *string    `json:"currency,omitempty"`
	Price            *float64   `json:"price,omitempty"`
	CoverImageURL    *string    `json:"cover_image_url,omitempty"`
	ShortDescription *string    `json:"short_description,omitempty"`
	ReleasedEpisodes *int       `json:"released_episodes,omitempty"`
	TotalEpisodes    *int       `json:"total_episodes,omitempty"`
	IsFinished       *bool      `json:"is_finished,omitempty"`
	ContentTypeID    *string    `json:"content_type_id,omitempty"`
}
