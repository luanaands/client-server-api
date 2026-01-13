package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	_ "github.com/glebarez/sqlite"
)

type Exchange struct {
	Code       string `json:"code"`
	Codein     string `json:"codein"`
	Name       string `json:"name"`
	High       string `json:"high"`
	Low        string `json:"low"`
	VarBid     string `json:"varBid"`
	PctChange  string `json:"pctChange"`
	Bid        string `json:"bid"`
	Ask        string `json:"ask"`
	Timestamp  string `json:"timestamp"`
	CreateDate string `json:"create_date"`
}

type ApiResponse struct {
	USDBRL Exchange `json:"USDBRL"`
}

type Response struct {
	Bid string `json:"bid"`
}

func main() {
	fmt.Println("Hello, World! Server!")
	http.HandleFunc("/cotacao", getExchangeHandler)
	http.ListenAndServe(":8080", nil)
}

func getExchangeHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	select {
	case <-ctx.Done():
		log.Println("Request cancelled")
	default:
		if r.URL.Path != "/cotacao" {
			http.NotFound(w, r)
			return
		}
		exchange, err := getExchange()
		if err != nil {
			log.Println(err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		err = insertRecord(exchange)
		if err != nil {
			log.Println(err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		var response Response
		response.Bid = exchange.Bid
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(response)
	}
}

func getExchange() (*Exchange, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", "https://economia.awesomeapi.com.br/json/last/USD-BRL", nil)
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
	var api ApiResponse
	if err := json.Unmarshal(body, &api); err != nil {
		return nil, err
	}
	return &api.USDBRL, nil
}

func initDataBase() (*sql.DB, error) {
	db, err := sql.Open("sqlite", "./exchange.db")
	if err != nil {
		return nil, err
	}
	// cria a tabela se não existir
	create := `
    CREATE TABLE IF NOT EXISTS Exchange (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        bid REAL,
        ask REAL,
        high REAL,
        low REAL,
        varBid REAL,
        pctChange REAL,
        timestamp INTEGER,
        createDate TEXT
    );
    `
	if _, err := db.Exec(create); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

func insertRecord(exchange *Exchange) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		db, err := initDataBase()
		if err != nil {
			return err
		}
		defer db.Close()
		stmt, err := db.Prepare("INSERT INTO Exchange (bid, ask, high, low, varBid, pctChange, timestamp, createDate) VALUES (?, ?, ?, ?, ?, ?, ?, ?)")
		if err != nil {
			return err
		}
		defer stmt.Close()
		_, err = stmt.Exec(exchange.Bid, exchange.Ask, exchange.High, exchange.Low, exchange.VarBid, exchange.PctChange, exchange.Timestamp, exchange.CreateDate)
		if err != nil {
			return err
		}
		return nil
	}
}
