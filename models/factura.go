package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type Invoice struct {
    ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
    OrderID     string             `bson:"order_id" json:"order_id"`
    QRCode      string             `bson:"qr_code" json:"qr_code"`           // base64 del QR
    PaymentLink string             `bson:"payment_link" json:"payment_link"` // link de pago de Mercado Pago
}
