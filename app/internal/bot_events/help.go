
package bot_events

import (
    "fmt"
    "strings"
)

func FormatNumber(num float64) string {
    s := strings.ReplaceAll(fmt.Sprintf("%.2f", num), ".", "|")
    parts := strings.Split(s, "|")
    intPart := parts[0]
    decPart := parts[1]
    
    var result string
    for i, r := range reverse(intPart) {
        if i > 0 && i%3 == 0 {
            result = " " + result
        }
        result = string(r) + result
    }
    
    return result + "." + decPart
}

func reverse(s string) string {
    runes := []rune(s)
    for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
        runes[i], runes[j] = runes[j], runes[i]
    }
    return string(runes)
}