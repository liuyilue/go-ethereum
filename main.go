package main

import (
	"context"
	"go-ethereum/counter"
	"log"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

func main() {
	client, _ := ethclient.Dial("")

	// 合约地址
	addr := common.HexToAddress("")
	instance, _ := counter.NewCounter(addr, client)

	// 读取 count
	count, _ := instance.Get(nil)
	log.Println("count =", count)

	// -------------------
	// 5. 写操作调用：调用 increment（需要私钥）
	// -------------------
	// 你的测试网钱包私钥（去掉 0x 前缀）
	privateKeyHex := ""
	privateKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		log.Fatal("私钥解析失败:", err)
	}

	// Sepolia chainID 是 11155111
	chainID := big.NewInt(11155111)

	// 创建签名器
	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
	if err != nil {
		log.Fatal("创建签名器失败:", err)
	}

	// 发送交易调用 increment
	tx, err := instance.Increment(auth)
	if err != nil {
		log.Fatal("调用 increment 失败:", err)
	}
	log.Printf("交易已发送，txHash: %s\n", tx.Hash().Hex())

	// 等待交易上链确认
	receipt, err := bind.WaitMined(context.Background(), client, tx)
	if err != nil {
		log.Fatal("等待交易确认失败:", err)
	}
	if receipt.Status == 1 {
		log.Println("交易成功！")
	} else {
		log.Println("交易失败！")
	}

	// 6. 再次读取 count，验证结果
	newCount, err := instance.Get(&bind.CallOpts{})
	if err != nil {
		log.Fatal("读取新 count 失败:", err)
	}
	log.Printf("更新后 count: %d\n", newCount)
}
