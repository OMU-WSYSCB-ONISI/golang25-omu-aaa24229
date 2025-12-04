package main

import (
	"fmt"
	"html"
	"net/http"
	"os"
	"runtime"
	"strings"
)

const saveFile = "public/memo.txt" // データファイルの保存先

func main() {
	fmt.Printf("Go version: %s\n", runtime.Version())

	http.HandleFunc("/hello", hellohandler)
	http.HandleFunc("/memo", memo)
	http.HandleFunc("/mwrite", mwrite)

	fmt.Println("Launch server...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
}

func hellohandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "こんにちは from Codespace !")
}

func memo(w http.ResponseWriter, r *http.Request) {

	// ------- ファイル読み込みと色の抽出 -------
	buf, err := os.ReadFile(saveFile)
	color := "black"
	text := ""

	if err == nil {
		lines := strings.SplitN(string(buf), "\n", 2)
		color = lines[0]
		if len(lines) == 2 {
			text = lines[1]
		}
	} else {
		text = "ここにメモを記入してください。"
	}
	// ------------------------------------------

	// ------- 更新日時の取得 -------
	info, err := os.Stat(saveFile)
	updateTime := "（まだ保存されていません）"
	if err == nil {
		updateTime = info.ModTime().Format("2006/01/02 15:04:05")
	}
	// ------------------------------------------

	// HTMLエスケープ
	htmlText := html.EscapeString(text)

	// 色選択ドロップダウン
	colorSelect := "<select name='color'>" +
		option("black", color) +
		option("red", color) +
		option("blue", color) +
		option("green", color) +
		"</select>"

	s := "<html><body>" +
		"<h3>文字色付きメモ帳</h3>" +

		// 更新日時の表示
		"<p><b>最終更新日時：</b> " + updateTime + "</p>" +

		// textarea の色を強制適用する CSS
		"<style>textarea.colored { color:" + color + "; }</style>" +

		"<form method='get' action='/mwrite'>" +
		"<p>文字色：" + colorSelect + "</p>" +

		"<textarea class='colored' name='text'>" + htmlText + "</textarea>" +
		"<br><input type='submit' value='保存' />" +
		"</form>" +
		"</body></html>"

	w.Write([]byte(s))
}

func option(value, current string) string {
	if value == current {
		return "<option selected>" + value + "</option>"
	}
	return "<option>" + value + "</option>"
}

func mwrite(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()

	color := r.Form.Get("color")
	text := r.Form.Get("text")

	if text == "" {
		w.Write([]byte("フォームから投稿してください。"))
		return
	}

	// 1行目に色、2行目以降に本文を保存
	saveData := color + "\n" + text
	os.WriteFile(saveFile, []byte(saveData), 0644)

	fmt.Println("save:", saveData)

	http.Redirect(w, r, "/memo", 301)
}
