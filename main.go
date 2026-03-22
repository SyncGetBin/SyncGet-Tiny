package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// Resource 结构体：存储采集到的资源档案
type Resource struct {
	TargetUrl  string
	RawContent []byte
	FetchTime  time.Time
}

func main() {
	var inputUrl string

	// --- 启动界面：小小仪式感 ---
	fmt.Println("------------------------------------")
	fmt.Println(" 🌱 SyncGet-Tiny (First-Step) v1.0")
	fmt.Println(" [ 初始之光：我的第一个爬虫练习 ]")
	fmt.Println("------------------------------------")

	// 1. 获取目标网址
	fmt.Print("📡 请输入目标 URL 并回车: ")
	fmt.Scanln(&inputUrl)

	fmt.Printf("🔍 正在采集: %s ...\n", inputUrl)

	// 2. 发起网络请求
	resp, err := http.Get(inputUrl)
	if err != nil {
		fmt.Printf("❌ 采集失败: %v\n", err)
		return
	}
	defer resp.Body.Close()

	// 3. 读取网页“Body”数据
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("❌ 读取失败: %v\n", err)
		return
	}

	// 4. 数据装箱
	myTask := Resource{
		TargetUrl:  inputUrl,
		RawContent: body,
		FetchTime:  time.Now(),
	}

	// 5. 自动命名并存盘（按时间戳归档，拒绝重名）
	fileName := myTask.FetchTime.Format("20060102_150405") + ".html"

	err = os.WriteFile(fileName, myTask.RawContent, 0644)
	if err != nil {
		fmt.Printf("❌ 存盘失败: %v\n", err)
		return
	}

	// 6. 任务报告
	fmt.Println("------------------------------------")
	fmt.Printf("✅ 资源建档成功！\n")
	fmt.Printf("📄 存储文件名: %s\n", fileName)
	fmt.Printf("📦 数据大小: %.2f KB\n", float64(len(myTask.RawContent))/1024.0)
	fmt.Printf("⏰ 采集时间: %v\n", myTask.FetchTime.Format("2006-01-02 15:04:05"))
	fmt.Println("====================================")
}
