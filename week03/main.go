package main

import (
	"fmt"
	"math/rand"
	"net/http"
)

func main() {
	// Week 03: ここに課題のコードを記述してください
	// 詳細な課題内容はLMSで確認してください

	fmt.Println("Week 03 課題")

	// 以下に実装してください

	http.HandleFunc("/webfortune", fortune)

	fmt.Println("Launch server...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}

}

func fortune(w http.ResponseWriter, r *http.Request) {
	randomInt := rand.Intn(21)

	if randomInt <= 2 {
		fmt.Fprintln(w, "今の運勢は大吉です")
	} else if randomInt <= 5 {
		fmt.Fprintln(w, "今の運勢は中吉です")
	} else if randomInt <= 8 {
		fmt.Fprintln(w, "今日の運勢は吉です")
	} else if randomInt <= 11 {
		fmt.Fprintln(w, "今日の運勢は小吉です")
	} else if randomInt <= 14 {
		fmt.Fprintln(w, "今日の運勢は末吉です")
	} else if randomInt <= 17 {
		fmt.Fprintln(w, "今日の運勢は凶です")
	} else if randomInt <= 20 {
		fmt.Fprintln(w, "今日の運勢は大吉です")
	}
}
