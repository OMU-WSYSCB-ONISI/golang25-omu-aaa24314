package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {
	// Week 04: ここに課題のコードを記述してください
	// 詳細な課題内容はLMSで確認してください

	fmt.Println("Week 04 課題")

	// 以下に実装してください

	http.HandleFunc("/info", info)

	fmt.Println("Launch server...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
}

func info(w http.ResponseWriter, r *http.Request) {
	var h map[string][]string
	h = r.Header
	jst, _ := time.LoadLocation("Asia/Tokyo")
	fmt.Fprint(w, (time.Now().In(jst)).Format("今の時刻は15:04で,"))
	fmt.Fprint(w, "利用しているブラウザは")
	fmt.Fprint(w, h["User-Agent"][0])
	fmt.Fprint(w, "ですね")
}
