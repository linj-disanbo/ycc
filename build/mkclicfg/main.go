// mkclicfg：打印"节点实际生效的配置"（节点 toml 合并内嵌配置后的结果），
// 便于排查 cli/节点配置差异；日常使用 ycc-cli 不需要它（cli 自己会在运行时合并）。
//
//	go run ./build/mkclicfg <节点 ycc.toml> [输出文件]   # 不给输出文件则打到 stdout
package main

import (
	"fmt"
	"os"

	"github.com/33cn/chain33/types"
	"github.com/yccproject/ycc/embedded"
)

func main() {
	if len(os.Args) < 2 || len(os.Args) > 3 {
		fmt.Fprintln(os.Stderr, "usage: mkclicfg <node.toml> [out.toml]")
		os.Exit(2)
	}
	merged := types.MergeCfg(types.ReadFile(os.Args[1]), embedded.Cfg)
	if len(os.Args) == 3 {
		if err := os.WriteFile(os.Args[2], []byte(merged), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "write:", err)
			os.Exit(1)
		}
		fmt.Printf("wrote %s (%d bytes)\n", os.Args[2], len(merged))
		return
	}
	fmt.Print(merged)
}
