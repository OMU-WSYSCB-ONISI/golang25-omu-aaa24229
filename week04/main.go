package main

import(
"fmt"
"net/http"
"time"
)

func main() {
	// Week 04: ここに課題のコードを記述してください
	// 詳細な課題内容はLMSで確認してください
	fmt.Println("Week 04 課題")

	// 以下に実装してください
http.HandleFunc("/hello", hellohandler)
	http.HandleFunc("/now", nowhandler)
	http.HandleFunc("/info", infohandler)

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("サーバ起動エラー:", err)
	}
}

func hellohandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "こんにちは from Codespace!")
}

func nowhandler(w http.ResponseWriter, r *http.Request) {
	jst, _ := time.LoadLocation("Asia/Tokyo")
	fmt.Fprintln(w, (time.Now().In(jst)).Format("2006年01月02日 15:04:05"))
}

func infohandler(w http.ResponseWriter, r *http.Request) {
	jst, _ := time.LoadLocation("Asia/Tokyo")
	now := time.Now().In(jst).Format("15:04:05")
	ua := r.Header.Get("User-Agent")
	fmt.Fprintf(w, "今の時刻は %s で，利用しているブラウザは「%s」，ですね。", now, ua)
}
