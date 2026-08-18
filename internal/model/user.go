package model

// 用户角色常量。
const (
	// RoleAdmin 管理员
	RoleAdmin = "admin"
	// RoleStudent 考生
	RoleStudent = "student"
)

// User 用户实体。
type User struct {
	ID           string `json:"id"`
	Username     string `json:"username"`
	PasswordHash string `json:"password_hash"`
	Salt         string `json:"salt"`
	Role         string `json:"role"`
	Name         string `json:"name"`
	CreatedAt    int64  `json:"created_at"`
}
