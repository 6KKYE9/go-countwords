package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
)

// 按非字母数字把文本切成词，统计频率（忽略大小写）
// minCount 过滤掉出现次数低于它的词；wordLen>0 时只统计该长度的词
func countWords(text string, minCount, wordLen int) map[string]int {
	re := regexp.MustCompile(`[[:alnum:]]+`)
	counts := map[string]int{}
	for _, w := range re.FindAllString(text, -1) {
		w = strings.ToLower(w)
		if wordLen > 0 && len(w) != wordLen {
			continue
		}
		counts[w]++
	}
	if minCount > 1 {
		for k, c := range counts {
			if c < minCount {
				delete(counts, k)
			}
		}
	}
	return counts
}

// 按频率从高到低，频率相同按字母序
func sorted(counts map[string]int) []struct {
	Word  string
	Count int
} {
	type kv struct {
		Word  string
		Count int
	}
	pairs := make([]kv, 0, len(counts))
	for w, c := range counts {
		pairs = append(pairs, kv{w, c})
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].Count == pairs[j].Count {
			return pairs[i].Word < pairs[j].Word
		}
		return pairs[i].Count > pairs[j].Count
	})
	res := make([]struct {
		Word  string
		Count int
	}, len(pairs))
	for i, p := range pairs {
		res[i] = p
	}
	return res
}

// jsonMarshal 统一用缩进输出，避免各处重复处理错误
func jsonMarshal(v interface{}) (string, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func main() {
	top := flag.Int("n", 10, "只显示前 N 个（0 表示全部）")
	minCount := flag.Int("min", 1, "只显示出现次数不少于这个数的词")
	wordLen := flag.Int("len", 0, "只统计指定长度的词（0 表示不限制）")
	csv := flag.Bool("csv", false, "用 词,次数 的 CSV 格式输出")
	byLen := flag.Bool("r", false, "按词长度分组，统计每组总次数（而不是列出每个词）")
	jsonOut := flag.Bool("json", false, "用 JSON 输出统计结果")
	flag.Parse()

	var b strings.Builder
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		b.WriteString(sc.Text())
		b.WriteByte(' ')
	}
	if err := sc.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "读输入出错: %v\n", err)
		os.Exit(1)
	}
	counts := countWords(b.String(), *minCount, *wordLen)

	if *byLen {
		// 按词长度分组，每组累加次数
		byLenMap := map[int]int{}
		for w, c := range counts {
			byLenMap[len(w)] += c
		}
		type kv struct {
			Len   int `json:"len"`
			Count int `json:"count"`
		}
		pairs := make([]kv, 0, len(byLenMap))
		for l, c := range byLenMap {
			pairs = append(pairs, kv{l, c})
		}
		sort.Slice(pairs, func(i, j int) bool { return pairs[i].Len < pairs[j].Len })
		if *jsonOut {
			out, _ := jsonMarshal(pairs)
			fmt.Println(out)
			return
		}
		for _, p := range pairs {
			fmt.Printf("长度 %2d 的词共出现 %d 次\n", p.Len, p.Count)
		}
		return
	}

	ranked := sorted(counts)
	if *top > 0 && *top < len(ranked) {
		ranked = ranked[:*top]
	}
	if *jsonOut {
		type item struct {
			Word  string `json:"word"`
			Count int    `json:"count"`
		}
		items := make([]item, len(ranked))
		for i, p := range ranked {
			items[i] = item{p.Word, p.Count}
		}
		out, _ := jsonMarshal(items)
		fmt.Println(out)
		return
	}
	for _, p := range ranked {
		if *csv {
			fmt.Printf("%s,%d\n", p.Word, p.Count)
		} else {
			fmt.Printf("%-15s %d\n", p.Word, p.Count)
		}
	}
}
