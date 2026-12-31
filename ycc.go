package main

import "github.com/yccproject/ycc/embedded"

// ycc 这部分配置随代码发布，不能修改。
// 实体在 embedded 包里（cli 也要用同一份），此处保持原变量名，内容逐字节未变。
var yccconfig = embedded.Cfg
