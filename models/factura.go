package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Invoice struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	OrderID     string             `bson:"order_id" json:"order_id"`
	QRCode      string             `bson:"qr_code" json:"qr_code"`           // base64 del QR
	PaymentLink string             `bson:"payment_link" json:"payment_link"` // link de pago de Mercado Pago
	Status      string             `bson:"status" json:"status"`             // "pending", "paid", "failed" 👈 NUEVO
	CreatedAt   time.Time          `bson:"created_at" json:"created_at"`     // 👈 NUEVO
}

//Evento de publicacion cuando se genera un QR
type QRGeneratedEvent struct {
	OrderID     string    `json:"order_id"`
	PaymentLink string    `json:"payment_link"`
	Total       float64   `json:"total"`
	CreatedAt   time.Time `json:"created_at"`
}

//Evento cuando se confirma un pago
type PaymentConfirmedEvent struct {
	OrderID string    `json:"order_id"`
	Status  string    `json:"status"` // "approved", "rejected"
	Amount  float64   `json:"amount"`
	PaidAt  time.Time `json:"paid_at"`
}