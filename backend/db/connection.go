package db

import (
	"fmt"
	"os"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var db *gorm.DB

func SetupDB() error {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		os.Getenv("MYSQL_USER"),
		os.Getenv("MYSQL_PASSWORD"),
		os.Getenv("MYSQL_HOST"),
		os.Getenv("MYSQL_PORT"),
		os.Getenv("MYSQL_DATABASE"),
	)

	var conn *gorm.DB
	var err error

	for i := 0; i < 5; i++ {
		conn, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
		if err == nil {
			db = conn
			fmt.Println("Successfully connected to the database")
			return nil
		}

		if i < 4 {
			time.Sleep(time.Duration(i+1) * time.Second)
		}
	}

	return fmt.Errorf("Failed to connect to database: %v", err)
}

func GetDB() *gorm.DB {
	return db
}
