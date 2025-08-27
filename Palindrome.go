/* package main

import (
    "fmt"
    "strconv"
)

func isPalindromeStr(x int) bool {
    if x < 0 {
        return false
    }
    s := strconv.Itoa(x) // 转成字符串
    // 反转字符串
    for i := 0; i < len(s)/2; i++ {
        if s[i] != s[len(s)-1-i] {
            return false
        }
    }
    return true
}

func main() {
    testCases := []int{121, -121, 10, 0, 12321, 123321, 12345}
    for _, num := range testCases {
        fmt.Printf("%d -> %v\n", num, isPalindromeStr(num))
    }
} */

func isPalindromeMath(x int) bool {
	if x < 0 || (x%10 == 0 && x != 0) {
		return false
	}
	reverted := 0
	for x > reverted {
		reverted = reverted*10 + x%10
		x /= 10
	}
	return x == reverted || x == reverted/10
}

// =========================================================
// Go Language Quick Notes
// =========================================================
//
// 1. strconv Common Functions (String <-> Number)
// ---------------------------------------------------------
// import "strconv"
//
// int    -> string : strconv.Itoa(i int) string
// string -> int    : strconv.Atoi(s string) (int, error)
// int64  -> string : strconv.FormatInt(i int64, base int) string
// string -> int64  : strconv.ParseInt(s string, base int, bitSize int) (int64, error)
// string -> bool   : strconv.ParseBool(s string) (bool, error)
// bool   -> string : strconv.FormatBool(b bool) string
//
// Example:
//   s := strconv.Itoa(123)        // "123"
//   num, err := strconv.Atoi("5") // 5, nil
//
// ---------------------------------------------------------
//
// 2. Go Multiple Return Values
// ---------------------------------------------------------
// - Go functions can return multiple values, commonly used for result + error.
// - Function signature: func Name(...) (resultType, error)
//
// Example:
//   num, err := strconv.Atoi("123")
//   if err != nil {
//       fmt.Println("Conversion failed:", err)
//   } else {
//       fmt.Println("Result:", num)
//   }
//
// - Ignore a return value: use underscore _
//   num, _ := strconv.Atoi("123") // ignore error
//
// ---------------------------------------------------------
//
// 3. fmt.Printf Common Format Verbs
// ---------------------------------------------------------
// %T    : print the type of the value
// %v    : print the value in default format
// %+v   : print struct with field names and values
// %#v   : print Go-syntax representation of the value
// %d    : decimal integer
// %f    : floating point number
// %s    : string
// %q    : quoted string or character
// %p    : pointer address
//
// Example:
//   s := "hello"
//   fmt.Printf("%T\n", s) // string
//   fmt.Printf("%v\n", s) // hello
//
// ---------------------------------------------------------
//
// 4. Go for ... range Loop
// ---------------------------------------------------------
// - Used to iterate over arrays, slices, strings, maps, channels
// - Returns two values: index and value
//
// Example:
//   nums := []int{10, 20, 30}
//   for i, v := range nums {
//       fmt.Println(i, v)
//   }
//
// - If index or value is not needed, use underscore _ to ignore:
//   for _, v := range nums { fmt.Println(v) } // only value
//   for i := range nums { fmt.Println(i) }    // only index
//
// ---------------------------------------------------------
//
// 5. Underscore _ (Blank Identifier)
// ---------------------------------------------------------
// - Used to discard unwanted values, prevents "declared and not used" error
// - Common use cases:
//   1. Ignore index in for range:
//        for _, v := range nums { ... }
//   2. Ignore a value in multiple return:
//        num, _ := strconv.Atoi("123")
//   3. Import a package only for its side effects (init()):
//        import _ "path/to/package"
// =========================================================
