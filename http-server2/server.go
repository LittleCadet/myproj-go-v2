package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/sirupsen/logrus"
)

func main() {
	logrus.SetFormatter(&logrus.TextFormatter{FullTimestamp: true})
	http.HandleFunc("/consumer2", func(w http.ResponseWriter, r *http.Request) {
		logrus.Info("请求处理完成:consumer2")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "OK")
	})
	log.Println("Server listening on :8082")
	log.Fatal(http.ListenAndServe(":8082", nil))
}
