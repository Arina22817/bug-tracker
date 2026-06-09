package database

import (
	"bug-tracker/internal/models"
	"fmt"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	// Автоматически определяем хост базы данных:
	// Если переменная окружения внутри Docker не задана, используем localhost для локального запуска
	dbHost := os.Getenv("DB_HOST")
	if dbHost == "" {
		dbHost = "localhost" // Для запуска через go run cmd/main.go
	}

	// Формируем динамический DSN
	dsn := fmt.Sprintf("host=%s user=postgres password=superpassword2026 dbname=bug_tracker port=5432 sslmode=disable", dbHost)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Не удалось подключиться к базе данных: ", err)
	}

	// Выполняем автоматическую миграцию новых CRUD-моделей
	err = db.AutoMigrate(&models.User{}, &models.Ticket{}, &models.TicketHistory{})
	if err != nil {
		log.Fatal("Ошибка миграции БД: ", err)
	}

	// Автоматическое заполнение (Сидинг): создаем тестового автора, если таблица пуста,
	// чтобы не срабатывали ограничения внешнего ключа (Foreign Key Constraint) при создании тикетов
	var count int64
	db.Model(&models.User{}).Count(&count)
	if count == 0 {
		defaultUser := models.User{
			ID:    1,
			Name:  "Игнатьева А.А.",
			Role:  "Тестировщик",
			Email: "arina@college.ru",
		}
		if err := db.Create(&defaultUser).Error; err != nil {
			log.Println("Предупреждение: не удалось создать дефолтного пользователя: ", err)
		} else {
			fmt.Println("Служебная запись автора (ID=1) успешно добавлена в PostgreSQL!")
		}
	}

	DB = db
	fmt.Println("База данных успешно подключена и настроена для работы с CRUD!")
}
