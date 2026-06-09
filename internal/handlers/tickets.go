package handlers

import (
	"bug-tracker/internal/database"
	"bug-tracker/internal/models"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// CreateTicket отвечает за создание новой заявки дефекта (Create)
func CreateTicket(c *gin.Context) {
	var ticket models.Ticket

	// Теперь ShouldBindJSON проверит наличие тегов binding:"required"
	if err := c.ShouldBindJSON(&ticket); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Ошибка валидации данных: " + err.Error(),
			"message": "Поля title, severity и author_id являются обязательными для заполнения!",
		})
		return
	}

	// Проверяем, сохранила ли база данных тикет
	if err := database.DB.Create(&ticket).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка базы данных: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, ticket)
}

// GetTickets отвечает за получение списка заявок с фильтрацией и жадной загрузкой авторов (Read)
func GetTickets(c *gin.Context) {
	severity := c.Query("severity")
	var tickets []models.Ticket

	query := database.DB.Preload("Author")
	if severity != "" {
		query = query.Where("severity = ?", severity)
	}

	query.Find(&tickets)
	c.JSON(http.StatusOK, tickets)
}

// UpdateTicketStatus отвечает за изменение статуса ошибки с записью транзакции в аудит-лог (Update)
func UpdateTicketStatus(c *gin.Context) {
	id := c.Param("id")
	var ticket models.Ticket

	if err := database.DB.First(&ticket, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Заявка не найдена"})
		return
	}

	var input struct {
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный статус"})
		return
	}

	// Записываем изменение в историю (журналирование)
	history := models.TicketHistory{
		TicketID:  ticket.ID,
		OldStatus: ticket.Status, // С БОЛЬШОЙ БУКВЫ (берем текущий статус из базы)
		NewStatus: input.Status,  // С БОЛЬШОЙ БУКВЫ (берем новый статус из запроса)
		ChangedBy: "Система тестирования",
		ChangedAt: time.Now(), // Через "t" (time.Now)
	}
	database.DB.Create(&history)

	// Обновляем статус заявки в БД
	database.DB.Model(&ticket).Update("status", input.Status)

	// Возвращаем успешный ответ клиенту
	c.JSON(http.StatusOK, gin.H{"message": "Статус успешно обновлен", "ticket": ticket})
}

// DeleteTicket отвечает за безопасное мягкое удаление дефекта по его ID (Delete)
func DeleteTicket(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный формат идентификатора заявки"})
		return
	}

	var ticket models.Ticket
	// Проверяем, существует ли запись в СУБД PostgreSQL
	if err := database.DB.First(&ticket, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Заявка с указанным ID не найдена"})
		return
	}

	// Выполняем Soft Delete (GORM автоматически установит deleted_at вместо физического удаления)
	if err := database.DB.Delete(&ticket).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось удалить запись из СУБД"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Заявка успешно переведена в статус удаленной (Soft Delete)",
	})
}
