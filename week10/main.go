package main

import (
	"fmt"
	"html"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// メモを保存するディレクトリ
const dataDir = "public/memos/"

func main() {
	// 保存用ディレクトリがなければ作成
	os.MkdirAll(dataDir, 0755)

	http.HandleFunc("/", listHandler)         // 一覧画面
	http.HandleFunc("/memo", memoHandler)     // 編集・新規作成画面
	http.HandleFunc("/save", saveHandler)     // 保存処理
	http.HandleFunc("/delete", deleteHandler) // ★追加: 削除処理

	fmt.Println("Server is running at :8080")
	http.ListenAndServe(":8080", nil)
}

// 1. メモ一覧を表示
func listHandler(w http.ResponseWriter, r *http.Request) {
	files, err := os.ReadDir(dataDir)
	if err != nil {
		http.Error(w, "ディレクトリの読み込みに失敗しました", http.StatusInternalServerError)
		return
	}

	htmlStr := `<html><head><title>メモ一覧</title></head><body>`
	htmlStr += `<h2>メモ一覧</h2>`
	htmlStr += `<a href="/memo">[ + 新規メモ作成 ]</a><hr>`
	htmlStr += `<ul>`

	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".txt") {
			title := strings.TrimSuffix(file.Name(), ".txt")
			htmlStr += fmt.Sprintf(`<li><a href="/memo?title=%s">%s</a></li>`, title, title)
		}
	}

	htmlStr += `</ul></body></html>`
	fmt.Fprint(w, htmlStr)
}


func memoHandler(w http.ResponseWriter, r *http.Request) {
	title := r.FormValue("title")
	content := ""

	if title != "" {
		filename := filepath.Join(dataDir, title+".txt")
		bytes, err := os.ReadFile(filename)
		if err == nil {
			content = string(bytes)
		}
	}

	safeTitle := html.EscapeString(title)
	safeContent := html.EscapeString(content)

	htmlStr := `
	<html>
		<head><title>メモ編集</title></head>
		<body>
			<h3>メモの編集</h3>
			<form action="/save" method="post">
				<div>タイトル: <input type="text" name="title" value="` + safeTitle + `"></div>
				<br>
				<div>内容:</div>
				<textarea name="content" style="width:300px; height:200px;">` + safeContent + `</textarea>
				<br><br>
				<input type="submit" value="保存">
			</form>
	`


	if title != "" {
		htmlStr += `
			<div style="text-align: right;">
				<form action="/delete" method="post">
					<input type="hidden" name="title" value="` + safeTitle + `">
					<input type="submit" value="このメモを削除" style="color: red;">
				</form>
			</div>
		`
	}

	htmlStr += `
			<hr>
			<a href="/">一覧に戻る</a>
		</body>
	</html>`

	fmt.Fprint(w, htmlStr)
}


func saveHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POSTメソッドのみ許可されています", http.StatusMethodNotAllowed)
		return
	}

	title := r.FormValue("title")
	content := r.FormValue("content")

	if title == "" {
		http.Error(w, "タイトルは必須です", http.StatusBadRequest)
		return
	}

	filename := filepath.Base(title) + ".txt"
	savePath := filepath.Join(dataDir, filename)

	err := os.WriteFile(savePath, []byte(content), 0644)
	if err != nil {
		http.Error(w, "保存に失敗しました", http.StatusInternalServerError)
		return
	}

	fmt.Println("Saved:", filename)
	http.Redirect(w, r, "/", http.StatusFound)
}


func deleteHandler(w http.ResponseWriter, r *http.Request) {
	// 安全のためPOSTメソッドのみ許可
	if r.Method != http.MethodPost {
		http.Error(w, "POSTメソッドのみ許可されています", http.StatusMethodNotAllowed)
		return
	}

	title := r.FormValue("title")
	if title == "" {
		http.Error(w, "タイトルが指定されていません", http.StatusBadRequest)
		return
	}

	// 削除するファイルのパスを作成
	filename := filepath.Base(title) + ".txt"
	targetPath := filepath.Join(dataDir, filename)

	// ファイルを削除 (os.Remove)
	err := os.Remove(targetPath)
	if err != nil {
		fmt.Println("Delete Error:", err)
		http.Error(w, "削除に失敗しました", http.StatusInternalServerError)
		return
	}

	fmt.Println("Deleted:", filename)

	// 削除後は一覧ページへリダイレクト
	http.Redirect(w, r, "/", http.StatusFound)
}
