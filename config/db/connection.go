package db

import (
	"database/sql"
	"fmt"
	"log"
	"net"
	"net/url"
	"os"
	"strings"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func BuildPostgresDSN(host string, port string, user string, password string, dbname string, sslMode string) string {
	mode := strings.TrimSpace(sslMode)
	if mode == "" {
		mode = "disable"
	}

	hostPort := strings.TrimSpace(host)
	if p := strings.TrimSpace(port); p != "" {
		hostPort = net.JoinHostPort(hostPort, p)
	}

	q := url.Values{}
	q.Set("sslmode", mode)

	u := &url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(user, password),
		Host:     hostPort,
		Path:     "/" + strings.TrimLeft(dbname, "/"),
		RawQuery: q.Encode(),
	}

	return u.String()
}

func Connect() error {
	host := os.Getenv("HOST")
	port := os.Getenv("PORT")
	user := os.Getenv("DBUSER")
	password := os.Getenv("PASSWORD")
	dbname := os.Getenv("DBNAME")
	sslMode := os.Getenv("DB_SSLMODE")

	dsn := BuildPostgresDSN(host, port, user, password, dbname, sslMode)

	isProd := strings.TrimSpace(os.Getenv("GO_ENV")) == "prod"
	logLevel := logger.Warn
	if !isProd {
		logLevel = logger.Info
	}

	gormLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold:             200 * time.Millisecond,
			LogLevel:                  logLevel,
			IgnoreRecordNotFoundError: true,
			Colorful:                  !isProd,
		},
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger:                 gormLogger,
		PrepareStmt:            true,
		SkipDefaultTransaction: true,
	})
	if err != nil {
		return err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return err
	}

	sqlDB.SetMaxOpenConns(10)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(time.Hour)
	sqlDB.SetConnMaxIdleTime(30 * time.Minute)

	DB = db
	return nil
}

func CloseDB() {
	if DB != nil {
		sqlDB, err := DB.DB()
		if err != nil {
			fmt.Println("Error closing database:", err)
			return
		}
		sqlDB.Close()
	}
}

func GetSQLDB() (*sql.DB, error) {
	if DB == nil {
		return nil, fmt.Errorf("database connection is not initialized")
	}
	sqlDB, err := DB.DB()
	if err != nil {
		return nil, err
	}
	return sqlDB, nil
}
