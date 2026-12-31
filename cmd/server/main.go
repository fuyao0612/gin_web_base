package main

import (
	"flag"
	"log"
)

func main() {
	// 相对路径从进程工作目录解析。GoLand 中将工作目录设为项目根目录。
	configPath := flag.String("config", "configs/config.example.yaml", "YAML 配置文件路径")
	flag.Parse()
	if err := run(*configPath); err != nil {
		log.Fatal(err)
	}
}
