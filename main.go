package main

import (
    "invoice-service/handlers"
    "github.com/gin-gonic/gin"
    "github.com/gin-contrib/cors"
    "time"
)

func main() {
    r := gin.Default()

    // Configuración de CORS
    r.Use(cors.New(cors.Config{
        AllowOrigins:     []string{"http://localhost:4201","http://localhost:5173"}, 
        AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"},
        AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
        ExposeHeaders:    []string{"Content-Length"},
        AllowCredentials: true,
        MaxAge:           12 * time.Hour,
    }))


    // Rutas
    r.POST("/invoices/:orderId", handlers.CreateInvoice)

    // Ejecutar servidor
    r.Run(":8080") // API corriendo en localhost:8080
}
