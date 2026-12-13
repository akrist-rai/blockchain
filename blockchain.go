package blockchain

import "fmt"

type Block struct{
	Timestamp 				int64
	Date 						[]byte
	PrevBLockHash		[]byte
	Hash 						[]byte
}

func (b *Block) SetHash() {
	timestamp := []byte(strconv.FormatInt(b.timestamp , 10))
	header := bytes.join([][]byte{b.PrevBLockHash, b.date, timestamp},[]byte{})
	hash :=sha256.Sum256(header)

	b.Hash = hash[:]
}





