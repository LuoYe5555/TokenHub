package gateway

import (
	"testing"
	"time"
)

// 探测失败退避：连续失败达到阈值触发、翻倍递增、探测成功清零。
func TestProbeBackoff(t *testing.T) {
	g := &Gateway{}

	if g.probeBackoffActive("m") {
		t.Fatal("初始不应处于退避期")
	}
	// 第 1 次失败：未达阈值，不退避
	g.pjProbeFailMark("m")
	if g.probeBackoffActive("m") {
		t.Fatal("第 1 次失败不应触发退避")
	}
	// 第 2 次失败：触发退避（5 分钟起步）
	g.pjProbeFailMark("m")
	if !g.probeBackoffActive("m") {
		t.Fatal("连续 2 次失败应触发退避")
	}
	f1 := g.pjProbeFails["m"]
	if f1.count != 2 {
		t.Fatalf("失败计数应为 2，got %d", f1.count)
	}
	// 第 3 次失败：退避窗口翻倍（10 分钟）
	g.pjProbeFailMark("m")
	f3 := g.pjProbeFails["m"]
	if f3.count != 3 {
		t.Fatalf("失败计数应为 3，got %d", f3.count)
	}
	w3 := time.Until(f3.retryAfter)
	if w3 <= 0 {
		t.Fatalf("退避截止时间应在未来: %v", w3)
	}
	// 清零后不再退避
	g.pjProbeFailClear("m")
	if g.probeBackoffActive("m") {
		t.Fatal("清零后不应处于退避期")
	}
	if _, ok := g.pjProbeFails["m"]; ok {
		t.Fatal("清零后应删除退避状态")
	}
}

// 不同模型的退避状态互不影响。
func TestProbeBackoffPerModel(t *testing.T) {
	g := &Gateway{}
	g.pjProbeFailMark("a")
	g.pjProbeFailMark("a")
	if !g.probeBackoffActive("a") {
		t.Fatal("模型 a 应处于退避期")
	}
	if g.probeBackoffActive("b") {
		t.Fatal("模型 b 不应受模型 a 退避影响")
	}
}
