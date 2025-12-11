// package main

// import (
// 	"fmt"
// 	"os"
// )

// // this program. will create files from 0 to 31 inside the current directory

// func main() {
// 	for i := 1; i < 47; i++ {
// 		f, err := os.Create(fmt.Sprintf("timezonemap/tzfind/call%d.go", i))
// 		if err != nil {
// 			panic(err)
// 		}
// 		defer f.Close()
// 	}
// }
