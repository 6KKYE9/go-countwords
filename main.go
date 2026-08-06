package main

import (
	"bufio"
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

func main() {
	top := flag.Int("n", 10, "只显示前 N 个（0 表示全部）")
	minCount := flag.Int("min", 1, "只显示出现次数不少于这个数的词")
	wordLen := flag.Int("len", 0, "只统计指定长度的词（0 表示不限制）")
	csv := flag.Bool("csv", false, "用 词,次数 的 CSV 格式输出")
	flag.Parse()

	var b strings.Builder
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		b.WriteString(sc.Text())
		b.WriteByte(' ')
	}
	counts := countWords(b.String(), *minCount, *wordLen)
	ranked := sorted(counts)
	if *top > 0 && *top < len(ranked) {
		ranked = ranked[:*top]
	}
	for _, p := range ranked {
		if *csv {
			fmt.Printf("%s,%d\n", p.Word, p.Count)
		} else {
			fmt.Printf("%-15s %d\n", p.Word, p.Count)
		}
	}
}
