# ycc 链迁移 —— 全部产物位置与关系索引

> 2026-08-26 整理，**2026-09-18 路径同步**（交付物已从 `33cn/plugin/ycc-migrate/` 迁至 `~/work/src/chain/ycc-project/`，旧目录已删除）。
> 目标：把代码/文档/工具/数据/环境全部对应起来，便于继续验证与部署。

## 0. 一图总览

```
【ycc 新链仓库】                              【交付数据】                    【真实链服务器】
~/work/src/chain/ycc-project/ycc/            ~/work/src/chain/ycc-project/    root@R1006-122-113-bak-bty-
  分支 new-ycc                               ycc-testdata/                    ycc-old-tass:/mnt/ycc/
        │                                          │                              │
        │ migrate/（工具源码）                      │ static-binaries/（8 个）      │ dump.gob（旧链状态导出）
        │ docs/migrate/（本套文档）                 │ test-result4/（最终验证结果）  │ out4/（转换结果）
        │ plugin/consensus/init/（注册上游 ticket）  │ 04/05/06-*（报告工件）        │ new-ycc/（新链 datadir）
        ▼                                          ▼                              ▼
   [构建：go1.18 + GOMODCACHE=/tmp/gomodcache]
        ▼
   ycc 节点二进制（ticket 共识 + powLimitBits=0x1e528e0c + chainID=1000）
```

## 1. 交付物目录（主交付，本地）

| 位置 | 内容 | 说明 |
|---|---|---|
| `~/work/src/chain/ycc-project/ycc/`（分支 `new-ycc`） | **ycc 新链仓库** | 新链代码 + 工具 + 文档，改动已提交（见 §2 提交列表） |
| └ `migrate/` | 迁移工具源码 + `lib.go` + `build.sh` | export/transform/build/verify/calib/gendump/**stats**/pos33stat/ticketdist/txscan/txpick/p0replay；随 ycc 模块编译 |
| └ `docs/migrate/` | 本套文档 | 00-INDEX / DESIGN / REPORT / RUNBOOK（收益参数推导见仓库外 `new-ycc/REWARD.md`） |
| └ `plugin/consensus/ticket/ticket.go` | ticket 共识 fork 版 | createMinerTx 用 `EncodeSignID(SECP256K1, eth.ID)`（eth 地址签名修复） |
| └ `ycc.go` / `ycc.toml` | 内嵌配置 + 运行配置 | 共识/难度/maxTxNumber/收益参数内嵌；ChainID 在 ycc.toml |
| `~/work/src/chain/ycc-project/ycc-testdata/static-binaries/` | 8 个**静态链接**可执行文件 | 服务器上直接运行，无依赖（linux-amd64）：build/calib/export/gendump/pos33stat/**ticketdist**/transform/verify |
| `…/ycc-testdata/test-result4/` | **真实链最终版验证结果** | report.txt / summary.json / state.bin / local.bin / new-ycc(datadir) / new-ycc.tgz / top100-tickets.txt —— 用于部署 |
| `…/ycc-testdata/test-result{,2,3}/` | 真实链第 1/2/3 次转换（旧版） | 只有 report.txt + summary.json，供对照，勿用于部署 |
| `…/ycc-testdata/04-…txt` `05-…json` `06-…json` | 测试报告工件 | 合成数据转换报告 / summary / 压力测试 |
| `~/work/src/chain/ycc-project/old-ycc/` | 旧链接口参考资料 | GetPos33ConsigneeEntrust 查询样例、ycc-to-assetchain |
| `~/work/src/chain/ycc-project/new-ycc/REWARD.md` | 收益参数定稿推导 | 旧链 13.76 ycc/s → 新链 75 ycc/5s（15 ycc/s）→ 45:30 = 3:2（2026-12-08 修订） |
| `~/work/src/chain/ycc-project/SESSION-SUMMARY.md` | 会话交接总结 | 项目目标/已完成/待办/关键路径 |
| `~/work/src/chain/ycc-project/TODO-new-ycc.md` | 新链任务清单 | 依赖升级/去 ticket fork 记录等 |

> **原 `33cn/plugin/ycc-migrate/` 已删除**，其内容去向：
> - `01-ycc-code-changes.patch` → 已应用到 ycc 仓库并提交（**不再单独保留**；需要时可 `git diff 25310e5..` 重新生成）；
> - `02-migrate-tools/` → ycc 仓库 `migrate/`；
> - `static-binaries/`、`test-result*/`、`04/05/06-*` → `ycc-testdata/`；
> - `DESIGN.md` / `RUNBOOK.md` / `REPORT.md` → ycc 仓库 `docs/migrate/`；
> - `03-new-chain-config-sample.toml`、`ticket-fork-ticket.go` → 曾并入 ycc.go / `plugin/consensus/ticket/ticket.go`；**该本地 fork 已于 2026-09-24 删除**（依赖升级到上游已修复版本后不再需要，见下）。

## 2. 代码改动落点（ycc 仓库）

`~/work/src/chain/ycc-project/ycc/`（分支 `new-ycc`，基于 master 25310e5）

| 文件 | 改动 |
|---|---|
| `go.mod` / `go.sum` | 依赖：**chain33 v1.75.5 + plugin v1.77.2（`go 1.23`，2026-12-15 升级）**；历史：2026-09-24 升 v1.72.2/v1.74.0 → v1.73.1/v1.76.4 → 现行；`replace avalanchego => 33cn/avalanchego`；gnet 固定 v1.4.3 |
| `ycc.go` | 内嵌配置：consensus=ticket、minerExecs=["ticket"]、[consensus.sub.ticket]、[mver.consensus.ticket]、[fork.sub.ticket]、maxTxNumber=30000、powLimitBits=0x1e528e0c、coinReward=45、coinDevFund=30、ticketPrice=100000、targetTimePerBlock=5、evmChainID=4000；**新 chain33 新增 fork 键须显式声明**（ForkEthAddressFormat/ForkProxyExec/ForkMaxTxFeeV1/ForkParaFee/ForkAccountBlacklist(V2)/ForkTxChainIDStrict、evm ForkEvmExecNonceV2/ForkEVMFixOverflow；v1.75.5/v1.77.2 再增 ForkEthSignEnvelopeV2、evm ForkEVMCompat、retrieve ForkRetrivePerformRelay、token ForkTokenFinishCheck、trade ForkTradeStatusGate、unfreeze ForkUnfreezeDecayBound，均=0） |
| `ycc.toml` | ChainID=1000；**删除 `[mver.consensus] maxTxNumber`**（与内嵌配置同键会 panic: rewrite defalut key） |
| `plugin/consensus/init/init.go` | 注册**上游** `github.com/33cn/plugin/plugin/consensus/ticket`（原本地 fork 已删） |
| `plugin/dapp/init/init.go` | 注册 ticket 执行器（33cn/plugin 原版） |
| `plugin/consensus/pos33/{sortition,gossip2}.go` | 适配新依赖：btcec v1→`btcec/v2`、libp2p v0.15→v0.30（core 路径 + mdns/routing discovery API） |
| `plugin/dapp/pos33/wallet/ticket.go` | `SendTransaction` 新增 addressID 参数（传 ethID） |
| `tokenTest/`、`plugin/consensus/pos33/t2/` | 适配 chain33 新 API（crypto.New→crypto.Load、types.Coin→DefaultCoinPrecision） |
| `migrate/` | 迁移工具源码（export/transform/build/verify/calib/gendump/**stats**/pos33stat/ticketdist + build.sh） |

提交（`git log --oneline`）：`7c3b751 引入 ticket` → `3687ce4 增加 migrate` → `d420144 add migrate build script` → `080bf54 add ycc migrate docs` → `376a656`/`903decb`（ignore bin）→ `89504e5 add ticketdist tool` → `954636c test chain id` → `cc25f1e add build ticketdist`

## 3. 迁移数据流（输入输出关系）

```
旧链 datadir/kvmvcc/store.db
        │ export-static-linux-amd64（服务器上跑，读 leveldb 只读）
        ▼
dump.gob（293.3 万键，445MB；Height/StateHash/KVs）
        │ transform-static-linux-amd64 -in dump.gob -out out4/ -symbol ycc -ticketPrice 100000
        ▼
out4/state.bin（2,973,678 键）   out4/local.bin（41,127 键）   out4/report.txt   out4/summary.json
        │ build-static-linux-amd64 -datadir new-ycc -state ... -local ...
        ▼
new-ycc/kvmvcc/store.db（版本0 状态预载）  new-ycc/blockchain.db（LODB 票列表预载）
        │ 新链节点启动（ticket 共识，chainID=1000，powLimitBits=0x1e528e0c）
        ▼
新链高度 0 = 迁移状态 → 矿工导入私钥挖矿（5s 出块）

（本地落盘位置：`~/work/src/chain/ycc-project/ycc-testdata/test-result4/`）
```

辅助：`pos33stat`（检查 pos33 资金分布）、`calib`（难度标定，真实链 40,645 票→0x1e528e0c）、`verify`（转换差异校验，0 违规）、`gendump`（合成测试数据）、`ticketdist`（持票地址分布 Top N）。

**`stats`（N1，2026-11-27 新增）**：从 `dump.gob` 直接生成空投口径清单，纯读不改状态：

```bash
stats -in dump.gob -symbol ycc -ticket-price 100000 -out out/
# 产出：totals.json（T/票数/票值/零头/奖励/pos33 池剩余/各执行器主余额分项/校验项）
#       addr-sheet.csv（addr,addr_type,主余额,pos33区域balance,pos33区域frozen,票数,票值,零头,未领奖励,应得合计）
#       addr-anomaly.txt（非 eth 且非 base58 的键地址，人工复核用）
```

口径：`应得 = 主余额(balance+frozen) + pos33区域(balance+frozen) + 未领奖励`；`票数=floor(区域frozen/票价)`、`零头=区域frozen−票值`（区域 **balance** 单列并入应得，不计票）；`Σ应得 + 无主残留 = T`，无主残留 = 各执行器主余额 + pos33 池剩余 + 排除地址。
首次实测（中期快照 height 143,872,889）：T=1,225,684,466,585,437,611、票数 40,645、零头 83,000、奖励 280.19037474、池剩余 274.91892913 ycc——与 `test-result4` 的 transform 报告逐项一致。

**票价确认（2026-09-18）**：ticketPrice=100,000 ycc/张。真实数据复核：40,645 张 × 100,000 = **40.645 亿 ycc**，与 test-result4 的“票价值(最小单位) 406450000000000000”/1e8 精确一致。

## 4. 构建环境（本地）

| 项 | 位置 | 说明 |
|---|---|---|
| Go 工具链 | `/home/linj/pkg/go1.18` | ycc 依赖 quic-go 要求 go≤1.18（go119.go 故意拒 1.19+） |
| module cache | `/tmp/gomodcache` | 从 `~/work/pkg/mod` 拷贝（沙箱只读），`GOMODCACHE` 指向它 |
| build cache | `/tmp/gocache18` | `GOCACHE` |
| 编译命令 | `CGO_ENABLED=0 GOROOT=/home/linj/pkg/go1.18 GOMODCACHE=/tmp/gomodcache GOCACHE=/tmp/gocache18 GOFLAGS=-mod=mod go build ...` | 静态链接需 CGO_ENABLED=0 |
| 一键编译工具 | `migrate/build.sh [输出目录]` | 输出到 `ycc-testdata/static-binaries/` |

## 5. 本地测试环境（历史，已清理）

2026-08-24/26 验证用的临时目录（`/tmp/yccwork`、`/tmp/ycc-clean`、`/tmp/clean-test`、`/tmp/node-b`、`/tmp/ycc-node*`、`/tmp/mig-*`）**已随 /tmp 清理不存在**，仅 `/tmp/gomodcache`、`/tmp/gocache18` 保留。
复现验证：用 `ycc-testdata/static-binaries/` 里工具 + `test-result4/new-ycc` 预载 datadir 重新起链即可。

## 6. 真实链服务器（部署目标）

`root@R1006-122-113-bak-bty-ycc-old-tass:/mnt/ycc/`
- `dump.gob`（export 产物）、`out4/`（transform 最终结果）、`new-ycc/`（build 生成的 datadir）
- 静态二进制已部署（transform/verify/build/pos33stat/ticketdist 等）

## 7. 后续待办

1. ~~**参数定稿**：chainID/evmChainID/收益参数~~ ✅ 2026-12-08 定稿：chainID=1000、evmChainID=4000、coinReward=45、coinDevFund=30（3:2，总增发 75 ycc/块 = 15 ycc/s，推导见 `~/work/src/chain/ycc-project/new-ycc/REWARD.md`）
2. **双节点新链同步验证**（真实状态）：两节点同 preload datadir 起链，确认同步
3. **正式迁移**：按 RUNBOOK 阶段四/五执行（用**最新 datadir**重新 export→transform→verify→calib→build→部署）
4. **2 张脏数据票**：上线后委托人 0x485703fc 等用 ticket close 取回（共 70 万 ycc）
5. **新链二进制**：用定稿配置重建 ycc 节点 → 服务器部署
