# Komari Stable 主题源

一个固定源地址，汇总由 Komari Stable 独立维护的前端主题仓库：

```text
https://raw.githubusercontent.com/xinian5216/komari-stable/stable/theme-market/v1.json
```

在管理后台「主题市场 → 管理源」添加，名称可填 `Komari Stable`。

| 主题 | 独立维护仓库 | 主题标识 |
| --- | --- | --- |
| Komari Next（Stable） | [komari-next-stable](https://github.com/xinian5216/komari-next-stable) | `next` |
| Lumina（Stable） | [komari-theme-lumina-stable](https://github.com/xinian5216/komari-theme-lumina-stable) | `Lumina` |

作者署名保留为原作者。此源由 xinian5216 独立维护，不属于官方主题市场。

## 安装与共存说明

1. 添加并启用此源，在「主题市场」中安装或更新对应的 Stable 主题卡片；不要删除正在使用的数据目录或配置。
2. 对本源维护版主题使用相同的 `short`（如 `next`）时，建议在「管理源」中关闭官方主题源，保留其配置以备需要。当前后台按 `short` 判断是否已安装；从官方源重装同 `short` 主题会覆盖维护版。关闭源不会卸载已经安装的主题。
3. 本目录仅发布主题市场目录与说明，不改变 Server 默认市场配置，不自动替换任何已部署实例的主题，也不需要为此重新编译或升级 Server。

## 收录与更新规则

- 收录新主题时保留原作者署名与上游仓库链接；上游有明确开源协议则原样保留，无显式协议文件时不自行杜撰许可证；上线前核对与 Komari Stable 及插件（如 Passkey）的兼容性。
- 在各主题仓库完成构建、回归测试与安全/密钥扫描并发布不可变 tag（资产名为 `dist-release.zip`）后，确认实际 SHA-256 与预览图链接，再更新本目录。
- 禁止指向 `main`、`latest` 或未经检查的临时包；已发布 tag 和资产不得覆盖。

本地检查：`node theme-market/validate.cjs`。在提供 `unzip` 的环境中增加 `--remote` 可校验预览图、下载正式资产并核验大小、SHA-256、根 `komari-theme.json` 与 `dist/index.html`。
