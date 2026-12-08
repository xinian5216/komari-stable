# MAINTENANCE_RULES.md — 维护与索引规范

本文件补充 `AGENTS.md` 的工程边界与 `.agent/` 索引维护规则；策略以 `MAINTENANCE_POLICY.md` 为准。

## 1. 修改与修复原则

- 控制单次改动范围，避免全项目格式化、无意义重命名、顺手重构或“为升级而升级”的依赖变更。
- 修复 Bug 时优先先写最小复现测试再修源码；无法自动化复现时，在提交说明写明原因与手工验证方式。
- 发现待改善但非本轮范围的技术债，记入 `TECH_DEBT.md` 即可，不顺手扩展 diff。

## 2. 数据库与兼容性要点

- 涉及数据库或配置迁移时，先评估兼容影响、备份与回滚路径，并补充“旧库升级 → 数据完整性核对”验证。
- 涉及接口、协议或配置字段变更时，对照 `.agent/CHANGE_IMPACT_MAP.md` 确认旧版客户端/Agent 可正常降级处理。
- 依赖升级仅在存在明确安全/缺陷修复需求时按模块族推进，并记录变更原因。

## 3. `.agent/` 索引维护对照

| 代码变化 | 需同步检查的文件 |
| --- | --- |
| 新增 / 删除一级目录 | `PROJECT_MAP.md` |
| 模块职责变化、文件搬移 | `MODULE_INDEX.md`、`ENTRY_POINTS.md` |
| 启动流程 / 入口变化 | `ENTRY_POINTS.md`、`ARCHITECTURE.md` |
| 数据库结构 / 迁移变化 | `DATABASE.md`、`CHANGE_IMPACT_MAP.md` |
| API / RPC 变化 | `API.md`、`CHANGE_IMPACT_MAP.md` |
| Agent 协议变化 | `AGENT_PROTOCOL.md` |
| 构建 / 测试 / 发布方式变化 | `BUILD_TEST.md`、`INSTALLERS.md` |
| 关键依赖增删 | `DEPENDENCY_MAP.md` |
| 风险区变化 | `KNOWN_RISKS.md` |

`stable-ci.yml` 的 `agent-index` 作业通过 `scripts/check_agent_index.py` 校验必需文件齐全、一级路径存在及关键源码事实一致性。
