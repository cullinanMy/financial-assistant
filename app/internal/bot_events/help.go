
package bot_events

import (
    "fmt"
    "strings"
)

func FormatNumber(num float64) string {
    if num == float64(int64(num)) {
        s := fmt.Sprintf("%d", int64(num))
        var result string
        for i, r := range reverse(s) {
            if i > 0 && i%3 == 0 {
                result = " " + result
            }
            result = string(r) + result
        }
        return result
    } else {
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
}

func reverse(s string) string {
    runes := []rune(s)
    for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
        runes[i], runes[j] = runes[j], runes[i]
    }
    return string(runes)
}