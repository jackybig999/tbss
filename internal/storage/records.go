package storage

import (
	"context"
	"encoding/json"
	"fmt"
)

// 测算记录数据访问层：usercs（登录用户）与 othercs（游客）两张表的读取与用户记录写入。
// 约定：查不到返回 ErrNotFound；数据库错误（含逐行扫描失败）原样返回，由调用方决定怎样回应。
// 删除函数仍在 userdata.go。

// NewUserRecord 保存一条用户测算记录所需字段；Sizhu/TiaowenNos/ResultJSON 是已序列化的 JSON 文本。
// YuanTang/HuangJi 列是 INTEGER 亲和：可传数字，或传文本（缺省传空串）由 SQLite 按亲和性转换。
type NewUserRecord struct {
	Username, BirthDate, BirthTime, Gender string
	Sizhu, GuaName                         string
	YuanTang, HuangJi                      any
	TiaowenNos, ResultJSON                 string
}

// CreateUserRecord 新增用户测算记录并返回其 id。
func CreateUserRecord(ctx context.Context, r NewUserRecord) (int64, error) {
	res, err := UserDB.ExecContext(ctx, `
		INSERT INTO usercs (username, birth_date, birth_time, gender, sizhu, gua_name, yuan_tang, huang_ji, tiaowen_nos, result_json)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, r.Username, r.BirthDate, r.BirthTime, r.Gender, r.Sizhu, r.GuaName, r.YuanTang, r.HuangJi, r.TiaowenNos, r.ResultJSON)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// NewGuestRecord 保存一条游客测算记录所需字段（IPHash 是客户端 IP 的截断哈希，不存原始 IP）。
type NewGuestRecord struct {
	SessionID, BirthDate, BirthTime, Gender string
	Sizhu, GuaName                          string
	YuanTang, HuangJi                       any
	TiaowenNos, ResultJSON, IPHash          string
}

// CreateGuestRecord 新增游客测算记录。
func CreateGuestRecord(ctx context.Context, r NewGuestRecord) error {
	_, err := UserDB.ExecContext(ctx, `
		INSERT INTO othercs (session_id, birth_date, birth_time, gender, sizhu, gua_name, yuan_tang, huang_ji, tiaowen_nos, result_json, ip_hash)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, r.SessionID, r.BirthDate, r.BirthTime, r.Gender, r.Sizhu, r.GuaName, r.YuanTang, r.HuangJi, r.TiaowenNos, r.ResultJSON, r.IPHash)
	return err
}

// NewCalibrationRecord 考刻记录。CreatedAt 由调用方给出（表上 created_at 无默认值）。
type NewCalibrationRecord struct {
	UserID, PreciseTime, CreatedAt string
	AdjustValue, Confidence        float64
}

// CreateCalibrationRecord 新增考刻记录。
func CreateCalibrationRecord(ctx context.Context, r NewCalibrationRecord) error {
	_, err := UserDB.ExecContext(ctx, `
		INSERT INTO calibration_records (user_id, precise_time, adjust_value, confidence, created_at)
		VALUES (?, ?, ?, ?, ?)
	`, r.UserID, r.PreciseTime, r.AdjustValue, r.Confidence, r.CreatedAt)
	return err
}

// MyRecordItem 用户本人的记录列表项（不含 result_json，tiaowen_nos 保持原文）。
type MyRecordItem struct {
	ID         int64  `json:"id"`
	BirthDate  string `json:"birth_date"`
	BirthTime  string `json:"birth_time"`
	Gender     string `json:"gender"`
	Sizhu      string `json:"sizhu"`
	GuaName    string `json:"gua_name"`
	YuanTang   any    `json:"yuan_tang"`
	HuangJi    any    `json:"huang_ji"`
	TiaowenNos string `json:"tiaowen_nos"`
	CreatedAt  string `json:"created_at"`
}

// ListMyRecords 取某用户名下的记录（按创建时间倒序）与总数。
func ListMyRecords(ctx context.Context, username string, limit, offset int) ([]MyRecordItem, int, error) {
	rows, err := UserDB.QueryContext(ctx, `
		SELECT id, birth_date, birth_time, gender, COALESCE(sizhu, ''), COALESCE(gua_name, ''),
		       COALESCE(yuan_tang, 0), COALESCE(huang_ji, 0), COALESCE(tiaowen_nos, '[]'), COALESCE(created_at, '')
		FROM usercs
		WHERE username = ?
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`, username, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := []MyRecordItem{}
	for rows.Next() {
		var it MyRecordItem
		if err := rows.Scan(&it.ID, &it.BirthDate, &it.BirthTime, &it.Gender, &it.Sizhu, &it.GuaName, &it.YuanTang, &it.HuangJi, &it.TiaowenNos, &it.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("读取记录失败: %w", err)
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	var count int
	if err := UserDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM usercs WHERE username = ?`, username).Scan(&count); err != nil {
		return nil, 0, err
	}
	return items, count, nil
}

// UserRecordDetail 单条用户记录的原始字段（JSON 列保持文本，由调用方按需解析）。
type UserRecordDetail struct {
	ID                                                int64
	Username, BirthDate, BirthTime, Gender            string
	Sizhu, GuaName, TiaowenNos, ResultJSON, CreatedAt string
	YuanTang, HuangJi                                 any
}

// GetMyRecord 按 id 取某用户名下的一条记录；不属于该用户或不存在都返回 ErrNotFound。
func GetMyRecord(ctx context.Context, username string, id int64) (*UserRecordDetail, error) {
	var d UserRecordDetail
	err := UserDB.QueryRowContext(ctx, `
		SELECT id, username, birth_date, birth_time, gender, COALESCE(sizhu, ''), COALESCE(gua_name, ''),
		       yuan_tang, huang_ji, COALESCE(tiaowen_nos, '[]'), COALESCE(result_json, '{}'), COALESCE(created_at, '')
		FROM usercs
		WHERE id = ? AND username = ?
	`, id, username).Scan(&d.ID, &d.Username, &d.BirthDate, &d.BirthTime, &d.Gender, &d.Sizhu, &d.GuaName,
		&d.YuanTang, &d.HuangJi, &d.TiaowenNos, &d.ResultJSON, &d.CreatedAt)
	if err != nil {
		return nil, mapNotFound(err)
	}
	return &d, nil
}

// ListAllUserRecords 管理端：全部用户记录（按创建时间倒序）与总数。JSON 列解析失败时对应字段留空。
func ListAllUserRecords(ctx context.Context, limit, offset int) ([]UserRecordItem, int, error) {
	rows, err := UserDB.QueryContext(ctx, `
		SELECT id, username, birth_date, birth_time, gender, COALESCE(sizhu, ''),
		       COALESCE(gua_name, ''), COALESCE(yuan_tang, 0), COALESCE(huang_ji, 0),
		       COALESCE(tiaowen_nos, '[]'), COALESCE(result_json, '{}'), COALESCE(created_at, '')
		FROM usercs ORDER BY created_at DESC LIMIT ? OFFSET ?
	`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := []UserRecordItem{}
	for rows.Next() {
		var it UserRecordItem
		var rawNos, rawJSON string
		if err := rows.Scan(&it.ID, &it.Username, &it.BirthDate, &it.BirthTime, &it.Gender, &it.Sizhu, &it.GuaName, &it.YuanTang, &it.HuangJi, &rawNos, &rawJSON, &it.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("读取记录失败: %w", err)
		}
		_ = json.Unmarshal([]byte(rawNos), &it.TiaowenNos)
		_ = json.Unmarshal([]byte(rawJSON), &it.ResultJson)
		list = append(list, it)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	var count int
	if err := UserDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM usercs`).Scan(&count); err != nil {
		return nil, 0, err
	}
	return list, count, nil
}

// ListAllGuestRecords 管理端：全部游客记录（按创建时间倒序）与总数。
func ListAllGuestRecords(ctx context.Context, limit, offset int) ([]GuestRecordItem, int, error) {
	rows, err := UserDB.QueryContext(ctx, `
		SELECT id, session_id, birth_date, birth_time, gender, COALESCE(sizhu, ''),
		       COALESCE(gua_name, ''), COALESCE(yuan_tang, 0), COALESCE(huang_ji, 0),
		       COALESCE(result_json, '{}'), COALESCE(created_at, '')
		FROM othercs ORDER BY created_at DESC LIMIT ? OFFSET ?
	`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := []GuestRecordItem{}
	for rows.Next() {
		var it GuestRecordItem
		var rawJSON string
		if err := rows.Scan(&it.ID, &it.SessionID, &it.BirthDate, &it.BirthTime, &it.Gender, &it.Sizhu, &it.GuaName, &it.YuanTang, &it.HuangJi, &rawJSON, &it.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("读取记录失败: %w", err)
		}
		_ = json.Unmarshal([]byte(rawJSON), &it.ResultJson)
		list = append(list, it)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	var count int
	if err := UserDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM othercs`).Scan(&count); err != nil {
		return nil, 0, err
	}
	return list, count, nil
}
