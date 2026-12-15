package tools

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"regexp"
	"strings"
	"time"
)

const crockfordBase32 = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

func GenerateULID(now time.Time) (string, error) {
	ms := uint64(now.UnixMilli())
	var entropy [10]byte
	if _, err := rand.Read(entropy[:]); err != nil {
		return "", err
	}

	var out [26]byte
	out[0] = crockfordBase32[(ms>>45)&31]
	out[1] = crockfordBase32[(ms>>40)&31]
	out[2] = crockfordBase32[(ms>>35)&31]
	out[3] = crockfordBase32[(ms>>30)&31]
	out[4] = crockfordBase32[(ms>>25)&31]
	out[5] = crockfordBase32[(ms>>20)&31]
	out[6] = crockfordBase32[(ms>>15)&31]
	out[7] = crockfordBase32[(ms>>10)&31]
	out[8] = crockfordBase32[(ms>>5)&31]
	out[9] = crockfordBase32[ms&31]

	out[10] = crockfordBase32[(entropy[0]>>3)&31]
	out[11] = crockfordBase32[((entropy[0]<<2)|(entropy[1]>>6))&31]
	out[12] = crockfordBase32[(entropy[1]>>1)&31]
	out[13] = crockfordBase32[((entropy[1]<<4)|(entropy[2]>>4))&31]
	out[14] = crockfordBase32[((entropy[2]<<1)|(entropy[3]>>7))&31]
	out[15] = crockfordBase32[(entropy[3]>>2)&31]
	out[16] = crockfordBase32[((entropy[3]<<3)|(entropy[4]>>5))&31]
	out[17] = crockfordBase32[entropy[4]&31]
	out[18] = crockfordBase32[(entropy[5]>>3)&31]
	out[19] = crockfordBase32[((entropy[5]<<2)|(entropy[6]>>6))&31]
	out[20] = crockfordBase32[(entropy[6]>>1)&31]
	out[21] = crockfordBase32[((entropy[6]<<4)|(entropy[7]>>4))&31]
	out[22] = crockfordBase32[((entropy[7]<<1)|(entropy[8]>>7))&31]
	out[23] = crockfordBase32[(entropy[8]>>2)&31]
	out[24] = crockfordBase32[((entropy[8]<<3)|(entropy[9]>>5))&31]
	out[25] = crockfordBase32[entropy[9]&31]

	return string(out[:]), nil
}

func GenerateSecureTokenWithEntropy(length int) (token string, entropyBits float64, err error) {
	if length < 8 || length > 128 {
		return "", 0, errors.New("la longitud debe estar entre 8 y 128 caracteres")
	}
	const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*_-+="
	maxIdx := big.NewInt(int64(len(alphabet)))
	var b strings.Builder
	b.Grow(length)
	for i := 0; i < length; i++ {
		n, err := rand.Int(rand.Reader, maxIdx)
		if err != nil {
			return "", 0, err
		}
		b.WriteByte(alphabet[n.Int64()])
	}
	entropyBits = float64(length) * math.Log2(float64(len(alphabet)))
	return b.String(), entropyBits, nil
}

func InspectJWT(token string, now time.Time) (string, error) {
	parts := strings.Split(strings.TrimSpace(token), ".")
	if len(parts) != 3 {
		return "", errors.New("un JWT debe tener exactamente 3 segmentos separados por punto (header.payload.signature)")
	}
	hdrBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return "", fmt.Errorf("header Base64URL inválido: %w", err)
	}
	payBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", fmt.Errorf("payload Base64URL inválido: %w", err)
	}

	var hdrMap, payMap map[string]any
	if err := json.Unmarshal(hdrBytes, &hdrMap); err != nil {
		return "", errors.New("header no es JSON válido")
	}
	if err := json.Unmarshal(payBytes, &payMap); err != nil {
		return "", errors.New("payload no es JSON válido")
	}

	hdrPretty, _ := json.MarshalIndent(hdrMap, "", "  ")
	payPretty, _ := json.MarshalIndent(payMap, "", "  ")

	var status []string
	if expRaw, ok := payMap["exp"].(float64); ok {
		expT := time.Unix(int64(expRaw), 0).UTC()
		if now.UTC().After(expT) {
			status = append(status, fmt.Sprintf("EXPIRADO desde %s", expT.Format(time.RFC3339)))
		} else {
			status = append(status, fmt.Sprintf("VIGENTE hasta %s", expT.Format(time.RFC3339)))
		}
	}
	if iatRaw, ok := payMap["iat"].(float64); ok {
		status = append(status, fmt.Sprintf("Emitido (iat): %s", time.Unix(int64(iatRaw), 0).UTC().Format(time.RFC3339)))
	}

	estado := "sin reclamo temporal 'exp'"
	if len(status) > 0 {
		estado = strings.Join(status, " | ")
	}
	return fmt.Sprintf("Resultado — Inspección pasiva JWT (%s)\n• Header:\n%s\n• Payload:\n%s\n• Advertencia: decodificación 100%% local sin verificar firma criptográfica.",
		estado, string(hdrPretty), string(payPretty)), nil
}

func ComputeHMACSHA256(message, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(message))
	return hex.EncodeToString(mac.Sum(nil))
}

func ComputeSHA512(text string) string {
	sum := sha512.Sum512([]byte(text))
	return hex.EncodeToString(sum[:])
}

var (
	reJWT  = regexp.MustCompile(`[A-Za-z0-9_\-]+\.[A-Za-z0-9_\-]+\.[A-Za-z0-9_\-]*`)
	reHMAC = regexp.MustCompile(`(?i)hmac(?:-|\s*)sha256\s+de\s+['"](.+?)['"]\s+con\s+clave\s+['"](.+?)['"]`)
)

func RunCryptoCodec(input string) (string, bool) {
	low := strings.ToLower(strings.TrimSpace(input))

	if strings.Contains(low, "ulid") {
		u, err := GenerateULID(time.Now())
		if err != nil {
			return "Error generando ULID: " + err.Error(), true
		}
		return fmt.Sprintf("Resultado — ULID: %s\n• Desglose: 48 bits timestamp ms + 80 bits entropía crypto/rand (Base32 Crockford)", u), true
	}

	if m := reHMAC.FindStringSubmatch(input); len(m) == 3 {
		return fmt.Sprintf("Resultado — HMAC-SHA256: %s", ComputeHMACSHA256(m[1], m[2])), true
	}

	if strings.Contains(low, "jwt") {
		tok := reJWT.FindString(input)
		if tok == "" {
			return "Pega el token JWT (header.payload.signature) para inspeccionarlo localmente.", true
		}
		res, err := InspectJWT(tok, time.Now())
		if err != nil {
			return "JWT inválido: " + err.Error(), true
		}
		return res, true
	}

	if strings.Contains(low, "sha512") {
		idx := strings.Index(input, ":")
		if idx == -1 {
			return "Indica el texto después de ':' (ejemplo: sha512: hola mundo).", true
		}
		return "Resultado — SHA-512: " + ComputeSHA512(strings.TrimSpace(input[idx+1:])), true
	}

	return "", false
}
