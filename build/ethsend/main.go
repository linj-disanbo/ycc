// ethsend：用 M4 之类的私钥构造并签名一笔 eth 兼容交易（legacy RLP），
// 输出 raw tx hex，交给节点的 eth_sendRawTransaction。
//
//	go run ./build/ethsend -priv <hex> -to 0x... -amount 1 -chainid 3999 -nonce 0
//
// amount 单位是 ycc（本链 eth 视角 1 ycc = 1e18 wei）。
package main

import (
	"encoding/hex"
	"flag"
	"fmt"
	"math/big"
	"os"
	"strings"

	ethcommon "github.com/ethereum/go-ethereum/common"
	etypes "github.com/ethereum/go-ethereum/core/types"
	ethcrypto "github.com/ethereum/go-ethereum/crypto"
)

func main() {
	privHex := flag.String("priv", "", "私钥 hex（不带 0x）")
	to := flag.String("to", "", "接收地址 0x...")
	amount := flag.String("amount", "1", "金额（ycc，支持小数）")
	gasLimit := flag.Uint64("gaslimit", 21000, "gasLimit")
	gasPrice := flag.Int64("gasprice", 1000000000, "gasPrice(wei)")
	nonce := flag.Uint64("nonce", 0, "eth nonce")
	chainID := flag.Int64("chainid", 3999, "evmChainID")
	flag.Parse()

	if *privHex == "" || *to == "" {
		fmt.Fprintln(os.Stderr, "usage: ethsend -priv <hex> -to <0x...> [-amount 1] [-nonce 0] [-chainid 3999]")
		os.Exit(2)
	}
	key, err := ethcrypto.HexToECDSA(strings.TrimPrefix(*privHex, "0x"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "私钥无效:", err)
		os.Exit(1)
	}
	// ycc(1e18 wei) → wei
	val, ok := new(big.Float).SetString(*amount)
	if !ok {
		fmt.Fprintln(os.Stderr, "金额无效:", *amount)
		os.Exit(1)
	}
	wei, _ := new(big.Float).Mul(val, big.NewFloat(1e18)).Int(nil)

	tx := etypes.NewTransaction(*nonce, ethcommon.HexToAddress(*to), wei, *gasLimit, big.NewInt(*gasPrice), nil)
	signed, err := etypes.SignTx(tx, etypes.NewEIP155Signer(big.NewInt(*chainID)), key)
	if err != nil {
		fmt.Fprintln(os.Stderr, "签名失败:", err)
		os.Exit(1)
	}
	raw, err := signed.MarshalBinary()
	if err != nil {
		fmt.Fprintln(os.Stderr, "RLP 编码失败:", err)
		os.Exit(1)
	}
	fmt.Printf("from=%s nonce=%d to=%s value_wei=%s\n",
		ethcrypto.PubkeyToAddress(key.PublicKey).Hex(), *nonce, *to, wei.String())
	fmt.Println(hex.EncodeToString(raw))
}
