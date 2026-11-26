//go:build go1.8
// +build go1.8

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	_ "github.com/33cn/chain33/system"
	"github.com/33cn/chain33/types"
	"github.com/33cn/chain33/util/cli"
	"github.com/yccproject/ycc/cli/buildflags"
	"github.com/yccproject/ycc/embedded"
	_ "github.com/yccproject/ycc/plugin"
)

func main() {
	if buildflags.RPCAddr == "" {
		buildflags.RPCAddr = "http://127.0.0.1:19901"
	}
	if conf, tmp := resolveConf(); conf != "" {
		if tmp != "" {
			defer os.Remove(tmp)
		}
		// 插到最前面：放到末尾会被 cobra 当成子命令/多余参数
		os.Args = append([]string{os.Args[0], "--conf", conf}, os.Args[1:]...)
	}
	cli.Run(buildflags.RPCAddr, buildflags.ParaName, "ycc")
}

// resolveConf 让 cli 与节点共用同一份配置，部署机上只需要 ycc.toml：
//   - 显式传了 --conf：原样使用，不做任何合并；
//   - 没传、且当前目录有 ycc.toml：把它 merge 到内嵌配置上，写临时文件给 cli 用
//     （ycc.toml 只有差异项，直接喂给 cli 会因缺 [mempool] 等键 panic）；
//   - 没传也没有 ycc.toml：只用内嵌配置。
//
// 返回（配置文件路径，需在退出时删除的临时文件路径）。
func resolveConf() (string, string) {
	for i, a := range os.Args {
		if a == "--conf" && i+1 < len(os.Args) {
			return "", ""
		}
		if strings.HasPrefix(a, "--conf=") {
			return "", ""
		}
	}

	// 先找当前目录，再找二进制所在目录（部署机上 cli 与 ycc.toml 同在 /data/yccv2）
	src := ""
	for _, cand := range confCandidates() {
		if _, err := os.Stat(cand); err == nil {
			src = cand
			break
		}
	}
	merged := embedded.Cfg
	if src != "" {
		if m, err := mergeOrRaw(src); err == nil {
			merged = m
		}
	}

	f, err := os.CreateTemp("", "ycc-cli-*.toml")
	if err != nil {
		fmt.Fprintln(os.Stderr, "ycc-cli: 无法写临时配置:", err)
		return "", ""
	}
	_, err = f.WriteString(merged)
	f.Close()
	if err != nil {
		fmt.Fprintln(os.Stderr, "ycc-cli: 写临时配置失败:", err)
		os.Remove(f.Name())
		return "", ""
	}
	return f.Name(), f.Name()
}

// confCandidates 返回候选的节点配置文件路径。
func confCandidates() []string {
	out := []string{"ycc.toml"}
	if exe, err := os.Executable(); err == nil {
		out = append(out, filepath.Join(filepath.Dir(exe), "ycc.toml"))
	}
	return out
}

// mergeOrRaw 把差异配置合并到内嵌配置；若传入的已是完整配置（合并会因重复键 panic），
// 则退回原文件内容。
func mergeOrRaw(path string) (merged string, err error) {
	defer func() {
		if r := recover(); r != nil {
			merged, err = types.ReadFile(path), nil
		}
	}()
	return types.MergeCfg(types.ReadFile(path), embedded.Cfg), nil
}
