package storage

import (
	"context"
	"encoding/json"
	"fmt"
)

// 规则库浏览（后台只读）：铁板/紫微规则与条文、六爻规则。读规则库 TbDB，错误原样返回，
// 逐行扫描失败也作为错误返回（不再静默丢行）。

// RuleItem 铁板/紫微规则行。
type RuleItem struct {
	ID          int    `json:"id"`
	Category    string `json:"category"`
	Subcategory string `json:"subcategory"`
	RuleKey     string `json:"rule_key"`
	Description string `json:"description"`
	Priority    int    `json:"priority"`
	CreatedAt   string `json:"created_at"`
}

// listRules 读 tb_rule / zw_rule；table 只能是这两个常量之一（不接受外部输入）。
func listRules(ctx context.Context, table string) ([]RuleItem, error) {
	rows, err := TbDB.QueryContext(ctx, `
		SELECT id, category, COALESCE(subcategory, ''), rule_key, COALESCE(description, ''), priority, COALESCE(created_at, '')
		FROM `+table+` ORDER BY priority ASC, id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []RuleItem{}
	for rows.Next() {
		var it RuleItem
		if err := rows.Scan(&it.ID, &it.Category, &it.Subcategory, &it.RuleKey, &it.Description, &it.Priority, &it.CreatedAt); err != nil {
			return nil, fmt.Errorf("读取规则失败: %w", err)
		}
		list = append(list, it)
	}
	return list, rows.Err()
}

// ListTbRules 铁板神数核心规则（全量）。
func ListTbRules(ctx context.Context) ([]RuleItem, error) { return listRules(ctx, "tb_rule") }

// ListZwRules 紫微斗数规则（全量）。
func ListZwRules(ctx context.Context) ([]RuleItem, error) { return listRules(ctx, "zw_rule") }

// MlRuleItem 六爻规则行。
type MlRuleItem struct {
	ID          int    `json:"id"`
	Category    string `json:"category"`
	RuleKey     string `json:"rule_key"`
	Description string `json:"description"`
	Priority    int    `json:"priority"`
	CreatedAt   string `json:"created_at"`
}

// ListMlRules 六爻规则（全量，按创建时间倒序）。
func ListMlRules(ctx context.Context) ([]MlRuleItem, error) {
	rows, err := TbDB.QueryContext(ctx, `
		SELECT id, category, rule_key, COALESCE(description, ''), priority, COALESCE(created_at, '')
		FROM ly_rule ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []MlRuleItem{}
	for rows.Next() {
		var it MlRuleItem
		if err := rows.Scan(&it.ID, &it.Category, &it.RuleKey, &it.Description, &it.Priority, &it.CreatedAt); err != nil {
			return nil, fmt.Errorf("读取六爻规则失败: %w", err)
		}
		list = append(list, it)
	}
	return list, rows.Err()
}

// TbArticleItem 铁板条文。Content 取 content_plain，为空则回退 original_text。
type TbArticleItem struct {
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

// ListTbArticles 铁板条文分页（category 非空时按类别过滤），返回该页条目与过滤后的总数。
func ListTbArticles(ctx context.Context, category string, limit, offset int) ([]TbArticleItem, int, error) {
	query := `SELECT id, category, tiaowen_no, COALESCE(original_text, ''), COALESCE(age_info, ''),
	                 COALESCE(baihua, ''), COALESCE(explanation, ''), COALESCE(aspects, ''),
	                 COALESCE(fortune_level, ''), COALESCE(fortune_desc, ''), COALESCE(content_plain, ''),
	                 is_active, COALESCE(created_at, '')
	          FROM tb_data`
	countQuery := `SELECT COUNT(*) FROM tb_data`
	var args, countArgs []any
	if category != "" {
		query += " WHERE category = ?"
		countQuery += " WHERE category = ?"
		args = append(args, category)
		countArgs = append(countArgs, category)
	}
	query += " ORDER BY tiaowen_no ASC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)

	rows, err := TbDB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list := []TbArticleItem{}
	for rows.Next() {
		var it TbArticleItem
		var plain string
		if err := rows.Scan(&it.ID, &it.Category, &it.TiaowenNo, &it.OriginalText, &it.AgeInfo, &it.Baihua, &it.Explanation, &it.Aspects, &it.FortuneLevel, &it.FortuneDesc, &plain, &it.IsActive, &it.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("读取条文失败: %w", err)
		}
		it.Content = plain
		if plain == "" {
			it.Content = it.OriginalText
		}
		list = append(list, it)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	var total int
	if err := TbDB.QueryRowContext(ctx, countQuery, countArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// ZwArticleItem 紫微断文（content 为库里的原样文本）。
type ZwArticleItem struct {
	ID        int    `json:"id"`
	Category  string `json:"category"`
	DataNo    int    `json:"data_no"`
	Content   string `json:"content"`
	IsActive  int    `json:"is_active"`
	CreatedAt string `json:"created_at"`
}

// ListZwArticles 紫微断文分页（category 非空时按类别过滤），返回该页条目与过滤后的总数。
func ListZwArticles(ctx context.Context, category string, limit, offset int) ([]ZwArticleItem, int, error) {
	query := `SELECT id, category, data_no, COALESCE(content_enc, ''), is_active, COALESCE(created_at, '') FROM zw_data`
	countQuery := `SELECT COUNT(*) FROM zw_data`
	var args, countArgs []any
	if category != "" {
		query += " WHERE category = ?"
		countQuery += " WHERE category = ?"
		args = append(args, category)
		countArgs = append(countArgs, category)
	}
	query += " ORDER BY data_no ASC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)

	rows, err := TbDB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list := []ZwArticleItem{}
	for rows.Next() {
		var it ZwArticleItem
		if err := rows.Scan(&it.ID, &it.Category, &it.DataNo, &it.Content, &it.IsActive, &it.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("读取紫微断文失败: %w", err)
		}
		list = append(list, it)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	var total int
	if err := TbDB.QueryRowContext(ctx, countQuery, countArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// CalibrationItem 考刻记录（precise_time 解析成对象，解析失败留空）。
type CalibrationItem struct {
	ID          int64          `json:"id"`
	UserID      string         `json:"user_id"`
	PreciseTime map[string]any `json:"precise_time"`
	AdjustValue float64        `json:"adjust_value"`
	Confidence  float64        `json:"confidence"`
	CreatedAt   string         `json:"created_at"`
}

// ListCalibrations 考刻记录分页（按创建时间倒序）与总数，读用户库。
func ListCalibrations(ctx context.Context, limit, offset int) ([]CalibrationItem, int, error) {
	rows, err := UserDB.QueryContext(ctx, `
		SELECT id, COALESCE(user_id, ''), COALESCE(precise_time, '{}'), COALESCE(adjust_value, 0), COALESCE(confidence, 0), COALESCE(created_at, '')
		FROM calibration_records
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := []CalibrationItem{}
	for rows.Next() {
		var it CalibrationItem
		var rawTime string
		if err := rows.Scan(&it.ID, &it.UserID, &rawTime, &it.AdjustValue, &it.Confidence, &it.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("读取考刻记录失败: %w", err)
		}
		_ = json.Unmarshal([]byte(rawTime), &it.PreciseTime)
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	var total int
	if err := UserDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM calibration_records`).Scan(&total); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}
