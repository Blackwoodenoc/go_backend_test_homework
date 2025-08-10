// package main

// import "fmt"

// func main() {
//     fmt.Println("Это моя локальная Go программа!")
// }
package main
// import (
//     "strings"
//     "unicode"
//     "fmt"
// )
// func isPalindrome(s string) bool {
//     w := []string{}
//     for _, i := range s {
//         if unicode.IsLetter(i){
//             w = append(w, strings.ToLower(string(i)))
//         }
//     }
// 	for i, j := 0, len(w)-1; i < j; i, j = i+1, j-1 {
//         if w[i] != w[j] {
// 		    return false
//         }
//     }
//     return  true
// }
import "fmt"
func singleNumber(nums []int) int {
    w := make(map[int]int)
    for _, i := range nums {
        _, ok := w[i]
        if ok {
            w[i] = w[i] + 1
        } else {
            w[i] = 1
        }
    }
    var s int
    for key, val := range w {
        if val == 1 {
            s = key
        }
    } 
    return s
}

func main() {
    fmt.Println(singleNumber([]int{1, 2, 2, 3, 3}))
}
// 