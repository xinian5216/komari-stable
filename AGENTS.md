# AGENTS.md — Komari Stable 工作规则

本仓库维护 Komari Stable 服务端（仅做 Bug/安全修复、兼容性维护、构建 CI、文档与可选市场目录；不做架构重写或无必要重构）。

## 按需查阅

- 代码与模块定位：先看 `.agent/PROJECT_MAP.md` 与对应模块索引，避免无目的全仓扫描。
- CI 与发布门禁：参见 `.github/REQUIRED_CHECKS.md`；工具链版本以 `go.mod` 与 workflow 为准。

## 核心红线

- **数据库**：未经维护者确认，禁止修改 Schema、迁移逻辑或用户数据结构；变更前说明影响与回滚方案。
- **兼容性**：Agent v2 线协议、HTTP API 字段、配置格式与 Docker 部署方式保持向后兼容（仅做增量，不拒绝旧 Agent）。
- **远控保持移除**：远程命令、终端与 Agent 文件管理已移除，`/terminal` 保留 `410 Gone`，RPC 注销与事件拒绝逻辑不得恢复。
- **供应链与发布**：禁止提交真实密钥/凭据、禁止 force push 或覆盖已发布不可变 tag / Release / Docker 镜像；`bundled-themes.lock.json` 资产须指向不可变 tag 与核验后的 SHA-256。
- **权限边界**：所有变更经 PR 合入 `stable`；发布与生产环境部署须在明确授权范围内执行。

## 分级验证

- **纯文档 / `plugin-market` / `theme-market` 改动**：运行对应校验（`node plugin-market/validate.cjs` / `node theme-market/validate.cjs`，目录变更加 `--remote`）、`python scripts/check_agent_index.py`、`.github/scripts/check-workflow-pins.py` 与 `git diff --check`。
- **Go 业务代码改动**：先按 `.agent/BUILD_TEST.md` 准备锁定资产，再运行相关的 `go test` / `go vet`；涉及核心/跨模块改动时跑全量 `go test ./... -count=1`。
- **重型与交叉门禁**：跨平台编译、E2E 演练、CodeQL、`govulncheck` 与全历史 `gitleaks` 由 GitHub Actions 门禁统一执行，不在本地机械重复运行。

## 提交与索引维护

- 提交信息使用 `fix:` / `security:` / `build:` / `ci:` / `docs:` / `test:` / `chore:`，单次提交聚焦单一问题。
- 一级目录、模块职责、入口、协议、数据库或构建方式变更时，同步更新 `.agent/` 对应索引及 `CHANGELOG.md`。
