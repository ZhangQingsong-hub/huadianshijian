package controllers

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
	"sync"
	"time"

	"huadianshijian/utils"

	"github.com/gin-gonic/gin"
)

// CaptchaStore holds generated captcha answers in memory
type CaptchaStore struct {
	mu      sync.RWMutex
	entries map[string]captchaEntry
}

type captchaEntry struct {
	answer    string
	expiresAt time.Time
}

var Captcha = &CaptchaStore{
	entries: make(map[string]captchaEntry),
}

func (s *CaptchaStore) Set(id, answer string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entries[id] = captchaEntry{
		answer:    answer,
		expiresAt: time.Now().Add(5 * time.Minute),
	}
}

func (s *CaptchaStore) Validate(id, answer string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.entries[id]
	if !ok {
		return false
	}
	delete(s.entries, id) // one-time use
	if time.Now().After(entry.expiresAt) {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(answer), strings.TrimSpace(entry.answer))
}

// generateRandomCode produces a 4-character alphanumeric code
func generateRandomCode() (string, error) {
	const charset = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	code := make([]byte, 4)
	for i := range code {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return "", err
		}
		code[i] = charset[n.Int64()]
	}
	return string(code), nil
}

// GenerateCaptchaSVG creates an SVG captcha image with the given code
func GenerateCaptchaSVG(code string) string {
	// Colors for characters
	colors := []string{"#9D174D", "#BE185D", "#DB2777", "#831843", "#4A0E2F"}

	var chars strings.Builder
	for i, ch := range code {
		x := 18 + i*30
		y := 27 + (i%3-1)*3 // slight vertical offset
		rotation := (i%5 - 2) * 5
		color := colors[i%len(colors)]
		size := 20.0 + float64(i%3)*1.5
		chars.WriteString(fmt.Sprintf(
			`<text x="%d" y="%d" transform="rotate(%d,%d,%d)" fill="%s" font-size="%.0f" font-family="Georgia,serif" font-weight="bold" text-anchor="middle">%c</text>`,
			x, y, rotation, x, y, color, size, ch,
		))
	}

	// Noise lines
	var lines strings.Builder
	for i := 0; i < 2; i++ {
		x1 := i * 50
		y1 := 5 + i*12
		x2 := 110 - i*30
		y2 := 10 + i*12
		lines.WriteString(fmt.Sprintf(
			`<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="%s" stroke-width="%.1f" opacity="0.4"/>`,
			x1, y1, x2, y2, colors[i], 0.8+float64(i)*0.2,
		))
	}

	// Noise dots
	var dots strings.Builder
	for i := 0; i < 14; i++ {
		x := 6 + i*10
		y := 6 + (i*11)%30
		dots.WriteString(fmt.Sprintf(
			`<circle cx="%d" cy="%d" r="%.1f" fill="%s" opacity="0.3"/>`,
			x, y, 0.6+float64(i%2)*0.3, colors[i%len(colors)],
		))
	}

	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="150" height="40" viewBox="0 0 150 40">
  <rect width="150" height="40" rx="6" fill="rgba(255,255,255,0.25)"/>
  %s
  %s
  %s
</svg>`, dots.String(), lines.String(), chars.String())
}

// generateID creates a random hex ID for captcha
func generateID() (string, error) {
	b := make([]byte, 16)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// GetCaptcha generates a captcha and returns it as SVG + id
func GetCaptcha(c *gin.Context) {
	code, err := generateRandomCode()
	if err != nil {
		utils.ServerError(c, "生成验证码失败")
		return
	}

	id, err := generateID()
	if err != nil {
		utils.ServerError(c, "生成验证码失败")
		return
	}

	Captcha.Set(id, code)
	svg := GenerateCaptchaSVG(code)

	utils.Success(c, gin.H{
		"captcha_id": id,
		"svg":        svg,
	})
}
