package handlers

import (
	"bug-tracker/internal/database"
	"bug-tracker/internal/models"
	"net/http"
	"time"
	"github.com/gin-gonic/gin"
)

// Создание заявки
func CreateTicket(c *gin.Context) {
	var ticket models.Ticket
	if err := c.ShouldBindJSON(&ticket); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный формат данных"})
		return
	}
	database.DB.Create(&ticket)
	c.JSON(http.StatusCreated, ticket)
}

// Получение списка заявок с фильтрацией по критичности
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

// Изменение статуса ошибки с записью в историю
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

	// Записываем изменение в историю
	history := models.TicketHistory{
		TicketID:  ticket.ID,
		OldStatus: ticket.Status,
		NewStatus: input.Status,
		ChangedBy: "Система тестирования",
		ChangedAt: time.Now(),
	}
	database.DB.Create(&history)

	// Обновляем статус заявки
	database.DB.Model(&ticket).Update("status", input.Status)
	c.JSON(http.StatusOK, gin.H{"message": "Статус успешно обновлен", "ticket": ticket})
}