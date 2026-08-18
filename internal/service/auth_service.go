package service

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"exam-system/internal/model"
	"exam-system/internal/store"
)

var (
	// ErrInvalidCredentials 用户名或密码错误。
	ErrInvalidCredentials = errors.New("用户名或密码错误")
	// ErrUsernameExists 用户名已存在。
	ErrUsernameExists = errors.New("用户名已存在")
	// ErrInvalidRole 角色不合法。
	ErrInvalidRole = errors.New("角色不合法")
	// ErrInvalidToken 令牌无效。
	ErrInvalidToken = errors.New("令牌无效")
)

// AuthService 负责注册、登录与令牌签发/校验。
type AuthService struct {
	store  *store.Store
	secret string
	ttl    time.Duration
}

// NewAuthService 创建认证服务。
func NewAuthService(st *store.Store, secret string, ttl time.Duration) *AuthService {
	return &AuthService{store: st, secret: secret, ttl: ttl}
}

// Register 注册新用户。
func (s *AuthService) Register(req *model.RegisterRequest) (*model.User, error) {
	username := strings.TrimSpace(req.Username)
	if username == "" {
		return nil, errors.New("用户名不能为空")
	}
	if len(req.Password) < 6 {
		return nil, errors.New("密码长度至少 6 位")
	}
	role := req.Role
	if role == "" {
		role = model.RoleStudent
	}
	if role != model.RoleStudent && role != model.RoleAdmin {
		return nil, ErrInvalidRole
	}
	if _, ok := s.store.User.GetByUsername(username); ok {
		return nil, ErrUsernameExists
	}
	salt, err := randomHex(16)
	if err != nil {
		return nil, err
	}
	user := &model.User{
		ID:           newID("u"),
		Username:     username,
		PasswordHash: hashPassword(req.Password, salt),
		Salt:         salt,
		Role:         role,
		Name:         req.Name,
		CreatedAt:    time.Now().Unix(),
	}
	if err := s.store.User.Create(user); err != nil {
		return nil, err
	}
	return user, nil
}

// Login 校验用户名密码并签发令牌。
func (s *AuthService) Login(username, password string) (string, *model.User, error) {
	user, ok := s.store.User.GetByUsername(username)
	if !ok {
		return "", nil, ErrInvalidCredentials
	}
	if hashPassword(password, user.Salt) != user.PasswordHash {
		return "", nil, ErrInvalidCredentials
	}
	token, err := s.IssueToken(user)
	if err != nil {
		return "", nil, err
	}
	return token, user, nil
}

// IssueToken 签发带签名的令牌，格式为 base64(userID.expiry).signature。
func (s *AuthService) IssueToken(user *model.User) (string, error) {
	expiry := time.Now().Add(s.ttl).Unix()
	payload := fmt.Sprintf("%s.%d", user.ID, expiry)
	sig := s.sign(payload)
	return base64.RawURLEncoding.EncodeToString([]byte(payload)) + "." + sig, nil
}

// VerifyToken 校验令牌，成功返回对应用户。
func (s *AuthService) VerifyToken(token string) (*model.User, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return nil, ErrInvalidToken
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, ErrInvalidToken
	}
	payload := string(payloadBytes)
	if s.sign(payload) != parts[1] {
		return nil, ErrInvalidToken
	}
	dot := strings.LastIndex(payload, ".")
	if dot < 0 {
		return nil, ErrInvalidToken
	}
	userID := payload[:dot]
	expiry, err := strconv.ParseInt(payload[dot+1:], 10, 64)
	if err != nil {
		return nil, ErrInvalidToken
	}
	if time.Now().Unix() > expiry {
		return nil, errors.New("令牌已过期")
	}
	// 从存储回填完整用户，确保 Role 等字段可用。
	user, ok := s.store.User.Get(userID)
	if !ok {
		return nil, ErrInvalidToken
	}
	return user, nil
}

// sign 计算 payload 的 HMAC-SHA256 签名。
func (s *AuthService) sign(payload string) string {
	mac := hmac.New(sha256.New, []byte(s.secret))
	_, _ = mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}

// hashPassword 使用盐值哈希密码。
func hashPassword(password, salt string) string {
	sum := sha256.Sum256([]byte(salt + password))
	return hex.EncodeToString(sum[:])
}

// randomHex 生成 n 字节随机数的十六进制表示。
func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
