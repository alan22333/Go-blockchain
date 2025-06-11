rm -rf tmp
mkdir -p tmp/blocks
./main createblockchain -address Alan
./main blockchaininfo
./main balance -address Alan
./main send -from Alan -to Ghost-him -amount 100
./main balance -address Ghost-him
./main mine
./main blockchaininfo
./main balance -address Alan
./main balance -address Ghost-him
./main send -from Alan -to NOC -amount 100
./main send -from Ghost-him -to NOC -amount 30
./main mine
./main blockchaininfo
./main balance -address Alan
./main balance -address Ghost-him
./main balance -address NOC