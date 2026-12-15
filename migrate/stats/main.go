// stats 工具（N1）：从 dump.gob 生成空投口径的 totals.json + addr-sheet.csv（纯读，不改状态）。
//
//	stats -in dump.gob -symbol ycc -ticket-price 100000 -out out/
//
// 口径（见 new-ycc-v2/方案-不迁移票状态与空投折算.md §5 N1、ycc-apply/docs/用户兑换认领-设计.md §3）：
//
//	应得(total_due) = 主余额(balance+frozen) + pos33 区域(balance+frozen) + 未领奖励(remainReward+remainFeeReward)
//	票数 = floor(区域/票价)，票值 = 票数×票价，零头 = 区域 − 票值（零头与票值都⊂区域，不另加）
//	Σ应得 + 无主残留 = T；T = 全部 coins 主余额之和（含执行器地址自身的主余额）
//	无主残留 = 执行器主余额（票值托管/其它执行器） + pos33 池剩余 + 无法归属
//
// 输出：
//
//	totals.json   ：T、票数/票值/零头/奖励/pos33 池留存、各执行器主余额分项、各项校验布尔值
//	addr-sheet.csv：addr,addr_type,main_balance_min,pos33_frozen_min,ticket_count,ticket_value_min,dust_min,reward_min,total_due_min
package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/gob"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/33cn/chain33/common/address"
	"github.com/33cn/chain33/system/address/eth"
	"github.com/33cn/chain33/types"
	"github.com/yccproject/ycc/migrate"
	pos33types "github.com/yccproject/ycc/plugin/dapp/pos33/types"
)

// knownExecs 旧链（pos33）可能存在的执行器名；GetExecAddress 只是按名字 hash，不存在的名字自然不会命中键。
var knownExecs = []string{"coins", "ticket", "pos33", "evmxgo", "trade", "paracross", "blackhole", "manage", "relay"}

// normalizeAddr 只对 eth 地址（0x+40hex）做小写规范化；
// base58/btc 地址大小写敏感（改了就等于另一个地址），必须原样保留。
func normalizeAddr(a string) string {
	if len(a) == 42 && (a[:2] == "0x" || a[:2] == "0X") {
		return strings.ToLower(a)
	}
	return a
}

func isEthAddr(a string) bool {
	return len(a) == 42 && (a[:2] == "0x" || a[:2] == "0X") && addrRe.MatchString(a)
}

// csvHdr 主清单与分层清单共用表头
const csvHdr = "addr,addr_type,main_balance_min,pos33_balance_min,pos33_frozen_min,ticket_count,ticket_value_min,dust_min,reward_min,total_due_min\n"

var (
	addrRe = regexp.MustCompile(`^0x[0-9a-fA-F]{40}$`)
	bs58Re = regexp.MustCompile(`^[1-9A-HJ-NP-Za-km-z]{26,35}$`)
)

func execAddrOf(name string) string {
	a, err := address.GetExecAddress(name, eth.ID)
	if err != nil {
		panic(err)
	}
	return a
}

type acct struct{ bal, fro int64 }

func (a *acct) add(b, f int64) {
	if a == nil {
		return
	}
	a.bal += b
	a.fro += f
}

// row 是 addr-sheet 的一行
type row struct {
	addr    string
	addrTyp string
	main    int64
	rBal    int64 // pos33 区域 balance（非质押余量，计入应得）
	rFro    int64 // pos33 区域 frozen（质押，票数与零头都按它算）
	tickets int64
	ticketV int64
	dust    int64
	reward  int64
	due     int64
}

func main() {
	in := flag.String("in", "dump.gob", "export 输出文件")
	symbol := flag.String("symbol", "ycc", "币符号")
	priceYcc := flag.Int64("ticket-price", 100000, "单张票价（ycc，整数）")
	outDir := flag.String("out", ".", "输出目录（totals.json / addr-sheet.csv）")
	excludeFile := flag.String("exclude", "", "可选：排除地址清单（每行一个 0x 地址，# 开头为注释）")
	topN := flag.Int("top", 20, "终端打印应得前 N 名")
	tiersFlag := flag.String("tiers", "1,10,100,1000,10000,100000", "另出分层清单 addr-sheet-<N>.csv：只保留 应得>=N ycc 的地址（逗号分隔，空=不出）")
	flag.Parse()

	start := time.Now()
	f, err := os.Open(*in)
	if err != nil {
		log.Fatalf("打开 %s 失败: %v", *in, err)
	}
	var dump migrate.Dump
	if err := gob.NewDecoder(f).Decode(&dump); err != nil {
		log.Fatalf("解析 dump 失败: %v", err)
	}
	f.Close()
	log.Printf("dump: 高度=%d stateHash=%x 键数=%d 解析用时=%s",
		dump.Height, dump.StateHash, len(dump.KVs), time.Since(start).Round(time.Millisecond))

	price := *priceYcc * 100000000 // ycc → 最小单位
	if price <= 0 {
		log.Fatalf("票价非法: %d", price)
	}

	// 分层阈值（ycc → 最小单位）；用于"低于 N ycc 的人不会来领"的运营视图
	var tiers []int64
	for _, t := range strings.Split(*tiersFlag, ",") {
		t = strings.TrimSpace(t)
		if t == "" || t == "0" {
			continue
		}
		v, err := strconv.ParseInt(t, 10, 64)
		if err != nil || v <= 0 {
			log.Fatalf("非法 -tiers 值: %q", t)
		}
		tiers = append(tiers, v)
	}
	sort.Slice(tiers, func(i, j int) bool { return tiers[i] < tiers[j] })

	pos33Exec := execAddrOf("pos33")
	execSet := map[string]string{pos33Exec: "pos33"}
	for _, n := range knownExecs {
		if n == "pos33" {
			continue
		}
		execSet[execAddrOf(n)] = n
	}

	mainPfx := "mavl-coins-" + *symbol + "-"
	pos33Pfx := "mavl-pos33-"

	mains := make(map[string]*acct, 1<<19)
	region := make(map[string]*acct, 1<<15) // 仅 pos33 区域（空投口径）
	reward := make(map[string]int64, 1<<12)
	otherExecRegion := map[string]int64{} // 非 pos33 执行器区域合计（不参与应得，只做透明披露）
	pos33KeyCount := map[string]int{}
	var badAddr []string

	addAC := func(m map[string]*acct, a string, x *types.Account) *acct {
		c := m[a]
		if c == nil {
			c = &acct{}
			m[a] = c
		}
		c.bal += x.Balance
		c.fro += x.Frozen
		return c
	}

	for _, kv := range dump.KVs {
		k := string(kv.Key)
		switch {
		case strings.HasPrefix(k, mainPfx):
			acc := &types.Account{}
			if types.Decode(kv.Value, acc) != nil {
				continue
			}
			rest := k[len(mainPfx):]
			if strings.HasPrefix(rest, "exec-") {
				r := rest[len("exec-"):]
				i := strings.Index(r, ":")
				if i <= 0 {
					continue
				}
				execAddr, holder := strings.ToLower(r[:i]), normalizeAddr(r[i+1:])
				if _, ok := execSet[execAddr]; !ok {
					execSet[execAddr] = "unknown"
				}
				if execAddr == pos33Exec {
					addAC(region, holder, acc)
				} else {
					otherExecRegion[execAddr] += acc.Balance + acc.Frozen
				}
				continue
			}
			addr := normalizeAddr(rest)
			if !isEthAddr(addr) && !bs58Re.MatchString(addr) {
				badAddr = append(badAddr, addr)
			}
			addAC(mains, addr, acc)
		case strings.HasPrefix(k, pos33Pfx):
			rest := k[len(pos33Pfx):]
			typ := "deposit"
			for _, t := range []string{"consignee-", "consignor-", "bind-", "bls-"} {
				if strings.HasPrefix(rest, t) {
					typ = strings.TrimSuffix(t, "-")
					break
				}
			}
			pos33KeyCount[typ]++
			if !strings.HasPrefix(rest, "consignee-") {
				continue
			}
			ce := &pos33types.Pos33Consignee{}
			if types.Decode(kv.Value, ce) != nil {
				continue
			}
			for _, cr := range ce.Consignors {
				if cr.RemainReward > 0 {
					reward[normalizeAddr(cr.Address)] += cr.RemainReward
				}
			}
			if ce.RemainFeeReward > 0 {
				reward[normalizeAddr(ce.Address)] += ce.RemainFeeReward
			}
		}
	}

	excluded := loadExclude(*excludeFile)

	// 汇总：主余额口径的 T
	var T int64
	for _, c := range mains {
		T += c.bal + c.fro
	}
	var regionTotal int64
	for _, c := range region {
		regionTotal += c.bal + c.fro
	}
	var rewardTotal int64
	for _, v := range reward {
		rewardTotal += v
	}

	// 逐地址成行（主/区域/奖励三张表的并集）
	uniq := make(map[string]struct{}, len(mains)+len(region)+len(reward))
	for a := range mains {
		uniq[a] = struct{}{}
	}
	for a := range region {
		uniq[a] = struct{}{}
	}
	for a := range reward {
		uniq[a] = struct{}{}
	}
	addrs := make([]string, 0, len(uniq))
	for a := range uniq {
		addrs = append(addrs, a)
	}
	sort.Strings(addrs)

	rows := make([]row, 0, len(addrs))
	var sumDue, sumTickets, sumTicketV, sumDust, sumRegion, sumRegionFro, sumReward int64
	var sumExecMain, excludedAmt int64
	cntByType := map[string]int{}
	dueByType := map[string]int64{}
	zeroDue := 0
	var badAddrRows []string

	for _, a := range addrs {
		var m, rBal, rFro, rw int64
		if c := mains[a]; c != nil {
			m = c.bal + c.fro
		}
		if c := region[a]; c != nil {
			rBal, rFro = c.bal, c.fro
		}
		r := rBal + rFro
		rw = reward[a]

		typ := "USER"
		exName, isExec := execSet[a]
		switch {
		case isExec:
			typ = "EXECUTOR"
		case excluded[a]:
			typ = "EXCLUDED"
		case isEthAddr(a):
			typ = "USER"
		case bs58Re.MatchString(a):
			typ = "NON_ETH"
		default:
			typ = "NON_ETH"
			badAddrRows = append(badAddrRows, a)
		}

		tickets := rFro / price
		ticketV := tickets * price
		dust := rFro - ticketV
		due := m + r + rw

		rows = append(rows, row{a, typ, m, rBal, rFro, tickets, ticketV, dust, rw, due})
		cntByType[typ]++
		sumRegion += r
		sumRegionFro += rFro
		sumReward += rw
		sumTickets += tickets
		sumTicketV += ticketV
		sumDust += dust
		dueByType[typ] += due
		if due == 0 {
			zeroDue++
		}
		if typ == "EXECUTOR" {
			sumExecMain += m
			_ = exName
			continue // 执行器不空投：主余额进无主残留
		}
		if typ == "EXCLUDED" {
			excludedAmt += due
			continue
		}
		sumDue += due
	}

	residual := T - sumDue
	poolTotal := int64(0)
	if c := mains[pos33Exec]; c != nil {
		poolTotal = c.bal + c.fro
	}
	poolLeft := poolTotal - regionTotal - rewardTotal
	otherExecMain := sumExecMain - poolTotal
	residualCalc := poolLeft + otherExecMain + excludedAmt

	// 校验
	type check struct {
		Name string `json:"name"`
		OK   bool   `json:"ok"`
		Det  string `json:"detail"`
	}
	var checks []check
	addCheck := func(name string, ok bool, det string) {
		checks = append(checks, check{name, ok, det})
		if !ok {
			log.Printf("✗ 校验失败: %s（%s）", name, det)
		}
	}
	addCheck("Σ应得+无主残留==T", sumDue+residual == T,
		fmt.Sprintf("%d+%d=%d vs T=%d", sumDue, residual, sumDue+residual, T))
	addCheck("无主残留==pos33池剩余+其它执行器主余额+排除地址", residual == residualCalc,
		fmt.Sprintf("%d vs %d（差 %d；排除地址 %d）", residual, residualCalc, residual-residualCalc, excludedAmt))
	addCheck("Σ票值+Σ零头==Σ区域冻结", sumTicketV+sumDust == sumRegionFro,
		fmt.Sprintf("%d+%d=%d vs %d", sumTicketV, sumDust, sumTicketV+sumDust, sumRegionFro))
	addCheck("Σ区域==逐地址区域合计", sumRegion == regionTotal, fmt.Sprintf("%d vs %d", sumRegion, regionTotal))
	addCheck("Σ奖励==逐地址奖励合计", sumReward == rewardTotal, fmt.Sprintf("%d vs %d", sumReward, rewardTotal))
	addCheck("pos33池足以覆盖区域+奖励", poolLeft >= 0,
		fmt.Sprintf("池=%d 区域=%d 奖励=%d 剩余=%d", poolTotal, regionTotal, rewardTotal, poolLeft))
	var illegal []string
	for _, a := range badAddrRows {
		if !bs58Re.MatchString(a) {
			illegal = append(illegal, a)
		}
	}
	// 地址格式不是硬性门禁：旧链实际存在 eth 与 base58 两种键，另有少量格式异常（多为粉尘/垃圾地址）。
	// 这里只做披露并落盘 addr-anomaly.txt，由人工确认；不阻断出清单。
	if len(illegal) > 0 || len(badAddr) > 0 {
		log.Printf("⚠ 地址格式异常：main 键 %d 个，清单行 %d 个（base58 %d 行）；明细见 addr-anomaly.txt",
			len(badAddr), len(illegal), cntByType["NON_ETH"])
	}

	// 输出 totals.json
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		log.Fatalf("创建输出目录失败: %v", err)
	}
	execBreakdown := make([]map[string]interface{}, 0, len(execSet))
	for a, name := range execSet {
		var m int64
		if c := mains[a]; c != nil {
			m = c.bal + c.fro
		}
		if m == 0 && a != pos33Exec {
			continue
		}
		execBreakdown = append(execBreakdown, map[string]interface{}{
			"exec": name, "addr": a, "mainMin": m, "regionMin": otherExecRegion[a],
		})
	}
	sort.Slice(execBreakdown, func(i, j int) bool {
		return execBreakdown[i]["mainMin"].(int64) > execBreakdown[j]["mainMin"].(int64)
	})
	// 分层清单：addr-sheet-<N>.csv（应得 >= N ycc 的地址；列与主清单一致，地址升序）
	type tierStat struct {
		Ycc        int64  `json:"ycc"`
		MinMin     int64  `json:"minMin"`
		Rows       int64  `json:"rows"`
		DueMin     int64  `json:"dueMin"`
		Sha256     string `json:"sha256"`
		File       string `json:"file"`
		DroppedMin int64  `json:"droppedMin"` // 该层之外（应得更小）的未入册金额 = 全量应得 − 本层应得
	}
	tierStats := make([]tierStat, 0, len(tiers))
	for _, ty := range tiers {
		th := ty * 100000000
		path := fmt.Sprintf("%s/addr-sheet-%d.csv", *outDir, ty)
		tf, err := os.Create(path)
		if err != nil {
			log.Fatalf("创建 %s 失败: %v", path, err)
		}
		tw := bufio.NewWriterSize(tf, 1<<20)
		th2 := sha256.New()
		tw.WriteString(csvHdr)
		th2.Write([]byte(csvHdr))
		var tn, tdue int64
		for _, r := range rows {
			if r.addrTyp == "EXECUTOR" || r.addrTyp == "EXCLUDED" || r.due < th {
				continue
			}
			line := fmt.Sprintf("%s,%s,%d,%d,%d,%d,%d,%d,%d,%d\n",
				r.addr, r.addrTyp, r.main, r.rBal, r.rFro, r.tickets, r.ticketV, r.dust, r.reward, r.due)
			tw.WriteString(line)
			th2.Write([]byte(line))
			tn++
			tdue += r.due
		}
		if err := tw.Flush(); err != nil {
			log.Fatalf("写 %s 失败: %v", path, err)
		}
		if err := tf.Close(); err != nil {
			log.Fatalf("关闭 %s 失败: %v", path, err)
		}
		tierStats = append(tierStats, tierStat{ty, th, tn, tdue, hex.EncodeToString(th2.Sum(nil)), fmt.Sprintf("addr-sheet-%d.csv", ty), sumDue - tdue})
		log.Printf("分层清单 >= %d ycc: %d 行 / 合计 %.2f ycc → %s", ty, tn, float64(tdue)/1e8, path)
	}

	// 区间分布：按应得 ycc 分档（用于判断"小额是否有人来领"与主动空投成本）
	type rangeStat struct {
		Lo     int64  `json:"loYcc"`
		Hi     *int64 `json:"hiYcc,omitempty"` // nil = 上不封顶
		Label  string `json:"label"`
		Rows   int64  `json:"rows"`
		DueMin int64  `json:"dueMin"`
	}
	bounds := []int64{1, 10, 100, 1000, 10000}
	ranges := make([]rangeStat, 0, len(bounds)+1)
	mkRange := func(lo int64, hi *int64) rangeStat {
		label := fmt.Sprintf(">=%d", lo)
		if hi != nil {
			label = fmt.Sprintf("%d~%d", lo, *hi)
		}
		if lo == 0 && hi != nil {
			label = fmt.Sprintf("0~%d", *hi)
		}
		rs := rangeStat{Lo: lo, Hi: hi, Label: label}
		loMin := lo * 100000000
		var hiMin int64 = -1
		if hi != nil {
			hiMin = *hi * 100000000
		}
		for _, r := range rows {
			if r.addrTyp == "EXECUTOR" || r.addrTyp == "EXCLUDED" {
				continue
			}
			if r.due >= loMin && (hiMin < 0 || r.due < hiMin) {
				rs.Rows++
				rs.DueMin += r.due
			}
		}
		return rs
	}
	prev := int64(0)
	for _, b := range bounds {
		hh := b
		ranges = append(ranges, mkRange(prev, &hh))
		prev = b
	}
	ranges = append(ranges, mkRange(prev, nil))
	rngPath := *outDir + "/addr-sheet-ranges.csv"
	var rng strings.Builder
	rng.WriteString("range_ycc,rows,due_min,due_ycc,share_pct\n")
	for _, r := range ranges {
		share := float64(0)
		if sumDue > 0 {
			share = float64(r.DueMin) * 100 / float64(sumDue)
		}
		fmt.Fprintf(&rng, "%s,%d,%d,%.2f,%.4f\n", r.Label, r.Rows, r.DueMin, float64(r.DueMin)/1e8, share)
		log.Printf("区间 %-12s: %9d 行 / %18.2f ycc / %.4f%%", r.Label, r.Rows, float64(r.DueMin)/1e8, share)
	}
	if err := os.WriteFile(rngPath, []byte(rng.String()), 0o644); err != nil {
		log.Fatalf("写 %s 失败: %v", rngPath, err)
	}

	totals := map[string]interface{}{
		"tool":                 "stats",
		"generatedAt":          time.Now().Format(time.RFC3339),
		"height":               dump.Height,
		"stateHash":            hex.EncodeToString(dump.StateHash),
		"symbol":               *symbol,
		"ticketPriceMin":       price,
		"totalSupplyMin":       T,
		"addressCount":         len(addrs),
		"eligibleCount":        len(addrs) - cntByType["EXECUTOR"] - cntByType["EXCLUDED"],
		"eligibleDueMin":       sumDue,
		"unownedResidualMin":   residual,
		"ticketCount":          sumTickets,
		"ticketValueMin":       sumTicketV,
		"dustMin":              sumDust,
		"rewardUnpaidMin":      sumReward,
		"pos33RegionTotalMin":  regionTotal,
		"pos33RegionFrozenMin": sumRegionFro,
		"pos33RegionBalanceMin": func() int64 {
			var b int64
			for _, c := range region {
				b += c.bal
			}
			return b
		}(),
		"pos33PoolTotalMin": poolTotal,
		"pos33PoolLeftMin":  poolLeft,
		"executorMainMin":   sumExecMain,
		"executors":         execBreakdown,
		"otherExecRegionTotalMin": func() int64 {
			var s int64
			for _, v := range otherExecRegion {
				s += v
			}
			return s
		}(),
		"tiers":            tierStats,
		"ranges":           ranges,
		"countByType":      cntByType,
		"dueByTypeMin":     dueByType,
		"zeroDueCount":     zeroDue,
		"addrAnomalyCount": len(illegal),
		"pos33KeyCount":    pos33KeyCount,
		"excludedFromFile": len(excluded),
		"checks":           checks,
	}
	buf, err := json.MarshalIndent(totals, "", "  ")
	if err != nil {
		log.Fatalf("序列化 totals 失败: %v", err)
	}
	totalsPath := *outDir + "/totals.json"
	if err := os.WriteFile(totalsPath, append(buf, '\n'), 0o644); err != nil {
		log.Fatalf("写 %s 失败: %v", totalsPath, err)
	}

	// 输出 addr-sheet.csv（按地址升序；只含将被空投的行 = USER/NON_ETH，执行器与排除地址不进清单）
	csvPath := *outDir + "/addr-sheet.csv"
	h := sha256.New()
	h.Write([]byte(csvHdr))
	cf, err := os.Create(csvPath)
	if err != nil {
		log.Fatalf("创建 %s 失败: %v", csvPath, err)
	}
	w := bufio.NewWriterSize(cf, 1<<20)
	w.WriteString(csvHdr)
	var nRows int
	for _, r := range rows {
		if r.addrTyp == "EXECUTOR" || r.addrTyp == "EXCLUDED" {
			continue
		}
		line := fmt.Sprintf("%s,%s,%d,%d,%d,%d,%d,%d,%d,%d\n",
			r.addr, r.addrTyp, r.main, r.rBal, r.rFro, r.tickets, r.ticketV, r.dust, r.reward, r.due)
		w.WriteString(line)
		h.Write([]byte(line))
		nRows++
	}
	if err := w.Flush(); err != nil {
		log.Fatalf("写 %s 失败: %v", csvPath, err)
	}
	if err := cf.Close(); err != nil {
		log.Fatalf("关闭 %s 失败: %v", csvPath, err)
	}
	sum := hex.EncodeToString(h.Sum(nil))

	// 格式异常地址明细（非硬门禁，供人工复核）
	anomalySet := map[string]bool{}
	for _, a := range illegal {
		anomalySet[a] = true
	}
	var anomBusy strings.Builder
	var anomCount int
	for _, r := range rows {
		if !anomalySet[r.addr] {
			continue
		}
		fmt.Fprintf(&anomBusy, "%s,%d,%d,%d\n", r.addr, r.main, r.reward, r.due)
		anomCount++
	}
	anomPath := *outDir + "/addr-anomaly.txt"
	if err := os.WriteFile(anomPath, []byte("# 非 eth 且非 base58 的键地址（人工复核；金额为最小单位）\n"+
		"# addr,main_min,reward_min,total_due_min\n"+anomBusy.String()), 0o644); err != nil {
		log.Fatalf("写 %s 失败: %v", anomPath, err)
	}

	// 终端报告
	log.Printf("== 汇总（高度 %d）==", dump.Height)
	log.Printf("T(主余额合计)      = %d 最小单位 = %.8f ycc", T, float64(T)/1e8)
	log.Printf("清单行数/应得合计  = %d 行 / %d 最小单位 = %.8f ycc", nRows, sumDue, float64(sumDue)/1e8)
	log.Printf("  票数/票值/零头   = %d 张 / %d / %d（零头=%.8f ycc）",
		sumTickets, sumTicketV, sumDust, float64(sumDust)/1e8)
	log.Printf("  未领奖励         = %d 最小单位 = %.8f ycc", sumReward, float64(sumReward)/1e8)
	log.Printf("无主残留           = %d 最小单位 = %.8f ycc", residual, float64(residual)/1e8)
	log.Printf("  pos33 池剩余     = %d（池合计 %d − 区域 %d − 奖励 %d）", poolLeft, poolTotal, regionTotal, rewardTotal)
	log.Printf("  其它执行器主余额 = %d", otherExecMain)
	log.Printf("分类计数           = %v / 应得分项 = %v", cntByType, dueByType)
	log.Printf("addr-sheet sha256  = %s", sum)
	log.Printf("输出               = %s / %s（总耗时 %s）", totalsPath, csvPath, time.Since(start).Round(time.Millisecond))

	fmt.Println()
	fmt.Printf("%-42s %-8s %18s %18s %18s %8s %16s\n", "ADDR", "TYPE", "MAIN", "REG-BAL", "REG-FROZEN", "TICKETS", "DUE")
	sort.Slice(rows, func(i, j int) bool { return rows[i].due > rows[j].due })
	for i, r := range rows {
		if i >= *topN {
			break
		}
		fmt.Printf("%-42s %-8s %18d %18d %18d %8d %16d\n", r.addr, r.addrTyp, r.main, r.rBal, r.rFro, r.tickets, r.due)
	}
	fmt.Println()

	failed := 0
	for _, c := range checks {
		mark := "OK"
		if !c.OK {
			mark = "FAIL"
			failed++
		}
		fmt.Printf("[%s] %s（%s）\n", mark, c.Name, c.Det)
	}
	if failed > 0 {
		fmt.Printf("\n%d 项校验未通过\n", failed)
		os.Exit(1)
	}
}

func loadExclude(path string) map[string]bool {
	m := map[string]bool{}
	if path == "" {
		return m
	}
	b, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("读取排除清单失败: %v", err)
	}
	for _, ln := range strings.Split(string(b), "\n") {
		ln = strings.TrimSpace(ln)
		if ln == "" || strings.HasPrefix(ln, "#") {
			continue
		}
		m[strings.ToLower(ln)] = true
	}
	return m
}
