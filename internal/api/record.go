package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"tbgo/internal/storage"
	"time"

	"github.com/gin-gonic/gin"
)

// maxRecordsPageSize 是“我的记录”单页上限，防止一次拉取整表。
const maxRecordsPageSize = 200

// validateUserRecord 在信任边界拒绝空记录：出生日期必须是真实存在的公历日期，
// 出生时间可空，非空须为 HH:MM，性别必须是 男 或 女，四柱不能为空。
func validateUserRecord(birthDate, birthTime, gender string, sizhu any) error {
	if _, err := time.Parse("2006-01-02", birthDate); err != nil {
		return fmt.Errorf("出生日期无效，应为 YYYY-MM-DD")
	}
	if birthTime != "" {
		if _, err := time.Parse("15:04", birthTime); err != nil {
			return fmt.Errorf("出生时间无效，应为 HH:MM")
		}
	}
	if gender != "男" && gender != "女" {
		return fmt.Errorf("性别必须是 男 或 女")
	}
	if sizhu == nil {
		return fmt.Errorf("缺少四柱")
	}
	return nil
}

// anyToText 把可选的数字/字符串字段转成文本；缺失（nil）存空串，避免写入 "<nil>"。
func anyToText(v any) string {
	if v == nil {
		return ""
	}
	return fmt.Sprint(v)
}

func HandleUserRecordPost(c *gin.Context) {
	claimsVal, exists := c.Get("claims")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "未登录"})
		return
	}
	claims := claimsVal.(*storage.CustomClaims)
	if claims.Type != "user" && claims.Type != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"success": false, "error": "仅限有效用户"})
		return
	}

	var req struct {
		BirthDate   string `json:"birth_date"`
		BirthTime   string `json:"birth_time"`
		Gender      string `json:"gender"`
		Sizhu       any    `json:"sizhu"`
		GuaName     string `json:"gua_name"`
		YuanTang    any    `json:"yuan_tang"`
		HuangJi     any    `json:"huang_ji"`
		ResultJson  any    `json:"result_json"`
		TiaowenRefs any    `json:"tiaowen_refs"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		if respondRequestBodyTooLarge(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "参数错误"})
		return
	}

	if err := validateUserRecord(req.BirthDate, req.BirthTime, req.Gender, req.Sizhu); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	sizhuStr, _ := json.Marshal(req.Sizhu)
	resStr, _ := json.Marshal(req.ResultJson)
	twStr, _ := json.Marshal(req.TiaowenRefs)

	res, err := storage.UserDB.Exec(`
		INSERT INTO usercs (username, birth_date, birth_time, gender, sizhu, gua_name, yuan_tang, huang_ji, tiaowen_nos, result_json)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, claims.Username, req.BirthDate, req.BirthTime, req.Gender, string(sizhuStr), req.GuaName, anyToText(req.YuanTang), anyToText(req.HuangJi), string(twStr), string(resStr))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "保存记录失败: " + err.Error()})
		return
	}
	id, _ := res.LastInsertId()
	c.JSON(http.StatusOK, gin.H{"success": true, "data": gin.H{"record_id": id}})
}

func HandleUserRecordsGet(c *gin.Context) {
	claimsVal, exists := c.Get("claims")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "未登录"})
		return
	}
	claims := claimsVal.(*storage.CustomClaims)

	limit := 50
	if l, err := strconv.Atoi(c.Query("limit")); err == nil && l > 0 {
		limit = min(l, maxRecordsPageSize)
	}
	offset := 0
	if o, err := strconv.Atoi(c.Query("offset")); err == nil && o >= 0 {
		offset = o
	}

	rows, err := storage.UserDB.Query(`
		SELECT id, birth_date, birth_time, gender, COALESCE(sizhu, ''), COALESCE(gua_name, ''),
		       COALESCE(yuan_tang, 0), COALESCE(huang_ji, 0), COALESCE(tiaowen_nos, '[]'), COALESCE(created_at, '')
		FROM usercs
		WHERE username = ?
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`, claims.Username, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "查询失败"})
		return
	}
	defer rows.Close()

	type RecordItem struct {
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
	var items []RecordItem
	for rows.Next() {
		var it RecordItem
		if err := rows.Scan(&it.ID, &it.BirthDate, &it.BirthTime, &it.Gender, &it.Sizhu, &it.GuaName, &it.YuanTang, &it.HuangJi, &it.TiaowenNos, &it.CreatedAt); err == nil {
			items = append(items, it)
		}
	}
	if items == nil {
		items = []RecordItem{}
	}

	var count int
	_ = storage.UserDB.QueryRow("SELECT COUNT(*) FROM usercs WHERE username = ?", claims.Username).Scan(&count)
	c.JSON(http.StatusOK, gin.H{"success": true, "count": count, "data": items})
}

func HandleUserRecordById(c *gin.Context) {
	claimsVal, exists := c.Get("claims")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "未登录"})
		return
	}
	claims := claimsVal.(*storage.CustomClaims)
	idStr := c.Param("id")

	var id int64
	var username, birthDate, birthTime, gender, sizhu, guaName, createdAt string
	var yuanTang, huangJi any
	var tiaowenNos, resultJson string

	err := storage.UserDB.QueryRow(`
		SELECT id, username, birth_date, birth_time, gender, COALESCE(sizhu, ''), COALESCE(gua_name, ''),
		       yuan_tang, huang_ji, COALESCE(tiaowen_nos, '[]'), COALESCE(result_json, '{}'), COALESCE(created_at, '')
		FROM usercs
		WHERE id = ? AND username = ?
	`, idStr, claims.Username).Scan(&id, &username, &birthDate, &birthTime, &gender, &sizhu, &guaName, &yuanTang, &huangJi, &tiaowenNos, &resultJson, &createdAt)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "error": "记录不存在"})
		return
	}

	var resMap map[string]any
	_ = json.Unmarshal([]byte(resultJson), &resMap)
	var twList []any
	_ = json.Unmarshal([]byte(tiaowenNos), &twList)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"id":          id,
			"username":    username,
			"birth_date":  birthDate,
			"birth_time":  birthTime,
			"gender":      gender,
			"sizhu":       sizhu,
			"gua_name":    guaName,
			"yuan_tang":   yuanTang,
			"huang_ji":    huangJi,
			"tiaowen_nos": twList,
			"result_json": resMap,
			"created_at":  createdAt,
		},
	})
}

// HandleAdminUserRecords 管理后台用户测算记录
func HandleAdminUserRecords(c *gin.Context) {
	limit := 50
	if l, err := strconv.Atoi(c.Query("limit")); err == nil && l > 0 {
		limit = min(l, adminSQLMaxRows)
	}
	offset := 0
	if o, err := strconv.Atoi(c.Query("offset")); err == nil && o >= 0 {
		offset = o
	}

	rows, err := storage.UserDB.Query(`
		SELECT id, username, birth_date, birth_time, gender, COALESCE(sizhu, ''),
		       COALESCE(gua_name, ''), COALESCE(yuan_tang, 0), COALESCE(huang_ji, 0),
		       COALESCE(tiaowen_nos, '[]'), COALESCE(result_json, '{}'), COALESCE(created_at, '')
		FROM usercs ORDER BY created_at DESC LIMIT ? OFFSET ?
	`, limit, offset)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"success": true, "count": 0, "data": []any{}})
		return
	}
	defer rows.Close()

	type RecItem struct {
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
	var list []RecItem
	for rows.Next() {
		var it RecItem
		var rawNos, rawJson string
		if err := rows.Scan(&it.ID, &it.Username, &it.BirthDate, &it.BirthTime, &it.Gender, &it.Sizhu, &it.GuaName, &it.YuanTang, &it.HuangJi, &rawNos, &rawJson, &it.CreatedAt); err == nil {
			_ = json.Unmarshal([]byte(rawNos), &it.TiaowenNos)
			_ = json.Unmarshal([]byte(rawJson), &it.ResultJson)
			list = append(list, it)
		}
	}
	if list == nil {
		list = []RecItem{}
	}
	var count int
	_ = storage.UserDB.QueryRow("SELECT COUNT(*) FROM usercs").Scan(&count)
	c.JSON(http.StatusOK, gin.H{"success": true, "count": count, "data": list})
}

// HandleAdminGuestRecords 游客测算记录
func HandleAdminGuestRecords(c *gin.Context) {
	limit := 50
	if l, err := strconv.Atoi(c.Query("limit")); err == nil && l > 0 {
		limit = min(l, adminSQLMaxRows)
	}
	offset := 0
	if o, err := strconv.Atoi(c.Query("offset")); err == nil && o >= 0 {
		offset = o
	}

	rows, err := storage.UserDB.Query(`
		SELECT id, session_id, birth_date, birth_time, gender, COALESCE(sizhu, ''),
		       COALESCE(gua_name, ''), COALESCE(yuan_tang, 0), COALESCE(huang_ji, 0),
		       COALESCE(result_json, '{}'), COALESCE(created_at, '')
		FROM othercs ORDER BY created_at DESC LIMIT ? OFFSET ?
	`, limit, offset)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"success": true, "count": 0, "data": []any{}})
		return
	}
	defer rows.Close()

	type GuestRecItem struct {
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
	var list []GuestRecItem
	for rows.Next() {
		var it GuestRecItem
		var rawJson string
		if err := rows.Scan(&it.ID, &it.SessionID, &it.BirthDate, &it.BirthTime, &it.Gender, &it.Sizhu, &it.GuaName, &it.YuanTang, &it.HuangJi, &rawJson, &it.CreatedAt); err == nil {
			_ = json.Unmarshal([]byte(rawJson), &it.ResultJson)
			list = append(list, it)
		}
	}
	if list == nil {
		list = []GuestRecItem{}
	}
	var count int
	_ = storage.UserDB.QueryRow("SELECT COUNT(*) FROM othercs").Scan(&count)
	c.JSON(http.StatusOK, gin.H{"success": true, "count": count, "data": list})
}

func HandleAdminDeleteUserRecord(c *gin.Context) {
	id, ok := parsePathID(c, "记录")
	if !ok {
		return
	}
	if err := storage.DeleteUserRecordById(strconv.FormatInt(id, 10)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "记录已删除"})
}

func HandleAdminDeleteGuestRecord(c *gin.Context) {
	id, ok := parsePathID(c, "记录")
	if !ok {
		return
	}
	if err := storage.DeleteGuestRecordById(strconv.FormatInt(id, 10)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "记录已删除"})
}

type BatchDeleteReq struct {
	IDs []int64 `json:"ids"`
}

func HandleAdminBatchDeleteUserRecords(c *gin.Context) {
	var req BatchDeleteReq
	if err := c.ShouldBindJSON(&req); err != nil {
		if respondRequestBodyTooLarge(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "请选择要删除的用户测算记录"})
		return
	}
	if len(req.IDs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "请选择要删除的用户测算记录"})
		return
	}
	affected, err := storage.BatchDeleteUserRecords(req.IDs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": fmt.Sprintf("已成功批量删除 %d 条记录", affected), "affected": affected})
}

func HandleAdminBatchDeleteGuestRecords(c *gin.Context) {
	var req BatchDeleteReq
	if err := c.ShouldBindJSON(&req); err != nil {
		if respondRequestBodyTooLarge(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "请选择要删除的游客测算记录"})
		return
	}
	if len(req.IDs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "请选择要删除的游客测算记录"})
		return
	}
	affected, err := storage.BatchDeleteGuestRecords(req.IDs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": fmt.Sprintf("已成功批量删除 %d 条记录", affected), "affected": affected})
}
