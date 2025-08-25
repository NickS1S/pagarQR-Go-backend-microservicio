package utils

import (
    "encoding/base64"
    "github.com/skip2/go-qrcode"
)

func GenerateQR(data string) (string, error) {
    var png []byte
    png, err := qrcode.Encode(data, qrcode.Medium, 256)
    if err != nil {
        return "", err
    }
    return base64.StdEncoding.EncodeToString(png), nil
}
