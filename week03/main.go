package main

import(
"fmt"
"net/http"
"time"
"math/rand"
)

func main() {


	fmt.Println("Week 03 課題")

	//以下に実装してください
http.HandleFunc("/webfortune", webfortuneHandler)
http.ListenAndServe(":8080", nil)
}

func webfortuneHandler(w http.ResponseWriter, r *http.Request){
fortunes:=[]string{"大吉", "中吉", "吉", "小吉", "末吉","凶"}

rand.Seed(time.Now().UnixNano())
f:= fortunes[rand.Intn(len(fortunes))]

fmt.Fprintf(w, "今の運勢は %s です！", f)
}
