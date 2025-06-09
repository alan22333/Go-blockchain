package blockchain

import (
	"bytes"
	"crypto/sha256"
	"goblockchain/constcoe"
	"goblockchain/utils"
	"math"
	"math/big"
)

// difficulty larger => target smaller
func (b *Block) GetTarget() []byte {
	target := big.NewInt(1)
	target.Lsh(target, uint(256-constcoe.Difficulty))
	return target.Bytes()
}

// join with nonce
func (b *Block) GetBase4Nonce(nonce int64) []byte{
	data := bytes.Join(
		[][]byte{
			utils.ToHexInt(b.Timestamp),
			b.PrevHash,
			utils.ToHexInt(int64(nonce)),
			b.Target,
			b.BackTrasactionSummary(),
		},
		[]byte{},
	)
	return data
}

// find right nonce (mine)
func (b *Block)FindNonce() int64{
	var intHash big.Int
	var intTarget big.Int
	var hash [32]byte
	var nonce int64 = 0
	
	intTarget.SetBytes(b.Target)

	// mine
	for nonce < math.MaxInt64 {
		data := b.GetBase4Nonce(nonce)
		hash = sha256.Sum256(data)
		intHash.SetBytes(hash[:])
		if intHash.Cmp(&intTarget) == -1 {
			break
		}else {
			nonce ++
		}
	}
	return nonce
}

// validate the block: compare with the target
func (b *Block) ValidatePoW() bool {
	var intHash big.Int
	var intTarget big.Int
	var hash [32]byte
	intTarget.SetBytes(b.Target)
	data := b.GetBase4Nonce(b.Nonce)
	hash = sha256.Sum256(data)
	intHash.SetBytes(hash[:])
	if intHash.Cmp(&intTarget) == -1 {
		return true
	}
	return false
}



