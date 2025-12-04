package main

import(
"fmt"
"net/http"
"runtime"
"strconv"
)

func main() {
	// Week 07: ここに課題のコードを記述してください
	// 詳細な課題内容はLMSで確認してください

	fmt.Println("Week 07 課題")

	// 以下に実装してください
fmt.Printf("Go version: %s\n", runtime.Version())

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "public/form.html")
	})

	http.HandleFunc("/hello", hellohandler)
	http.HandleFunc("/fdump", fdump)
	http.HandleFunc("/enq", enqhandler)
	http.HandleFunc("/cal00", cal00handler)
	http.HandleFunc("/sum", sumhandler)

http.HandleFunc("/cal01", calpmhandler)

	fmt.Println("Launch Week07 server...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v\n", err)
	}
}

func hellohandler(w http.ResponseWriter, r *http.Request) { fmt.Fprintf(w, "こんにちは (Week07) !") }
func fdump(w http.ResponseWriter, r *http.Request) { _ = r.ParseForm(); for k, v := range r.Form { fmt.Printf("%v : %v\n", k, v) } }
func enqhandler(w http.ResponseWriter, r *http.Request) { _ = r.ParseForm(); fmt.Fprintln(w, r.FormValue("name")+"さん、ありがとうございます。") }
func cal00handler(w http.ResponseWriter, r *http.Request) { _ = r.ParseForm(); price, _ := strconv.Atoi(r.FormValue("price")); num, _ := strconv.Atoi(r.FormValue("num")); fmt.Fprintf(w, "合計金額は %d\n", price*num) }
func sumhandler(w http.ResponseWriter, r *http.Request) { _ = r.ParseForm(); fmt.Fprintln(w, "sum handler (Week07 実行時は簡易表示)") }

func calpmhandler(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	x, _ := strconv.Atoi(r.FormValue("x"))
	y, _ := strconv.Atoi(r.FormValue("y"))
	switch r.FormValue("cal0") {
	case "+":
		fmt.Fprintln(w, x+y)
	case "-":
		fmt.Fprintln(w, x-y)
	case "*":
		fmt.Fprintln(w, x*y)
	case "/":
		if y == 0 {
			fmt.Fprintln(w, "0では割れません")
		} else {
			// 整数除算（要望あれば浮動小数点で返す）
			fmt.Fprintln(w, x/y)
		}
	default:
		fmt.Fprintln(w, "不明な演算子です")
	}
}
