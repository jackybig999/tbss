package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"tbgo/internal/api"
	"tbgo/internal/engine"
	"tbgo/internal/storage"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func initTestEnv(t *testing.T) {
	t.Helper()
	testDBDir := t.TempDir()
	mldataPath := filepath.Join("..", "..", "database", "mldata.db")
	userdataPath := filepath.Join("..", "..", "database", "userdata.db")
	isolatedMldataPath := filepath.Join(testDBDir, "mldata.db")
	isolatedUserdataPath := filepath.Join(testDBDir, "userdata.db")
	copySQLiteFiles(t, mldataPath, isolatedMldataPath, false)
	// 用户库不入 Git（.gitignore），干净克隆/CI 里没有；缺失时从空库起，由 InitDatabases 建表。
	copySQLiteFiles(t, userdataPath, isolatedUserdataPath, true)
	t.Setenv("MLDATA_PATH", isolatedMldataPath)
	t.Setenv("USERDATA_PATH", isolatedUserdataPath)
	t.Setenv("JWT_SECRET", "test-only-jwt-secret-with-at-least-32-bytes")
	t.Setenv("ADMIN_INITIAL_PASSWORD", "test-only-admin-password")
	storage.CloseDatabases()
	t.Cleanup(storage.CloseDatabases)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
		defer cancel()
		if err := api.WaitBackgroundTasks(ctx); err != nil {
			t.Errorf("等待测试后台任务结束失败: %v", err)
		}
	})
	cfg := LoadConfig()
	if err := storage.SetJWTSecret(cfg.JWTSecret); err != nil {
		t.Fatalf("SetJWTSecret failed: %v", err)
	}
	if err := storage.InitDatabases(cfg.MldataPath, cfg.UserdataPath); err != nil {
		t.Fatalf("InitDatabases failed: %v", err)
	}
	if _, err := engine.GetTables14(filepath.Join("..", "..", "database", "liunian_14biao")); err != nil {
		t.Fatalf("初始化十四表测试数据失败: %v", err)
	}
}

// superAdminTokenFromDB 用库里超管账号的真实 id 与密码哈希签发令牌：鉴权中间件每次请求都会回库比对密码指纹，
// 用空指纹或随手写的 id 会被 401 拒绝（这正是它要防的事）。
func superAdminTokenFromDB(t *testing.T) string {
	t.Helper()
	var id int64
	var hash string
	if err := storage.UserDB.QueryRow(`SELECT id, password_hash FROM admin WHERE username='superadmin'`).Scan(&id, &hash); err != nil {
		t.Fatalf("读取超管账号失败: %v", err)
	}
	tok, err := storage.GenerateToken(id, "superadmin", "admin", "super", "", hash)
	if err != nil {
		t.Fatalf("生成管理员测试令牌失败: %v", err)
	}
	return tok
}

// copySQLiteFiles 复制 SQLite 主文件及 -wal/-shm。optional 为 true 时，主文件不存在就跳过（目标库将被新建）。
func copySQLiteFiles(t *testing.T, source, destination string, optional bool) {
	t.Helper()
	for _, suffix := range []string{"", "-wal", "-shm"} {
		data, err := os.ReadFile(source + suffix)
		if err != nil {
			if os.IsNotExist(err) && (suffix != "" || optional) {
				if suffix == "" {
					return // 主文件缺失：不复制 -wal/-shm，避免孤立的日志文件
				}
				continue
			}
			t.Fatalf("读取测试数据库副本源 %s 失败: %v", source+suffix, err)
		}
		if err := os.WriteFile(destination+suffix, data, 0o600); err != nil {
			t.Fatalf("写入隔离测试数据库 %s 失败: %v", destination+suffix, err)
		}
	}
}

func TestJWTSecretConfiguration(t *testing.T) {
	t.Setenv("JWT_SECRET", "")
	if cfg := LoadConfig(); cfg.JWTSecret != "" {
		t.Fatalf("LoadConfig supplied a default JWT secret")
	}
	if err := storage.SetJWTSecret(""); err == nil {
		t.Fatal("SetJWTSecret accepted an empty secret")
	}
	if err := storage.SetJWTSecret(strings.Repeat("x", 31)); err == nil {
		t.Fatal("SetJWTSecret accepted a secret shorter than 32 bytes")
	}
	if err := storage.SetJWTSecret(strings.Repeat("x", 32)); err != nil {
		t.Fatalf("SetJWTSecret rejected a 32-byte secret: %v", err)
	}
}

// ============================================================
// 1. 门禁测试：附录P、大公开铁板门、皇极门、十四表流年、张椿来大运
// ============================================================

func TestGateAppendixP(t *testing.T) {
	initTestEnv(t)
	// 附录P.3-P.4：奇数45、偶数32、本命7 → 震坤坎艮 5831+7=5838
	if !storage.SelfCheckP4() {
		t.Fatalf("附录P自检断言失败！预期震坤坎艮5838")
	}
	r := engine.JiazeFromOddEven(45, 32, 7)
	if r.Base != 5831 || r.Number != 5838 {
		t.Errorf("JiazeFromOddEven(45, 32, 7) = %d, expected 5838", r.Number)
	}
	t.Logf("PASS: 附录P断言自检 5838 满分通过")
}

func TestGateTiebanCore(t *testing.T) {
	initTestEnv(t)

	// 12.1 单柱起卦 甲子 → 水地比
	jiazi := engine.PillarQiGua("甲", "子", "甲", 1924, "男")
	if jiazi.FullName != "水地比" {
		t.Errorf("12.1 甲子起卦 = %s, expected 水地比", jiazi.FullName)
	}

	// 12.1 年柱戊辰 天水讼
	wuchen := engine.PillarQiGua("戊", "辰", "戊", 1988, "男")
	if wuchen.FullName != "天水讼" {
		t.Errorf("12.1 戊辰起卦 = %s, expected 天水讼", wuchen.FullName)
	}

	// §5例1 天数22→2，地数48→8
	ex1Sz := engine.SiZhu{
		Nian: engine.Pillar{Gan: "癸", Zhi: "卯"},
		Yue:  engine.Pillar{Gan: "壬", Zhi: "戌"},
		Ri:   engine.Pillar{Gan: "甲", Zhi: "辰"},
		Shi:  engine.Pillar{Gan: "癸", Zhi: "酉"},
	}
	g1 := engine.GetQiGua(ex1Sz, engine.GetBaZiNums(ex1Sz), "男", 1903)
	if g1.DanSum != 22 || g1.DanYu != 2 {
		t.Errorf("§5例1 天数预期22/2，实际 %d/%d", g1.DanSum, g1.DanYu)
	}
	if g1.ShuangSum != 48 || g1.ShuangYu != 8 {
		t.Errorf("§5例1 地数预期48/8，实际 %d/%d", g1.ShuangSum, g1.ShuangYu)
	}

	// §5例2 天数27，地数32
	ex2Sz := engine.SiZhu{
		Nian: engine.Pillar{Gan: "庚", Zhi: "子"},
		Yue:  engine.Pillar{Gan: "戊", Zhi: "寅"},
		Ri:   engine.Pillar{Gan: "丁", Zhi: "巳"},
		Shi:  engine.Pillar{Gan: "壬", Zhi: "辰"},
	}
	g2 := engine.GetQiGua(ex2Sz, engine.GetBaZiNums(ex2Sz), "男", 1960)
	if g2.DanSum != 27 || g2.ShuangSum != 32 {
		t.Errorf("§5例2 天数地数预期27/32，实际 %d/%d", g2.DanSum, g2.ShuangSum)
	}

	// 灵遁者金标准 1988-07-11 01:30 男
	gold := engine.CalculateFull(1988, 7, 11, 1, 30, "男")
	goldPillars := fmt.Sprintf("%s%s %s%s %s%s %s%s",
		gold.Sizhu.Nian.Gan, gold.Sizhu.Nian.Zhi,
		gold.Sizhu.Yue.Gan, gold.Sizhu.Yue.Zhi,
		gold.Sizhu.Ri.Gan, gold.Sizhu.Ri.Zhi,
		gold.Sizhu.Shi.Gan, gold.Sizhu.Shi.Zhi)
	if goldPillars != "戊辰 己未 丁卯 辛丑" {
		t.Errorf("金标准四柱 = %s, expected 戊辰 己未 丁卯 辛丑", goldPillars)
	}
	if !strings.Contains(gold.GuaInfo.FullName, "比") && !strings.Contains(gold.GuaInfo.Name, "比") {
		t.Errorf("金标准起卦 = %s, expected 水地比", gold.GuaInfo.FullName)
	}

	// 坤集六亲：父龙9203，母鸡10055，兄弟三7659
	facts := engine.KaokeFacts{
		FatherZodiac: "龙",
		MotherZodiac: "鸡",
		Siblings:     intPtr(3),
	}
	q := engine.VerifyQinFacts(gold.Sizhu, "男", facts)
	byItem := make(map[string]engine.CheckItem)
	for _, c := range q.Checks {
		byItem[c.Item] = c
	}
	if byItem["父生肖"].Number != 9203 || !byItem["父生肖"].Matched {
		t.Errorf("坤集父龙 = %d, expected 9203 matched", byItem["父生肖"].Number)
	}
	if byItem["母生肖"].Number != 10055 || !byItem["母生肖"].Matched {
		t.Errorf("坤集母鸡 = %d, expected 10055 matched", byItem["母生肖"].Number)
	}
	if byItem["兄弟人数"].Number != 7659 || !byItem["兄弟人数"].Matched {
		t.Errorf("坤集兄弟三 = %d, expected 7659 matched", byItem["兄弟人数"].Number)
	}

	// 命盘初刻含9203
	mingNos := engine.GetMingPanTiaowenNos(&gold.GuaInfo, gold.Sizhu, "男", engine.KaokeFacts{}, 0)
	found9203 := false
	for _, n := range mingNos {
		if n == 9203 {
			found9203 = true
			break
		}
	}
	if !found9203 {
		t.Errorf("初刻命盘应包含 9203，实际: %v", mingNos)
	}
	yuanNos := engine.GetYuanFlowTiaowenNos(&gold.GuaInfo, 1, 7, "男", 0)
	if len(yuanNos) == 0 {
		t.Error("原流程加则应保留条文号")
	}
	for _, y := range yuanNos {
		for _, m := range mingNos {
			if y == m {
				t.Errorf("命盘不应混入加则号 %d", y)
			}
		}
	}

	// 父龙是年支初刻，锁上。母鸡直查 10055，不是一步加减，不锁。兄弟三人是甲表直查。
	kLock := engine.LockKeByKunji(gold.Sizhu, "男", facts)
	if kLock.KeHits != "2/3" {
		t.Errorf("金标准考刻锁定 = %s, expected 2/3（父锁、母不锁、兄弟直查）", kLock.KeHits)
	}
	for _, lk := range kLock.Locks {
		switch lk.Item {
		case "父":
			if !lk.Matched || lk.Target != 9203 {
				t.Errorf("父锁 = %+v", lk)
			}
		case "母":
			if lk.Matched || lk.Target != 10055 {
				t.Errorf("母应直查 10055 且加减未锁，实际 %+v", lk)
			}
		case "兄弟人数":
			if !lk.Matched || lk.Target != 7659 {
				t.Errorf("兄弟直查 = %+v", lk)
			}
		}
	}
	t.Logf("PASS: 铁板大公开核心门禁 100%% PASS")
}

func TestGateGuaBianShu(t *testing.T) {
	initTestEnv(t)
	gold := engine.CalculateFull(1988, 7, 11, 1, 30, "男")
	if gold.GuaInfo.Shang != "坎" || gold.GuaInfo.Xia != "坤" {
		t.Fatalf("灵遁者上下卦 = %s/%s，预期 坎/坤", gold.GuaInfo.Shang, gold.GuaInfo.Xia)
	}
	xian, hou := engine.ChartBianShu(&gold.GuaInfo, 1, 7, "男")
	// 水地比：二三四爻=坤（内互），三四五爻=艮（外互，爻画 初→上 为 0,0,1）。
	// 上坎6、下坤8、外互艮7、内互坤8 → 6878。旧断言“外互巽 6858”依据的是错位的 GuaSymbols 爻画表。
	if xian.No != 6878 || xian.Shang != "坎" || xian.Xia != "坤" || xian.HuShang != "艮" || xian.HuXia != "坤" {
		t.Errorf("先天基本数 = %+v，预期 坎/坤/互上艮/互下坤/6878", xian)
	}
	if hou.No < 1001 || hou.No > 13000 || hou.Shang == "" || hou.Xia == "" {
		t.Errorf("后天基本数越界 %+v", hou)
	}
	wantHou := engine.FourGuaNo(map[string]int{"坎": 1, "坤": 2, "震": 3, "巽": 4, "乾": 6, "兑": 7, "艮": 8, "离": 9}, hou.Shang, hou.Xia, hou.HuShang, hou.HuXia)
	if hou.No != wantHou {
		t.Errorf("后天基本数 %d 与四位公式 %d 不一致 %+v", hou.No, wantHou, hou)
	}
	yuan := engine.GetYuanFlowTiaowenNos(&gold.GuaInfo, 1, 7, "男", 0)
	has := func(n int) bool {
		for _, v := range yuan {
			if v == n {
				return true
			}
		}
		return false
	}
	if !has(xian.No) || !has(hou.No) {
		t.Errorf("原流程应含先天 %d、后天 %d，实际 %v", xian.No, hou.No, yuan)
	}
	ming := engine.GetMingPanTiaowenNos(&gold.GuaInfo, gold.Sizhu, "男", engine.KaokeFacts{}, 0)
	for _, m := range ming {
		if m == xian.No || m == hou.No {
			t.Errorf("命盘不应写入由卦变数 %d", m)
		}
	}
	t.Logf("PASS: 由卦变数 先天 %d 后天 %d（%s上%s下），未入命盘", xian.No, hou.No, hou.Shang, hou.Xia)
}

func TestGateHuangjiCore(t *testing.T) {
	initTestEnv(t)

	// 皇极§10文档例：乙丑 己卯 辛未 甲午
	docSz := engine.SiZhu{
		Nian: engine.Pillar{Gan: "乙", Zhi: "丑"},
		Yue:  engine.Pillar{Gan: "己", Zhi: "卯"},
		Ri:   engine.Pillar{Gan: "辛", Zhi: "未"},
		Shi:  engine.Pillar{Gan: "甲", Zhi: "午"},
	}
	hj := engine.CalculateHuangJi(docSz, 0)
	if hj.Detail.YuanHui != 1615 {
		t.Errorf("皇极元会 = %d, expected 1615", hj.Detail.YuanHui)
	}
	if hj.Detail.KaoFuMu0 != 9615 {
		t.Errorf("皇极考父母 = %d, expected 9615", hj.Detail.KaoFuMu0)
	}
	if hj.Detail.YunShiRev != 5181 {
		t.Errorf("皇极逆数 = %d, expected 5181", hj.Detail.YunShiRev)
	}
	art9615, _ := storage.GetArticleFromCache(9615)
	if art9615 == nil || !strings.Contains(art9615.OriginalText, "母命丙子") {
		t.Errorf("9615 条文库文预期含 '母命丙子'，实际: %v", art9615)
	}

	// 金标准 戊辰 己未 丁卯 辛丑
	goldSz := engine.SiZhu{
		Nian: engine.Pillar{Gan: "戊", Zhi: "辰"},
		Yue:  engine.Pillar{Gan: "己", Zhi: "未"},
		Ri:   engine.Pillar{Gan: "丁", Zhi: "卯"},
		Shi:  engine.Pillar{Gan: "辛", Zhi: "丑"},
	}
	hjg := engine.CalculateHuangJi(goldSz, 0)
	if hjg.Detail.YuanHui != 1017 {
		t.Errorf("金标准皇极元会 = %d, expected 1017", hjg.Detail.YuanHui)
	}
	if hjg.Detail.KaoFuMu0 != 6017 {
		t.Errorf("金标准皇极考亲 = %d, expected 6017", hjg.Detail.KaoFuMu0)
	}
	t.Logf("PASS: 皇极独立系统门禁 100%% PASS")
}

func TestGateDayunAndLiuNian14(t *testing.T) {
	initTestEnv(t)

	// 张椿来大运硬证：庚寅甲申丙午甲午 乙酉8648
	no8648 := engine.ComposeNo("甲", "丙", "甲", "庚", "乙", "酉")
	if no8648 != 8648 {
		t.Errorf("张椿来大运 乙酉 预期 8648，实际 %d", no8648)
	}
	no10649 := engine.ComposeNo("甲", "丙", "甲", "庚", "丙", "戌")
	if no10649 != 10649 {
		t.Errorf("张椿来大运 丙戌 预期 10649，实际 %d", no10649)
	}
	no7645 := engine.ComposeNo("甲", "丙", "甲", "庚", "丁", "亥")
	if no7645 != 7645 {
		t.Errorf("张椿来大运 丁亥 预期 7645，实际 %d", no7645)
	}

	// 十四表流年硬证：1924 甲子 庚午 乙丑 甲申 男 五月十四 求测己巳 → 1岁 2408→6539
	sz1924 := engine.SiZhu{
		Nian: engine.Pillar{Gan: "甲", Zhi: "子"},
		Yue:  engine.Pillar{Gan: "庚", Zhi: "午"},
		Ri:   engine.Pillar{Gan: "乙", Zhi: "丑"},
		Shi:  engine.Pillar{Gan: "甲", Zhi: "申"},
	}
	ln14 := engine.ComputeLiuNian14(sz1924, "男", 1924, 6, 16, 15, 0, 5, 14, false, "己巳", engine.KaokeFacts{}, 1)
	if !ln14.Ok || len(ln14.Years) < 1 {
		t.Fatalf("十四表流年计算失败: %v", ln14.Error)
	}
	y1 := ln14.Years[0]
	if y1.N0 != "2133" {
		t.Errorf("十四表 1岁 n0 预期 2133，实际 %s", y1.N0)
	}
	if y1.N1 != "2408" {
		t.Errorf("十四表 1岁 n1 预期 2408，实际 %s", y1.N1)
	}
	if y1.TiaowenNo != 2408 {
		t.Errorf("十四表 1岁 最终条文号预期 2408，实际 %d", y1.TiaowenNo)
	}
	t.Logf("PASS: 张椿来大运与十四表流年引擎 100%% PASS")
}

// ============================================================
// 2. 13 个经典古籍命例全量回测
// ============================================================

type TestCaseDef struct {
	ID     int
	Source string
	Solar  []int
	Want   map[string]string
	Years  []int
	Hours  []int
	Facts  engine.KaokeFacts
	// ExpectGuaFull 先天卦全称。有独立书面依据的写在用例注释里；标“快照”的是当前实现输出，
	// 只用于发现无意改动，不是书面真值。
	ExpectGuaFull string
	SnapYao       int    // 快照：元堂爻位
	SnapHou       string // 快照：后天卦全称
	// ExpectQin 六亲条文号（坤集表项）。命中判断本身是查表，只能证明表项没被改坏，
	// 不能证明预测正确；因此额外钉死条文号。
	ExpectQin          map[string]int
	ExpectHjYuanHui    int
	ExpectHjParent0    int
	ExpectHjYunShiRev  int
	ExpectHjParentText string
}

func intPtr(n int) *int {
	return &n
}

func gzStr(p engine.Pillar) string {
	return p.Gan + p.Zhi
}

func daysInMonth(y, m int) int {
	switch m {
	case 1, 3, 5, 7, 8, 10, 12:
		return 31
	case 4, 6, 9, 11:
		return 30
	case 2:
		if (y%4 == 0 && y%100 != 0) || (y%400 == 0) {
			return 29
		}
		return 28
	}
	return 30
}

func Test13ClassicCases(t *testing.T) {
	initTestEnv(t)

	cases := []TestCaseDef{
		{
			// 书面依据：mingli.md §3 水地比；docx 起卦规则复算 天数35→1、地数42→2。
			ID: 1, Source: "灵遁者金标准",
			Solar:         []int{1988, 7, 11, 1, 30},
			Want:          map[string]string{"nian": "戊辰", "yue": "己未", "ri": "丁卯", "shi": "辛丑"},
			Facts:         engine.KaokeFacts{FatherZodiac: "龙", MotherZodiac: "鸡", Siblings: intPtr(3)},
			ExpectGuaFull: "水地比", SnapYao: 5, SnapHou: "坤为地",
			ExpectQin: map[string]int{"父生肖": 9203, "母生肖": 10055, "兄弟人数": 7659},
		},
		{
			ID: 2, Source: "皇极§10乙丑己卯辛未甲午",
			Want:  map[string]string{"nian": "乙丑", "yue": "己卯", "ri": "辛未", "shi": "甲午"},
			Years: []int{1985}, Hours: []int{11},
			ExpectHjYuanHui:    1615,
			ExpectHjParent0:    9615,
			ExpectHjYunShiRev:  5181,
			ExpectHjParentText: "母命丙子",
		},
		{
			ID: 3, Source: "天机阁",
			Solar:         []int{1985, 3, 22, 9, 30},
			Want:          map[string]string{"nian": "乙丑", "yue": "己卯", "ri": "庚申", "shi": "辛巳"},
			Facts:         engine.KaokeFacts{FatherZodiac: "虎", MotherZodiac: "兔"},
			ExpectGuaFull: "雷水解", SnapYao: 3, SnapHou: "风雷益", // 快照
			ExpectQin: map[string]int{"父生肖": 9103, "母生肖": 9755},
		},
		{
			ID: 4, Source: "张椿来庚寅甲申丙午甲午",
			Want:  map[string]string{"nian": "庚寅", "yue": "甲申", "ri": "丙午", "shi": "甲午"},
			Years: []int{2010}, Hours: []int{11},
			ExpectHjYuanHui: 1516,
			ExpectHjParent0: 9516,
		},
		{
			// 先天卦水风井 = mingli.md §2.1 “水风井卦”（洛书起卦）；书例为天山遁，两者不一致，
			// 属已知差异，待原书裁决，不在此处断言遁。
			ID: 5, Source: "曹展硕丁巳丙午壬寅辛丑(书例遁≠洛书)",
			Want:  map[string]string{"nian": "丁巳", "yue": "丙午", "ri": "壬寅", "shi": "辛丑"},
			Years: []int{1917}, Hours: []int{1},
			Facts:         engine.KaokeFacts{FatherZodiac: "虎", MotherZodiac: "狗"},
			ExpectGuaFull: "水风井", SnapYao: 3, SnapHou: "坎为水",
			ExpectQin: map[string]int{"父生肖": 9103, "母生肖": 10105},
		},
		{
			// 来源写“1968-12-30”是农历腊月三十，对应公历 1969-02-16（立春后，己酉年丙寅月）。
			ID: 6, Source: "农历1968腊月三十=1969-02-16卯",
			Solar:         []int{1969, 2, 16, 5, 30},
			Want:          map[string]string{"nian": "己酉", "yue": "丙寅", "ri": "壬戌", "shi": "癸卯"},
			ExpectGuaFull: "天风姤", SnapYao: 5, SnapHou: "风火家人", // 快照（五阳卦阳时，docx §四：卯时取第4个阳爻=5爻）
		},
		{
			ID: 7, Source: "Nanphy1951辛卯戊戌丁亥己酉",
			Want:  map[string]string{"nian": "辛卯", "yue": "戊戌", "ri": "丁亥", "shi": "己酉"},
			Years: []int{1951}, Hours: []int{17},
		},
		{
			ID: 8, Source: "Nanphy1924甲子庚午乙丑甲申",
			Want:  map[string]string{"nian": "甲子", "yue": "庚午", "ri": "乙丑", "shi": "甲申"},
			Years: []int{1924}, Hours: []int{15},
		},
		{
			ID: 9, Source: "v3.6 O.5乙亥戊寅己未壬申",
			Want:  map[string]string{"nian": "乙亥", "yue": "戊寅", "ri": "己未", "shi": "壬申"},
			Years: []int{1935}, Hours: []int{15},
		},
		{
			// 先天卦雷山小过 = mingli.md §2.2。
			ID: 10, Source: "曹展硕壬寅戊申壬辰辛丑父虎母犬",
			Want:  map[string]string{"nian": "壬寅", "yue": "戊申", "ri": "壬辰", "shi": "辛丑"},
			Years: []int{1902}, Hours: []int{1},
			Facts:         engine.KaokeFacts{FatherZodiac: "虎", MotherZodiac: "狗"},
			ExpectGuaFull: "雷山小过", SnapYao: 4, SnapHou: "山地剥",
			ExpectQin: map[string]int{"父生肖": 9103, "母生肖": 10105},
		},
		{
			ID: 11, Source: "倪海厦乙巳年支巳父蛇",
			Want:  map[string]string{"nian": "乙巳"},
			Years: []int{1965}, Hours: []int{12},
			Facts:     engine.KaokeFacts{FatherZodiac: "蛇"},
			ExpectQin: map[string]int{"父生肖": 9253},
		},
		{
			ID: 12, Source: "灵遁者1928同八字",
			Solar:         []int{1928, 7, 26, 1, 30},
			Want:          map[string]string{"nian": "戊辰", "yue": "己未", "ri": "丁卯", "shi": "辛丑"},
			Facts:         engine.KaokeFacts{FatherZodiac: "龙", MotherZodiac: "鸡", Siblings: intPtr(3)},
			ExpectGuaFull: "水地比", SnapYao: 5, SnapHou: "坤为地",
			ExpectQin: map[string]int{"父生肖": 9203, "母生肖": 10055, "兄弟人数": 7659},
		},
		{
			// 烟测：没有书面真值，只检查不崩溃与输出结构完整，不计入算理验证。
			ID: 13, Source: "烟测1990-05-22(无真值，仅结构检查)",
			Solar: []int{1990, 5, 22, 14, 30},
		},
	}

	passCount := 0
	for _, c := range cases {
		var calc engine.FullCalcResult
		found := false
		if len(c.Solar) >= 5 {
			calc = engine.CalculateFull(c.Solar[0], c.Solar[1], c.Solar[2], c.Solar[3], c.Solar[4], "男")
			found = true
		} else {
			hs := c.Hours
			if len(hs) == 0 {
				hs = []int{1, 3, 5, 7, 9, 11, 13, 15, 17, 19, 21, 23}
			}
			for _, y := range c.Years {
				for m := 1; m <= 12 && !found; m++ {
					maxD := daysInMonth(y, m)
					for d := 1; d <= maxD && !found; d++ {
						for _, h := range hs {
							res := engine.CalculateFull(y, m, d, h, 30, "男")
							s := res.Sizhu
							if c.Want["nian"] != "" && gzStr(s.Nian) != c.Want["nian"] {
								continue
							}
							if c.Want["yue"] != "" && gzStr(s.Yue) != c.Want["yue"] {
								continue
							}
							if c.Want["ri"] != "" && gzStr(s.Ri) != c.Want["ri"] {
								continue
							}
							if c.Want["shi"] != "" && gzStr(s.Shi) != c.Want["shi"] {
								continue
							}
							calc = res
							found = true
							break
						}
					}
				}
			}
		}

		if !found {
			t.Fatalf("Case #%d %s 未找到匹配公历", c.ID, c.Source)
		}

		sz := calc.Sizhu
		// 四柱：所有给出 Want 的用例都要核对（含直接给公历的）。
		for key, got := range map[string]string{"nian": gzStr(sz.Nian), "yue": gzStr(sz.Yue), "ri": gzStr(sz.Ri), "shi": gzStr(sz.Shi)} {
			if w := c.Want[key]; w != "" && w != got {
				t.Errorf("Case #%d %s %s柱 预期 %s，实际 %s", c.ID, c.Source, key, w, got)
			}
		}
		// 结构完整性：6 爻先天、6 爻后天、卦名非空。
		if len(calc.XianTianLines) != 6 || len(calc.HouTianLines) != 6 || calc.GuaInfo.FullName == "" || calc.HouTianFullName == "" {
			t.Errorf("Case #%d %s 卦象结构不完整: %+v", c.ID, c.Source, calc.GuaInfo)
		}
		if c.ExpectGuaFull != "" && calc.GuaInfo.FullName != c.ExpectGuaFull {
			t.Errorf("Case #%d %s 先天卦预期 %s，实际 %s", c.ID, c.Source, c.ExpectGuaFull, calc.GuaInfo.FullName)
		}
		if c.SnapYao != 0 && calc.YuanTang.Yao != c.SnapYao {
			t.Errorf("Case #%d %s 元堂快照 %d爻，实际 %d爻", c.ID, c.Source, c.SnapYao, calc.YuanTang.Yao)
		}
		if c.SnapHou != "" && calc.HouTianFullName != c.SnapHou {
			t.Errorf("Case #%d %s 后天卦快照 %s，实际 %s", c.ID, c.Source, c.SnapHou, calc.HouTianFullName)
		}

		if c.Facts.FatherZodiac != "" || c.Facts.MotherZodiac != "" || c.Facts.Siblings != nil {
			// 注意：VerifyQinFacts 直接用所填生肖查坤集表，不读四柱，所以这一段只证明“表项完整、条文号对应”，
			// 不能证明起卦或六亲爻链算对；链路是否正确由 TestLiuQinChuKeBookExample、TestLiuQinChainIndependentSource 把关。
			v := engine.VerifyQinFacts(sz, "男", c.Facts)
			// 每一项事实都必须命中；不再只要“任一项命中”。
			if v.Total == 0 || v.Verified != v.Total {
				t.Errorf("Case #%d %s 坤集表项校验(不读四柱) %d/%d，应全部命中: %+v", c.ID, c.Source, v.Verified, v.Total, v.Checks)
			}
			got := map[string]engine.CheckItem{}
			for _, ck := range v.Checks {
				got[ck.Item] = ck
			}
			for item, no := range c.ExpectQin {
				if got[item].Number != no {
					t.Errorf("Case #%d %s %s 条文号预期 %d，实际 %d", c.ID, c.Source, item, no, got[item].Number)
				}
			}
		}

		if c.ExpectHjYuanHui > 0 {
			hj := engine.CalculateHuangJi(sz, 0)
			if hj.Detail.YuanHui != c.ExpectHjYuanHui {
				t.Errorf("Case #%d %s 皇极元会预期 %d，实际 %d", c.ID, c.Source, c.ExpectHjYuanHui, hj.Detail.YuanHui)
			}
			if c.ExpectHjParent0 > 0 && hj.Detail.KaoFuMu0 != c.ExpectHjParent0 {
				t.Errorf("Case #%d %s 皇极考亲预期 %d，实际 %d", c.ID, c.Source, c.ExpectHjParent0, hj.Detail.KaoFuMu0)
			}
			if c.ExpectHjParentText != "" {
				art, _ := storage.GetArticleFromCache(hj.Detail.KaoFuMu0)
				if art == nil || !strings.Contains(art.OriginalText, c.ExpectHjParentText) {
					t.Errorf("Case #%d %s 条文预期包含 %s", c.ID, c.Source, c.ExpectHjParentText)
				}
			}
		}

		passCount++
		t.Logf("Case #%d %s: 命盘四柱 [%s%s %s%s %s%s %s%s] 卦 [%s] PASS",
			c.ID, c.Source,
			sz.Nian.Gan, sz.Nian.Zhi, sz.Yue.Gan, sz.Yue.Zhi,
			sz.Ri.Gan, sz.Ri.Zhi, sz.Shi.Gan, sz.Shi.Zhi,
			calc.GuaInfo.FullName)
	}

	if passCount != len(cases) {
		t.Errorf("13经典命例测试未全过: %d/%d", passCount, len(cases))
	} else {
		t.Logf("==================================================")
		t.Logf(" 13 经典古籍命例全量测试 13/13 100%% PASS！")
		t.Logf("==================================================")
	}
}

// ============================================================
// 3. HTTP API 接口集成与全链路回测
// ============================================================

func TestHTTPEndpoints(t *testing.T) {
	initTestEnv(t)

	gin.SetMode(gin.TestMode)
	r := api.SetupRouter(filepath.Join("public"))

	// 1. /api/health
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/health", nil)
	r.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Errorf("GET /api/health code = %d", w.Code)
	}

	// 2. /api/config
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/api/config", nil)
	r.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Errorf("GET /api/config code = %d", w.Code)
	}
	var cfgRes map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &cfgRes)
	dataMap := cfgRes["data"].(map[string]any)
	if dataMap["rulesLoaded"].(float64) < 30 {
		t.Errorf("规则加载数不足: %v", dataMap["rulesLoaded"])
	}

	// 3. /api/calculate (全步骤推导兼容易学验证)
	body := `{
		"year": 1988, "month": 7, "day": 11, "hour": 1, "minute": 30, "gender": "男",
		"fatherZodiac": "龙", "motherZodiac": "鸡", "siblings": 3
	}`
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("POST", "/api/calculate", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Errorf("POST /api/calculate code = %d, body = %s", w.Code, w.Body.String())
	}
	var calcRes map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &calcRes)
	if calcRes["success"] != true {
		t.Fatalf("POST /api/calculate success != true: %v", calcRes)
	}
	resData := calcRes["data"].(map[string]any)
	// 验证管理后台 13 步渲染所必须的核心字段
	requiredFields := []string{
		"input", "lunar", "sizhu", "baziNums", "tianShu", "diShu", "tianGua", "diGua",
		"nianYang", "shiChen", "guaInfo", "pillarGua", "yuanTang", "xianTianLines",
		"houTianLines", "houTianName", "houTianFullName", "huNei", "huWai", "huNeiLines",
		"huWaiLines", "huGuaHe", "shiYing", "nayinInfo", "zhiYun", "yaoHours", "huangJi",
		"huangJiCalc", "qinqi", "ming_pan", "liu_nian", "liu_nian_14", "tiaowen",
	}
	for _, field := range requiredFields {
		if _, exists := resData[field]; !exists {
			t.Errorf("缺少管理后台演算核心字段: %s", field)
		}
	}

	// 4. /api/kunji/lookup
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/api/kunji/lookup?table=乾宫甲流度&key=辰", nil)
	r.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Errorf("GET /api/kunji/lookup code = %d", w.Code)
	}
	var lkRes map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &lkRes)
	lkData := lkRes["data"].(map[string]any)
	if int(lkData["number"].(float64)) != 9203 {
		t.Errorf("Kunji lookup 乾宫甲流度 辰 预期 9203，实际: %v", lkData["number"])
	}

	// 5. /api/tiaowen/9203
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/api/tiaowen/9203", nil)
	r.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Errorf("GET /api/tiaowen/9203 code = %d", w.Code)
	}

	// 6. 双端登录隔离测试：普通用户访问管理端必须 403 Forbidden
	userToken, _ := storage.GenerateToken(100, "testuser", "user", "user", "", "")
	adminToken := superAdminTokenFromDB(t)

	wUserAccessAdmin := httptest.NewRecorder()
	reqUserAccessAdmin, _ := http.NewRequest("GET", "/api/admin/stats", nil)
	reqUserAccessAdmin.Header.Set("Authorization", "Bearer "+userToken)
	r.ServeHTTP(wUserAccessAdmin, reqUserAccessAdmin)
	if wUserAccessAdmin.Code != http.StatusForbidden {
		t.Errorf("普通用户访问管理后台接口应被拦截403，实际状态码: %d", wUserAccessAdmin.Code)
	}

	// 7. 管理员 Token 访问管理后台应 200 OK
	wAdminAccess := httptest.NewRecorder()
	reqAdminAccess, _ := http.NewRequest("GET", "/api/admin/stats", nil)
	reqAdminAccess.Header.Set("Authorization", "Bearer "+adminToken)
	r.ServeHTTP(wAdminAccess, reqAdminAccess)
	if wAdminAccess.Code != http.StatusOK {
		t.Errorf("管理员访问 /api/admin/stats 失败: %d", wAdminAccess.Code)
	}

	// 8. 批量删除接口回测
	batchReq := `{"ids": [999991, 999992]}`
	wBatchUser := httptest.NewRecorder()
	reqBatchUser, _ := http.NewRequest("POST", "/api/admin/records/user/batch-delete", strings.NewReader(batchReq))
	reqBatchUser.Header.Set("Authorization", "Bearer "+adminToken)
	reqBatchUser.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wBatchUser, reqBatchUser)
	if wBatchUser.Code != http.StatusOK {
		t.Errorf("用户测算记录批量删除接口失败: %d: %s", wBatchUser.Code, wBatchUser.Body.String())
	}

	wBatchGuest := httptest.NewRecorder()
	reqBatchGuest, _ := http.NewRequest("POST", "/api/admin/records/guest/batch-delete", strings.NewReader(batchReq))
	reqBatchGuest.Header.Set("Authorization", "Bearer "+adminToken)
	reqBatchGuest.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wBatchGuest, reqBatchGuest)
	if wBatchGuest.Code != http.StatusOK {
		t.Errorf("游客测算记录批量删除接口失败: %d: %s", wBatchGuest.Code, wBatchGuest.Body.String())
	}

	// 9. 静态页面与单二进制嵌入双模分发及 Cache-Control 响应头回测
	wStaticIndex := httptest.NewRecorder()
	reqStaticIndex, _ := http.NewRequest("GET", "/", nil)
	r.ServeHTTP(wStaticIndex, reqStaticIndex)
	if wStaticIndex.Code != http.StatusOK {
		t.Errorf("首页静态页面访问失败: %d", wStaticIndex.Code)
	}
	if !strings.Contains(wStaticIndex.Header().Get("Cache-Control"), "no-cache") {
		t.Errorf("HTML 页面必须携带 no-cache 控制头: %s", wStaticIndex.Header().Get("Cache-Control"))
	}

	wStaticAdmin := httptest.NewRecorder()
	reqStaticAdmin, _ := http.NewRequest("GET", "/admin", nil)
	r.ServeHTTP(wStaticAdmin, reqStaticAdmin)
	if wStaticAdmin.Code != http.StatusOK {
		t.Errorf("管理后台静态页面访问失败: %d", wStaticAdmin.Code)
	}

	// 10. 管理后台防 SQL 注入与非法表名/字段拦截回测
	wBadTable := httptest.NewRecorder()
	reqBadTable, _ := http.NewRequest("PATCH", "/api/admin/db/update/userdata/invalid_table/1", strings.NewReader(`{"name": "test"}`))
	reqBadTable.Header.Set("Authorization", "Bearer "+adminToken)
	reqBadTable.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wBadTable, reqBadTable)
	if wBadTable.Code != http.StatusBadRequest {
		t.Errorf("非法表名应返回 400 Bad Request，实际: %d", wBadTable.Code)
	}

	wBadCol := httptest.NewRecorder()
	reqBadCol, _ := http.NewRequest("PATCH", "/api/admin/db/update/userdata/user/1", strings.NewReader(`{"bad--column;": "test"}`))
	reqBadCol.Header.Set("Authorization", "Bearer "+adminToken)
	reqBadCol.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(wBadCol, reqBadCol)
	if wBadCol.Code != http.StatusBadRequest {
		t.Errorf("非法字段名注入应返回 400 Bad Request，实际: %d", wBadCol.Code)
	}

	t.Logf("PASS: API 集成、权限隔离、批量操作、静态分发与 SQL 防护全量通过")
}

func TestGuestRecordsRequireAdminAuth(t *testing.T) {
	initTestEnv(t)
	gin.SetMode(gin.TestMode)
	r := api.SetupRouter(filepath.Join("public"))
	request := func(token string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/api/cs/guest-records", nil)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		response := httptest.NewRecorder()
		r.ServeHTTP(response, req)
		return response
	}

	if got := request("").Code; got != http.StatusUnauthorized {
		t.Fatalf("匿名游客记录请求状态码 = %d，期望 %d", got, http.StatusUnauthorized)
	}
	userToken, err := storage.GenerateToken(100, "testuser", "user", "user", "", "")
	if err != nil {
		t.Fatalf("生成用户测试令牌失败: %v", err)
	}
	if got := request(userToken).Code; got != http.StatusForbidden {
		t.Fatalf("普通用户游客记录请求状态码 = %d，期望 %d", got, http.StatusForbidden)
	}
	adminToken := superAdminTokenFromDB(t)
	if got := request(adminToken).Code; got != http.StatusOK {
		t.Fatalf("管理员游客记录请求状态码 = %d，期望 %d", got, http.StatusOK)
	}
}

// 六亲爻链（docx §十二）：甲子年 → 水地比 → 最近世的父母爻乙巳 → 乾宫甲流度“巳”9253、坤宫甲流度“巳”9855。
func TestLiuQinChuKeBookExample(t *testing.T) {
	initTestEnv(t)
	sz := engine.SiZhu{
		Nian: engine.Pillar{Gan: "甲", Zhi: "子"}, Yue: engine.Pillar{Gan: "庚", Zhi: "午"},
		Ri: engine.Pillar{Gan: "乙", Zhi: "丑"}, Shi: engine.Pillar{Gan: "甲", Zhi: "申"},
	}
	items := engine.LiuqinChuKe(sz, 1924, "男")
	byItem := map[string]engine.LiuqinChuKeItem{}
	for _, it := range items {
		byItem[it.Item] = it
	}
	father, mother := byItem["父"], byItem["母"]
	if father.Gua != "水地比" || father.Chosen == nil || father.Chosen.Zhi != "巳" || father.Hit == nil || father.Hit.Number != 9253 {
		t.Errorf("父 = %+v，书例应为 水地比/巳/9253", father)
	}
	if mother.Chosen == nil || mother.Chosen.Zhi != "巳" || mother.Hit == nil || mother.Hit.Number != 9855 {
		t.Errorf("母 = %+v，书例应为 巳/9855", mother)
	}
	art, _ := storage.GetArticleFromCache(9253)
	if art == nil || !strings.Contains(art.OriginalText, "蛇") {
		t.Errorf("9253 条文应含“蛇”，实际 %+v", art)
	}
}

// 六亲爻链对已知六亲事实的情况（仅记录，不作断言）：初刻是否就是事实本身，不是则差几格。
// docx 只说“初刻不中可推进”，推进量与方向未定，所以这里不把它当通过/失败。
func TestLiuQinChuKeAgainstKnownFacts(t *testing.T) {
	initTestEnv(t)
	type c struct {
		name           string
		sz             engine.SiZhu
		year           int
		father, mother string
	}
	mk := func(a, b, c2, d string) engine.SiZhu {
		r := []rune(a + b + c2 + d)
		return engine.SiZhu{
			Nian: engine.Pillar{Gan: string(r[0]), Zhi: string(r[1])}, Yue: engine.Pillar{Gan: string(r[2]), Zhi: string(r[3])},
			Ri: engine.Pillar{Gan: string(r[4]), Zhi: string(r[5])}, Shi: engine.Pillar{Gan: string(r[6]), Zhi: string(r[7])},
		}
	}
	cases := []c{
		{"灵遁者戊辰", mk("戊辰", "己未", "丁卯", "辛丑"), 1988, "辰", "酉"},
		{"曹展硕丁巳", mk("丁巳", "丙午", "壬寅", "辛丑"), 1917, "寅", "戌"},
		{"曹展硕壬寅", mk("壬寅", "戊申", "壬辰", "辛丑"), 1902, "寅", "戌"},
	}
	idx := func(z string) int {
		for i, v := range engine.ZodiacList {
			if v == z {
				return i
			}
		}
		return -1
	}
	for _, cs := range cases {
		for _, it := range engine.LiuqinChuKe(cs.sz, cs.year, "男") {
			if it.Item != "父" && it.Item != "母" {
				continue
			}
			want := cs.father
			if it.Item == "母" {
				want = cs.mother
			}
			if it.Chosen == nil {
				t.Logf("%s %s：%s %s宫 %s；%s", cs.name, it.Item, it.Gua, it.Palace, it.Pillar, it.Note)
				continue
			}
			step := (idx(want) - idx(it.Chosen.Zhi) + 12) % 12
			t.Logf("%s %s：%s(%s宫) 取%d爻 %s → 初刻 %v，事实 %s，需顺推 %d 格", cs.name, it.Item, it.Gua, it.Palace, it.Chosen.Pos, it.Chosen.Zhi, it.Hit != nil, want, step)
		}
	}
}

// 独立来源（网络转载的《铁板神数详细取法》等，非大公开原书页，版本可能有差异）：
//   - 天地否卦，父母爻为乙未，查乾宫甲流度“未”得 9353“父命羊年生方合”，坤宫甲流度“未”得 9955；
//   - 乾宫甲流度 子9003 起每格加 50（共 12 格），坤宫甲流度 子9605 起每格加 50。
//
// 用来旁证六亲爻链从“卦”到“初刻”的选爻与表数据（最近世的父母爻：初爻未，而不是上爻戌）。
// 注意：该来源称“乙未年生人起天地否”，而 docx 的起卦规则对乙未（奇数和 5 须寄宫）得坤为地，
// 两家起卦在五寄宫上不同，此处不断言起卦，只从卦开始核对。
func TestLiuQinChainIndependentSource(t *testing.T) {
	initTestEnv(t)
	g, ok := engine.BuildLiuqinGua("乾", "坤")
	if !ok || g.Name != "否" || g.Palace != "乾" {
		t.Fatalf("否卦排盘 = %+v ok=%v", g, ok)
	}
	c := g.NearestQinYao("父母", true)
	if len(c) != 1 || c[0].Pos != 1 || c[0].Zhi != "未" {
		t.Fatalf("否卦最近世的父母爻 = %+v，独立来源为 初爻乙未", c)
	}
	if h := engine.KunjiLookup("乾宫甲流度", c[0].Zhi, true); h == nil || h.Number != 9353 {
		t.Errorf("乾宫甲流度 未 = %+v，独立来源为 9353", h)
	}
	if h := engine.KunjiLookup("坤宫甲流度", c[0].Zhi, true); h == nil || h.Number != 9955 {
		t.Errorf("坤宫甲流度 未 = %+v，独立来源为 9955", h)
	}
	for i, z := range engine.ZodiacList {
		if h := engine.KunjiLookup("乾宫甲流度", z, true); h == nil || h.Number != 9003+50*i {
			t.Errorf("乾宫甲流度 %s = %+v，独立来源为 %d", z, h, 9003+50*i)
		}
		if h := engine.KunjiLookup("坤宫甲流度", z, true); h == nil || h.Number != 9605+50*i {
			t.Errorf("坤宫甲流度 %s = %+v，独立来源为 %d", z, h, 9605+50*i)
		}
	}
}

// 测算接口新增 data.liuqinChuKe：六亲爻链的推导记录，填了亲属生肖时带“顺推格数”。
func TestCalculateReturnsLiuqinChuKe(t *testing.T) {
	initTestEnv(t)
	gin.SetMode(gin.TestMode)
	r := api.SetupRouter(filepath.Join("public"))
	body := `{"year":1988,"month":7,"day":11,"hour":1,"minute":30,"gender":"男","fatherZodiac":"龙","motherZodiac":"鸡"}`
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/calculate", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("POST /api/calculate code=%d body=%s", w.Code, w.Body.String())
	}
	var res struct {
		Data struct {
			LiuqinChuKe []struct {
				Item   string `json:"item"`
				Gua    string `json:"gua"`
				Palace string `json:"palace"`
				Fact   string `json:"fact"`
				Steps  *int   `json:"steps"`
				Text   string `json:"text"`
				Note   string `json:"note"`
				Hit    *struct {
					Number int `json:"number"`
				} `json:"hit"`
			} `json:"liuqinChuKe"`
			GuaInfo struct {
				WinterHalf *bool `json:"winterHalf"`
				YangMonth  *bool `json:"yangMonth"`
			} `json:"guaInfo"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	got := map[string]int{}
	for _, it := range res.Data.LiuqinChuKe {
		if it.Gua == "" || it.Palace == "" {
			t.Errorf("%s 缺卦或宫: %+v", it.Item, it)
		}
		if it.Hit == nil {
			// 卦中没有对应六亲爻（伏神）或并列时不查表，必须说明原因。灵遁者日柱丁卯起水山蹇，兑宫无木爻，妻属此情形。
			if it.Note == "" {
				t.Errorf("%s 未查表却没有说明: %+v", it.Item, it)
			}
			continue
		}
		if it.Text == "" {
			t.Errorf("%s 命中 %d 却没有条文原文", it.Item, it.Hit.Number)
		}
		got[it.Item] = it.Hit.Number
		if (it.Item == "父" || it.Item == "母") && (it.Steps == nil || it.Fact == "") {
			t.Errorf("%s 填了生肖却没有 steps: %+v", it.Item, it)
		}
	}
	if len(res.Data.LiuqinChuKe) != 3 || got["父"] == 0 || got["母"] == 0 { // 父、母、妻 三条，父母必须查到
		t.Errorf("liuqinChuKe = %+v 命中 %v，应有 父 母 妻 三条且父母已查到", res.Data.LiuqinChuKe, got)
	}
	if res.Data.GuaInfo.WinterHalf == nil || res.Data.GuaInfo.YangMonth == nil {
		t.Errorf("guaInfo 应带 winterHalf、yangMonth 字段")
	}
}

// docx §十三 皇极书例（乙丑 己卯 辛未 甲午）：初刻 9615 母命丙子；不中推进 30 分 9645 母命壬子……
// 条文库中 9615/9645/9675/9705 的库文已与书、与推进规律核对。
func TestHuangJiKaoKeMotherBookExample(t *testing.T) {
	initTestEnv(t)
	sz := engine.SiZhu{
		Nian: engine.Pillar{Gan: "乙", Zhi: "丑"}, Yue: engine.Pillar{Gan: "己", Zhi: "卯"},
		Ri: engine.Pillar{Gan: "辛", Zhi: "未"}, Shi: engine.Pillar{Gan: "甲", Zhi: "午"},
	}
	cases := []struct {
		fact string
		step int
		no   int
		text string
	}{
		{"子", 0, 9615, "母命丙子"},
		{"鼠", 0, 9615, "母命丙子"},
		{"壬子", 1, 9645, "母命壬子"},
		{"丑", 2, 9675, "母命己丑"},
		{"虎", 3, 9705, "母命虎年"},
	}
	for _, c := range cases {
		got := engine.HuangJiKaoKeMother(sz, c.fact)
		if got == nil || !got.Found || got.Step != c.step || got.Number != c.no || !strings.Contains(got.Text, c.text) {
			t.Errorf("母命 %s：期望 第%d步 %d %s，实际 %+v", c.fact, c.step, c.no, c.text, got)
		}
	}
	if got := engine.HuangJiKaoKeMother(sz, "<script>"); got == nil || got.Found || got.Fact != "" {
		t.Errorf("无法识别的生肖应被忽略且不回显: %+v", got)
	}
	// 未能核实：书例“9615 + 会数 900 = 10515，此命生人五旬之外必扬眉”，本库 10515 的库文不是这句。
	hj := engine.CalculateHuangJi(sz, 0)
	art, _ := storage.GetArticleFromCache(hj.Detail.KaoFuMuHui)
	if hj.Detail.KaoFuMuHui != 10515 || art == nil {
		t.Fatalf("会数加法应得 10515，实际 %d", hj.Detail.KaoFuMuHui)
	}
	if strings.Contains(art.OriginalText, "五旬之外必扬眉") {
		t.Logf("10515 与书例一致")
	} else {
		t.Logf("未能核实：书例称 10515 为“此命生人五旬之外必扬眉”，本库实为 %q；会数之后的加数链不输出为结论", art.OriginalText)
	}
}

// 测算接口 data.videoMethod：四柱八条必有；填 videoBasis 才演算基数，且始终标“未验证”。
func TestCalculateReturnsVideoMethod(t *testing.T) {
	initTestEnv(t)
	gin.SetMode(gin.TestMode)
	r := api.SetupRouter(filepath.Join("public"))
	post := func(body string) (verdict string, nPillars int, basis map[string]any) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/calculate", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		if w.Code != 200 {
			t.Fatalf("POST /api/calculate code=%d body=%s", w.Code, w.Body.String())
		}
		var res struct {
			Data struct {
				VideoMethod *struct {
					Verdict string           `json:"verdict"`
					Pillars []map[string]any `json:"pillars"`
					Basis   map[string]any   `json:"basis"`
				} `json:"videoMethod"`
			} `json:"data"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
			t.Fatal(err)
		}
		if res.Data.VideoMethod == nil {
			t.Fatalf("响应缺 videoMethod: %s", w.Body.String())
		}
		return res.Data.VideoMethod.Verdict, len(res.Data.VideoMethod.Pillars), res.Data.VideoMethod.Basis
	}
	v, n, basis := post(`{"year":1988,"month":7,"day":11,"hour":1,"minute":30,"gender":"男"}`)
	if n != 4 || basis != nil || !strings.Contains(v, "未验证") {
		t.Errorf("未填基数：柱数=%d basis=%v verdict=%q", n, basis, v)
	}
	_, _, basis = post(`{"year":1988,"month":7,"day":11,"hour":1,"minute":30,"gender":"男","videoBasis":9003}`)
	if basis == nil || int(basis["number"].(float64)) != 1387 {
		t.Errorf("videoBasis=9003 应得 1387，实际 %v", basis)
	}
	_, _, basis = post(`{"year":1988,"month":7,"day":11,"hour":1,"minute":30,"gender":"男","videoBasis":9999}`)
	if basis == nil || basis["status"] != engine.VideoStatusUnresolved {
		t.Errorf("videoBasis=9999 应如实返回视频未给规则，实际 %v", basis)
	}
}

// 值年卦分支是留口：接口必须如实回传“未实现”，不得带任何卦或断语。
func TestCalculateReturnsZhiNianBranchStub(t *testing.T) {
	initTestEnv(t)
	gin.SetMode(gin.TestMode)
	r := api.SetupRouter(filepath.Join("public"))
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/calculate", strings.NewReader(`{"year":1988,"month":7,"day":11,"hour":1,"minute":30,"gender":"男"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	var res struct {
		Data struct {
			ZhiNianBranch *struct {
				Implemented bool     `json:"implemented"`
				Providers   []string `json:"providers"`
				Note        string   `json:"note"`
			} `json:"zhiNianBranch"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil || res.Data.ZhiNianBranch == nil {
		t.Fatalf("响应缺 zhiNianBranch: err=%v body=%s", err, w.Body.String())
	}
	zb := res.Data.ZhiNianBranch
	if zb.Implemented || len(zb.Providers) != 0 || !strings.Contains(zb.Note, "未建立") {
		t.Errorf("zhiNianBranch = %+v，应如实为未实现", zb)
	}
}

// 计算接口应带十九法第一、二法号头；书例（阳男 1968-03-03 00:30）七个号逐项一致。
func TestCalculateReturnsBook19First(t *testing.T) {
	initTestEnv(t)
	gin.SetMode(gin.TestMode)
	r := api.SetupRouter(filepath.Join("public"))
	body := `{"year":1968,"month":3,"day":3,"hour":0,"minute":30,"gender":"男","age":40}`
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/calculate", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	var m map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil || m["success"] != true {
		t.Fatalf("calculate 失败 code=%d body=%s", w.Code, w.Body.String())
	}
	data := m["data"].(map[string]any)
	b, ok := data["book19First"].(map[string]any)
	if !ok {
		t.Fatalf("响应缺少 book19First：%v", data["book19First"])
	}
	nums := b["numbers"].([]any)
	want := []int{2634, 1356, 1452, 2639, 8389, 8293, 4226}
	if len(nums) != len(want) {
		t.Fatalf("应有 %d 个号，实际 %d", len(want), len(nums))
	}
	for i, w := range want {
		if int(nums[i].(map[string]any)["no"].(float64)) != w {
			t.Errorf("第 %d 项应为 %d，实际 %v", i+1, w, nums[i])
		}
	}
	if !strings.Contains(b["verdict"].(string), "未验证") {
		t.Errorf("verdict 必须如实标“未验证”：%v", b["verdict"])
	}
}
