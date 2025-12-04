package main

import(
"fmt"
"net/http"
"runtime"
"strconv"
"strings"
)

func main() {
	// Week 08: ここに課題のコードを記述してください
	// 詳細な課題内容はLMSで確認してください

	fmt.Println("Week 08 課題")

	// 以下に実装してください
fmt.Printf("Go version: %s\n", runtime.Version())

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "public/form.html")
	})

	http.HandleFunc("/hello", hellohandler)
	http.HandleFunc("/fdump", fdump)
	http.HandleFunc("/enq", enqhandler)
	http.HandleFunc("/cal00", cal00handler)
	http.HandleFunc("/cal01", calpmhandler)
	http.HandleFunc("/avr", avrhandler)
	http.HandleFunc("/sum", sumhandler)

	fmt.Println("Launch Week08 server...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v\n", err)
	}
}

func hellohandler(w http.ResponseWriter, r *http.Request) { fmt.Fprintf(w, "こんにちは (Week08) !") }
func fdump(w http.ResponseWriter, r *http.Request) { _ = r.ParseForm(); for k, v := range r.Form { fmt.Printf("%v : %v\n", k, v) } }
func enqhandler(w http.ResponseWriter, r *http.Request) { _ = r.ParseForm(); fmt.Fprintln(w, r.FormValue("name")+"さん、ありがとうございます。") }
func cal00handler(w http.ResponseWriter, r *http.Request) { _ = r.ParseForm(); price, _ := strconv.Atoi(r.FormValue("price")); num, _ := strconv.Atoi(r.FormValue("num")); fmt.Fprintf(w, "合計金額は %d\n", price*num) }
func calpmhandler(w http.ResponseWriter, r *http.Request) { _ = r.ParseForm(); fmt.Fprintln(w, "cal01 handler (Week08 実行時は簡易表示)") }
func sumhandler(w http.ResponseWriter, r *http.Request) { _ = r.ParseForm(); fmt.Fprintln(w, "sum handler (Week08 実行時は簡易表示)") }

// Week08: 平均と10点ごとの分布を返す avrhandler
func avrhandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	raw := r.FormValue("scores")
	if raw == "" {
		fmt.Fprintln(w, "scores に値をカンマ区切りで指定してください（例: 10,20,30）")
		return
	}
	tokens := strings.Split(raw, ",")
	var sum, count int
	bins := make([]int, 11) // 0-9,10-19,...,90-100

	for _, t := range tokens {
		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}
		s, err := strconv.Atoi(t)
		if err != nil {
			continue
		}
		if s < 0 || s > 100 {
			continue
		}
		sum += s
		count++
		idx := s / 10
		if idx > 10 {
			idx = 10
		}
		bins[idx]++
	}

	if count == 0 {
		fmt.Fprintln(w, "有効な得点がありませんでした")
		return
	}
	avg := float64(sum) / float64(count)
	fmt.Fprintf(w, "平均値: %.2f (件数: %d)\n\n", avg, count)
	fmt.Fprintln(w, "分布:")
	for i := 0; i < 10; i++ {
		fmt.Fprintf(w, "%2d〜%2d 点: %d\n", i*10, i*10+9, bins[i])
	}
	fmt.Fprintf(w, "90〜100 点: %d\n", bins[10])
}

