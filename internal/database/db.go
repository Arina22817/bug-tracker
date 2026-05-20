package database

import (
	"bug-tracker/internal/models"
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	// Подключаемся к контейнеру 'db' с паролем из docker-compose
	dsn := "host=db user=postgres password=superpassword2026 dbname=bug_tracker port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Не удалось подключиться к базе данных: ", err)
	}

	// Автоматически создаем таблицы на основе наших структур
	err = db.AutoMigrate(&models.User{}, &models.Ticket{}, &models.TicketHistory{})
	if err != nil {
		log.Fatal("Ошибка миграции БД: ", err)
	}

	DB = db
	fmt.Println("База данных успешно подключена и настроена!")
}
