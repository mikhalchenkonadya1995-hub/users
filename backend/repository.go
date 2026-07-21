package main

import (
	"database/sql"
	"errors"
)

var ErrUserNotFound = errors.New("user not found")

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) GetAll() ([]User, error) {
	rows, err := r.db.Query(`
		SELECT id, name, email
		FROM users
		ORDER BY id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []User{}

	for rows.Next() {
		var user User

		err := rows.Scan(&user.ID, &user.Name, &user.Email)
		if err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	return users, rows.Err()
}

func (r *UserRepository) GetByID(id int) (User, error) {
	var user User

	err := r.db.QueryRow(`
		SELECT id, name, email
		FROM users
		WHERE id = $1
	`, id).Scan(&user.ID, &user.Name, &user.Email)

	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrUserNotFound
	}

	if err != nil {
		return User{}, err
	}

	return user, nil
}

func (r *UserRepository) Create(user User) (User, error) {
	err := r.db.QueryRow(`
		INSERT INTO users (name, email)
		VALUES ($1, $2)
		RETURNING id, name, email
	`, user.Name, user.Email).Scan(&user.ID, &user.Name, &user.Email)

	if err != nil {
		return User{}, err
	}

	return user, nil
}

func (r *UserRepository) Update(id int, user User) (User, error) {
	err := r.db.QueryRow(`
		UPDATE users
		SET name = $1, email = $2
		WHERE id = $3
		RETURNING id, name, email
	`, user.Name, user.Email, id).Scan(&user.ID, &user.Name, &user.Email)

	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrUserNotFound
	}

	if err != nil {
		return User{}, err
	}

	return user, nil
}

func (r *UserRepository) Delete(id int) error {
	result, err := r.db.Exec(`
		DELETE FROM users
		WHERE id = $1
	`, id)

	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrUserNotFound
	}

	return nil
}
