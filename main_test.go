package main

import (
	"strings"
	"testing"
)

func TestCountWords(t *testing.T) {
	counts := countWords("Go go GO lang Lang go", 1, 0)
	if counts["go"] != 4 {
		t.Fatalf("go 应出现 4 次，实际 %d", counts["go"])
	}
	if counts["lang"] != 2 {
		t.Fatalf("lang 应出现 2 次，实际 %d", counts["lang"])
	}
}

func TestCountWordsMin(t *testing.T) {
	// 只保留出现 >=2 次的词，go(4) 留、lang(2) 留、其余低频被删
	counts := countWords("go go go go lang lang hi", 2, 0)
	if _, ok := counts["hi"]; ok {
		t.Fatalf("hi 只出现 1 次应被过滤掉")
	}
	if counts["go"] != 4 {
		t.Fatalf("go 应保留，实际 %d", counts["go"])
	}
}

func TestCountWordsLen(t *testing.T) {
	// 只统计长度为 2 的词
	counts := countWords("go hi aaa go hi", 1, 2)
	if counts["go"] != 2 || counts["hi"] != 2 {
		t.Fatalf("长度2的词统计不符: %#v", counts)
	}
	if _, ok := counts["aaa"]; ok {
		t.Fatalf("aaa 长度3应被排除")
	}
}

func TestSorted(t *testing.T) {
	counts := map[string]int{"a": 1, "b": 3, "c": 3}
	ranked := sorted(counts)
	if ranked[0].Count != 3 {
		t.Fatalf("最高频应在前: %#v", ranked)
	}
	if ranked[1].Word != "c" || ranked[2].Word != "a" {
		t.Fatalf("同频应按字母序: %#v", ranked)
	}
}

func TestJsonMarshal(t *testing.T) {
	out, err := jsonMarshal([]struct {
		W string `json:"word"`
		C int    `json:"count"`
	}{{"go", 4}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "\"word\": \"go\"") {
		t.Fatalf("JSON 应含 word 字段: %s", out)
	}
}

func TestCountWordsByLen(t *testing.T) {
	// 验证按词长度分组的逻辑：go(2)x2、lang(4)x1
	counts := countWords("go go lang", 1, 0)
	byLenMap := map[int]int{}
	for w, c := range counts {
		byLenMap[len(w)] += c
	}
	if byLenMap[2] != 2 || byLenMap[4] != 1 {
		t.Fatalf("按长度分组不符: %#v", byLenMap)
	}
}
