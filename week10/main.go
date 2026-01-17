package main

import (
	"fmt"
	"html"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

const saveDire = "public"

func main() {
	fmt.Printf("Go version: %s\n", runtime.Version())

	http.HandleFunc("/hello", hellohandler)
	http.HandleFunc("/memo", memo)
	http.HandleFunc("/mwrite", mwrite)
	http.HandleFunc("/list", listHandler)
	http.HandleFunc("/view", viewHandler)
	http.HandleFunc("/delete", deleteHandler)

	fmt.Println("Launch server...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
}

func hellohandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "こんにちは from Codespace !")
}

func memo(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	html := `
	<!DOCTYPE html>
	<html lang="ja">
	<head>
		<meta charset="UTF-8">
		<title>新規メモ作成</title>
		<style>
			body { font-family: "Helvetica Neue", Arial, sans-serif; line-height: 1.6; max-width: 800px; margin: 0 auto; padding: 20px; background-color: #f4f7f6; }
			h2 { color: #333; border-bottom: 2px solid #2ecc71; padding-bottom: 10px; }
			.nav { margin-bottom: 20px; }
			.nav a { color: #2ecc71; text-decoration: none; font-weight: bold; }
			.nav a:hover { text-decoration: underline; }

			form { background: #fff; padding: 20px; border-radius: 8px; box-shadow: 0 2px 5px rgba(0,0,0,0.1); }
			.field { margin-bottom: 15px; }
			label { display: block; margin-bottom: 5px; font-weight: bold; color: #555; }

			input[type="text"] { width: 100%; padding: 10px; border: 1px solid #ddd; border-radius: 4px; box-sizing: border-box; font-size: 16px; }
			textarea { width: 100%; height: 300px; padding: 10px; border: 1px solid #ddd; border-radius: 4px; box-sizing: border-box; font-size: 16px; resize: vertical; }

			input[type="submit"] { background-color: #2ecc71; color: white; padding: 12px 20px; border: none; border-radius: 4px; cursor: pointer; font-size: 16px; transition: background 0.3s; }
			input[type="submit"]:hover { background-color: #27ae60; }
			.hint { font-size: 0.9em; color: #888; }
		</style>
	</head>
	<body>
		<h2>新規メモ作成</h2>

		<div class="nav">
			<a href="/list">← 保存済みメモ一覧を見る</a>
		</div>

		<form method="POST" action="/mwrite">
			<div class="field">
				<label for="filename">ファイル名</label>
				<input type="text" id="filename" name="filename" placeholder="例: 今日の日記, 買い物リスト" required>
				<span class="hint">※保存時にタイムスタンプが自動で付与されます（例: 20240117_名前.txt）</span>
			</div>

			<div class="field">
				<label for="text">内容</label>
				<textarea id="text" name="text" placeholder="ここにメモの内容を入力してください..."></textarea>
			</div>

			<input type="submit" value="タイムスタンプ付きで保存する">
		</form>
	</body>
	</html>
	`
	w.Write([]byte(html))
}

func mwrite(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	inputText := r.FormValue("text")
	inputFilename := r.FormValue("filename")

	if inputFilename == "" {
		w.Write([]byte("ファイル名を入力してください。"))
		return
	}

	timestamp := time.Now().Format("20060102-150405")

	safeFilename := filepath.Base(inputFilename)

	savePath := filepath.Join(saveDire, fmt.Sprintf("%s_%s.txt", timestamp, safeFilename))

	err := os.WriteFile(savePath, []byte(inputText), 0644)
	if err != nil {
		fmt.Printf("Save error: %v\n", err)
		w.Write([]byte("保存に失敗しました。"))
		return
	}

	fmt.Println("Saved: " + savePath)
	http.Redirect(w, r, "/list", 303)
}

func listHandler(w http.ResponseWriter, r *http.Request) {
	files, err := os.ReadDir(saveDire)
	if err != nil {
		http.Error(w, "ディレクトリを読み込めません", http.StatusInternalServerError)
		return
	}

	fmt.Fprint(w, "<html><body><h2>保存済みメモ一覧</h2><ul>")

	for _, file := range files {
		if !file.IsDir() {
			fname := file.Name()
			link := "/view?filename=" + url.QueryEscape(fname)

			fmt.Fprintf(w, "<li><a href='%s'>%s</a> ", link, fname)

			fmt.Fprintf(w, `
                <form action="/delete" method="POST" style="display:inline;">
                    <input type="hidden" name="filename" value="%s">
                    <input type="submit" value="削除" onclick="return confirm('本当に削除しますか？');" style="color:red; cursor:pointer;">
                </form>
            </li>`, fname)
		}
	}

	fmt.Fprint(w, "</ul><br><a href='/memo'>新規作成に戻る</a></body></html>")
}

func viewHandler(w http.ResponseWriter, r *http.Request) {

	fname := r.URL.Query().Get("filename")
	safePath := filepath.Join(saveDire, fname)

	content, err := os.ReadFile(safePath)
	if err != nil {
		http.Error(w, "メモを読み込めませんでした", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, "<html><body><h2>詳細: %s</h2>", html.EscapeString(fname))

	fmt.Fprintf(w, "<pre style='background:#f0f0f0; padding:10px; border-radius:5px;'>%s</pre>", html.EscapeString(string(content)))

	fmt.Fprint(w, "<br><a href='/list'>一覧に戻る</a> | <a href='/memo'>新規作成</a></body></html>")
}

func deleteHandler(w http.ResponseWriter, r *http.Request) {

	fname := r.FormValue("filename")

	safePath := filepath.Join(saveDire, fname)

	os.Remove(safePath)

	fmt.Println("削除成功: " + safePath)
	http.Redirect(w, r, "/list", http.StatusSeeOther)
}
