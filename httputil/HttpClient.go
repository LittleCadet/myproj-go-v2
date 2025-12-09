package httputil

import (
	"fmt"

	"io"

	"net/http"
)

func HttpSend() {
	url := "http://localhost:8079/demo/async"
	response, err := http.Get(url)

	if nil != err {
		fmt.Println("http调用报错:", err)
		return
	}

	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if nil != err {
		fmt.Println("response.body报错：", err)
	}
	fmt.Println("response:", string(body))
}
