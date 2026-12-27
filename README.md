# go-countwords

一堆文本要处理，开编辑器点来点去太慢，命令行一把梭最省事。

﻿统计词频，按出现次数从高到低排，同次数按字母序。加 -n 只看前几名。

用法：
  cat 文章.txt | go-countwords
  cat 文章.txt | go-countwords -n 20
  cat 文章.txt | go-countwords -min 3          # 只看出现 3 次以上的词
  cat 文章.txt | go-countwords -len 4          # 只统计 4 个字母的词
  cat 文章.txt | go-countwords -csv            # 输出 词,次数
  cat 文章.txt | go-countwords -r              # 按词长度分组，看每组总次数
  cat 文章.txt | go-countwords -json           # 用 JSON 输出

参数：
  -n N       只显示前 N 个（0 表示全部）
  -min N     只显示出现次数不少于 N 的词
  -len N     只统计指定长度的词（0 表示不限制）
  -csv       用 词,次数 的 CSV 格式输出
  -r         按词长度分组，统计每组总次数
  -json      用 JSON 输出统计结果

测试：
  go test
