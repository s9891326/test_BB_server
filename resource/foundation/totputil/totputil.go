package totputil

import (
	"bytes"
	"github.com/pquerna/otp/totp"
	"image/png"
	"time"
)

func Generate(accountName string) (secret string, pngQrCode []byte, err error) {
	totpKey, err := totp.Generate(totp.GenerateOpts{
		Issuer:      "New planet",
		AccountName: accountName,
	})
	if err != nil {
		return "", nil, err
	}

	img, err := totpKey.Image(255, 255)
	if err != nil {
		return "", nil, err
	}

	pngBuf := new(bytes.Buffer)
	if err := png.Encode(pngBuf, img); err != nil {
		return "", nil, err
	}

	return totpKey.Secret(), pngBuf.Bytes(), nil
}

func GenerateTOTPCode(secret string) string {
	passcode, err := totp.GenerateCode(secret, time.Now())
	if err != nil {
		return ""
	}
	return passcode
}
