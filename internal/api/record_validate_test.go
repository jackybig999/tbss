package api

import "testing"

func TestValidateUserRecord(t *testing.T) {
	sizhu := map[string]any{"nian": "庚午"}
	cases := []struct {
		name             string
		date, tm, gender string
		sizhu            any
		wantErr          bool
	}{
		{"正常", "1990-05-15", "12:30", "男", sizhu, false},
		{"时间可空", "1990-05-15", "", "女", sizhu, false},
		{"日期为空", "", "12:30", "男", sizhu, true},
		{"日期不存在", "1990-02-31", "12:30", "男", sizhu, true},
		{"日期格式错", "1990/05/15", "12:30", "男", sizhu, true},
		{"时间格式错", "1990-05-15", "25:99", "男", sizhu, true},
		{"性别非法", "1990-05-15", "12:30", "x", sizhu, true},
		{"性别为空", "1990-05-15", "12:30", "", sizhu, true},
		{"四柱缺失", "1990-05-15", "12:30", "男", nil, true},
	}
	for _, c := range cases {
		err := validateUserRecord(c.date, c.tm, c.gender, c.sizhu)
		if (err != nil) != c.wantErr {
			t.Errorf("%s: err=%v wantErr=%v", c.name, err, c.wantErr)
		}
	}
}

func TestAnyToText(t *testing.T) {
	if anyToText(nil) != "" {
		t.Error("nil 应为空串，不能写成 <nil>")
	}
	if anyToText(float64(1711)) != "1711" || anyToText("3") != "3" {
		t.Error("数字/字符串应原样转文本")
	}
}
