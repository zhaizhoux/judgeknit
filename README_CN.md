# judgeknit

[![CI](https://github.com/zhaizhoux/judgeknit/actions/workflows/ci.yml/badge.svg)](https://github.com/zhaizhoux/judgeknit/actions/workflows/ci.yml)
[![Live Playground](https://img.shields.io/badge/在线体验-Live_Playground-fbbf24?style=flat&logo=googlechrome&logoColor=black)](https://zhaizhoux.github.io/judgeknit/)

**[立即打开在线校准仪表盘 Playground（纯浏览器本地运行）&rarr;](https://zhaizhoux.github.io/judgeknit/)** &nbsp;|&nbsp; [English Documentation (README.md)](README.md)

<p align="center">
  <img src="./assets/demo.svg" alt="judgeknit 演示：LLM-as-a-Judge 偏差与校准审计" width="100%"/>
</p>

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
# Homebrew (macOS / Linux，无需安装 Go 环境)
brew install zhaizhoux/tap/judgeknit

# 或使用 Go 安装（全平台预编译二进制见 GitHub Releases）
go install github.com/zhaizhoux/judgeknit/cmd/judgeknit@latest

# 1) 100% 离线体验未校准裁判 vs 校准裁判对比演示
judgeknit demo --html calibration.html

# 2) 在 CI 中审计 LLM-as-a-Judge 日志
judgeknit audit eval_judgments.jsonl --fail-on high --format markdown
```

---

## 相关零依赖 AI Agent 工程工具矩阵

支持 Homebrew（`brew tap zhaizhoux/tap`）或 Go 一键安装，同属纯 Go 标准库零依赖的 AI 编程助手工具套件：

| 工具 | 解决的核心痛点 | 在线体验 / 安装 |
| :--- | :--- | :--- |
| **[`mcpcast`](https://github.com/zhaizhoux/mcpcast)** | 一次编写 MCP 配置 -> 确定性编译同步至 **Claude Code / Cursor / VS Code / Windsurf / Codex TOML** + 7 项安全审计 | [在线 Playground](https://zhaizhoux.github.io/mcpcast/) · `brew install zhaizhoux/tap/mcpcast` |
| **[`ruleweld`](https://github.com/zhaizhoux/ruleweld)** | 一次编写编码规则 -> 编译至 `CLAUDE.md`、`.cursor/rules/*.mdc`、`AGENTS.md`、Copilot 与 Windsurf + SARIF 2.1.0 CI 门禁 | [在线 Playground](https://zhaizhoux.github.io/ruleweld/) · `brew install zhaizhoux/tap/ruleweld` |
| **[`mojiguard`](https://github.com/zhaizhoux/mojiguard)** | 拦截大模型工具调用中的 `\uXXXX` 转义泄漏、单半字节中日韩字符漂移、乱码与 BiDi 隐藏字符 | `brew install zhaizhoux/tap/mojiguard` |
| **[`repoknit`](https://github.com/zhaizhoux/repoknit)** | 基于 `--budget` Token 预算与 BM25 + `git diff` 相关性排序的代码库打包器（5 语言符号骨架 + 自动密钥脱敏） | `brew install zhaizhoux/tap/repoknit` |
| **[`toolleash`](https://github.com/zhaizhoux/toolleash)** | 亚 3ms AI Agent 工具调用前防火墙、工作区路径沙箱与 SHA-256 防篡改审计日志 | PreToolUse 安全防火墙 |
| **[`judgeknit`](https://github.com/zhaizhoux/judgeknit)** | LLM-as-a-Judge 评测偏差与校准审计工具（位置翻转、长度偏好、QWK 与离线 SVG 仪表盘） | 零 CDN 仪表盘报告 |

## 开源协议

MIT License — 详见 [LICENSE](LICENSE)。

## GitHub Action（LLM 评委校准 CI 门禁）

3 行 YAML 即可在 CI 中拦截评委模型位置偏置、长度偏置与一致性漂移（自动校验 `v0.2.0` 二进制 SHA-256）：

```yaml
- uses: zhaizhoux/judgeknit@v0.2.0
  with:
    mode: audit
    file: evals/judgments.jsonl
    format: markdown
    fail-on: high
```
