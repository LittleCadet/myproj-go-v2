package main

import (
	"net/http"
	"time"

	"github.com/sirupsen/logrus"
)

func main() {
	logrus.SetFormatter(&logrus.TextFormatter{FullTimestamp: true})
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get("http://localhost:8081/consumer")
	if err != nil {
		logrus.Fatal("请求失败:", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		logrus.Info("请求发送成功")
	}
	time.Sleep(3 * time.Second)
}
