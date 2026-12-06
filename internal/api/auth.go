package api

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"tbgo/internal/storage"

	"github.com/gin-gonic/gin"
)

type RegisterReq struct {
	Username  string `json:"username"`
	Password  string `json:"password"`
	RealName  string `json:"real_name"`
	BirthDate string `json:"birth_date"`
	Gender    string `json:"gender"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
}

func HandleUserRegister(c *gin.Context) {
	var req RegisterReq
	if err := c.ShouldBindJSON(&req); err != nil {
		if respondRequestBodyTooLarge(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "请求参数不完整"})
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	req.Password = strings.TrimSpace(req.Password)
	if req.Username == "" || req.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "用户名和密码不能为空"})
		return
	}
	if len(req.Password) < 6 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "密码长度至少6位"})
		return
	}

	var existsId int
	_ = storage.UserDB.QueryRow("SELECT id FROM user WHERE username = ?", req.Username).Scan(&existsId)
	if existsId > 0 {
		c.JSON(http.StatusConflict, gin.H{"success": false, "error": "用户名已存在"})
		return
	}
	if req.Email != "" {
		var emailId int
		_ = storage.UserDB.QueryRow("SELECT id FROM user WHERE email = ?", req.Email).Scan(&emailId)
		if emailId > 0 {
			c.JSON(http.StatusConflict, gin.H{"success": false, "error": "该邮箱已被注册"})
			return
		}
	}

	hash, _ := storage.HashPassword(req.Password)
	res, err := storage.UserDB.Exec(`
		INSERT INTO user (username, password_hash, real_name, birth_date, gender, email, phone)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, req.Username, hash, req.RealName, req.BirthDate, req.Gender, req.Email, req.Phone)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "注册失败: " + err.Error()})
		return
	}
	id, _ := res.LastInsertId()
	token, _ := storage.GenerateToken(id, req.Username, "user", "user", "")
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"token":    token,
			"username": req.Username,
			"role":     "user",
			"type":     "user",
		},
	})
}

type LoginReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func HandleUserLogin(c *gin.Context) {
	var req LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		if respondRequestBodyTooLarge(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "用户名和密码不能为空"})
		return
	}

	trimmedUser := strings.TrimSpace(req.Username)
	trimmedPass := strings.TrimSpace(req.Password)

	// 用户登录：严格仅查 user 表，杜绝与管理员表混查混用
	var id int64
	var username, hash, realName, birthDate, gender, email, phone string
	err := storage.UserDB.QueryRow(`
		SELECT id, username, password_hash, COALESCE(real_name, ''), birth_date, gender, email, COALESCE(phone, '')
		FROM user WHERE username = ?
	`, trimmedUser).Scan(&id, &username, &hash, &realName, &birthDate, &gender, &email, &phone)

	if err == nil && storage.CheckPasswordHash(trimmedPass, hash) {
		token, _ := storage.GenerateToken(id, username, "user", "user", "")
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"data": gin.H{
				"token":      token,
				"username":   username,
				"role":       "user",
				"type":       "user",
				"real_name":  realName,
				"birth_date": birthDate,
				"gender":     gender,
				"email":      email,
				"phone":      phone,
			},
		})
		return
	}

	c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "用户名或密码错误"})
}

func HandleAdminLogin(c *gin.Context) {
	var req LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		if respondRequestBodyTooLarge(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "用户名和密码不能为空"})
		return
	}
	trimmedUser := strings.TrimSpace(req.Username)
	trimmedPass := strings.TrimSpace(req.Password)

	var id int64
	var username, hash, role, permissions, email, phone string
	err := storage.UserDB.QueryRow(`
		SELECT id, username, password_hash, role, COALESCE(permissions, '[]'), COALESCE(email, ''), COALESCE(phone, '')
		FROM admin WHERE username = ? AND is_active = 1
	`, trimmedUser).Scan(&id, &username, &hash, &role, &permissions, &email, &phone)
	if err != nil || !storage.CheckPasswordHash(trimmedPass, hash) {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "管理员用户名或密码错误"})
		return
	}
	token, _ := storage.GenerateToken(id, username, "admin", role, permissions)
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"token":       token,
			"username":    username,
			"role":        role,
			"type":        "admin",
			"permissions": permissions,
			"email":       email,
			"phone":       phone,
		},
	})
}

func HandleUserProfile(c *gin.Context) {
	claimsVal, exists := c.Get("claims")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "未登录"})
		return
	}
	claims := claimsVal.(*storage.CustomClaims)
	var realName, birthDate, gender, email, phone string
	_ = storage.UserDB.QueryRow(`
		SELECT COALESCE(real_name, ''), birth_date, gender, email, COALESCE(phone, '')
		FROM user WHERE id = ?
	`, claims.UserId).Scan(&realName, &birthDate, &gender, &email, &phone)
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"userId":     claims.UserId,
			"username":   claims.Username,
			"role":       claims.Role,
			"type":       claims.Type,
			"real_name":  realName,
			"birth_date": birthDate,
			"gender":     gender,
			"email":      email,
			"phone":      phone,
		},
	})
}

func HandleAuthMe(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "未登录"})
		return
	}
	tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
	claims, err := storage.VerifyToken(tokenStr)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"success": false, "error": "登录已过期"})
		return
	}

	if claims.Type == "admin" {
		var id int64
		var username, role, email, phone, permissions, createdAt string
		err := storage.UserDB.QueryRow(`
			SELECT id, username, role, COALESCE(email, ''), COALESCE(phone, ''), COALESCE(permissions, '[]'), COALESCE(created_at, '')
			FROM admin WHERE id = ?
		`, claims.UserId).Scan(&id, &username, &role, &email, &phone, &permissions, &createdAt)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"success": false, "error": "管理员不存在"})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"data": gin.H{
				"id":          id,
				"username":    username,
				"role":        role,
				"email":       email,
				"phone":       phone,
				"permissions": permissions,
				"created_at":  createdAt,
				"type":        "admin",
			},
		})
	} else {
		var id int64
		var username, realName, birthDate, gender, email, phone, createdAt string
		err := storage.UserDB.QueryRow(`
			SELECT id, username, COALESCE(real_name, ''), birth_date, gender, email, COALESCE(phone, ''), COALESCE(created_at, '')
			FROM user WHERE id = ?
		`, claims.UserId).Scan(&id, &username, &realName, &birthDate, &gender, &email, &phone, &createdAt)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"success": false, "error": "用户不存在"})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"data": gin.H{
				"id":         id,
				"username":   username,
				"real_name":  realName,
				"birth_date": birthDate,
				"gender":     gender,
				"email":      email,
				"phone":      phone,
				"created_at": createdAt,
				"role":       "user",
				"type":       "user",
			},
		})
	}
}

type ChangePasswordReq struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

func HandleChangePassword(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "请先登录"})
		return
	}
	tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
	claims, err := storage.VerifyToken(tokenStr)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"success": false, "error": "登录已过期"})
		return
	}

	var req ChangePasswordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		if respondRequestBodyTooLarge(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "旧密码和新密码不能为空"})
		return
	}
	if len(req.NewPassword) < 6 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "新密码长度至少6位"})
		return
	}

	tbl := "user"
	if claims.Type == "admin" {
		tbl = "admin"
	}
	var hash string
	err = storage.UserDB.QueryRowContext(c.Request.Context(), fmt.Sprintf("SELECT password_hash FROM %s WHERE id = ?", tbl), claims.UserId).Scan(&hash)
	if errors.Is(err, sql.ErrNoRows) {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "error": "账户不存在"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "读取账户失败"})
		return
	}
	if !storage.CheckPasswordHash(req.OldPassword, hash) {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "旧密码错误"})
		return
	}
	newHash, err := storage.HashPassword(req.NewPassword)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "密码处理失败"})
		return
	}
	if _, err := storage.UserDB.ExecContext(c.Request.Context(), fmt.Sprintf("UPDATE %s SET password_hash = ? WHERE id = ?", tbl), newHash, claims.UserId); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "更新密码失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "密码修改成功"})
}
