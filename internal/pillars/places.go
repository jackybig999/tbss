package pillars

import (
	"fmt"
	"time"
)

// Place 出生地：经度（东经为正）与 IANA 时区。经度取城市中心的公开地理坐标，精度约 0.01°
// （折合时间约 2.4 秒）；城市内部差异不会超过几分钟，需要更精确时可在界面手动输入经度。
type Place struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Region string  `json:"region"`
	Lon    float64 `json:"lon"`
	TZ     string  `json:"tz"`
}

const tzCN = "Asia/Shanghai"

// Places 出生地表。顺序即界面顺序。
var Places = []Place{
	{"beijing", "北京", "华北", 116.41, tzCN},
	{"tianjin", "天津", "华北", 117.20, tzCN},
	{"shijiazhuang", "石家庄", "华北", 114.51, tzCN},
	{"tangshan", "唐山", "华北", 118.18, tzCN},
	{"baoding", "保定", "华北", 115.46, tzCN},
	{"taiyuan", "太原", "华北", 112.55, tzCN},
	{"datong", "大同", "华北", 113.30, tzCN},
	{"hohhot", "呼和浩特", "华北", 111.67, tzCN},
	{"shenyang", "沈阳", "东北", 123.43, tzCN},
	{"dalian", "大连", "东北", 121.61, tzCN},
	{"anshan", "鞍山", "东北", 122.99, tzCN},
	{"changchun", "长春", "东北", 125.32, tzCN},
	{"jilin", "吉林", "东北", 126.55, tzCN},
	{"harbin", "哈尔滨", "东北", 126.64, tzCN},
	{"qiqihar", "齐齐哈尔", "东北", 123.92, tzCN},
	{"daqing", "大庆", "东北", 125.10, tzCN},
	{"shanghai", "上海", "华东", 121.47, tzCN},
	{"nanjing", "南京", "华东", 118.80, tzCN},
	{"suzhou", "苏州", "华东", 120.62, tzCN},
	{"wuxi", "无锡", "华东", 120.31, tzCN},
	{"hangzhou", "杭州", "华东", 120.15, tzCN},
	{"ningbo", "宁波", "华东", 121.55, tzCN},
	{"wenzhou", "温州", "华东", 120.70, tzCN},
	{"hefei", "合肥", "华东", 117.23, tzCN},
	{"fuzhou", "福州", "华东", 119.30, tzCN},
	{"xiamen", "厦门", "华东", 118.09, tzCN},
	{"quanzhou", "泉州", "华东", 118.68, tzCN},
	{"nanchang", "南昌", "华东", 115.86, tzCN},
	{"jinan", "济南", "华东", 117.00, tzCN},
	{"qingdao", "青岛", "华东", 120.38, tzCN},
	{"yantai", "烟台", "华东", 121.45, tzCN},
	{"zhengzhou", "郑州", "华中", 113.62, tzCN},
	{"luoyang", "洛阳", "华中", 112.45, tzCN},
	{"kaifeng", "开封", "华中", 114.31, tzCN},
	{"wuhan", "武汉", "华中", 114.31, tzCN},
	{"changsha", "长沙", "华中", 112.94, tzCN},
	{"guangzhou", "广州", "华南", 113.26, tzCN},
	{"shenzhen", "深圳", "华南", 114.06, tzCN},
	{"dongguan", "东莞", "华南", 113.75, tzCN},
	{"foshan", "佛山", "华南", 113.12, tzCN},
	{"zhuhai", "珠海", "华南", 113.58, tzCN},
	{"shantou", "汕头", "华南", 116.68, tzCN},
	{"nanning", "南宁", "华南", 108.37, tzCN},
	{"guilin", "桂林", "华南", 110.29, tzCN},
	{"haikou", "海口", "华南", 110.33, tzCN},
	{"sanya", "三亚", "华南", 109.51, tzCN},
	{"chongqing", "重庆", "西南", 106.55, tzCN},
	{"chengdu", "成都", "西南", 104.07, tzCN},
	{"guiyang", "贵阳", "西南", 106.63, tzCN},
	{"zunyi", "遵义", "西南", 106.93, tzCN},
	{"kunming", "昆明", "西南", 102.83, tzCN},
	{"lijiang", "丽江", "西南", 100.23, tzCN},
	{"lhasa", "拉萨", "西南", 91.11, tzCN},
	{"xian", "西安", "西北", 108.94, tzCN},
	{"lanzhou", "兰州", "西北", 103.83, tzCN},
	{"xining", "西宁", "西北", 101.78, tzCN},
	{"yinchuan", "银川", "西北", 106.23, tzCN},
	{"urumqi", "乌鲁木齐", "西北", 87.62, tzCN},
	{"hongkong", "香港", "港澳台", 114.17, "Asia/Hong_Kong"},
	{"macau", "澳门", "港澳台", 113.54, "Asia/Macau"},
	{"taipei", "台北", "港澳台", 121.57, "Asia/Taipei"},
	{"taichung", "台中", "港澳台", 120.68, "Asia/Taipei"},
	{"kaohsiung", "高雄", "港澳台", 120.31, "Asia/Taipei"},
	{"singapore", "新加坡", "海外", 103.82, "Asia/Singapore"},
	{"kualalumpur", "吉隆坡", "海外", 101.69, "Asia/Kuala_Lumpur"},
	{"bangkok", "曼谷", "海外", 100.50, "Asia/Bangkok"},
	{"tokyo", "东京", "海外", 139.69, "Asia/Tokyo"},
	{"seoul", "首尔", "海外", 126.98, "Asia/Seoul"},
	{"sydney", "悉尼", "海外", 151.21, "Australia/Sydney"},
	{"melbourne", "墨尔本", "海外", 144.96, "Australia/Melbourne"},
	{"london", "伦敦", "海外", -0.13, "Europe/London"},
	{"paris", "巴黎", "海外", 2.35, "Europe/Paris"},
	{"newyork", "纽约", "海外", -74.01, "America/New_York"},
	{"losangeles", "洛杉矶", "海外", -118.24, "America/Los_Angeles"},
	{"sanfrancisco", "旧金山", "海外", -122.42, "America/Los_Angeles"},
	{"vancouver", "温哥华", "海外", -123.12, "America/Vancouver"},
	{"toronto", "多伦多", "海外", -79.38, "America/Toronto"},
}

// FindPlace 按 ID 取出生地。
func FindPlace(id string) (Place, bool) {
	for _, p := range Places {
		if p.ID == id {
			return p, true
		}
	}
	return Place{}, false
}

// AllowedTimezones 手动输入经度时允许选用的时区（只取出生地表里出现过的，避免把任意字符串交给时区库）。
func AllowedTimezones() []string {
	seen := map[string]bool{}
	var out []string
	for _, p := range Places {
		if !seen[p.TZ] {
			seen[p.TZ] = true
			out = append(out, p.TZ)
		}
	}
	return out
}

// IsAllowedTimezone 时区名是否在允许列表内。
func IsAllowedTimezone(tz string) bool {
	for _, p := range Places {
		if p.TZ == tz {
			return true
		}
	}
	return false
}

// ChinaDSTNote 中国大陆 1986–1991 年实行过夏令时（钟表比标准时早 1 小时）。
// 日期落在该期间时返回给用户的提示与案例；否则返回空串。只是提示，不参与任何换算。
// 判定取自 IANA 时区库（Asia/Shanghai），不另存日期表。
// 系统不考虑夏令时（2026-12-09 使用者决定）：一律把所填时间当作标准时间，夏令时钟表读数须使用者自己减 1 小时。
func ChinaDSTNote(year, month, day int) string {
	if year < 1986 || year > 1991 || month < 1 || month > 12 || day < 1 || day > 31 {
		return ""
	}
	loc, err := time.LoadLocation(tzCN)
	if err != nil {
		return ""
	}
	if t := time.Date(year, time.Month(month), day, 12, 0, 0, 0, loc); !t.IsDST() {
		return ""
	}
	return fmt.Sprintf("%d-%02d-%02d 在中国大陆夏令时期间（钟表比标准时早 1 小时）。系统不考虑夏令时，按所填时间当作标准时间；"+
		"若出生时钟表读数是夏令时，请减 1 小时再填，例：%d-%02d-%02d 16:50 请填 15:50。", year, month, day, year, month, day)
}
