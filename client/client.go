package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

type Exchange struct {
	Bid string `json:"bid"`
}

func main() {
	log.Println("Hello, World!, Client!")
	exchange, err := getExchange()
	if err != nil {
		log.Println("Error:", err)
		return
	}
	log.Println("Exchange Rate (USD to BRL):", exchange.Bid)
	createRecord(exchange)
}

func createRecord(exchange *Exchange) {
	f, err := os.Create("cotacao.txt")
	if err != nil {
		log.Println("Error:", err)
		return
	}
	_, err = f.Write([]byte(fmt.Sprintf("Dólar: %s", exchange.Bid)))
	if err != nil {
		log.Println("Error:", err)
	}
	f.Close()
}

func getExchange() (*Exchange, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", "http://localhost:8080/cotacao", nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var exchange Exchange
	if err := json.Unmarshal(body, &exchange); err != nil {
		return nil, err
	}
	return &exchange, nil
}
