package main

import (
	"testing"

	"tbgo/internal/engine"
)

// 条文 1001 标签为“47岁”，1004 为“21岁、22岁”（来自库内 age_info）；
// 1002 无标签。核对函数必须据此给出确定结果。
func TestAgeTagCheck(t *testing.T) {
	initTestEnv(t)
	cases := []struct {
		no, age int
		want    string
	}{
		{1001, 47, engine.AgeMatch},
		{1001, 46, engine.AgeNear},
		{1001, 48, engine.AgeNear},
		{1001, 30, engine.AgeMismatch},
		{1004, 21, engine.AgeMatch},
		{1004, 22, engine.AgeMatch},
		{1004, 23, engine.AgeNear},
		{1004, 24, engine.AgeMismatch},
		{1002, 10, engine.AgeNoTag},
		{99999999, 10, engine.AgeNoTag},
	}
	for _, c := range cases {
		if got := engine.AgeTagCheck(c.no, c.age); got != c.want {
			t.Errorf("AgeTagCheck(%d,%d)=%s，应为 %s", c.no, c.age, got, c.want)
		}
	}
}
