package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
)

// 账号数据访问层：user / admin 两张表的读写集中在这里，HTTP 处理函数不直接写 SQL。
// 约定：查不到返回 ErrNotFound；其他数据库错误原样返回，由调用方决定怎样回应。

// ErrNotFound 查询的账号不存在。
var ErrNotFound = errors.New("not found")

// AccountKind 账号类型，对应 user / admin 两张表。
type AccountKind string

const (
	KindUser  AccountKind = "user"
	KindAdmin AccountKind = "admin"
)

// UserAccount 注册用户。
type UserAccount struct {
	ID           int64
	Username     string
	PasswordHash string
	RealName     string
	BirthDate    string
	Gender       string
	Email        string
	Phone        string
	CreatedAt    string
}

// AdminAccount 后台管理员。
type AdminAccount struct {
	ID           int64
	Username     string
	PasswordHash string
	Role         string
	Permissions  string
	Email        string
	Phone        string
	CreatedAt    string
	Active       bool
}

// NewUser 注册新用户所需字段（密码已哈希）。
type NewUser struct {
	Username, PasswordHash, RealName, BirthDate, Gender, Email, Phone string
}

func mapNotFound(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

// UserIDByUsername 按用户名取用户 id，不存在返回 ErrNotFound。
func UserIDByUsername(ctx context.Context, username string) (int64, error) {
	var id int64
	err := UserDB.QueryRowContext(ctx, `SELECT id FROM user WHERE username = ?`, username).Scan(&id)
	return id, mapNotFound(err)
}

// UserIDByEmail 按邮箱取用户 id，不存在返回 ErrNotFound。
func UserIDByEmail(ctx context.Context, email string) (int64, error) {
	var id int64
	err := UserDB.QueryRowContext(ctx, `SELECT id FROM user WHERE email = ?`, email).Scan(&id)
	return id, mapNotFound(err)
}

// CreateUser 新增用户并返回其 id。
func CreateUser(ctx context.Context, u NewUser) (int64, error) {
	res, err := UserDB.ExecContext(ctx, `
		INSERT INTO user (username, password_hash, real_name, birth_date, gender, email, phone)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, u.Username, u.PasswordHash, u.RealName, u.BirthDate, u.Gender, u.Email, u.Phone)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// UsernameOfUser 只取用户名（令牌续期时核对账号仍存在且未被换人）。
func UsernameOfUser(ctx context.Context, id int64) (string, error) {
	var name string
	err := UserDB.QueryRowContext(ctx, `SELECT username FROM user WHERE id = ?`, id).Scan(&name)
	return name, mapNotFound(err)
}

// FindUserByUsername 登录用：按用户名取完整资料（含密码哈希）。
func FindUserByUsername(ctx context.Context, username string) (*UserAccount, error) {
	var u UserAccount
	err := UserDB.QueryRowContext(ctx, `
		SELECT id, username, password_hash, COALESCE(real_name, ''), birth_date, gender, email, COALESCE(phone, '')
		FROM user WHERE username = ?
	`, username).Scan(&u.ID, &u.Username, &u.PasswordHash, &u.RealName, &u.BirthDate, &u.Gender, &u.Email, &u.Phone)
	if err != nil {
		return nil, mapNotFound(err)
	}
	return &u, nil
}

// FindUserByID 按 id 取用户资料（不含密码哈希，含创建时间）。
func FindUserByID(ctx context.Context, id int64) (*UserAccount, error) {
	var u UserAccount
	err := UserDB.QueryRowContext(ctx, `
		SELECT id, username, COALESCE(real_name, ''), birth_date, gender, email, COALESCE(phone, ''), COALESCE(created_at, '')
		FROM user WHERE id = ?
	`, id).Scan(&u.ID, &u.Username, &u.RealName, &u.BirthDate, &u.Gender, &u.Email, &u.Phone, &u.CreatedAt)
	if err != nil {
		return nil, mapNotFound(err)
	}
	return &u, nil
}

// FindActiveAdminByUsername 登录用：只取未停用的管理员（含密码哈希）。
func FindActiveAdminByUsername(ctx context.Context, username string) (*AdminAccount, error) {
	var a AdminAccount
	err := UserDB.QueryRowContext(ctx, `
		SELECT id, username, password_hash, role, COALESCE(permissions, '[]'), COALESCE(email, ''), COALESCE(phone, '')
		FROM admin WHERE username = ? AND is_active = 1
	`, username).Scan(&a.ID, &a.Username, &a.PasswordHash, &a.Role, &a.Permissions, &a.Email, &a.Phone)
	if err != nil {
		return nil, mapNotFound(err)
	}
	a.Active = true
	return &a, nil
}

// FindAdminByID 按 id 取管理员（含已停用的，由调用方看 Active；不含密码哈希）。
func FindAdminByID(ctx context.Context, id int64) (*AdminAccount, error) {
	var a AdminAccount
	var active int
	err := UserDB.QueryRowContext(ctx, `
		SELECT id, username, role, COALESCE(email, ''), COALESCE(phone, ''), COALESCE(permissions, '[]'), COALESCE(created_at, ''), COALESCE(is_active, 0)
		FROM admin WHERE id = ?
	`, id).Scan(&a.ID, &a.Username, &a.Role, &a.Email, &a.Phone, &a.Permissions, &a.CreatedAt, &active)
	if err != nil {
		return nil, mapNotFound(err)
	}
	a.Active = active == 1
	return &a, nil
}

func tableOf(kind AccountKind) (string, error) {
	switch kind {
	case KindUser:
		return "user", nil
	case KindAdmin:
		return "admin", nil
	}
	return "", fmt.Errorf("未知账号类型 %q", kind)
}

// PasswordHashOf 取某账号当前的密码哈希。
func PasswordHashOf(ctx context.Context, kind AccountKind, id int64) (string, error) {
	tbl, err := tableOf(kind)
	if err != nil {
		return "", err
	}
	var hash string
	err = UserDB.QueryRowContext(ctx, `SELECT password_hash FROM `+tbl+` WHERE id = ?`, id).Scan(&hash)
	return hash, mapNotFound(err)
}

// SetPasswordHash 更新某账号的密码哈希。
func SetPasswordHash(ctx context.Context, kind AccountKind, id int64, hash string) error {
	tbl, err := tableOf(kind)
	if err != nil {
		return err
	}
	_, err = UserDB.ExecContext(ctx, `UPDATE `+tbl+` SET password_hash = ? WHERE id = ?`, hash, id)
	return err
}

// ListUsers 管理端：用户列表（按创建时间倒序）与总数。
func ListUsers(ctx context.Context, limit, offset int) ([]UserItem, int, error) {
	rows, err := UserDB.QueryContext(ctx, `
		SELECT id, username, COALESCE(birth_date, ''), COALESCE(gender, ''),
		       COALESCE(real_name, ''), COALESCE(email, ''), COALESCE(phone, ''), COALESCE(created_at, '')
		FROM user ORDER BY created_at DESC LIMIT ? OFFSET ?
	`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := []UserItem{}
	for rows.Next() {
		var it UserItem
		if err := rows.Scan(&it.ID, &it.Username, &it.BirthDate, &it.Gender, &it.RealName, &it.Email, &it.Phone, &it.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("读取用户失败: %w", err)
		}
		list = append(list, it)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	var count int
	if err := UserDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM user`).Scan(&count); err != nil {
		return nil, 0, err
	}
	return list, count, nil
}

// ListAdmins 管理端：全部管理员（按创建时间倒序，不含密码哈希）。permissions 不是合法 JSON 数组时按空数组。
func ListAdmins(ctx context.Context) ([]AdminItem, error) {
	rows, err := UserDB.QueryContext(ctx, `
		SELECT id, username, role, COALESCE(email, ''), COALESCE(phone, ''), COALESCE(permissions, '[]'), COALESCE(is_active, 0), COALESCE(created_at, '')
		FROM admin ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []AdminItem{}
	for rows.Next() {
		var it AdminItem
		var rawPerm string
		if err := rows.Scan(&it.ID, &it.Username, &it.Role, &it.Email, &it.Phone, &rawPerm, &it.IsActive, &it.CreatedAt); err != nil {
			return nil, fmt.Errorf("读取管理员失败: %w", err)
		}
		// 非法 JSON 按空数组；库里存的是 null（创建时未给权限）则保持 null，与既有响应一致。
		if err := json.Unmarshal([]byte(rawPerm), &it.Permissions); err != nil {
			it.Permissions = []string{}
		}
		list = append(list, it)
	}
	return list, rows.Err()
}

// NewAdmin 新建管理员所需字段（密码已哈希；Permissions 是已序列化的 JSON 数组文本）。
type NewAdmin struct {
	Username, PasswordHash, Email, Phone, Role, Permissions string
}

// CreateAdmin 新增管理员并返回其 id；用户名或邮箱重复等约束冲突以错误返回。
func CreateAdmin(ctx context.Context, a NewAdmin) (int64, error) {
	res, err := UserDB.ExecContext(ctx, `
		INSERT INTO admin (username, password_hash, email, phone, role, permissions)
		VALUES (?, ?, ?, ?, ?, ?)
	`, a.Username, a.PasswordHash, a.Email, a.Phone, a.Role, a.Permissions)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// SetAdminRole 更新管理员角色。
func SetAdminRole(ctx context.Context, id int64, role string) error {
	_, err := UserDB.ExecContext(ctx, `UPDATE admin SET role = ? WHERE id = ?`, role, id)
	return err
}

// DeleteAdmin 删除管理员。
func DeleteAdmin(ctx context.Context, id int64) error {
	_, err := UserDB.ExecContext(ctx, `DELETE FROM admin WHERE id = ?`, id)
	return err
}
