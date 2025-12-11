// main.go

package main

import (
	"myproj-go/httputil" // 注意：这里仍用模块名作为前缀
	"time"

	_ "github.com/apache/skywalking-go"
)

func main() {

	httputil.HttpSend()

	time.Sleep(5 * time.Second)

}
