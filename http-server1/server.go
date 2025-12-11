package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/sirupsen/logrus"
)

func main() {
	logrus.SetFormatter(&logrus.TextFormatter{FullTimestamp: true})
	http.HandleFunc("/consumer", func(w http.ResponseWriter, r *http.Request) {
		send()
		logrus.Info("请求处理完成:consumer")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "OK")
	})
	log.Println("Server listening on :8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}

func send() {
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get("http://localhost:8079/rpc")
	if err != nil {
		logrus.Error("调用normal-server异常：", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			logrus.Error("读取normal-server的返回值异常：", err)

		}
		logrus.Info("调用normal-server成功:", string(body))
	}

}
