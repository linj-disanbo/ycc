// Package embedded 保存"随代码发布、不能修改"的链级配置（原 ycc.go 里的 yccconfig）。
//
// 节点：types.MergeCfg(节点 toml, Cfg) —— 节点 toml 只写差异项。
// cli ：没有 --conf 时也用 Cfg 兜底，并把工作目录下的 ycc.toml 合并上去，
//
//	因此部署机上只需要一份 ycc.toml，不需要额外的 cli 专用配置。
package embedded

// Cfg 是链级内嵌配置；改动它等于改链（所有节点必须逐字节相同）。
//
// 配置项与参考配置（chain33 v1.73.1 + plugin v1.76.4）的内嵌配置按行对齐；
// 节点级配置（log/metrics/p2p 细项/store 细项等）在 ycc.toml，与参考节点配置对齐。
// 全部键显式写出，不依赖 chain33 默认配置：
// MergeCfg 的默认是这份 Cfg，chain33 内置 defaultcfg 不会参与合并。
//
// ycc 特有条目（参考配置里没有的）：
//   - [consensus.sub.pos33] / [[consensus.sub.pos33.genesis]] / [mver.consensus.pos33] /
//     [fork.sub.pos33]：旧链 pos33 已停用（fork Enable=-1），配置保留用于状态兼容；
//   - [health]：探活端口参数；
//   - [fork.system] ForkTicketFundAddrV1=-1（不启用基金地址分叉，直接用 fundKeyAddr）；
//   - blockchain.singleMode 留在 ycc.toml（seed1 需按节点设 true；MergeCfg 不允许同名键重复）。
const Cfg = `TxHeight = true
TestNet=false
version="2.0.0"
CoinSymbol="ycc"
# 关闭 fork 声明的强校验：允许在 [fork.system] 里声明 chain33 代码未内置注册的自定义系统 fork
# （本例为 ForkPowLimitBitsV2，用于按高度切换 powLimitBits）。chain33 的系统 fork 名单写死在
# types/fork.go RegisterSystemFork 里，不 fork chain33 就无法新增内置 fork，只能靠此开关放行。
# 代价：fork 名拼写错误/漏声明不再启动即 panic（会静默用默认高度），新增 fork 时需人工复核。
DisableForkCheck = true

[crypto]
enableTypes=[]    #设置启用的加密插件名称，不配置启用所有
[crypto.enableHeight]  #配置已启用插件的启用高度，不配置采用默认高度0， 负数表示不启用
bls=-1
btcscript=0
[crypto.sub.secp256k1eth]
evmChainID=3999

[address]
defaultDriver="eth"
[address.enableHeight]
eth=0
btc=0
btcMultiSign=0

#账户黑名单按高度分版本，每个 [mver.blacklist.<分叉名>] 段是一份【全量】名单而非增量，
#基线段不受分叉门控，自创世生效，现网必须留空
[mver.blacklist]
accountBlacklist=[]

[mver.blacklist.ForkAccountBlacklist]
accountBlacklist=[]

[mver.blacklist.ForkAccountBlacklistV2]
accountBlacklist=[]

[blockchain]
defCacheSize = 128
maxFetchBlockNum=128
timeoutSeconds=5
batchBlockNum=128
driver="leveldb"
isStrongConsistency=false
onChainTimeout=1
# 注：singleMode 在 ycc.toml（seed1 需按节点改 true；MergeCfg 不允许同名键同时出现在 embedded 与 toml）
# 分片 chunk 的粒度：每 N 个区块打成一个 chunk（默认 1 = 每块一个 chunk，元数据量极大）。
# ⚠ 起链后不可更改：chunk 边界会写入分片记录，各节点必须一致
chunkblockNum = 1000
# 保留最近 N 个区块不参与分片归档：安全分片高度 = height - 10000(MaxRollBlockNum) - chunkblockNum - 本值
reservedBlockNum = 300000

[p2p]
enable=true
msgCacheSize=10240
driver="leveldb"

[p2p.sub.gossip]
serverStart=true

[p2p.sub.dht]
#bootstraps是内置不能修改的引导节点；ycc 新链为空（多节点由 ycc.toml 的 seeds 指定）
bootstraps=[]

[p2p.sub.dht.broadcast]
# 区块哈希广播最小大小 100KB
minLtBlockSize=100
#关闭交易批量广播功能, 后续全网升级后再开启
disableBatchTx=true
#关闭轻广播方案, 后续全网升级后再开启
disableLtBlock=true

#下一个版本改成: price 模式
[mempool]
name="price"
poolCacheSize=102400
# 2026-11-25 定：与上游参考配置一致
minTxFeeRate = 100000
maxTxFee = 1000000000     # 单笔最大交易费 10 ycc
isLevelFee = true

[mver.mempool.ForkMaxTxFeeV1]
# 单笔交易最大的手续费,  50 coins
maxTxFee = 5000000000

[mempool.sub.score]
poolCacheSize=102400
minTxFee=100000
# 每账户在 mempool 的最大待打包交易数（生效读取点是 [mempool] 顶层同名键，见 ycc.toml）
# ⚠ 空投/批量关票脚本单账户单批不得超过该值，否则交易会被拒
maxTxNumPerAccount=100
timeParam=1      #时间占价格比例
priceConstant=1544  #手续费相对于时间的一个合适的常量,取当前unxi时间戳前四位数,排序时手续费高1e-5~=快1s
pricePower=1     #常量比例

[mempool.sub.price]
poolCacheSize = 102400

[consensus]
name="ticket"
minerstart=true
# 正式链创世时间戳（2026-12-17 14:38:45 CST = 06:38:45 UTC 选定；与 [consensus.sub.ticket] 保持一致）
genesisBlockTime=1797489525
# 正式链共识创世地址（地址表 CGEN = /home/linj/ycc-address.md ycc21）
genesis="0x9a94C605D32d5C6fB81cf3aBD550B2F2AC72AD44"
minerExecs=["ticket"]
# 同高度、同总难度、同父块时，由共识模块 CmpBestBlock 裁决最优块；
# 不开则"先到先得"，多矿工场景下各节点易选到不同块、临时分叉变长。
enableBestBlockCmp = true

[mver.consensus]
# 正式链发展基金地址（地址表 FUND = /home/linj/ycc-address.md ycc19）。
# 配套 ForkTicketFundAddrV1=-1：每块 30 ycc
# 冻结在该地址于 ticket 执行器下的子账户，关票时解冻，再用 coins withdraw -e ticket 提到主余额
fundKeyAddr = "0xBA41d55589B7b9da6626a003df0b6aFe31cf5dcD"
# 创世 124,686 票 @5s（calib -tickets 124686 -targetSec 5 解析标定；旧链最终快照 height 158,021,998）。
# 注：创世块会去重同 miner 的 coins.Genesis gas 交易（17 笔 → 4 笔），
# 故铸币 = 票面 124,686×100,000 + gas 4×100,000 = 12,469,000,000 ycc（比旧链总量 T 少 40,927.734572）。
# 旧值 0x1e1b6087 是按 122,564 票（中期快照 143,872,889）；0x1e528e0c 按 40,645 票。
# 高度 >= ForkPowLimitBitsV2 后切换为 0x1e6fd91d（30,000 票兜底），见 [mver.consensus.ForkPowLimitBitsV2]。
powLimitBits = "0x1e1ae940"
maxTxNumber = 1500          # 单块最多交易数。必须内嵌（缺失时 MaxTxNumber=0 → 同步区块 ErrManyTx）；
addWalletTx = false

[mver.consensus.ticket]
# 2026-12-08 定稿：每块总增发 75 ycc（5s 块 → 15 ycc/s ≈ 4.73 亿/年），按 3:2 分为
# ticket 收益 45 + 发展基金 30；两值必须写整数（45.0 会被 toml 解析成 float64，
# MGInt 只认 int64 → 静默变 0）。
coinReward = 45        # 每块挖矿奖励 45 ycc：进该票 ReturnAddress（委托人）的 ticket 区域
coinDevFund = 30       # 每块发展基金 30 ycc：ExecIssueCoins 增发给 fundKeyAddr
ticketPrice = 100000   # 与 ycc pos33 一致（UseEntrust=0 → 全程 ticketPrice2=100000），即 10 万 ycc/张
retargetAdjustmentFactor = 4
futureBlockTime = 15      # 2026-11-25 定：与上游参考配置一致（原 16）。CheckBlock 校验 blockTime-now > 15s → ErrFutureBlock
# 以下三个时间参数的【单位是秒】（不是块），且对创世票（IsGenesis=true）不生效：
# 创世票可立即挖、立即关；只约束用户后续新买的票（源码里仅在非创世票时检查）。
# 2026-11-25 定：与上游参考配置保持一致。
ticketFrozenTime = 43200    # 12h：新买的票要等 12h 才可用于出块（防快速倒手）
ticketWithdrawTime = 172800 # 48h：买票后 48h 内不能关票/提取
ticketMinerWaitTime = 7200  # 2h：已挖过矿的票要等 2h 才能关闭
targetTimespan = 2304
targetTimePerBlock = 5

# ForkChainParamV2=0（从创世生效）→ 以下数值与 [mver.consensus.ticket] 基础值保持一致
[mver.consensus.ticket.ForkChainParamV2]
coinReward = 45
coinDevFund = 30
targetTimespan = 2304
targetTimePerBlock = 5
ticketPrice = 100000

# ForkTicketFundAddrV1=-1（未启用）；显式写出与参考配置对齐
[mver.consensus.ForkTicketFundAddrV1]
fundKeyAddr = "0xBA41d55589B7b9da6626a003df0b6aFe31cf5dcD"

# powLimitBits 计划内分叉：按 30,000 票（最少预期挖矿票数下限）重新标定难度上限。
# calib -tickets 30000 -targetSec 5 → 0x1e6fd91d（预测出块 5.0s）。
# 逻辑：powLimitBits 是"最易上限"，应按【最少票数】标定——票数 >= 30,000 时 retarget 自动收敛回 5s，
# 只有跌破 30,000 才会变慢。旧值 0x1e1ae940 按 124,686（满票）标定，票一少就慢且无法自愈。
# 配套 [fork.system] ForkPowLimitBitsV2 高度【升级前再定】。
[mver.consensus.ForkPowLimitBitsV2]
powLimitBits = "0x1e6fd91d"

[consensus.sub.ticket]
# 正式链创世时间戳（与 [consensus] genesisBlockTime 一致：1797489525）
genesisBlockTime=1797489525
flushTicketInterval=3600

# ==================== 创世票（17 对 / 124,686 张 / 铸币 12,469,000,000 ycc） ====================
# 拓扑：4 组 ×(1 矿工+4 委托人)×7,500 + 收尾 1 对 4,686
# 正式地址：M1~M4 = 新生成矿工地址（私钥导入各矿机钱包）；R1~R17 = /home/linj/ycc-address.md 去重（ycc01~ycc15,ycc17,ycc18）
# 依据最终快照 height 158,021,998：T = 1,246,904,092,773,457,200 最小单位 = 12,469,040,927.734572 ycc
# 铸币 = 票面 124,686×100,000 + 矿工 gas 4×100,000 = 12,469,000,000 ycc
#   （创世块会去重同 miner 的 coins.Genesis gas 交易：17 笔 → 4 笔；另有 13 笔被去重，故创世交易数 = 38 而非 51）
# 与旧链总量 T 差 −40,927.734572 ycc（少一票方案）；powLimitBits=0x1e1ae940
# 硬约束 count x 100,000 < 1e9 ycc（单对 <= 9,999）；所有节点本段必须完全一致

[[consensus.sub.ticket.genesis]]
minerAddr="0xE70cb2082a7e848099C04687480B3a4475903B4e"
returnAddr="0x09e2cabc004B9A3747c6C98ac7E1ea994c64c066"
count=7500

[[consensus.sub.ticket.genesis]]
minerAddr="0xE70cb2082a7e848099C04687480B3a4475903B4e"
returnAddr="0xa3145Dfbf2287eeb734Ef3F314b57525e41C4D3f"
count=7500

[[consensus.sub.ticket.genesis]]
minerAddr="0xE70cb2082a7e848099C04687480B3a4475903B4e"
returnAddr="0x609BFD6F88c2C594668Ecf0a88b52F9dB1441F82"
count=7500

[[consensus.sub.ticket.genesis]]
minerAddr="0xE70cb2082a7e848099C04687480B3a4475903B4e"
returnAddr="0x1dE5C4f9375aEeAe9Db8455b8494e90D0e03EC9C"
count=7500

[[consensus.sub.ticket.genesis]]
minerAddr="0x454d446d481fE9514da1799C4E54B8aceD06b1F2"
returnAddr="0xEebE4a6c1D41f65609F66008bd19EDbadC5a4841"
count=7500

[[consensus.sub.ticket.genesis]]
minerAddr="0x454d446d481fE9514da1799C4E54B8aceD06b1F2"
returnAddr="0xAD0F2995111D0F0103B88F8cC45f96Ff2466b442"
count=7500

[[consensus.sub.ticket.genesis]]
minerAddr="0x454d446d481fE9514da1799C4E54B8aceD06b1F2"
returnAddr="0x0F6E903634b3440Ca39F9d350d05b4ab1A286251"
count=7500

[[consensus.sub.ticket.genesis]]
minerAddr="0x454d446d481fE9514da1799C4E54B8aceD06b1F2"
returnAddr="0x06B9cbF50B9ab0398353813D7e623e4875c81685"
count=7500

[[consensus.sub.ticket.genesis]]
minerAddr="0x7BBD2769c435964Dbf15a3C0a0Ab7439475B9c94"
returnAddr="0x46BC49Fb85ac3B161B92276FaB98A2280C2e34fb"
count=7500

[[consensus.sub.ticket.genesis]]
minerAddr="0x7BBD2769c435964Dbf15a3C0a0Ab7439475B9c94"
returnAddr="0x498996D9196D1346517bC510E417D713c73B1357"
count=7500

[[consensus.sub.ticket.genesis]]
minerAddr="0x7BBD2769c435964Dbf15a3C0a0Ab7439475B9c94"
returnAddr="0xAb659f71623404cDC6121Eee781abccbda921e43"
count=7500

[[consensus.sub.ticket.genesis]]
minerAddr="0x7BBD2769c435964Dbf15a3C0a0Ab7439475B9c94"
returnAddr="0x864135B1AD03eD11BE28C52CffbC9a8C26210dd3"
count=7500

[[consensus.sub.ticket.genesis]]
minerAddr="0xe0D1D55dadaBfb121014af08B212B881b5F335C2"
returnAddr="0x5A6fB997852Bf35a754aeCCf2c004C9736b58D7A"
count=7500

[[consensus.sub.ticket.genesis]]
minerAddr="0xe0D1D55dadaBfb121014af08B212B881b5F335C2"
returnAddr="0x31Eb6Be96417e595Cd002F27ffFC460C022C4843"
count=7500

[[consensus.sub.ticket.genesis]]
minerAddr="0xe0D1D55dadaBfb121014af08B212B881b5F335C2"
returnAddr="0x4bD6ea18069fa7e88C3C0b1BBC1e55Fbd5585330"
count=7500

[[consensus.sub.ticket.genesis]]
minerAddr="0xe0D1D55dadaBfb121014af08B212B881b5F335C2"
returnAddr="0xF94505E1Ff4AE5392587014b62Bf70B4F45F1063"
count=7500

[[consensus.sub.ticket.genesis]]
minerAddr="0xE70cb2082a7e848099C04687480B3a4475903B4e"
returnAddr="0x7bc86455169a335b773874b691b1a73171c5B0d0"
count=4686

# ==================== pos33（旧链共识，已停用：fork Enable=-1） ====================
[consensus.sub.pos33]
onlyVoter = false

[[consensus.sub.pos33.genesis]]
minerAddr="0x991fb09dc31a44b3177673f330c582ac2ea168e0"
returnAddr="0xf39e69a8f2c1041edd7616cf079c7084bb7a5242"
blsAddr="0x6da47c11230e44adb384fed56554bfd55dde1750"
count=1000

[mver.consensus.pos33]
ticketPrice1=10000
ticketPrice2=100000
minerFeePersent=10
rewardTransfer=1
blockReward=15
voteRewardPersent=25
mineRewardPersent=11

[store]
# 与上游参考配置同名：kvmvccmavl = "kvmvcc + mavl" 混合 store，不是另一种数据格式。
# 两者共用同一 MVCC 布局（.-mvcc-.d.<key>.<20位版本>），差别只在 kvmvccmavl 多一层 mavl 写路径：
#   height <  ForkKvmvccmavl → mavl + kvmvcc 双写
#   height >= ForkKvmvccmavl → 只写 kvmvcc（mavl 退役）
# ycc 的 ForkKvmvccmavl=0 → 从创世起就是"纯 kvmvcc"，mavl 层不写；行为与 name="kvmvcc" 等价。
name = "kvmvccmavl"
driver = "leveldb"
# store 库版本（写入空链的 StoreDBMeta）。2026-11-25 定：与上游参考配置一致 = 2.0.0（原未设 → 默认 1.0.0）。
# ⚠ 起链后不可再改：major 位变化会触发 NeedReExec（EnableReExecLocal=true 时会 delAllKeys 清空 localdb，
#   防重放 TX:/STX: 索引随之丢失）。所以必须在建链前定死。
storedbVersion = "2.0.0"

[wallet]
minFee = 100000
driver = "leveldb"
signType = "secp256k1"

[exec]
# 代理执行地址：eth 交易 to=该地址 且 data 为一条 chain33 交易时，按内层交易执行
# （EVM 钱包/合约 → chain33 执行器的代理执行，ForkProxyExec=0 从创世启用）
proxyExecAddress="0x0000000000000000000000000000000000200005"

[exec.sub.coins]
#允许evm执行器操作coins
friendExecer=["evm"]
disableAddrReceiver = false
disableCheckTxAmount = true

[exec.sub.token]
#配置一个空值，防止配置文件被覆盖
tokenApprs=[]

[exec.sub.relay]
# 正式链 relay 创世地址（地址表 RGEN = /home/linj/ycc-address.md ycc22）
genesis="0xc86324Ef06C7a59A37c893e0cf93a6c523168812"

[exec.sub.manage]
# 正式链超级管理员 3 个（地址表 SUPER1~SUPER3 = /home/linj/ycc-address.md ycc23~ycc25）
superManager=[
    "0xBA889d620e3F1320Cd1e628A8678D584A55A35fA",
    "0x2455B48f2c6c7E1bF03115640F911D1A6E00b3D7",
    "0xc8609F205Fb4Cef8e900c850a4C2c90481B8D848",
]
#自治合约执行器名字
autonomyExec="autonomy"

[exec.sub.paracross]
nodeGroupFrozenCoins=0
#平行链共识停止后主链等待的高度
paraConsensusStopBlocks=30000
# 平行链资产跨链交易的高度筛选列表（格式：title.hit.高度 / title.ignore.起-止）。
# 新链的平行链从高度 0 开始、没有历史遗留 → 留空即全部按正常逻辑处理
paraCrossAssetTxHeightList=[]

[exec.sub.autonomy]
# 正式链 autonomy 总量托管地址（地址表 AUTOTOTAL = /home/linj/ycc-address.md ycc26）
total="0x1a2509eFB209475bF076F678B46EcdCf1D88FFaf"
useBalance=false

[mver.autonomy]
#最小委员会数量
minBoards=20
#最大委员会数量
maxBoards=40
#公示一周时间，以区块高度计算
publicPeriod=120960
#单张票价
ticketPrice=3000
#重大项目公示金额阈值
largeProjectAmount=1000000
#创建者消耗金额
proposalAmount=500
#董事会成员赞成率，以%计，可修改
boardApproveRatio=51
#全体持票人参与率，以%计
pubAttendRatio=51
#全体持票人赞成率，以%计
pubApproveRatio=51
#全体持票人否决率，以%计
pubOpposeRatio=33
#提案开始结束最小周期高度
startEndBlockPeriod=720
#提案高度 结束高度最大周期 100W
propEndBlockPeriod=1000000
#最小董事会赞成率
minBoardApproveRatio=50
#最大董事会赞成率
maxBoardApproveRatio=66
#最小全体持票人否决率
minPubOpposeRatio=33
#最大全体持票人否决率
maxPubOpposeRatio=50
#可以调整，但是可能需要进行范围的限制：参与率最低设置为 50%， 最高设置为 80%，赞成率，最低 50.1%，最高80%
#不能设置太低和太高，太低就容易作弊，太高则有可能很难达到
#最小全体持票人参与率
minPubAttendRatio=50
#最大全体持票人参与率
maxPubAttendRatio=80
#最小全体持票人赞成率
minPubApproveRatio=50
#最大全体持票人赞成率
maxPubApproveRatio=80
#最小公示周期
minPublicPeriod=120960
#最大公示周期
maxPublicPeriod=241920
#最小重大项目阈值(coin)
minLargeProjectAmount=1000000
#最大重大项目阈值(coin)
maxLargeProjectAmount=3000000
#最小提案金(coin)
minProposalAmount=20
#最大提案金(coin)
maxProposalAmount=2000
#每个时期董事会审批最大额度300万
maxBoardPeriodAmount =3000000
#时期为一个月
boardPeriod=518400
#4w高度，大概2天 (未生效)
itemWaitBlockNumber=40000

[exec.sub.evm]
addressDriver="eth"
ethMapFromExecutor="coins"
#title的币种名称
ethMapFromSymbol="ycc"
evmGasLimit=5000000

#系统中所有的fork
[fork.system]
ForkChainParamV1=0
ForkCheckTxDup=0
# 区块 hash 算法分叉：新链从创世即用 HashNew（旧链当年在 5,000,000 高度才切；新链无历史不需要切点）
ForkBlockHash=0
ForkMinerTime=0
ForkTransferExec=0
ForkExecKey=0
ForkTxGroup=0
ForkResetTx0=0
ForkWithdraw=0
ForkExecRollback=0
ForkCheckBlockTime=0
ForkTxHeight=0
ForkTxGroupPara=0
ForkChainParamV2=0
ForkMultiSignAddress=0
ForkStateDBSet=0
ForkLocalDBAccess=0
ForkBlockCheck=0
ForkBase58AddressCheck=0
#平行链上使能平行链执行器如user.p.x.coins执行器的注册，缺省为0，对已有的平行链需要设置一个fork高度
ForkEnableParaRegExec=0
ForkCacheDriver=0
# 2026-12-08 定：-1 = 不启用基金地址分叉，直接用 [mver.consensus].fundKeyAddr
ForkTicketFundAddrV1=-1
#主链和平行链都使用同一个fork高度
ForkRootHash=0
#eth address key format fork
ForkFormatAddressKey=0
# mempool 打包时对 eth 签名交易按 nonce 升序排序（metamask 交易必需）。
# 旧链是未来高度 36,000,000（≈5.7 年，等于永不开启）；新链从 0 开启。
ForkCheckEthTxSort=0
#chain33 v1.72.0 起要求以下 fork 必须在配置中显式声明（缺失会 panic: system fork X not config）
#取值规则：参考配置（chain33 v1.73.1 + plugin v1.76.4）已开启的 fork → ycc 新链从高度 0 开启；未开启的 → -1 关闭
ForkEthAddressFormat=0
ForkProxyExec=0
ForkMaxTxFeeV1=0
ForkAccountBlacklist=0
ForkAccountBlacklistV2=0
ForkTxChainIDStrict=0
ForkParaFee=-1
ForkGenesisOnlyAtHeightZero=0
ForkEthSignEnvelope=0
#chain33 v1.75.5: eth nonce checked before the fee, expire window bound to block time
ForkEthSignEnvelopeV2=0
# powLimitBits 计划内分叉：30,000 票兜底，配套 [mver.consensus.ForkPowLimitBitsV2]。
# 高度 100,000：当前链高 ~99,574（2026-12-29），留 426 块部署窗口。
ForkPowLimitBitsV2 = 100000

[fork.sub.evm]
Enable=0
ForkEVMABI=0
ForkEVMYoloV1=0
ForkEVMState=0
ForkEVMFrozen=0
ForkEVMTxGroup=0
ForkEVMKVHash=0
ForkEVMMixAddress=0
ForkIntrinsicGas=0
ForkEVMAddressInit=0
ForkEvmExecNonce=0
ForkEvmExecNonceV2=0
ForkEVMFixOverflow=0
ForkEVMSuicidePayer=0
ForkEVMTransferRevert=0
#plugin v1.77.2: internal CREATE address derivation and PUSH0
ForkEVMCompat=0

[fork.sub.rollup]
# rollup 执行器激活高度：新链从 0 启用（2026-11-25 定；旧链是未来高度 36,000,000）
Enable=0
ForkSecurityHardening=0

[fork.sub.none]
ForkUseTimeDelay=0

[fork.sub.coins]
Enable=0
ForkFriendExecer=0

[fork.sub.ticket]
Enable=0
ForkTicketId = 0
ForkTicketVrf = 0
ForkMinerExecerCheck=0
ForkTicketCloseDup=0

[fork.sub.pos33]
# -1 = 停用 pos33 执行器（driver 激活高度=MaxHeight → LoadDriver 失败 → 交易在 checkTx 处
# 以 ErrExecNameNotAllow 被拒）。pos33 已在迁移中被 ticket 取代，交易重放依赖此停用 + txhash 索引。
Enable=-1
ForkReward15=0
ForkFixReward=0
UseEntrust=0

[fork.sub.retrieve]
Enable=0
ForkRetrive=0
ForkRetriveAsset=0
#plugin v1.77.2: clear the retrieve relation after perform
ForkRetrivePerformRelay=0

[fork.sub.hashlock]
Enable=0
ForkBadRepeatSecret=0

[fork.sub.manage]
Enable=0
ForkManageExec=0
ForkManageAutonomyEnable=-1

[fork.sub.token]
Enable=0
ForkTokenBlackList=0
ForkBadTokenSymbol=0
ForkTokenPrice=0
ForkTokenSymbolWithNumber=0
ForkTokenCheck=0
ForkTokenEvm=-1
#plugin v1.77.2: global symbol uniqueness in finishCreate
ForkTokenFinishCheck=0

[fork.sub.trade]
Enable=0
ForkTradeBuyLimit=0
ForkTradeAsset=0
ForkTradeID=0
ForkTradeFixAssetDB=0
ForkTradePrice=0
#plugin v1.77.2: only a live order can be filled, keep the real scheduled order status
ForkTradeStatusGate=0

[fork.sub.paracross]
Enable=0
ForkParacrossWithdrawFromParachain=0
ForkParacrossCommitTx=0
ForkLoopCheckCommitTxDone=0
#fork for 6.4
ForkParaAssetTransferRbk=0
ForkParaSelfConsStages=0
ForkParaSupervision=0
ForkParaAutonomySuperGroup = 0
#仅平行链适用（主链无影响）
ForkParaFullMinerHeight=-1
# 平行链计算 txRootHash 的高度分叉（开启后改用真实主链高度，不开则恒用 0）。
# 2026-11-25 定：保持 -1，与参考配置完全一致（一致性优先于启用该修复分叉）。
ForkParaRootHash=-1
ForkParaFreeRegister = 0
ForkParaCheckTx=0
ForkParaTitleExecMatch=0

[fork.sub.multisig]
Enable=0

[fork.sub.autonomy]
Enable=0
ForkAutonomyDelRule=0
ForkAutonomyEnableItem=0

[fork.sub.unfreeze]
Enable=0
ForkTerminatePart=0
ForkUnfreezeIDX=0
#plugin v1.77.2: bound the decay loop so a crafted StartTime cannot halt the chain
ForkUnfreezeDecayBound=0

[fork.sub.store-kvmvccmavl]
ForkKvmvccmavl=0

[health]
checkInterval=1
unSyncMaxTimes=2
`
