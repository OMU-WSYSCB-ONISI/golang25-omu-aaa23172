package main

import (
	"fmt"
	"net/http"
	"runtime"
	"strconv"
	"strings"
)

func main() {
	fmt.Printf("Go version: %s\n", runtime.Version())

	http.Handle("/", http.FileServer(http.Dir("public/")))

	// --- 既存のハンドラ ---
	http.HandleFunc("/hello", hellohandler)
	http.HandleFunc("/enq", enqhandler)
	http.HandleFunc("/fdump", fdump)
	http.HandleFunc("/cal00", cal00handler)
	http.HandleFunc("/cal01", calpmhandler)
	http.HandleFunc("/sum", sumhandler)
	http.HandleFunc("/bmi", bmihandler)     // Week06
	http.HandleFunc("/cal02", cal02handler) // Week07

	// --- Week08 追加: 平均と分布 ---
	http.HandleFunc("/stats", statshandler)

	fmt.Println("Launch server on :8080...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
}

// --- Week08 追加機能 ---
func statshandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("error")
	}

	rawStr := r.FormValue("dd")
	// カンマ区切りでデータを分割
	strScores := strings.Split(rawStr, ",")

	var sum int
	var count int
	// 分布用配列: インデックス0は0-9点, 1は10-19点 ... 10は100点
	var dist [11]int

	for _, s := range strScores {
		// 空白除去してから数値変換
		score, err := strconv.Atoi(strings.TrimSpace(s))
		// 0〜100点の数値のみ処理する
		if err == nil && score >= 0 && score <= 100 {
			sum += score
			count++
			// 分布のカウント (例: 75点 / 10 = 7 -> index 7 に加算)
			dist[score/10]++
		}
	}

	// 結果出力
	fmt.Fprintf(w, "入力データ: %s\n", rawStr)

	if count > 0 {
		avg := float64(sum) / float64(count)
		fmt.Fprintf(w, "平均値: %.2f\n\n", avg)

		fmt.Fprintln(w, "--- 得点分布 ---")
		for i := 0; i < 10; i++ {
			// 例: 0 - 9 : 2人
			fmt.Fprintf(w, "%d - %d : %d人\n", i*10, i*10+9, dist[i])
		}
		// 100点は個別に表示（配列の最後）
		fmt.Fprintf(w, "100      : %d人\n", dist[10])

	} else {
		fmt.Fprintln(w, "有効なデータがありませんでした。")
	}
}

// --- 以下、既存機能 (省略なし) ---

func hellohandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "こんにちは from Codespace !")
}

func fdump(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	for k, v := range r.Form {
		fmt.Printf("%v : %v\n", k, v)
	}
}

func enqhandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	fmt.Fprintln(w, r.FormValue("name")+"さん，ご協力ありがとうございます.\n年齢は"+r.FormValue("age")+"で，性別は"+r.FormValue("gend")+"で，出身地は"+r.FormValue("birthplace")+"ですね")
}

func cal00handler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	price, _ := strconv.Atoi(r.FormValue("price"))
	num, _ := strconv.Atoi(r.FormValue("num"))
	fmt.Fprint(w, "合計金額は ")
	fmt.Fprintln(w, price*num)
}

func calpmhandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	x, _ := strconv.Atoi(r.FormValue("x"))
	y, _ := strconv.Atoi(r.FormValue("y"))
	switch r.FormValue("cal0") {
	case "+":
		fmt.Fprintln(w, x+y)
	case "-":
		fmt.Fprintln(w, x-y)
	}
}

func sumhandler(w http.ResponseWriter, r *http.Request) {
	var sum, tt int
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	tokuten := strings.Split(r.FormValue("dd"), ",")
	for i := range tokuten {
		tt, _ = strconv.Atoi(tokuten[i])
		sum += tt
	}
	fmt.Fprintln(w, sum)
}

func bmihandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("error")
	}
	hInt, _ := strconv.Atoi(r.FormValue("h"))
	wInt, _ := strconv.Atoi(r.FormValue("w"))
	hMetre := float64(hInt) / 100.0
	weight := float64(wInt)
	if hMetre > 0 {
		bmi := weight / (hMetre * hMetre)
		fmt.Fprintf(w, "身長:%dcm, 体重:%dkg のBMIは %.2f です", hInt, wInt, bmi)
	} else {
		fmt.Fprintln(w, "身長は0より大きい値を入力してください")
	}
}

func cal02handler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("error")
	}
	x, _ := strconv.Atoi(r.FormValue("x"))
	y, _ := strconv.Atoi(r.FormValue("y"))
	op := r.FormValue("cal0")
	fmt.Fprintf(w, "%d %s %d = ", x, op, y)
	switch op {
	case "+":
		fmt.Fprintln(w, x+y)
	case "-":
		fmt.Fprintln(w, x-y)
	case "*":
		fmt.Fprintln(w, x*y)
	case "/":
		if y != 0 {
			fmt.Fprintln(w, float64(x)/float64(y))
		} else {
			fmt.Fprintln(w, "エラー (0で割れません)")
		}
	default:
		fmt.Fprintln(w, "不明な演算子です")
	}
}
