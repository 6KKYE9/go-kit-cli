package main

import (
	"strings"
	"testing"
	"time"
)

func TestNewUUIDFormat(t *testing.T) {
	id, err := newUUID()
	if err != nil {
		t.Fatal(err)
	}
	// 标准 v4 形如 xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx
	if len(id) != 36 {
		t.Fatalf("UUID 长度应为 36，实际 %d: %s", len(id), id)
	}
	if id[14] != '4' {
		t.Fatalf("版本位应为 4，实际 %c", id[14])
	}
	if id[19] != '8' && id[19] != '9' && id[19] != 'a' && id[19] != 'b' {
		t.Fatalf("变体位异常: %c", id[19])
	}
}

func TestJWTRoundTrip(t *testing.T) {
	claims := map[string]any{"sub": "tester", "exp": time.Now().Add(time.Hour).Unix()}
	tok, err := signJWT(claims, "k")
	if err != nil {
		t.Fatal(err)
	}
	got, err := parseJWT(tok, "k")
	if err != nil {
		t.Fatal(err)
	}
	if got["sub"] != "tester" {
		t.Fatalf("claims 解析错误: %v", got)
	}
}

func TestJWTBadSecret(t *testing.T) {
	tok, _ := signJWT(map[string]any{"a": 1}, "right")
	if _, err := parseJWT(tok, "wrong"); err == nil {
		t.Fatal("密钥错误应当校验失败")
	}
}

func TestLineDiff(t *testing.T) {
	a := []string{"x", "y", "z"}
	b := []string{"x", "Y", "z"}
	out := lineDiff(a, b)
	joined := strings.Join(out, "\n")
	if !strings.Contains(joined, "- y") || !strings.Contains(joined, "+ Y") {
		t.Fatalf("差异结果异常: %v", out)
	}
}

func TestParseCronEveryHour(t *testing.T) {
	c, err := parseCron("0 * * * *")
	if err != nil {
		t.Fatal(err)
	}
	if len(c.minute) != 1 || !c.minute[0] {
		t.Fatal("分字段应只有 0")
	}
	tm, ok := nextCron(c, time.Date(2026, 1, 1, 10, 30, 0, 0, time.UTC))
	if !ok {
		t.Fatal("应能找到下次触发")
	}
	if tm.Minute() != 0 || tm.Hour() != 11 {
		t.Fatalf("期望下一个整点 11:00，实际 %s", tm.Format("15:04"))
	}
}

func TestParseCronStep(t *testing.T) {
	c, err := parseCron("*/15 9 * * 1-5")
	if err != nil {
		t.Fatal(err)
	}
	if len(c.minute) != 4 {
		t.Fatalf("*/15 应有 4 个分钟值，实际 %d", len(c.minute))
	}
	if len(c.dow) != 5 {
		t.Fatalf("周一到周五应 5 个值，实际 %d", len(c.dow))
	}
}
