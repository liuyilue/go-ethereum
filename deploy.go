// package main

// import (
// 	"context"
// 	"log"
// 	"math/big"

// 	"go-ethereum/counter"

// 	"github.com/ethereum/go-ethereum/accounts/abi/bind"
// 	"github.com/ethereum/go-ethereum/crypto"
// 	"github.com/ethereum/go-ethereum/ethclient"
// )

// func main() {
// 	// 1. 连接 Sepolia 测试网
// 	client, err := ethclient.Dial("https://sepolia.infura.io/v3/e219105e14e14a26aff92251c9cdeb92")
// 	if err != nil {
// 		log.Fatal(err)
// 	}

// 	// 2. 你的钱包私钥（去掉 0x）
// 	privateKey, err := crypto.HexToECDSA("17afc261a49a9728e929b48537af8ff3275af6f07e0188b75f87df9bd387f5fc")
// 	if err != nil {
// 		log.Fatal(err)
// 	}

// 	// 3. 链 ID：Sepolia = 11155111
// 	chainID := big.NewInt(11155111)

// 	// 4. 创建签名器
// 	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
// 	if err != nil {
// 		log.Fatal(err)
// 	}

// 	// 5. 部署合约
// 	address, tx, _, err := counter.DeployCounter(auth, client)
// 	if err != nil {
// 		log.Fatal("部署失败:", err)
// 	}

// 	log.Println("合约地址:", address.Hex())
// 	log.Println("交易哈希:", tx.Hash().Hex())

// 	// 6. 等待部署完成
// 	_, err = bind.WaitMined(context.Background(), client, tx)
// 	if err != nil {
// 		log.Fatal(err)
// 	}

// 	log.Println("部署成功！")
// }