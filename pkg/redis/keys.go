package redis

import (
	"fmt"
)

const (
	MoviesListKey      = "movies:list"
	MovieDetailsKey    = "movie:details:%s"
	MoviesByGenreKey   = "movies:genre:%s"
	MoviesByContentKey = "movies:content:%s"
	GenresKey          = "genres:list"
	CountriesKey       = "countries:list"
	ContentTypesKey    = "content_types:list"
	ActorsKey          = "actors:list"
	DirectorsKey       = "directors:list"

	SessionKey      = "session:%s"
	UserSessionsKey = "user:sessions:%s"

	RateLimitIPKey       = "ratelimit:ip:%s"
	RateLimitUserKey     = "ratelimit:user:%s"
	RateLimitEndpointKey = "ratelimit:endpoint:%s:%s"

	UploadSessionKey  = "upload:session:%s"
	UploadProgressKey = "upload:progress:%s"

	UserLockKey  = "lock:user:%s"
	MovieLockKey = "lock:movie:%s"
	EmailLockKey = "lock:email:%s"

	MovieEventsChannel  = "movie:events"
	UserEventsChannel   = "user:events"
	RatingEventsChannel = "rating:events"
	SystemEventsChannel = "system:events"

	MovieViewCountKey = "stats:movie:views:%s"
	UserActivityKey   = "stats:user:activity:%s"
	SystemStatsKey    = "stats:system"
)

type KeyBuilder struct{}

func NewKeyBuilder() *KeyBuilder {
	return &KeyBuilder{}
}

func (kb *KeyBuilder) MovieDetails(movieID string) string {
	return formatKey(MovieDetailsKey, movieID)
}

func (kb *KeyBuilder) MoviesByGenre(genreID string) string {
	return formatKey(MoviesByGenreKey, genreID)
}

func (kb *KeyBuilder) MoviesByContent(contentType string) string {
	return formatKey(MoviesByContentKey, contentType)
}

func (kb *KeyBuilder) Session(token string) string {
	return formatKey(SessionKey, token)
}

func (kb *KeyBuilder) UserSessions(userID string) string {
	return formatKey(UserSessionsKey, userID)
}

func (kb *KeyBuilder) RateLimitIP(ip string) string {
	return formatKey(RateLimitIPKey, ip)
}

func (kb *KeyBuilder) RateLimitUser(userID string) string {
	return formatKey(RateLimitUserKey, userID)
}

func (kb *KeyBuilder) RateLimitEndpoint(endpoint, identifier string) string {
	return formatKey(RateLimitEndpointKey, endpoint, identifier)
}

func (kb *KeyBuilder) UploadSession(sessionID string) string {
	return formatKey(UploadSessionKey, sessionID)
}

func (kb *KeyBuilder) UploadProgress(sessionID string) string {
	return formatKey(UploadProgressKey, sessionID)
}

func (kb *KeyBuilder) UserLock(userID string) string {
	return formatKey(UserLockKey, userID)
}

func (kb *KeyBuilder) MovieLock(movieID string) string {
	return formatKey(MovieLockKey, movieID)
}

func (kb *KeyBuilder) EmailLock(email string) string {
	return formatKey(EmailLockKey, email)
}

func (kb *KeyBuilder) MovieViewCount(movieID string) string {
	return formatKey(MovieViewCountKey, movieID)
}

func (kb *KeyBuilder) UserActivity(userID string) string {
	return formatKey(UserActivityKey, userID)
}

func formatKey(pattern string, args ...interface{}) string {
	if len(args) == 0 {
		return pattern
	}
	strArgs := make([]interface{}, len(args))
	for i, arg := range args {
		strArgs[i] = arg
	}
	return fmt.Sprintf(pattern, strArgs...)
}
