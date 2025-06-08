package main

import (
	"fmt"
	"goblockchain/blockchain"
	"goblockchain/transaction"
)

func main() {
	// 交易池：当前未打包的交易
	txPool := make([]*transaction.Transaction, 0)
	var tempTx *transaction.Transaction // 临时变量用于创建交易
	var ok bool                         // 标记交易是否成功
	var property int                    // 查询到的余额

	// 创建一条新的区块链
	chain := blockchain.CreateBlockChain()

	// 查询账户 "alan" 当前余额
	property, _ = chain.FindUTXOs([]byte("alan"))
	fmt.Println("Balance of alan: ", property)

	// 尝试从 "alan" 向 "zk" 转账 100
	tempTx, ok = chain.CreateTransaction([]byte("alan"), []byte("zk"), 100)
	if ok {
		// 加入交易池
		txPool = append(txPool, tempTx)
	}
	// 进行一次挖矿操作，将交易池中的交易打包到区块中
	chain.Mine(txPool)

	// 清空交易池
	txPool = make([]*transaction.Transaction, 0)

	// 再次查询 alan 的余额
	property, _ = chain.FindUTXOs([]byte("alan"))
	fmt.Println("Balance of alan: ", property)

	// 尝试非法交易：zk 向 ghost-him 转账 200（余额不足）
	tempTx, ok = chain.CreateTransaction([]byte("zk"), []byte("ghost-him"), 200)
	if ok {
		txPool = append(txPool, tempTx)
	}

	// 合法交易：zk 向 ghost-him 转账 50
	tempTx, ok = chain.CreateTransaction([]byte("zk"), []byte("ghost-him"), 50)
	if ok {
		txPool = append(txPool, tempTx)
	}

	// alan 再次向 ghost-him 转账 100
	tempTx, ok = chain.CreateTransaction([]byte("alan"), []byte("ghost-him"), 100)
	if ok {
		txPool = append(txPool, tempTx)
	}

	// 再次挖矿，将以上交易打包进区块
	chain.Mine(txPool)
	txPool = make([]*transaction.Transaction, 0)

	// 查询每个账户余额
	property, _ = chain.FindUTXOs([]byte("alan"))
	fmt.Println("Balance of alan: ", property)

	property, _ = chain.FindUTXOs([]byte("zk"))
	fmt.Println("Balance of zk: ", property)

	property, _ = chain.FindUTXOs([]byte("ghost-him"))
	fmt.Println("Balance of ghost-him: ", property)

	// 遍历打印所有区块的信息
	for _, block := range chain.Blocks {
		fmt.Printf("Timestamp: %d\n", block.Timestamp)
		fmt.Printf("hash: %x\n", block.Hash)
		fmt.Printf("Previous hash: %x\n", block.PrevHash)
		fmt.Printf("nonce: %d\n", block.Nonce)
		// 验证工作量证明（PoW）是否正确
		fmt.Println("Proof of Work validation:", block.ValidatePoW())
	}

	// 💥 接下来模拟一个潜在 Bug 的演示逻辑

	// zk 创建两笔交易，每笔 30
	tempTx, ok = chain.CreateTransaction([]byte("zk"), []byte("ghost-him"), 30)
	if ok {
		txPool = append(txPool, tempTx)
	}

	tempTx, ok = chain.CreateTransaction([]byte("zk"), []byte("alan"), 30)
	if ok {
		txPool = append(txPool, tempTx)
	}

	// 如果当前版本没有正确防止“双花”攻击，上面两笔交易都可能被打包（错误行为）
	chain.Mine(txPool)
	txPool = make([]*transaction.Transaction, 0)

	// 再次打印所有区块信息
	for _, block := range chain.Blocks {
		fmt.Printf("Timestamp: %d\n", block.Timestamp)
		fmt.Printf("hash: %x\n", block.Hash)
		fmt.Printf("Previous hash: %x\n", block.PrevHash)
		fmt.Printf("nonce: %d\n", block.Nonce)
		fmt.Println("Proof of Work validation:", block.ValidatePoW())
	}

	// 最后查询所有账户余额，验证是否有异常
	property, _ = chain.FindUTXOs([]byte("alan"))
	fmt.Println("Balance of alan: ", property)
	property, _ = chain.FindUTXOs([]byte("zk"))
	fmt.Println("Balance of zk: ", property)
	property, _ = chain.FindUTXOs([]byte("ghost-him"))
	fmt.Println("Balance of ghost-him: ", property)
}
