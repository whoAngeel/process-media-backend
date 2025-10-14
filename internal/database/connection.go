package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func Connect() error {
	// construir string de conexion desde variables de entorno
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_SSLMODE"),
	)

	var err error
	DB, err = sql.Open("postgres", dsn)

	if err != nil {
		return fmt.Errorf("error al abrir conexion: %w", err)
	}

	DB.SetMaxOpenConns(25)                 // max conexiones abiertas
	DB.SetMaxIdleConns(5)                  // conexiones iddle en el pool
	DB.SetConnMaxIdleTime(5 * time.Minute) // tiempo de vida maximo de una conexion

	if err := DB.Ping(); err != nil {
		return fmt.Errorf("error al hacer ping a la base de datos: %w", err)
	}
	log.Println("Conexion exitosa a la base de datos")
	return nil
}

func Close() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}
