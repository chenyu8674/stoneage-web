package main

import (
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

// config.local.yaml 只写 rules 的一两项时，其余的项目要保留原来的值。
func TestRulesPartialOverride(t *testing.T) {
	cfg := defaultConfig()
	if err := yaml.Unmarshal([]byte("rules:\n  expRate: 2.5\n  shareExp: false\n"), &cfg); err != nil {
		t.Fatal(err)
	}
	r, err := cfg.Rules.world()
	if err != nil {
		t.Fatal(err)
	}
	if r.ExpRate != 2.5 || r.ShareExp || r.TurnTime != 30*time.Second || r.GroundGold != 1800*time.Second || r.FamilyFee != 10000 {
		t.Errorf("盖掉两项后的规则不对：%+v", r)
	}
	cfg.Rules.TurnTime = 1
	if _, err := cfg.Rules.world(); err == nil {
		t.Error("turnTime 1 秒应该不行")
	}
}

func TestApplyCloud(t *testing.T) {
	cfg := defaultConfig()
	t.Setenv("PORT", "")
	applyCloud(&cfg)
	if cfg.Addr != "127.0.0.1:8800" {
		t.Fatalf("没设 PORT 时应保持本机地址，得到 %s", cfg.Addr)
	}
	t.Setenv("PORT", "8800")
	applyCloud(&cfg)
	if cfg.Addr != "0.0.0.0:8800" {
		t.Fatalf("PORT 应改听所有网卡，得到 %s", cfg.Addr)
	}
	cfg = defaultConfig()
	t.Setenv("PORT", "nope")
	applyCloud(&cfg)
	if cfg.Addr != "127.0.0.1:8800" || len(cfg.Warnings) != 1 {
		t.Fatalf("坏的 PORT 不应改地址：%s %v", cfg.Addr, cfg.Warnings)
	}
}
