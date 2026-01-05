package utility

import (
	"crypto/md5"
	"encoding/hex"
	"strings"
	"time"

	"github.com/google/uuid"
)

func GenerateMessageID() uuid.UUID {
	return uuid.New()
}

func GenerateConnectionID() string {
	return uuid.New().String()
}

func HashPassword(password string) string {
	hash := md5.Sum([]byte(password))
	return hex.EncodeToString(hash[:])
}

func VerifyPassword(password, hash string) bool {
	return HashPassword(password) == hash
}

func GenerateToken() string {
	return uuid.New().String()
}

func FormatTime(t time.Time) string {
	return t.Format("2006-01-02 15:04:05")
}

func FormatTimeUnix(timestamp int64) string {
	return time.Unix(timestamp, 0).Format("2006-01-02 15:04:05")
}

func ParseTime(timeStr string) (time.Time, error) {
	return time.Parse("2006-01-02 15:04:05", timeStr)
}

func IsValidEmail(email string) bool {
	return strings.Contains(email, "@") && strings.Contains(email, ".")
}

func IsValidUsername(username string) bool {
	if len(username) < 3 || len(username) > 20 {
		return false
	}
	
	for _, char := range username {
		if !((char >= 'a' && char <= 'z') || 
			 (char >= 'A' && char <= 'Z') || 
			 (char >= '0' && char <= '9') || 
			 char == '_' || char == '-') {
			return false
		}
	}
	
	return true
}

func SanitizeMessageContent(content string) string {
	// 简单的消息内容清理
	content = strings.TrimSpace(content)
	content = strings.ReplaceAll(content, "<script>", "")
	content = strings.ReplaceAll(content, "</script>", "")
	return content
}

func CalculateMessageSize(content string) int {
	return len(content)
}

func IsMessageTooLarge(content string, maxSize int) bool {
	return len(content) > maxSize
}

func GetCurrentTimestamp() int64 {
	return time.Now().Unix()
}

func GetCurrentTime() time.Time {
	return time.Now()
}

func GenerateRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[uuid.New().ClockSequence()%len(charset)]
	}
	return string(b)
}