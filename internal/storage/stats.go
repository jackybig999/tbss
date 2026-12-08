package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// DashboardStats 后台首页的计数。
type DashboardStats struct {
	Users, Admins, UserRecords, GuestRecords int
	TodayUser, TodayGuest                    int
	TbRules, TbArticles, ZwRules, ZwData     int
}

// LoadDashboardStats 汇总后台首页计数；today 形如 2006-01-02，按记录 created_at 的日期部分匹配。
// 某一项查询失败时该项保持 0，其余照常返回，错误合并后一并给出（调用方决定是否仍展示部分数据）。
func LoadDashboardStats(ctx context.Context, today string) (DashboardStats, error) {
	var s DashboardStats
	var errs []error
	count := func(db *sql.DB, dst *int, query string, args ...any) {
		if err := db.QueryRowContext(ctx, query, args...).Scan(dst); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", query, err))
		}
	}
	count(UserDB, &s.Users, `SELECT COUNT(*) FROM user`)
	count(UserDB, &s.Admins, `SELECT COUNT(*) FROM admin`)
	count(UserDB, &s.UserRecords, `SELECT COUNT(*) FROM usercs`)
	count(UserDB, &s.GuestRecords, `SELECT COUNT(*) FROM othercs`)
	count(TbDB, &s.TbRules, `SELECT COUNT(*) FROM tb_rule`)
	count(TbDB, &s.TbArticles, `SELECT COUNT(*) FROM tb_data`)
	count(TbDB, &s.ZwRules, `SELECT COUNT(*) FROM zw_rule`)
	count(TbDB, &s.ZwData, `SELECT COUNT(*) FROM zw_data`)
	count(UserDB, &s.TodayUser, `SELECT COUNT(*) FROM usercs WHERE date(created_at) = ?`, today)
	count(UserDB, &s.TodayGuest, `SELECT COUNT(*) FROM othercs WHERE date(created_at) = ?`, today)
	return s, errors.Join(errs...)
}
