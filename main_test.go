package main

import "testing"

func TestCountWords(t *testing.T) {
	counts := countWords("Go go GO lang Lang go")
	if counts["go"] != 4 {
		t.Fatalf("go 应出现 4 次，实际 %d", counts["go"])
	}
	if counts["lang"] != 2 {
		t.Fatalf("lang 应出现 2 次，实际 %d", counts["lang"])
	}
}

func TestSorted(t *testing.T) {
	counts := map[string]int{"a": 1, "b": 3, "c": 3}
	ranked := sorted(counts)
	// 频率高的在前面，同频按字母序
	if ranked[0].Count != 3 {
		t.Fatalf("最高频应在前: %#v", ranked)
	}
	if ranked[1].Word != "c" || ranked[2].Word != "a" {
		t.Fatalf("同频应按字母序: %#v", ranked)
	}
}
