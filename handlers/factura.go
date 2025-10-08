package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"invoice-service/models"
	"invoice-service/utils"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var client *mongo.Client
var mpAccessToken string
var rabbitMQ *utils.RabbitMQ 

func init() {
	// Conexión a MongoDB
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var err error
	client, err = mongo.Connect(ctx, options.Client().ApplyURI("mongodb://localhost:27017"))
	if err != nil {
		log.Fatal(err)
	}

	// Leer Access Token de Mercado Pago desde variable de entorno
	mpAccessToken = os.Getenv("MP_ACCESS_TOKEN")
	if mpAccessToken == "" {
		log.Fatal("MP_ACCESS_TOKEN no está definido")
	}
}

func InitRabbitMQ(rabbit *utils.RabbitMQ) {
	rabbitMQ = rabbit
}

func CreateInvoice(c *gin.Context) {
	orderID := c.Param("orderId")

	ngrokURL := "https://946a7708bb55.ngrok-free.app"

	//Obtener token de autorización del frontend
	authHeader := c.GetHeader("Authorization") // ej: "Bearer ..."
	if authHeader == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Falta token de autorización"})
		return
	}

	//Obtener total de la orden desde microservicio de ecommerce
	orderURL := fmt.Sprintf("http://localhost:3004/orders/%s", orderID)
	reqOrder, err := http.NewRequest("GET", orderURL, nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error creando request a ecommerce"})
		return
	}
	reqOrder.Header.Set("Authorization", authHeader)
	fmt.Println("Token recibido:", authHeader) // probando que devuelve

	clientHTTP := &http.Client{}
	respOrder, err := clientHTTP.Do(reqOrder)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo obtener la orden"})
		return
	}
	defer respOrder.Body.Close()

	bodyOrder, _ := io.ReadAll(respOrder.Body)
	fmt.Println("Respuesta cruda del microservicio:", string(bodyOrder))

	if respOrder.StatusCode != http.StatusOK {
		c.JSON(respOrder.StatusCode, gin.H{"error": "Error del microservicio", "body": string(bodyOrder)})
		return
	}

	var orderData map[string]interface{}
	if err := json.Unmarshal(bodyOrder, &orderData); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error parseando la orden"})
		return
	}

	articles, ok := orderData["articles"].([]interface{})
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se encontraron artículos"})
		return
	}

	// Calcular valor total
	var total float64
	for _, a := range articles {
		artMap, ok := a.(map[string]interface{})
		if !ok {
			continue
		}
		unitPrice, _ := artMap["unitaryPrice"].(float64)
		quantity, _ := artMap["quantity"].(float64)
		total += unitPrice * quantity
	}


	//Crear preference en Mercado Pago
	mpPreferenceURL := "https://api.mercadopago.com/checkout/preferences"
	payload := map[string]interface{}{
		"items": []map[string]interface{}{
			{
				"title":      "Factura " + orderID,
				"quantity":   1,
				"unit_price": total,
			},
		},
		"back_urls": map[string]string{
			"success": ngrokURL + "/success",
			"failure": ngrokURL + "/failure",
			"pending": ngrokURL + "/pending",
		},
		"auto_return": "approved",
	}

	bodyBytes, _ := json.Marshal(payload)
	reqMP, _ := http.NewRequest("POST", mpPreferenceURL, bytes.NewBuffer(bodyBytes))
	reqMP.Header.Set("Authorization", "Bearer "+mpAccessToken)
	reqMP.Header.Set("Content-Type", "application/json")

	respMP, err := clientHTTP.Do(reqMP)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer respMP.Body.Close()

	bodyBytes, _ = io.ReadAll(respMP.Body)
	fmt.Println("Respuesta de Mercado Pago:", string(bodyBytes))

	var mpResponse map[string]interface{}
	if err := json.Unmarshal(bodyBytes, &mpResponse); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	paymentLink, ok := mpResponse["init_point"].(string)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo obtener el link de pago"})
		return
	}

	// Generar QR
	qrCodeBase64, err := utils.GenerateQR(paymentLink)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error generando QR: " + err.Error()})
		return
	}

	if qrCodeBase64 == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "QR generado está vacío"})
		return
	}

	invoice := models.Invoice{
		OrderID:     orderID,
		QRCode:      qrCodeBase64,
		PaymentLink: paymentLink,
		Status:      "pending",  
		CreatedAt:   time.Now(),  
	}

	collection := client.Database("pagoqr_db").Collection("facturas")
	fmt.Println("QR Base64 length:", len(qrCodeBase64))

	// Crear contexto con timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	result, err := collection.InsertOne(ctx, invoice)
	if err != nil {
		fmt.Printf("ERROR DETALLADO: %+v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error guardando en Mongo: " + err.Error()})
		return
	}

	fmt.Printf("✅ GUARDADO EXITOSO! ID: %v\n", result.InsertedID)

	//PUBLICAR EVENTO EN RABBITMQ
	if rabbitMQ != nil {
		event := models.QRGeneratedEvent{
			OrderID:     orderID,
			PaymentLink: paymentLink,
			Total:       total,
			CreatedAt:   time.Now(),
		}

		eventJSON, _ := json.Marshal(event)
		if err := rabbitMQ.Publish("qr_generados", eventJSON); err != nil {
			log.Printf("⚠️ Error publicando a RabbitMQ: %v", err)
		} else {
			log.Printf("✅ Evento QR publicado para orden: %s", orderID)
		}
	}

	c.JSON(http.StatusOK, invoice)
}

func WebhookMercadoPago(c *gin.Context) {
	var notification map[string]interface{}

	if err := c.ShouldBindJSON(&notification); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload"})
		return
	}

	log.Printf("🔔 Webhook recibido de MercadoPago: %+v", notification)

	// Aquí procesarías el webhook real de MercadoPago
	// Por ahora simulamos que el pago fue aprobado

	//Simular evento de pago confirmado
	event := models.PaymentConfirmedEvent{
		OrderID: "ejemplo-order-id", // Obtener del webhook real
		Status:  "approved",
		Amount:  300.0,
		PaidAt:  time.Now(),
	}

	//PUBLICAR A RABBITMQ
	if rabbitMQ != nil {
		eventJSON, _ := json.Marshal(event)
		if err := rabbitMQ.Publish("pagos_confirmados", eventJSON); err != nil {
			log.Printf("⚠️ Error publicando confirmación: %v", err)
		} else {
			log.Printf("✅ Pago confirmado publicado para orden: %s", event.OrderID)
		}
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}