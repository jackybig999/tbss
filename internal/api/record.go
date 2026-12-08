package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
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

	id, err := storage.CreateUserRecord(c.Request.Context(), storage.NewUserRecord{
		Username: claims.Username, BirthDate: req.BirthDate, BirthTime: req.BirthTime, Gender: req.Gender,
		Sizhu: string(sizhuStr), GuaName: req.GuaName, YuanTang: anyToText(req.YuanTang), HuangJi: anyToText(req.HuangJi),
		TiaowenNos: string(twStr), ResultJSON: string(resStr),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "保存记录失败: " + err.Error()})
		return
	}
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

	items, count, err := storage.ListMyRecords(c.Request.Context(), claims.Username, limit, offset)
	if err != nil {
		log.Printf("[RECORD] 查询用户记录失败: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "查询失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "count": count, "data": items})
}

func HandleUserRecordById(c *gin.Context) {
	claimsVal, exists := c.Get("claims")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "未登录"})
		return
	}
	claims := claimsVal.(*storage.CustomClaims)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "error": "记录不存在"})
		return
	}
	rec, err := storage.GetMyRecord(c.Request.Context(), claims.Username, id)
	if errors.Is(err, storage.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "error": "记录不存在"})
		return
	}
	if err != nil {
		log.Printf("[RECORD] 读取记录 %d 失败: %v", id, err)
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "查询失败"})
		return
	}

	var resMap map[string]any
	_ = json.Unmarshal([]byte(rec.ResultJSON), &resMap)
	var twList []any
	_ = json.Unmarshal([]byte(rec.TiaowenNos), &twList)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"id":          rec.ID,
			"username":    rec.Username,
			"birth_date":  rec.BirthDate,
			"birth_time":  rec.BirthTime,
			"gender":      rec.Gender,
			"sizhu":       rec.Sizhu,
			"gua_name":    rec.GuaName,
			"yuan_tang":   rec.YuanTang,
			"huang_ji":    rec.HuangJi,
			"tiaowen_nos": twList,
			"result_json": resMap,
			"created_at":  rec.CreatedAt,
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

	list, count, err := storage.ListAllUserRecords(c.Request.Context(), limit, offset)
	if err != nil {
		// 既有契约：管理端查询失败时回空列表（200）；至少把原因写进日志。
		log.Printf("[RECORD] 管理端查询用户记录失败: %v", err)
		c.JSON(http.StatusOK, gin.H{"success": true, "count": 0, "data": []any{}})
		return
	}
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

	list, count, err := storage.ListAllGuestRecords(c.Request.Context(), limit, offset)
	if err != nil {
		log.Printf("[RECORD] 管理端查询游客记录失败: %v", err)
		c.JSON(http.StatusOK, gin.H{"success": true, "count": 0, "data": []any{}})
		return
	}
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
