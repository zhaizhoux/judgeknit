# judgeknit

**纯 Go 零依赖 LLM-as-a-Judge 偏见与校准审计 CLI —— 无需 Python/SciPy，毫秒级量化位置偏见、冗长偏见、自我偏好、打分塌缩与人机一致性（Cohen's κ / QWK / Spearman ρ）。**

## 核心特性

- **6 项高信号裁判审计规则（`JK001`–`JK006`）**：
  - `JK001` 位置偏见：统计 A/B 与 B/A 交换顺序后的翻转率及首因（Primacy）/近因（Recency）倾向；
  - `JK002` 冗长偏见：对比裁判偏爱更长回答的比例及字数-分数 Spearman ρ / Pearson r 相关性；
  - `JK003` 人机一致性不足：内置精确 Cohen's κ、二次加权 Kappa（QWK）、Spearman ρ 与 MAE；
  - `JK004` 自我偏好：检测裁判模型偏袒同家族候选模型的溢价幅度；
  - `JK005` 评分塌缩：识别超过 65% 分数堆积在单一分档导致区分度失效；
  - `JK006` 系统宽严漂移：识别裁判均分相对人工标注的系统性偏移。
- **零 CDN SVG 校准仪表盘**：支持 Table / JSON / PR Markdown / 离线单文件 SVG HTML 报告。

## 快速开始

```bash
go install github.com/zhaizhoux/judgeknit/cmd/judgeknit@latest

# 1) 100% 离线体验未校准裁判 vs 校准裁判对比演示
judgeknit demo --html calibration.html

# 2) 在 CI 中审计 LLM-as-a-Judge 日志
judgeknit audit eval_judgments.jsonl --fail-on high --format markdown
```

## 开源协议

MIT License — 详见 [LICENSE](LICENSE)。
