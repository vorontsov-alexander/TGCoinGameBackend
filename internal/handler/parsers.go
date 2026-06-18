package handler

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

func ParseInitData(initData string) (map[string]string, string, error) {
	values, err := url.ParseQuery(initData)
	if err != nil {
		return nil, "", err
	}

	m := make(map[string]string, len(values))
	var hash string

	for k, vs := range values {
		if len(vs) == 0 {
			continue
		}
		if k == "hash" {
			hash = vs[0]
			continue
		}
		m[k] = vs[0]
	}

	return m, hash, nil
}

func BuildDataCheckString(fields map[string]string) string {
	keys := make([]string, 0, len(fields))
	for k := range fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+fields[k])
	}
	return strings.Join(parts, "\n")
}

// алгоритм именно для Telegram WebApp
func VerifyInitData(initDataMap map[string]string, receivedHash string, botToken string) (bool, error) {
	dataCheckString := BuildDataCheckString(initDataMap)

	// secret_key = HMAC_SHA256("WebAppData", bot_token)
	secretHmac := hmac.New(sha256.New, []byte("WebAppData"))
	if _, err := secretHmac.Write([]byte(botToken)); err != nil {
		return false, err
	}
	secretKey := secretHmac.Sum(nil)

	// calculated_hash = HMAC_SHA256(data_check_string, secret_key)
	h := hmac.New(sha256.New, secretKey)
	if _, err := h.Write([]byte(dataCheckString)); err != nil {
		return false, err
	}
	expectedHex := hex.EncodeToString(h.Sum(nil))

	if !hmac.Equal(
		[]byte(strings.ToLower(receivedHash)),
		[]byte(strings.ToLower(expectedHex)),
	) {
		return false, nil
	}
	return true, nil
}

func CheckAuthDate(initDataMap map[string]string, allowedSeconds int64) (bool, error) {
	v, ok := initDataMap["auth_date"]
	if !ok {
		return false, errors.New("auth_date not found")
	}
	sec, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return false, err
	}
	t := time.Unix(sec, 0)
	if time.Since(t) > time.Duration(allowedSeconds)*time.Second {
		return false, nil
	}
	return true, nil
}
