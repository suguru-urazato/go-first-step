package main

import "fmt"

type StudyLog struct {
	Title   string
	Minutes int
}

func main() {
	//ダミーの学習ログを3つ用意
	logs := []StudyLog{
		{Title: "Go入門", Minutes: 30},
		{Title: "HTTPの勉強", Minutes: 20},
		{Title: "Echoチュートリアル", Minutes: 40},
	}

	//１件ずつ表示しながら、合計時間を計算
	total := 0
	for _, log := range logs {
		fmt.Println("・", log.Title, "・", log.Minutes, "分")
		total += log.Minutes
	}

	fmt.Println("------------------------------")
	fmt.Println("合計学習時間：", total, "分")
}
