package pillars

import (
	"testing"
)

func TestPlacesTableSane(t *testing.T) {
	seen := map[string]bool{}
	for _, p := range Places {
		if seen[p.ID] {
			t.Errorf("重复 ID %s", p.ID)
		}
		seen[p.ID] = true
		if p.Lon < -180 || p.Lon > 180 || p.Name == "" || p.Region == "" {
			t.Errorf("条目异常 %+v", p)
		}
		// 每个地点都能被时区库解析，并能完成一次换算
		if _, err := ComputeSolarTime(SolarTimeInput{2000, 6, 1, 12, 0, p.Lon, p.TZ}); err != nil {
			t.Errorf("%s 换算失败: %v", p.Name, err)
		}
	}
	// 中国大陆城市经度应落在国土范围内，且都用 Asia/Shanghai
	for _, p := range Places {
		if p.TZ == tzCN && (p.Lon < 73 || p.Lon > 135) {
			t.Errorf("%s 经度 %.2f 不在中国范围", p.Name, p.Lon)
		}
	}
	if !IsAllowedTimezone("Asia/Shanghai") || IsAllowedTimezone("../../etc/passwd") || IsAllowedTimezone("UTC") {
		t.Error("时区白名单判断不对")
	}
}
