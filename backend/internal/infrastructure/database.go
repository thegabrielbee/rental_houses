package infrastructure

import (
	"database/sql"
	"fmt"
	"os"
)

type DBConnection struct {
	DB *sql.DB
}

func (db DBConnection) QueryRow(query string, dest any, args ...any) error {
	return db.DB.QueryRow(query, args).Scan(dest)
}

func (db DBConnection) Query(query string, args ...any) (*sql.Rows, error) {
	return db.DB.Query(query, args)
}

func NewDatabaseConnection() (DBConnection, error) {
	driverName := os.Getenv("DB_DRIVE_NAME")
	dbUser := os.Getenv("DB_USER_NAME")
	dbUserPassword := os.Getenv("DB_USER_PASSWORD")
	dbPort := os.Getenv("DB_PORT")
	dbName := os.Getenv("DB_NAME")
	dbSslMode := os.Getenv("DB_SSL_MODE")
	dbHost := os.Getenv("DB_HOST")

	connStr := fmt.Sprintf(
		"user=%s password=%s port=%s dbname=%s sslmode=%s host=%s",
		dbUser, dbUserPassword, dbPort, dbName, dbSslMode, dbHost,
	)

	db, err := sql.Open(driverName, connStr)
	if err != nil {
		return DBConnection{}, err
	}
	return DBConnection{db}, nil
}
