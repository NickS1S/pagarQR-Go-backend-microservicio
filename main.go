package main

import (
	"invoice-service/handlers"
	"invoice-service/utils" 
	"log"                   
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// CONECTAR A RABBITMQ
	rabbit, err := utils.NewRabbitMQ("amqp://guest:guest@localhost:5672/")
	if err != nil {
		log.Printf("⚠️ No se pudo conectar a RabbitMQ: %v", err)
		log.Println("⚠️ El servicio continuará sin RabbitMQ")
	} else {
		defer rabbit.Close()

		// Declarar colas
		rabbit.DeclareQueue("qr_generados")
		rabbit.DeclareQueue("pagos_confirmados")

		// Inicializar RabbitMQ en handlers
		handlers.InitRabbitMQ(rabbit)
	}

	r := gin.Default()

	// Configuración de CORS
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:4201", "http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Rutas
	r.POST("/invoices/:orderId", handlers.CreateInvoice)
	r.POST("/webhook/mercadopago", handlers.WebhookMercadoPago)

	//Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "invoice-service"})
	})

	// Ejecutar servidor
	log.Println("🚀 Invoice Service iniciado en :8080") 
	r.Run(":8080")                                       
}