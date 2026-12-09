package api

import (
	"context"
	"errors"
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

	ctx := c.Request.Context()
	if _, err := storage.UserIDByUsername(ctx, req.Username); err == nil {
		c.JSON(http.StatusConflict, gin.H{"success": false, "error": "用户名已存在"})
		return
	} else if !errors.Is(err, storage.ErrNotFound) {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "注册失败"})
		return
	}
	if req.Email != "" {
		if _, err := storage.UserIDByEmail(ctx, req.Email); err == nil {
			c.JSON(http.StatusConflict, gin.H{"success": false, "error": "该邮箱已被注册"})
			return
		} else if !errors.Is(err, storage.ErrNotFound) {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "注册失败"})
			return
		}
	}

	hash, err := storage.HashPassword(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "密码处理失败"})
		return
	}
	id, err := storage.CreateUser(ctx, storage.NewUser{
		Username: req.Username, PasswordHash: hash, RealName: req.RealName,
		BirthDate: req.BirthDate, Gender: req.Gender, Email: req.Email, Phone: req.Phone,
	})
	if err != nil {
		respondInternalError(c, "AUTH", err, "注册失败")
		return
	}
	token, err := storage.GenerateToken(id, req.Username, "user", "user", "", hash)
	if err != nil {
		respondInternalError(c, "AUTH", err, "签发登录凭证失败")
		return
	}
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
	u, err := storage.FindUserByUsername(c.Request.Context(), trimmedUser)
	if err == nil && storage.CheckPasswordHash(trimmedPass, u.PasswordHash) {
		token, err := storage.GenerateToken(u.ID, u.Username, "user", "user", "", u.PasswordHash)
		if err != nil {
			respondInternalError(c, "AUTH", err, "签发登录凭证失败")
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"data": gin.H{
				"token":      token,
				"username":   u.Username,
				"role":       "user",
				"type":       "user",
				"real_name":  u.RealName,
				"birth_date": u.BirthDate,
				"gender":     u.Gender,
				"email":      u.Email,
				"phone":      u.Phone,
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

	adm, err := storage.FindActiveAdminByUsername(c.Request.Context(), trimmedUser)
	if err != nil || !storage.CheckPasswordHash(trimmedPass, adm.PasswordHash) {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "管理员用户名或密码错误"})
		return
	}
	token, err := storage.GenerateToken(adm.ID, adm.Username, "admin", adm.Role, adm.Permissions, adm.PasswordHash)
	if err != nil {
		respondInternalError(c, "AUTH", err, "签发登录凭证失败")
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"token":       token,
			"username":    adm.Username,
			"role":        adm.Role,
			"type":        "admin",
			"permissions": adm.Permissions,
			"email":       adm.Email,
			"phone":       adm.Phone,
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
	var u storage.UserAccount
	if found, err := storage.FindUserByID(c.Request.Context(), claims.UserId); err == nil {
		u = *found
	} else if !errors.Is(err, storage.ErrNotFound) {
		respondInternalError(c, "AUTH", err, "读取用户资料失败")
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"userId":     claims.UserId,
			"username":   claims.Username,
			"role":       claims.Role,
			"type":       claims.Type,
			"real_name":  u.RealName,
			"birth_date": u.BirthDate,
			"gender":     u.Gender,
			"email":      u.Email,
			"phone":      u.Phone,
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
	// 该接口返回用户名、邮箱、角色等资料：改过密码后旧令牌（含被盗的）不能再读（与 AuthMiddleware 同一比对）。
	if err := checkTokenPasswordFingerprint(c.Request.Context(), claims); err != nil {
		respondTokenFingerprintError(c, err, "读取资料失败")
		return
	}

	if claims.Type == "admin" {
		adm, err := storage.FindAdminByID(c.Request.Context(), claims.UserId)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"success": false, "error": "管理员不存在"})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"data": gin.H{
				"id":          adm.ID,
				"username":    adm.Username,
				"role":        adm.Role,
				"email":       adm.Email,
				"phone":       adm.Phone,
				"permissions": adm.Permissions,
				"created_at":  adm.CreatedAt,
				"type":        "admin",
			},
		})
	} else {
		u, err := storage.FindUserByID(c.Request.Context(), claims.UserId)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"success": false, "error": "用户不存在"})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"data": gin.H{
				"id":         u.ID,
				"username":   u.Username,
				"real_name":  u.RealName,
				"birth_date": u.BirthDate,
				"gender":     u.Gender,
				"email":      u.Email,
				"phone":      u.Phone,
				"created_at": u.CreatedAt,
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
	// 与注册、登录口径一致：首尾空白不算密码的一部分（登录会 trim，不 trim 的新密码改完就登录不上）。
	req.OldPassword = strings.TrimSpace(req.OldPassword)
	req.NewPassword = strings.TrimSpace(req.NewPassword)
	if len(req.NewPassword) < 6 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "新密码长度至少6位"})
		return
	}

	kind := storage.KindUser
	if claims.Type == "admin" {
		kind = storage.KindAdmin
	}
	hash, err := storage.PasswordHashOf(c.Request.Context(), kind, claims.UserId)
	if errors.Is(err, storage.ErrNotFound) {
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
	if err := storage.SetPasswordHash(c.Request.Context(), kind, claims.UserId, newHash); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "更新密码失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "密码修改成功"})
}

var (
	errTokenAccountGone     = errors.New("账号不存在")
	errTokenPasswordChanged = errors.New("密码已变更")
)

// checkTokenPasswordFingerprint 回库确认令牌里的密码指纹仍是该账号当前密码哈希的指纹。
// 缺指纹的令牌（旧版本签发）、指纹对不上（改过密码）一律拒绝：被盗的令牌在改密后立即失效。
// 返回 errTokenAccountGone / errTokenPasswordChanged 或数据库错误（后者是内部错误，不是令牌的问题）。
func checkTokenPasswordFingerprint(ctx context.Context, claims *storage.CustomClaims) error {
	kind := storage.KindUser
	if claims.Type == "admin" {
		kind = storage.KindAdmin
	}
	pwHash, err := storage.PasswordHashOf(ctx, kind, claims.UserId)
	if errors.Is(err, storage.ErrNotFound) {
		return errTokenAccountGone
	}
	if err != nil {
		return err
	}
	if claims.PwFp == "" || claims.PwFp != storage.PasswordFingerprint(pwHash) {
		return errTokenPasswordChanged
	}
	return nil
}

// respondTokenFingerprintError 把 checkTokenPasswordFingerprint 的错误翻成响应：令牌问题 401，数据库问题 500。
func respondTokenFingerprintError(c *gin.Context, err error, internalMsg string) {
	switch {
	case errors.Is(err, errTokenAccountGone):
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"success": false, "error": "账号不可用，请重新登录"})
	case errors.Is(err, errTokenPasswordChanged):
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"success": false, "error": "密码已变更，请重新登录"})
	default:
		respondInternalError(c, "AUTH", err, internalMsg)
		c.Abort()
	}
}

// HandleRefreshToken 滑动会话续期：凭仍有效的令牌换一个新令牌（有效期顺延一个空闲时限）。
// 过了空闲时限没有续期，令牌自然过期，这里不会再认。续期时回库确认账号仍存在且未停用，
// 并用库里的最新角色/权限签发，被停用或降权的账号拿不到新令牌；改过密码的账号（令牌里的密码指纹对不上）也拿不到。
// 总寿命从登录起不超过 24 小时。
func HandleRefreshToken(c *gin.Context) {
	parts := strings.SplitN(c.GetHeader("Authorization"), " ", 2)
	if len(parts) != 2 || parts[0] != "Bearer" {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "未登录"})
		return
	}
	claims, err := storage.VerifyToken(parts[1])
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "登录已过期，请重新登录"})
		return
	}

	role, permissions := claims.Role, claims.Permissions
	switch claims.Type {
	case "admin":
		adm, err := storage.FindAdminByID(c.Request.Context(), claims.UserId)
		if err != nil || !adm.Active || adm.Username != claims.Username {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "账号不可用，请重新登录"})
			return
		}
		role, permissions = adm.Role, adm.Permissions
	case "user":
		name, err := storage.UsernameOfUser(c.Request.Context(), claims.UserId)
		if err != nil || name != claims.Username {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "账号不可用，请重新登录"})
			return
		}
	default:
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "令牌类型无效"})
		return
	}

	// 密码改过（或令牌里没有密码指纹）就不能再续期（AuthMiddleware 每次请求也做同一比对，见 checkTokenPasswordFingerprint）。
	if err := checkTokenPasswordFingerprint(c.Request.Context(), claims); err != nil {
		respondTokenFingerprintError(c, err, "续期失败")
		return
	}

	token, err := storage.RefreshToken(claims, role, permissions)
	if err != nil {
		if errors.Is(err, storage.ErrSessionTooOld) {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "登录时间已达上限，请重新登录"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "续期失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": gin.H{"token": token}})
}
