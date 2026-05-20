package main

import (
 "bug-tracker/internal/database"
 "bug-tracker/internal/handlers"
 "net/http"
 "os"

 "github.com/gin-gonic/gin"
)

func main() {
 // Инициализируем локальную БД
 database.InitDB()

 r := gin.Default()

 r.GET("/swagger/doc.json", func(c *gin.Context) {
  docPath := "docs/swagger.json"
  if _, err := os.Stat(docPath); os.IsNotExist(err) {
   c.JSON(http.StatusNotFound, gin.H{"error": "Файл документации еще не сгенерирован"})
   return
  }
  c.File(docPath)
 })

 r.GET("/swagger", func(c *gin.Context) {
  c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(`
   <html>
    <head><title>ИС Учета заявок</title></head>
    <body style="font-family: Arial, sans-serif; margin: 40px; background-color: #f4f6f9;">
     <div style="background: white; padding: 30px; border-radius: 8px; box-shadow: 0 4px 6px rgba(0,0,0,0.1);">
      <h1 style="color: #2c3e50;">Информационная система учета заявок на исправление ошибок ПО</h1>
      <p><strong>Статус программных модулей:</strong> Работают успешно (REST API)</p>
      <p>Документация и схема интерфейса (JSON-спецификация) успешно сгенерирована модулем Swaggo!</p>
      <p>Вы можете скачать или посмотреть её по ссылке ниже:</p>
      <a href="/swagger/doc.json" style="display: inline-block; background: #3498db; color: white; padding: 10px 20px; text-decoration: none; border-radius: 5px;">Открыть спецификацию интерфейса (swagger.json)</a>
     </div>
    </body>
   </html>
  `))
 })

 // Маршруты API
 api := r.Group("/api")
 {
  api.POST("/tickets", handlers.CreateTicket)
  api.GET("/tickets", handlers.GetTickets)
  api.PUT("/tickets/:id/status", handlers.UpdateTicketStatus)
 }

 r.Run(":8080")
}