package data

import (
	"path/filepath"
	"runtime"
	"testing"
)

func TestMagicResAndDefOptionUTF8(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	dir := filepath.Join(filepath.Dir(file), "..", "..", "..", "gamedata")
	m, _ := LoadMagic(dir)
	x := m[280]
	if x == nil {
		t.Fatal("magic 280 missing")
	}
	if x.Func != "MAGIC_ResAndDef" {
		t.Fatalf("func=%q", x.Func)
	}
	if x.Option != "100 吸 turn 1" {
		t.Fatalf("option=%q runes=%v", x.Option, []rune(x.Option))
	}
	y := m[250]
	if y == nil || y.Option != "吸  turn 1" && y.Option != "吸 turn 1" {
		t.Fatalf("magicdef option=%q", y.Option)
	}
}
