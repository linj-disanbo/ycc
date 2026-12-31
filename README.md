# ycc

ycc v2 链节点仓库。节点基于 chain33/plugin 的 ticket 共识，当前发布分支为 `ycc-v2-launch`。

## 当前链配置

| 项 | 值 |
|---|---|
| ChainID / evmChainID | `999` / `3999` |
| 共识 / 目标出块 | `ticket` / `5s` |
| 每块增发 | `45` 挖矿 + `30` 发展基金 = `75` ycc |
| 创世 | 17 对创世票，共 124,686 张；创世块 38 笔交易 |

链级参数在 [`embedded/embedded.go`](embedded/embedded.go) 中，所有节点必须一致；节点级配置在 `ycc.toml`。
**不要在 `ycc.toml` 重复声明内嵌配置已有的键**（启动会 `panic: rewrite defalut key`，例如
`[mver.consensus]` 的难度/收益参数、`[blockchain]` 的 `chunkblockNum` 等）。改动共识、收益、难度或
系统地址属于改链，必须重新编译并同步所有节点。

## 目录

| 路径 | 内容 |
|---|---|
| `embedded/` | 链级内嵌配置（正式链参数、创世票、系统地址、fork 高度） |
| `plugin/` | ticket/pos33 等执行器和钱包适配 |
| `cli/` | `ycc-cli` |
| `docs/` | 节点端口说明等 |
| `ycc.toml` | 节点级配置模板（正式链使用运维实际配置） |
| `ycc.go`、`main.go` | 节点入口 |

本仓库只包含链节点代码、内嵌配置和节点文档；迁移、统计和防重放索引工具不在本仓库内。
根目录的 `wallet-init.sh`、`deposit.sh`、`entrust.sh` 等是旧 pos33 时期的示例脚本，不适用于当前
ticket 正式链部署。

## 构建

要求 Go 1.23+（用 go1.24.7 验证），依赖对齐 chain33 `v1.75.5` + plugin `v1.77.2`。

```bash
make build          # 生成 ycc 与 ycc-cli
```

构建会先通过 chain33 `tool` 生成 plugin import。正式节点安装包不直接使用本机产物，而是由项目
发布流程提供带校验和的发布包。

## 运行与配置

正式节点以部署目录中的 `ycc.toml` 启动，例如：

```bash
./ycc -f ycc.toml
```

节点端口和配置项见 [`docs/端口说明.md`](docs/端口说明.md)。正式链当前节点、端口和监听地址以
部署环境的实际配置为准。

## 文档

- 节点端口说明：[`docs/端口说明.md`](docs/端口说明.md)
- 链级参数：[`embedded/embedded.go`](embedded/embedded.go)

私钥、钱包密码、正式链密钥材料和运行数据不提交到本仓库。
