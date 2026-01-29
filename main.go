package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

var blockchain *Blockchain

func getBlocks(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(blockchain.Blocks)
}

func addBlock(w http.ResponseWriter, r *http.Request) {
	data := r.URL.Query().Get("data")
	blockchain.AddBlock(data)
	fmt.Fprintf(w, "Added block: %s\n", data)
}

func main() {
	blockchain = NewBlockchain()

	http.HandleFunc("/blocks", getBlocks)
	http.HandleFunc("/add", addBlock)

	fmt.Println("Node running at :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
