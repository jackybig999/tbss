package storage

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// UserItem 用户简要信息
type UserItem struct {
	ID        int64  `json:"id"`
	Username  string `json:"username"`
	BirthDate string `json:"birth_date"`
	Gender    string `json:"gender"`
	RealName  string `json:"real_name"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	CreatedAt string `json:"created_at"`
}

// AdminItem 管理员信息
type AdminItem struct {
	ID          int64    `json:"id"`
	Username    string   `json:"username"`
	Role        string   `json:"role"`
	Email       string   `json:"email"`
	Phone       string   `json:"phone"`
	Permissions []string `json:"permissions"`
	IsActive    int      `json:"is_active"`
	CreatedAt   string   `json:"created_at"`
}

// UserRecordItem 用户测算记录
type UserRecordItem struct {
	ID         int64          `json:"id"`
	Username   string         `json:"username"`
	BirthDate  string         `json:"birth_date"`
	BirthTime  string         `json:"birth_time"`
	Gender     string         `json:"gender"`
	Sizhu      string         `json:"sizhu"`
	GuaName    string         `json:"gua_name"`
	YuanTang   any            `json:"yuan_tang"`
	HuangJi    any            `json:"huang_ji"`
	TiaowenNos []int          `json:"tiaowen_nos"`
	ResultJson map[string]any `json:"result_json"`
	CreatedAt  string         `json:"created_at"`
}

// GuestRecordItem 游客测算记录
type GuestRecordItem struct {
	ID         int64          `json:"id"`
	SessionID  string         `json:"session_id"`
	BirthDate  string         `json:"birth_date"`
	BirthTime  string         `json:"birth_time"`
	Gender     string         `json:"gender"`
	Sizhu      string         `json:"sizhu"`
	GuaName    string         `json:"gua_name"`
	YuanTang   any            `json:"yuan_tang"`
	HuangJi    any            `json:"huang_ji"`
	ResultJson map[string]any `json:"result_json"`
	CreatedAt  string         `json:"created_at"`
}

// BatchDeleteUserRecords 批量删除用户测算记录
func BatchDeleteUserRecords(ids []int64) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	placeholders := make([]string, len(ids))
	args := make([]interface{}, len(ids))
	for i, id := range ids {
		placeholders[i] = "?"
		args[i] = id
	}
	query := fmt.Sprintf("DELETE FROM usercs WHERE id IN (%s)", strings.Join(placeholders, ","))
	res, err := UserDB.Exec(query, args...)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// BatchDeleteGuestRecords 批量删除游客测算记录
func BatchDeleteGuestRecords(ids []int64) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	placeholders := make([]string, len(ids))
	args := make([]interface{}, len(ids))
	for i, id := range ids {
		placeholders[i] = "?"
		args[i] = id
	}
	query := fmt.Sprintf("DELETE FROM othercs WHERE id IN (%s)", strings.Join(placeholders, ","))
	res, err := UserDB.Exec(query, args...)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// DeleteUserRecordById 单条删除用户记录
func DeleteUserRecordById(id string) error {
	_, err := UserDB.Exec("DELETE FROM usercs WHERE id = ?", id)
	return err
}

// DeleteGuestRecordById 单条删除游客记录
func DeleteGuestRecordById(id string) error {
	_, err := UserDB.Exec("DELETE FROM othercs WHERE id = ?", id)
	return err
}

// DeleteUserById 删除注册用户及其关联档案
func DeleteUserById(id string) (resultErr error) {
	tx, err := UserDB.Begin()
	if err != nil {
		return fmt.Errorf("开始删除用户事务失败: %w", err)
	}
	defer func() {
		if err := tx.Rollback(); err != nil && !errors.Is(err, sql.ErrTxDone) {
			resultErr = errors.Join(resultErr, fmt.Errorf("回滚删除用户事务失败: %w", err))
		}
	}()

	var username string
	if err := tx.QueryRow("SELECT username FROM user WHERE id = ?", id).Scan(&username); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("查询待删除用户失败: %w", err)
	}
	if username != "" {
		if _, err := tx.Exec("DELETE FROM usercs WHERE username = ?", username); err != nil {
			return fmt.Errorf("删除用户测算记录失败: %w", err)
		}
	}
	if _, err := tx.Exec("DELETE FROM user WHERE id = ?", id); err != nil {
		return fmt.Errorf("删除用户账号失败: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("提交删除用户事务失败: %w", err)
	}
	return nil
}
