package repository

import (
	"context"
	"errors"
	"fmt"
	"log"
	"streamHelper_backend/internal/types"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type Store struct {
	db *pgxpool.Pool
}

func NewStore (db *pgxpool.Pool) *Store {
	return &Store{db : db}
}

func (s *Store) GetUserByEmail(ctx context.Context, email string) (*types.User, error) {
	rows ,err := s.db.Query(ctx, "SELECT user_id, name, email, picture, password, update_at, created_at FROM users WHERE email = $1", email)

	fmt.Println("[DEBUG] Query returned:", email)
	if err != nil {
		return  nil, err
	}
	u := new(types.User)

	defer rows.Close()

	if !rows.Next() {
		fmt.Println("[DEBUG] No rows found for email:", email)
	} else {
		fmt.Println("[DEBUG] Row found, starting scan...")
		u, err = scanRowIntoUser(rows)
		if err != nil {
			return  nil, err
		}
		fmt.Printf("[DEBUG] User scanned successfully: %+v\n", u)
		for rows.Next(){
			u, err = scanRowIntoUser(rows)
		fmt.Println("[DEBUG] user scan: \n", u)
		if err != nil {
			return  nil, err
		}
	}
	fmt.Println("[DEBUG] user after scan:", u)
	if u.ID == 0 {
		return nil, fmt.Errorf("User not found")
	}
}
	fmt.Print("[DEBUG] user found :" , u)
	return u, err
}

func (s *Store) GetUserById(ctx context.Context, id int ) (*types.User, error) {

	query := `SELECT user_id, name, email, picture, password, update_at, created_at FROM users WHERE user_id = $1 `
	
	row , err := s.db.Query(ctx, query, id)
	if err != nil {
		return nil, err
	}
	user := new(types.User)
	for row.Next(){
		user, err = scanRowIntoUser(row)
		if err != nil {
			return nil, err
		}

		if user.ID == 0 {
			return  nil, fmt.Errorf("")
		}
	}

	return user, err
}


func (s *Store) GetOrCreateCoreUser(ctx context.Context, payload *types.GoogleUserInfo) (int, error) {
	query := `
			INSERT INTO users (name, email, picture)
			VALUES ($1, $2, $3)
			ON CONFLICT (email)
			DO UPDATE SET 
				name = EXCLUDED.name
			RETURNING user_id
	`
	var userID int
	err := s.db.QueryRow(ctx, query,
		payload.Name,
		payload.Email,
		payload.Picture,
	).Scan(&userID)
	
	if err != nil {
		return 0, fmt.Errorf("gagal mendapatkan atau membuat core user: %v", err)
	}

	return userID, nil
}

func (s *Store) UpsertProviderToken(ctx context.Context, data types.UserProviders) (int, error) {
	query := `
			INSERT INTO user_providers 
			( user_id , providers_name , providers_user_id , refresh_token , access_token_expired)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (providers_user_id) DO UPDATE
			SET 
				refresh_token = EXCLUDED.refresh_token,
				access_token_expired = EXCLUDED.access_token_expired
			RETURNING user_id
	`

	var userID int
	err := s.db.QueryRow(ctx, query, 
		data.UserID, data.ProvidersName, data.ProvidersUserID,
		data.RefreshToken, data.AccessTokenExpired,
		).Scan(&userID)
	

	if err != nil {
		log.Printf("DB ERROR di UpsertProviderToken: %v", err)
		return 0, fmt.Errorf( "gagal menyimpan atau memperbarui token pengguna %s" , err)
	}

	return userID, nil
}

func (s *Store) GetUserTokenDataByID(ctx context.Context, id int) (*types.UserProviders, error) {
	query := `
        SELECT user_id , providers_name , providers_user_id, refresh_token, access_token_expired
        FROM user_providers
        WHERE user_id = $1
    `

	var data types.UserProviders
	 err := s.db.QueryRow(ctx, query, id).Scan(
		&data.UserID, 
        &data.ProvidersName, 
        &data.ProvidersUserID,
		&data.RefreshToken,
		&data.AccessTokenExpired,
	 )

	 if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil,  fmt.Errorf("User not found")
		}

		return nil, fmt.Errorf("failed take token data : %s", err)
	 }

	return &data, nil

}

func scanRowIntoUser(rows pgx.Rows) (*types.User, error) {
	user := new(types.User)
	err := rows.Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Picture,
		&user.Password,
		&user.UpdateAt,
		&user.CreatedAt,
		)

		if err != nil {
			return  nil, err
		}
		return user, nil
}



func (s *Store) CreateUser( ctx context.Context , user *types.User) error {
	var hashedPassword *string
	if user.Password != nil && !strings.HasPrefix(*user.Password, "$2"){
		hash, err := bcrypt.GenerateFromPassword([]byte(*user.Password), bcrypt.DefaultCost) 
		if err != nil {
			return err
		}

		str := string(hash)
		hashedPassword = &str
	} else {
		hashedPassword = user.Password
	}
	query := `	INSERT INTO users (name, email, password) 
				VALUES ($1, $2, $3)
				RETURNING user_id, created_at
				`
	err := s.db.QueryRow(ctx, query, user.Name, user.Email, hashedPassword).Scan(&user.ID, &user.CreatedAt)
	if err != nil {
		return err
	}

	return nil
}