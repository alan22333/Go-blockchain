package blockchain

import (
	"fmt"
	"goblockchain/utils"
)

// mine method
func (bc *BlockChain) RunMine() {
	transactionPool := CreateTransactionPool()
	//In the near future, we'll have to validate the transactions first here.
	candidateBlock := CreateBlock(bc.LastHash, transactionPool.PubTx)

	// validate block (check nonce)
	if candidateBlock.ValidatePoW() {
		bc.AddBlock(candidateBlock)
		err := RemoveTransactionPoolFile()
		utils.Handle(err)
		return
	}
	fmt.Println("Block has invalid nonce.")
}
