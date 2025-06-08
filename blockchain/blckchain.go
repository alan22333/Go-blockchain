//blockchain.go

package blockchain

import (
	"encoding/hex"
	"fmt"
	"goblockchain/transaction"
	"goblockchain/utils"
)

type BlockChain struct {
	Blocks []*Block
}

func (bc *BlockChain) AddBlock(txs []*transaction.Transaction) {
	newBlock := CreateBlock(bc.Blocks[len(bc.Blocks)-1].Hash, txs)
	bc.Blocks = append(bc.Blocks, newBlock)
}

func CreateBlockChain() *BlockChain {
	blockchain := BlockChain{}
	blockchain.Blocks = append(blockchain.Blocks, GenesisBlock())
	return &blockchain
}

// Create traction: from to amount
// 1. find unspent output（交易图回溯算法）
func (bc *BlockChain) FindUnspentTransactions(from []byte) []transaction.Transaction {
	var unSpentTxs []transaction.Transaction // 当前用户的未使用交易切片
	spentTxs := make(map[string][]int)       // 标记交易的输出已经被使用，交易ID => {输出的某个索引}，切片中一个元素表示该索引的输出在未来被使用了

	// range blocks in the blockchain
	for idx := len(bc.Blocks)-1; idx >= 0; idx-- {
		block := bc.Blocks[idx]
		// range txs in the block
		for _, tx := range block.Transactions {
			txID := hex.EncodeToString(tx.ID)

		IterOutputs:
			for outIdx, out := range tx.Outputs { // 检查每一个交易的输出（目标：将没有使用过的加入切片）
				if spentTxs[txID] != nil { // 检查已经使用的输出的前提是，存在已经使用的输出，否则直接到下一个if
					for _, spentOut := range spentTxs[txID] { // 检查当前交易中的每一个已经使用过的并标记过的输出（索引）
						if spentOut == outIdx { // 恰好为当前输出
							continue IterOutputs // 则不用添加，直接检查下一个输出即可
						}
					}
				}
				if out.ToAddressRight(from) { // 检查是否是输出到当前用户，否则和当前用户无关
					unSpentTxs = append(unSpentTxs, *tx) // 添加到当前用户的未使用交易的切片中
				}
			}
			if !tx.IsBase() {
				for _, in := range tx.Inputs { // 检查每一个交易的输入（目标：将每一个源输出标记为已经使用过）
					if in.FromAddressRight(from) { // 前提是当前用户的源输出，否则和当前用户无关
						inTxID := hex.EncodeToString(in.TxId)
						spentTxs[inTxID] = append(spentTxs[inTxID], in.OutIdx) // 将过去那个输出标记为已经使用
					}
				}
			}
		}
	}
	return unSpentTxs
}

func (bc *BlockChain) FindUTXOs(address []byte) (int, map[string]int) {
	unspentOuts := make(map[string]int)               // 当前用户所有未使用的输出（交易ID+输出索引）
	unspentTxs := bc.FindUnspentTransactions(address) // 当前用户所有未使用的交易
	accumulated := 0
Work:
	for _, tx := range unspentTxs {
		txID := hex.EncodeToString(tx.ID)
		for index, out := range tx.Outputs {
			if out.ToAddressRight(address) {
				accumulated += out.Value
				unspentOuts[txID] = index
				// one transaction can only have one output referred to adderss
				// so rediect to next tx ,then check its outputs
				// use lable to cross serveral for
				continue Work
			}
		}
	}
	return accumulated, unspentOuts
}

func (bc *BlockChain) FindSpendableOutputs(address []byte, amount int) (int, map[string]int) {
	unspentOuts := make(map[string]int)
	unspentTxs := bc.FindUnspentTransactions(address)
	accumulated := 0
Work:
	for _, tx := range unspentTxs {
		txID := hex.EncodeToString(tx.ID)
		for index, out := range tx.Outputs {
			if out.ToAddressRight(address) {
				accumulated += out.Value
				unspentOuts[txID] = index
				// enough
				if accumulated >= amount {
					break Work
				}
				continue Work
			}
		}
	}
	return accumulated, unspentOuts
}

func (bc *BlockChain) CreateTransaction(from, to []byte, amount int) (*transaction.Transaction, bool) {
	// 直观上的一笔交易构成：发送者、接收者、数量
	// 实际系统内部的数据结构构成：交易哈希（ID）、若干输入（TxInput）、若干输出（TxOutput）

	txInputs := make([]transaction.TxInput, 0)
	txOutputs := make([]transaction.TxOutput, 0)

	// input come from output
	total, unspentOuts := bc.FindSpendableOutputs(from, amount)
	if total < amount {
		fmt.Println("Not enough coins!")
		// return nil,false
		return &transaction.Transaction{},false
	}
	for txId, outIndex := range unspentOuts {
		id,err := hex.DecodeString(txId)
		utils.Handle(err)
		txInput := transaction.TxInput{
			TxId:        id,
			OutIdx:      outIndex,
			FromAddress: from,
		}
		txInputs = append(txInputs, txInput)
	}

	// output divde into change-back and to-addr
	txOutputs = append(txOutputs, transaction.TxOutput{
		Value: amount,
		ToAddress: to,
	})
	if total > amount {
		txOutputs = append(txOutputs, transaction.TxOutput{
			Value: total - amount,
			ToAddress: from,
		})
	} 

	// set hash
	tx := transaction.Transaction{
		// ID: []byte{},
		ID: nil,
		Inputs: txInputs,
		Outputs: txOutputs,
	}
	tx.SetID()

	return &tx,true
}

// simulate package and mine
func (bc *BlockChain) Mine(txs []*transaction.Transaction){
	bc.AddBlock(txs)
}