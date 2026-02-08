package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"rucinema/services/auth/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type userRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) domain.UserRepository {
	return &userRepository{
		db: db,
	}
}

func (r *userRepository) Create(ctx context.Context, user *domain.User) error {
	query := `
		INSERT INTO users (id, email, username, first_name, last_name, date_of_birth, country_id, user_photo, role, password_hash, registered_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`

	_, err := r.db.Exec(ctx, query,
		user.ID,
		user.Email,
		user.Username,
		user.FirstName,
		user.LastName,
		user.DateOfBirth,
		user.CountryID,
		user.UserPhoto,
		user.Role,
		user.PasswordHash,
		user.RegisteredAt,
	)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" { // unique_violation
				return fmt.Errorf("user already exists: %w", err)
			}
		}
		return fmt.Errorf("failed to create user: %w", err)
	}

	return nil
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	query := `
		SELECT id, email, username, first_name, last_name, date_of_birth, country_id, user_photo, role, password_hash, registered_at
		FROM users
		WHERE email = $1
	`

	user := &domain.User{}
	err := r.db.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.Email,
		&user.Username,
		&user.FirstName,
		&user.LastName,
		&user.DateOfBirth,
		&user.CountryID,
		&user.UserPhoto,
		&user.Role,
		&user.PasswordHash,
		&user.RegisteredAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("user not found by email: %s", email)
		}
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}

	return user, nil
}

func (r *userRepository) GetByUsername(ctx context.Context, username string) (*domain.User, error) {
	query := `
		SELECT id, email, username, first_name, last_name, date_of_birth, country_id, user_photo, role, password_hash, registered_at
		FROM users
		WHERE username = $1
	`

	user := &domain.User{}
	err := r.db.QueryRow(ctx, query, username).Scan(
		&user.ID,
		&user.Email,
		&user.Username,
		&user.FirstName,
		&user.LastName,
		&user.DateOfBirth,
		&user.CountryID,
		&user.UserPhoto,
		&user.Role,
		&user.PasswordHash,
		&user.RegisteredAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("user not found by username: %s", username)
		}
		return nil, fmt.Errorf("failed to get user by username: %w", err)
	}

	return user, nil
}

func (r *userRepository) GetByID(ctx context.Context, userID string) (*domain.User, error) {
	query := `
		SELECT id, email, username, first_name, last_name, date_of_birth, country_id, user_photo, role, password_hash, registered_at
		FROM users
		WHERE id = $1
	`

	user := &domain.User{}
	err := r.db.QueryRow(ctx, query, userID).Scan(
		&user.ID,
		&user.Email,
		&user.Username,
		&user.FirstName,
		&user.LastName,
		&user.DateOfBirth,
		&user.CountryID,
		&user.UserPhoto,
		&user.Role,
		&user.PasswordHash,
		&user.RegisteredAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("user not found by id: %s", userID)
		}
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}

	return user, nil
}

func (r *userRepository) Update(ctx context.Context, userID string, updates *domain.UserUpdates) error {
	query := "UPDATE users SET "
	args := []interface{}{}
	argId := 1

	if updates.FirstName != nil {
		query += fmt.Sprintf("first_name = $%d, ", argId)
		args = append(args, *updates.FirstName)
		argId++
	}
	if updates.LastName != nil {
		query += fmt.Sprintf("last_name = $%d, ", argId)
		args = append(args, *updates.LastName)
		argId++
	}
	if updates.DateOfBirth != nil {
		query += fmt.Sprintf("date_of_birth = $%d, ", argId)
		args = append(args, *updates.DateOfBirth)
		argId++
	}
	if updates.CountryID != nil {
		query += fmt.Sprintf("country_id = $%d, ", argId)
		args = append(args, *updates.CountryID)
		argId++
	}
	if updates.Username != nil {
		query += fmt.Sprintf("username = $%d, ", argId)
		args = append(args, *updates.Username)
		argId++
	}
	if updates.UserPhoto != nil {
		query += fmt.Sprintf("user_photo = $%d, ", argId)
		args = append(args, *updates.UserPhoto)
		argId++
	}

	// Remove trailing comma and space
	if len(args) == 0 {
		return nil // No updates
	}
	query = query[:len(query)-2]

	query += fmt.Sprintf(" WHERE id = $%d", argId)
	args = append(args, userID)

	cmdTag, err := r.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf("user not found with id: %s", userID)
	}

	return nil
}

func (r *userRepository) Delete(ctx context.Context, userID string) error {
	query := `DELETE FROM users WHERE id = $1`

	cmdTag, err := r.db.Exec(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf("user not found with id: %s", userID)
	}

	return nil
}

func (r *userRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`

	var exists bool
	err := r.db.QueryRow(ctx, query, email).Scan(&exists)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return false, fmt.Errorf("failed to check if user exists by email: %w", err)
	}

	return exists, nil
}
