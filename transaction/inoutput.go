package transaction

import "bytes"

type TxOutput struct{
	Value int
	ToAddress []byte
}

type TxInput struct{
	TxId []byte // pre-tx info
	OutIdx int // index of pre-tx output
	FromAddress []byte // input-from == output-to
}


// check address
func (in *TxInput) FromAddressRight(address []byte) bool {
	return bytes.Equal(in.FromAddress, address)
}

func (out *TxOutput) ToAddressRight(address []byte) bool {
	return bytes.Equal(out.ToAddress, address)
}
