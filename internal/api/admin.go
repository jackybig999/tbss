package api

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"tbgo/internal/storage"
	"time"

	"github.com/gin-gonic/gin"
)

func selectDb(name string) *sql.DB {
	switch strings.ToLower(name) {
	case "userdata", "user_data", "cs_data", "userdata.db":
		return storage.UserDB
	case "mldata", "tb_data", "ml_data", "mldata.db":
		return storage.TbDB
	default:
		return storage.TbDB
	}
}

var allowedAdminTables = map[string]bool{
	"user": true, "admin": true, "usercs": true, "othercs": true,
	"calibration_records": true, "tb_rule": true, "tb_data": true,
	"zw_rule": true, "zw_data": true, "hjys_rule": true, "ly_rule": true,
	"tiangan": true, "dizhi": true, "dayun_ref": true, "rule_backup": true,
	"schema_version": true, "gua_base": true, "nayin_data": true,
}

func isSafeIdent(s string) bool {
	if len(s) == 0 || len(s) > 64 {
		return false
	}
	for _, c := range s {
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_') {
			return false
		}
	}
	return true
}

func isValidAdminTable(t string) bool {
	if !isSafeIdent(t) {
		return false
	}
	return allowedAdminTables[strings.ToLower(t)]
}

var tableNotes = map[string]string{
	"tb_rule":             "铁板神数40条核心排演规则",
	"tb_data":             "铁板神数12000条条文库",
	"zw_rule":             "紫微斗数排盘规则",
	"zw_data":             "紫微斗数断文库",
	"ly_rule":             "六爻命理规则",
	"gua_base":            "六十四卦基础元数据",
	"nayin_data":          "六十甲子纳音配数",
	"tiangan":             "十天干阴阳五行配数",
	"dizhi":               "十二地支阴阳五行配数",
	"dayun_ref":           "张椿来大运参考数据",
	"user":                "系统注册用户账户表",
	"admin":               "管理员账户与权限表",
	"usercs":              "注册用户测算归档记录",
	"othercs":             "游客测算归档记录",
	"calibration_records": "坤集考刻定分校准日志",
	"rule_backup":         "历史规则备份记录",
	"schema_version":      "数据库版本与结构迁移",
	"hjys_rule":           "皇极易数元会运世规则",
}

func getDbTablesList(db *sql.DB) []gin.H {
	rows, err := db.Query("SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name")
	if err != nil {
		return []gin.H{}
	}
	defer rows.Close()
	var res []gin.H
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err == nil {
			note := tableNotes[n]
			if note == "" {
				note = "数据表"
			}
			res = append(res, gin.H{"name": n, "note": note})
		}
	}
	return res
}

func HandleAdminStats(c *gin.Context) {
	var users, admins, userRecords, guestRecords, tbRules, tbArticles, zwRules, zwData, todayUser, todayGuest int

	_ = storage.UserDB.QueryRow("SELECT COUNT(*) FROM user").Scan(&users)
	_ = storage.UserDB.QueryRow("SELECT COUNT(*) FROM admin").Scan(&admins)
	_ = storage.UserDB.QueryRow("SELECT COUNT(*) FROM usercs").Scan(&userRecords)
	_ = storage.UserDB.QueryRow("SELECT COUNT(*) FROM othercs").Scan(&guestRecords)

	_ = storage.TbDB.QueryRow("SELECT COUNT(*) FROM tb_rule").Scan(&tbRules)
	_ = storage.TbDB.QueryRow("SELECT COUNT(*) FROM tb_data").Scan(&tbArticles)
	_ = storage.TbDB.QueryRow("SELECT COUNT(*) FROM zw_rule").Scan(&zwRules)
	_ = storage.TbDB.QueryRow("SELECT COUNT(*) FROM zw_data").Scan(&zwData)

	today := time.Now().Format("2006-01-02")
	_ = storage.UserDB.QueryRow("SELECT COUNT(*) FROM usercs WHERE date(created_at) = ?", today).Scan(&todayUser)
	_ = storage.UserDB.QueryRow("SELECT COUNT(*) FROM othercs WHERE date(created_at) = ?", today).Scan(&todayGuest)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"users":         users,
			"admins":        admins,
			"user_records":  userRecords,
			"guest_records": guestRecords,
			"today_user":    todayUser,
			"today_guest":   todayGuest,
			"tb_rules":      tbRules,
			"tb_articles":   tbArticles,
			"zw_rules":      zwRules,
			"zw_data":       zwData,
		},
	})
}

func HandleAdminSystemArch(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"framework": gin.H{
				"name":  "铁版神数预测系统 (Go 纯血高性能版)",
				"entry": "main.go",
				"port":  3456,
				"middleware": []gin.H{
					{"name": "CORSMiddleware", "note": "跨域请求中间件"},
					{"name": "GzipMiddleware", "note": "极致带宽透明压缩中间件"},
					{"name": "AuthMiddleware", "note": "双端严格隔离 JWT 认证中间件"},
				},
				"routes": []gin.H{
					{"file": "api/calc.go", "note": "排盘测算/坤集/条文/考刻路由"},
					{"file": "api/admin.go", "note": "中台管理/规则/条文/数据库浏览器"},
					{"file": "api/record.go", "note": "单条与批量删除及归档记录"},
					{"file": "api/auth.go", "note": "双端隔离认证与用户档案"},
				},
				"services": []gin.H{
					{"file": "engine/bazi.go", "note": "四柱排盘/节气/纳音/干支配数"},
					{"file": "engine/gua.go", "note": "以数起卦/元堂动爻/天旋地转/内外互卦/世应"},
					{"file": "engine/jiaze.go", "note": "八卦加则附录P 5838核心断言自检"},
					{"file": "engine/kunji.go", "note": "坤集十七表初刻定分与六亲锁刻"},
					{"file": "engine/dayun.go", "note": "阳九阴六值运卦/张椿来大运流年"},
					{"file": "engine/huangji.go", "note": "皇极易数元会运世独立系统"},
					{"file": "engine/kaoke.go", "note": "张椿来八刻十五分考刻演算法式"},
					{"file": "engine/liunian14.go", "note": "十四表流年纯Go零Python引擎"},
					{"file": "engine/engine.go", "note": "全算法装配总门面 CalculateFull"},
				},
			},
			"databases": []gin.H{
				{
					"name":   "userdata.db",
					"note":   "用户与管理员及测算记录数据库",
					"tables": getDbTablesList(storage.UserDB),
				},
				{
					"name":   "mldata.db",
					"note":   "铁板神数与命理规则条文核心数据库",
					"tables": getDbTablesList(storage.TbDB),
				},
			},
		},
	})
}

func HandleAdminUsers(c *gin.Context) {
	limit := 50
	if l, err := strconv.Atoi(c.Query("limit")); err == nil && l > 0 {
		limit = min(l, adminSQLMaxRows)
	}
	offset := 0
	if o, err := strconv.Atoi(c.Query("offset")); err == nil && o >= 0 {
		offset = o
	}

	rows, err := storage.UserDB.Query(`
		SELECT id, username, COALESCE(birth_date, ''), COALESCE(gender, ''),
		       COALESCE(real_name, ''), COALESCE(email, ''), COALESCE(phone, ''), COALESCE(created_at, '')
		FROM user ORDER BY created_at DESC LIMIT ? OFFSET ?
	`, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	defer rows.Close()

	var list []storage.UserItem
	for rows.Next() {
		var it storage.UserItem
		if err := rows.Scan(&it.ID, &it.Username, &it.BirthDate, &it.Gender, &it.RealName, &it.Email, &it.Phone, &it.CreatedAt); err == nil {
			list = append(list, it)
		}
	}
	if list == nil {
		list = []storage.UserItem{}
	}
	var count int
	_ = storage.UserDB.QueryRow("SELECT COUNT(*) FROM user").Scan(&count)
	c.JSON(http.StatusOK, gin.H{"success": true, "count": count, "data": list})
}

func HandleAdminDeleteUser(c *gin.Context) {
	id, ok := parsePathID(c, "用户")
	if !ok {
		return
	}
	if err := storage.DeleteUserById(strconv.FormatInt(id, 10)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "用户及其关联档案已删除"})
}

func HandleAdminAdminsList(c *gin.Context) {
	rows, err := storage.UserDB.Query(`
		SELECT id, username, role, COALESCE(email, ''), COALESCE(phone, ''), COALESCE(permissions, '[]'), is_active, COALESCE(created_at, '')
		FROM admin ORDER BY created_at DESC
	`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	defer rows.Close()

	type AdminItem struct {
		ID          int64  `json:"id"`
		Username    string `json:"username"`
		Role        string `json:"role"`
		Email       string `json:"email"`
		Phone       string `json:"phone"`
		Permissions any    `json:"permissions"`
		IsActive    int    `json:"is_active"`
		CreatedAt   string `json:"created_at"`
	}
	var list []AdminItem
	for rows.Next() {
		var it AdminItem
		var rawPerm string
		if err := rows.Scan(&it.ID, &it.Username, &it.Role, &it.Email, &it.Phone, &rawPerm, &it.IsActive, &it.CreatedAt); err == nil {
			var permSlice []string
			if err := json.Unmarshal([]byte(rawPerm), &permSlice); err == nil {
				it.Permissions = permSlice
			} else {
				it.Permissions = []string{}
			}
			list = append(list, it)
		}
	}
	if list == nil {
		list = []AdminItem{}
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "count": len(list), "data": list})
}

func HandleAdminCreateAdmin(c *gin.Context) {
	var req struct {
		Username    string   `json:"username"`
		Password    string   `json:"password"`
		Email       string   `json:"email"`
		Phone       string   `json:"phone"`
		Role        string   `json:"role"`
		Permissions []string `json:"permissions"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		if respondRequestBodyTooLarge(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "参数错误"})
		return
	}
	if len(req.Username) < 5 || len(req.Password) < 6 || req.Email == "" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "用户名、密码或邮箱格式不符"})
		return
	}
	if req.Role == "" {
		req.Role = "level3"
	}
	if !adminRoles[req.Role] {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "无效的角色，可选：super、manager、level1、level2、level3"})
		return
	}
	hash, err := storage.HashPassword(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "密码处理失败"})
		return
	}
	permStr, _ := json.Marshal(req.Permissions)
	res, err := storage.UserDB.Exec(`
		INSERT INTO admin (username, password_hash, email, phone, role, permissions)
		VALUES (?, ?, ?, ?, ?, ?)
	`, req.Username, hash, req.Email, req.Phone, req.Role, string(permStr))
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"success": false, "error": "创建失败: " + err.Error()})
		return
	}
	id, _ := res.LastInsertId()
	c.JSON(http.StatusOK, gin.H{"success": true, "data": gin.H{"id": id}})
}

// parsePathID 把路径里的 :id 严格解析为规范的正整数；失败直接回 400。
// SQLite 对整数列做亲和性比较，'01'、'1.0'、'1e0'、' 1' 都会等于 1，所以必须先解析、
// 再比较、再查询，不能把原始字符串直接带进 SQL 或受保护行的判断。
func parsePathID(c *gin.Context, what string) (int64, bool) {
	raw := c.Param("id")
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 || strconv.FormatInt(id, 10) != raw {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "无效的" + what + " ID"})
		return 0, false
	}
	return id, true
}

func parseAdminID(c *gin.Context) (int64, bool) { return parsePathID(c, "管理员") }

func HandleAdminUpdateRole(c *gin.Context) {
	id, ok := parseAdminID(c)
	if !ok {
		return
	}
	if id == 1 {
		c.JSON(http.StatusForbidden, gin.H{"success": false, "error": "不能修改默认超级管理员角色"})
		return
	}
	var req struct {
		Role string `json:"role"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		if respondRequestBodyTooLarge(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "无效的角色"})
		return
	}
	if !adminRoles[req.Role] {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "无效的角色，可选：super、manager、level1、level2、level3"})
		return
	}
	if id == currentAdminID(c) {
		c.JSON(http.StatusForbidden, gin.H{"success": false, "error": "不能修改自己的角色"})
		return
	}
	_, err := storage.UserDB.Exec("UPDATE admin SET role = ? WHERE id = ?", req.Role, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "角色已更新"})
}

func HandleAdminDeleteAdmin(c *gin.Context) {
	id, ok := parseAdminID(c)
	if !ok {
		return
	}
	if id == 1 {
		c.JSON(http.StatusForbidden, gin.H{"success": false, "error": "不能删除默认超级管理员"})
		return
	}
	if id == currentAdminID(c) {
		c.JSON(http.StatusForbidden, gin.H{"success": false, "error": "不能删除自己"})
		return
	}
	_, err := storage.UserDB.Exec("DELETE FROM admin WHERE id = ?", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "管理员已删除"})
}

func HandleAdminTbRules(c *gin.Context) {
	rows, err := storage.TbDB.Query(`
		SELECT id, category, COALESCE(subcategory, ''), rule_key, COALESCE(description, ''), priority, COALESCE(created_at, '')
		FROM tb_rule ORDER BY priority ASC, id ASC
	`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	defer rows.Close()

	type RuleItem struct {
		ID          int    `json:"id"`
		Category    string `json:"category"`
		Subcategory string `json:"subcategory"`
		RuleKey     string `json:"rule_key"`
		Description string `json:"description"`
		Priority    int    `json:"priority"`
		CreatedAt   string `json:"created_at"`
	}
	var list []RuleItem
	for rows.Next() {
		var it RuleItem
		if err := rows.Scan(&it.ID, &it.Category, &it.Subcategory, &it.RuleKey, &it.Description, &it.Priority, &it.CreatedAt); err == nil {
			list = append(list, it)
		}
	}
	if list == nil {
		list = []RuleItem{}
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "count": len(list), "data": list})
}

func HandleAdminTbArticles(c *gin.Context) {
	limit := 50
	if l, err := strconv.Atoi(c.Query("limit")); err == nil && l > 0 {
		limit = min(l, adminSQLMaxRows)
	}
	offset := 0
	if o, err := strconv.Atoi(c.Query("offset")); err == nil && o >= 0 {
		offset = o
	}
	category := c.Query("category")

	query := `SELECT id, category, tiaowen_no, COALESCE(original_text, ''), COALESCE(age_info, ''),
	                 COALESCE(baihua, ''), COALESCE(explanation, ''), COALESCE(aspects, ''),
	                 COALESCE(fortune_level, ''), COALESCE(fortune_desc, ''), COALESCE(content_plain, ''),
	                 is_active, COALESCE(created_at, '')
	          FROM tb_data`
	var args []any
	if category != "" {
		query += " WHERE category = ?"
		args = append(args, category)
	}
	query += " ORDER BY tiaowen_no ASC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)

	rows, err := storage.TbDB.Query(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	defer rows.Close()

	type ArtItem struct {
		ID           int    `json:"id"`
		Category     string `json:"category"`
		TiaowenNo    int    `json:"tiaowen_no"`
		OriginalText string `json:"original_text"`
		AgeInfo      string `json:"age_info"`
		Baihua       string `json:"baihua"`
		Explanation  string `json:"explanation"`
		Aspects      string `json:"aspects"`
		FortuneLevel string `json:"fortune_level"`
		FortuneDesc  string `json:"fortune_desc"`
		Content      string `json:"content"`
		IsActive     int    `json:"is_active"`
		CreatedAt    string `json:"created_at"`
	}
	var list []ArtItem
	for rows.Next() {
		var it ArtItem
		var plain string
		if err := rows.Scan(&it.ID, &it.Category, &it.TiaowenNo, &it.OriginalText, &it.AgeInfo, &it.Baihua, &it.Explanation, &it.Aspects, &it.FortuneLevel, &it.FortuneDesc, &plain, &it.IsActive, &it.CreatedAt); err == nil {
			if plain != "" {
				it.Content = plain
			} else {
				it.Content = it.OriginalText
			}
			list = append(list, it)
		}
	}
	if list == nil {
		list = []ArtItem{}
	}

	countQuery := "SELECT COUNT(*) FROM tb_data"
	var countArgs []any
	if category != "" {
		countQuery += " WHERE category = ?"
		countArgs = append(countArgs, category)
	}
	var total int
	_ = storage.TbDB.QueryRow(countQuery, countArgs...).Scan(&total)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"count":   len(list),
		"total":   total,
		"data":    list,
	})
}

func HandleAdminZwRules(c *gin.Context) {
	rows, err := storage.TbDB.Query(`
		SELECT id, category, COALESCE(subcategory, ''), rule_key, COALESCE(description, ''), priority, COALESCE(created_at, '')
		FROM zw_rule ORDER BY priority ASC, id ASC
	`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	defer rows.Close()

	type ZwRuleItem struct {
		ID          int    `json:"id"`
		Category    string `json:"category"`
		Subcategory string `json:"subcategory"`
		RuleKey     string `json:"rule_key"`
		Description string `json:"description"`
		Priority    int    `json:"priority"`
		CreatedAt   string `json:"created_at"`
	}
	var list []ZwRuleItem
	for rows.Next() {
		var it ZwRuleItem
		if err := rows.Scan(&it.ID, &it.Category, &it.Subcategory, &it.RuleKey, &it.Description, &it.Priority, &it.CreatedAt); err == nil {
			list = append(list, it)
		}
	}
	if list == nil {
		list = []ZwRuleItem{}
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "count": len(list), "data": list})
}

func HandleAdminZwArticles(c *gin.Context) {
	limit := 50
	if l, err := strconv.Atoi(c.Query("limit")); err == nil && l > 0 {
		limit = min(l, adminSQLMaxRows)
	}
	offset := 0
	if o, err := strconv.Atoi(c.Query("offset")); err == nil && o >= 0 {
		offset = o
	}
	category := c.Query("category")

	query := `SELECT id, category, data_no, COALESCE(content_enc, ''), is_active, COALESCE(created_at, '') FROM zw_data`
	var args []any
	if category != "" {
		query += " WHERE category = ?"
		args = append(args, category)
	}
	query += " ORDER BY data_no ASC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)

	rows, err := storage.TbDB.Query(query, args...)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"success": true, "count": 0, "total": 0, "data": []any{}})
		return
	}
	defer rows.Close()

	type ZwArtItem struct {
		ID        int    `json:"id"`
		Category  string `json:"category"`
		DataNo    int    `json:"data_no"`
		Content   string `json:"content"`
		IsActive  int    `json:"is_active"`
		CreatedAt string `json:"created_at"`
	}
	var list []ZwArtItem
	for rows.Next() {
		var it ZwArtItem
		if err := rows.Scan(&it.ID, &it.Category, &it.DataNo, &it.Content, &it.IsActive, &it.CreatedAt); err == nil {
			list = append(list, it)
		}
	}
	if list == nil {
		list = []ZwArtItem{}
	}

	countQuery := "SELECT COUNT(*) FROM zw_data"
	var countArgs []any
	if category != "" {
		countQuery += " WHERE category = ?"
		countArgs = append(countArgs, category)
	}
	var total int
	_ = storage.TbDB.QueryRow(countQuery, countArgs...).Scan(&total)

	c.JSON(http.StatusOK, gin.H{"success": true, "count": len(list), "total": total, "data": list})
}

func HandleAdminMlRules(c *gin.Context) {
	rows, err := storage.TbDB.Query(`
		SELECT id, category, rule_key, COALESCE(description, ''), priority, COALESCE(created_at, '')
		FROM ly_rule ORDER BY created_at DESC
	`)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"success": true, "count": 0, "data": []any{}})
		return
	}
	defer rows.Close()

	type MlRuleItem struct {
		ID          int    `json:"id"`
		Category    string `json:"category"`
		RuleKey     string `json:"rule_key"`
		Description string `json:"description"`
		Priority    int    `json:"priority"`
		CreatedAt   string `json:"created_at"`
	}
	var list []MlRuleItem
	for rows.Next() {
		var it MlRuleItem
		if err := rows.Scan(&it.ID, &it.Category, &it.RuleKey, &it.Description, &it.Priority, &it.CreatedAt); err == nil {
			list = append(list, it)
		}
	}
	if list == nil {
		list = []MlRuleItem{}
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "count": len(list), "data": list})
}

func HandleAdminCalibrations(c *gin.Context) {
	page := 1
	if p, err := strconv.Atoi(c.Query("page")); err == nil && p > 0 {
		page = p
	}
	limit := 20
	if l, err := strconv.Atoi(c.Query("limit")); err == nil && l > 0 {
		limit = min(l, adminSQLMaxRows)
	}
	offset := (page - 1) * limit

	rows, err := storage.UserDB.Query(`
		SELECT id, COALESCE(user_id, ''), COALESCE(precise_time, '{}'), adjust_value, confidence, COALESCE(created_at, '')
		FROM calibration_records
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`, limit, offset)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"data":    []any{},
			"pagination": gin.H{
				"page":       page,
				"limit":      limit,
				"total":      0,
				"totalPages": 0,
			},
		})
		return
	}
	defer rows.Close()

	type CalibItem struct {
		ID          int64          `json:"id"`
		UserID      string         `json:"user_id"`
		PreciseTime map[string]any `json:"precise_time"`
		AdjustValue float64        `json:"adjust_value"`
		Confidence  float64        `json:"confidence"`
		CreatedAt   string         `json:"created_at"`
	}
	var items []CalibItem
	for rows.Next() {
		var it CalibItem
		var rawTime string
		if err := rows.Scan(&it.ID, &it.UserID, &rawTime, &it.AdjustValue, &it.Confidence, &it.CreatedAt); err == nil {
			_ = json.Unmarshal([]byte(rawTime), &it.PreciseTime)
			items = append(items, it)
		}
	}
	if items == nil {
		items = []CalibItem{}
	}

	var total int
	_ = storage.UserDB.QueryRow("SELECT COUNT(*) FROM calibration_records").Scan(&total)
	totalPages := (total + limit - 1) / limit

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    items,
		"pagination": gin.H{
			"page":       page,
			"limit":      limit,
			"total":      total,
			"totalPages": totalPages,
		},
	})
}

// ============ 数据库浏览器 API ============

func HandleAdminDbList(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": []gin.H{
			{"name": "mldata", "path": filepath.Join("database", "mldata.db")},
			{"name": "userdata", "path": filepath.Join("database", "userdata.db")},
			{"name": "tb_Data", "path": filepath.Join("database", "mldata.db")},
			{"name": "user_data", "path": filepath.Join("database", "userdata.db")},
			{"name": "cs_data", "path": filepath.Join("database", "userdata.db")},
			{"name": "ml_data", "path": filepath.Join("database", "mldata.db")},
		},
	})
}

func HandleAdminDbTables(c *gin.Context) {
	db := selectDb(c.Param("db"))
	rows, err := db.Query("SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	defer rows.Close()

	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err == nil {
			tables = append(tables, name)
		}
	}
	if tables == nil {
		tables = []string{}
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": tables})
}

func HandleAdminDbSchema(c *gin.Context) {
	db := selectDb(c.Param("db"))
	table := c.Param("table")
	if !isValidAdminTable(table) {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "非法或未授权的数据表名"})
		return
	}

	cRows, err := db.Query(fmt.Sprintf("PRAGMA table_info(%s)", table))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	defer cRows.Close()

	type ColInfo struct {
		CID          int     `json:"cid"`
		Name         string  `json:"name"`
		Type         string  `json:"type"`
		NotNull      int     `json:"notnull"`
		DefaultValue *string `json:"dflt_value"`
		PK           int     `json:"pk"`
	}
	var cols []ColInfo
	for cRows.Next() {
		var ci ColInfo
		if err := cRows.Scan(&ci.CID, &ci.Name, &ci.Type, &ci.NotNull, &ci.DefaultValue, &ci.PK); err == nil {
			cols = append(cols, ci)
		}
	}

	iRows, _ := db.Query(fmt.Sprintf("PRAGMA index_list(%s)", table))
	type IdxInfo struct {
		Seq     int    `json:"seq"`
		Name    string `json:"name"`
		Unique  int    `json:"unique"`
		Origin  string `json:"origin"`
		Partial int    `json:"partial"`
	}
	var indices []IdxInfo
	if iRows != nil {
		defer iRows.Close()
		for iRows.Next() {
			var ii IdxInfo
			if err := iRows.Scan(&ii.Seq, &ii.Name, &ii.Unique, &ii.Origin, &ii.Partial); err == nil {
				indices = append(indices, ii)
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"columns": cols,
			"indices": indices,
		},
	})
}

func HandleAdminDbData(c *gin.Context) {
	db := selectDb(c.Param("db"))
	table := c.Param("table")
	if !isValidAdminTable(table) {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "非法或未授权的数据表名"})
		return
	}
	limit := 50
	if l, err := strconv.Atoi(c.Query("limit")); err == nil && l > 0 {
		limit = min(l, adminSQLMaxRows)
	}
	offset := 0
	if o, err := strconv.Atoi(c.Query("offset")); err == nil && o >= 0 {
		offset = o
	}

	cRows, err := db.Query(fmt.Sprintf("PRAGMA table_info(%s)", table))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	defer cRows.Close()

	var colNames []string
	for cRows.Next() {
		var cid, notnull, pk int
		var name, tp string
		var dflt *string
		if err := cRows.Scan(&cid, &name, &tp, &notnull, &dflt, &pk); err == nil {
			colNames = append(colNames, name)
		}
	}

	var count int
	_ = db.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM %s", table)).Scan(&count)

	rows, err := db.Query(fmt.Sprintf("SELECT * FROM %s LIMIT %d OFFSET %d", table, limit, offset))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	defer rows.Close()

	var result []map[string]any
	for rows.Next() {
		cols := make([]any, len(colNames))
		colPointers := make([]any, len(colNames))
		for i := range cols {
			colPointers[i] = &cols[i]
		}
		if err := rows.Scan(colPointers...); err == nil {
			rowMap := make(map[string]any)
			for i, colName := range colNames {
				val := cols[i]
				if b, ok := val.([]byte); ok {
					rowMap[colName] = string(b)
				} else {
					rowMap[colName] = val
				}
			}
			maskSensitiveRow(rowMap)
			result = append(result, rowMap)
		}
	}
	if result == nil {
		result = []map[string]any{}
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"count":   count,
		"limit":   limit,
		"offset":  offset,
		"columns": colNames,
		"data":    result,
	})
}

func HandleAdminDbSql(c *gin.Context) {
	db, ok := consoleDB(c.Param("db"))
	if !ok {
		c.JSON(http.StatusForbidden, gin.H{"success": false, "error": "SQL 控制台只开放规则库（mldata）；用户库请用表浏览或专用管理页"})
		return
	}
	if ruleDBHasAccountTables(c.Request.Context(), db) {
		c.JSON(http.StatusForbidden, gin.H{"success": false, "error": "规则库中发现账号表，SQL 控制台已停用"})
		return
	}
	var req struct {
		Sql string `json:"sql"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		if respondRequestBodyTooLarge(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "缺少 SQL 语句"})
		return
	}
	query, err := checkAdminReadOnlySQL(req.Sql)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"success": false, "error": err.Error()})
		return
	}

	start := time.Now()
	result, truncated, err := runAdminReadOnlyQuery(c.Request.Context(), db, query)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":    true,
		"count":      len(result),
		"truncated":  truncated, // true 表示结果超过 adminSQLMaxRows 行被截断
		"elapsed_ms": time.Since(start).Milliseconds(),
		"data":       result,
	})
}

// denyGenericWrite 禁止用通用库编辑器改写管理员账号表：该表的增删改角色、改密、停用
// 都必须走 /admin/admins* 的专用接口，那里有“默认超管 / 自己不可动”等守卫，通用编辑器会绕开它们。
func denyGenericWrite(c *gin.Context, table string) bool {
	if strings.EqualFold(table, "admin") {
		c.JSON(http.StatusForbidden, gin.H{"success": false, "error": "管理员账号表不能用通用编辑器改写，请使用管理员管理接口"})
		return true
	}
	return false
}

func HandleAdminDbUpdate(c *gin.Context) {
	db := selectDb(c.Param("db"))
	table := c.Param("table")

	if !isValidAdminTable(table) {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "非法或未授权的数据表名"})
		return
	}
	if denyGenericWrite(c, table) {
		return
	}
	idInt, ok := parsePathID(c, "记录")
	if !ok {
		return
	}

	var updates map[string]any
	if err := c.ShouldBindJSON(&updates); err != nil {
		if respondRequestBodyTooLarge(c, err) {
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "缺少更新数据"})
		return
	}
	if len(updates) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "缺少更新数据"})
		return
	}

	var setParts []string
	var values []any
	for k, v := range updates {
		if strings.EqualFold(k, "id") {
			continue
		}
		if !isSafeIdent(k) {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "非法字段名: " + k})
			return
		}
		if sensitiveColumns[strings.ToLower(k)] {
			c.JSON(http.StatusForbidden, gin.H{"success": false, "error": "不能通过通用编辑器修改口令哈希，请使用改密接口"})
			return
		}
		setParts = append(setParts, fmt.Sprintf("%s = ?", k))
		values = append(values, v)
	}
	if len(setParts) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "无可更新字段"})
		return
	}
	values = append(values, idInt)
	query := fmt.Sprintf("UPDATE %s SET %s WHERE id = ?", table, strings.Join(setParts, ", "))
	if _, err := db.Exec(query, values...); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "更新成功"})
}

func HandleAdminDbDelete(c *gin.Context) {
	db := selectDb(c.Param("db"))
	table := c.Param("table")

	if !isValidAdminTable(table) {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "非法或未授权的数据表名"})
		return
	}
	if denyGenericWrite(c, table) {
		return
	}
	idInt, ok := parsePathID(c, "记录")
	if !ok {
		return
	}

	if _, err := db.Exec(fmt.Sprintf("DELETE FROM %s WHERE id = ?", table), idInt); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "删除成功"})
}
