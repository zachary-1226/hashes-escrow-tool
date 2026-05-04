package main

import (
	"fmt"
	"os"
	"time"
)

func printZachary() {
	clearScreen()
	zachary := `
  _ _ _ _ _ 
 |__  /  _ \
   / /| |_) |
  / /_|  __/
 /____|_|   
`
	fmt.Fprintln(os.Stderr, zachary)
	fmt.Fprintln(os.Stderr, "Zachary 的本地服务已启动，一切正常...")
	time.Sleep(1 * time.Second)
	clearScreen()
}
