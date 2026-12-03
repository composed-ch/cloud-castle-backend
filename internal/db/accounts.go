package db

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type Account struct {
	Id         int
	Name       string
	Role       string
	Registered time.Time
	Password   string
	Tenant     string
	Email      string
}

func InsertAccount(ctx context.Context, pool *pgxpool.Pool, name, role, hashedPassword, tenant, email string) (int, error) {
	var id int
	err := pool.QueryRow(ctx,
		"insert into account (name, role, password, tenant, email) values (lower($1), $2, $3, $4, lower($5)) returning id",
		name, role, hashedPassword, tenant, email).Scan(&id)
	if err != nil {
		return -1, fmt.Errorf("insert user: %v", err)
	}
	return id, nil
}

func LoadAccountIdByName(ctx context.Context, pool *pgxpool.Pool, name string) (int, error) {
	var id int
	if err := pool.QueryRow(ctx, "select id from account where lower(name) = lower($1)", name).Scan(&id); err != nil {
		return -1, fmt.Errorf("load account id by name '%s': %v", name, err)
	}
	return id, nil
}

func LoadAccountIdByEmail(ctx context.Context, pool *pgxpool.Pool, email string) (int, error) {
	var id int
	if err := pool.QueryRow(ctx, "select id from account where lower(email) = lower($1)", email).Scan(&id); err != nil {
		return -1, fmt.Errorf("load account id by email '%s': %w", email, err)
	}
	return id, nil
}

func LoadAccountByName(ctx context.Context, pool *pgxpool.Pool, name string) (*Account, error) {
	var registered sql.NullTime
	var role, password, tenant, email sql.NullString
	var id sql.NullInt32
	err := pool.QueryRow(context.TODO(),
		"select id, role, registered, password, tenant, email from account where lower(name) = lower($1)",
		name).Scan(&id, &role, &registered, &password, &tenant, &email)
	if err != nil {
		return nil, fmt.Errorf(`load account by name "%s": %v`, name, err)
	}
	return &Account{
		Id:         int(id.Int32),
		Name:       name,
		Role:       role.String,
		Registered: registered.Time,
		Password:   password.String,
		Tenant:     tenant.String,
		Email:      email.String,
	}, nil
}

func UpdatePassword(ctx context.Context, pool *pgxpool.Pool, name, password string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password: %v", err)
	}
	_, err = pool.Exec(ctx, "update account set password = $1 where lower(name) = lower($2)",
		hashedPassword, name)
	if err != nil {
		return fmt.Errorf("update account with name '%s': %v", name, err)
	}
	return nil
}
