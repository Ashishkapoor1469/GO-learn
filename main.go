// ============================================================
// 📦 PACKAGE DECLARATION
// Every Go program starts with a package.
// `main` is special — it tells Go this is an executable program.
// ============================================================

package main

// ============================================================
// 📚 IMPORTS
// Import only what you need. Go enforces clean imports.
// ============================================================

import (
	"fmt" // Standard formatting & printing
	// "os"
	// "strings"
	// "maps"
	// "slices" // Utility helpers for slices (Go 1.21+)
	// "time"
	// "math"
	// "strings"
)

// ============================================================
// 🔢 FUNCTION: sq
// Purpose: Make a triangle in the form of arr
// ============================================================

func printTriangle(height int) {
	for i := 1; i <= height; i++ {
		var arr [15]string
		k := height / 2
		for k != 0 {
			arr[k] = "*"
			k--
			fmt.Println(arr)
		}
		return
	}
}

// ============================================================
// 🚀 MAIN FUNCTION
// Program execution starts here
// ============================================================

func main() {

	// ---------- Basic Output ----------
	fmt.Println("Hello world")

	// fmt.Println("Welcome to the Simple Calculator!")
	// 	for {
	// 		fmt.Print("Enter your operation (addition +, subtraction -, multiplication *, division /, exit): ")
	// 		var input string
	// 		if _, err := fmt.Scan(&input); err != nil {
	// 			fmt.Println("Error reading input. Please try again.")
	// 			continue
	// 		}

	// 		switch input {
	// 		case "exit":
	// 			fmt.Println("Exiting the calculator.")
	// 			os.Exit(0)
	// 		case "+", "-", "*", "/":
	// 			fmt.Print("Enter two numbers: ")
	// 			var num1, num2 float64
	// 			if _, err := fmt.Scan(&num1, &num2); err != nil {
	// 				fmt.Println("Error reading input. Please try again.")
	// 				continue
	// 			}

	// 			switch input {
	// 			case "+":
	// 				sum := num1 + num2
	// 				fmt.Printf("Result: %.2f\n", sum)
	// 			case "-":
	// 				diff := num1 - num2
	// 				fmt.Printf("Result: %.2f\n", diff)
	// 			case "*":
	// 				product := num1 * num2
	// 				fmt.Printf("Result: %.2f\n", product)
	// 			case "/":
	// 				if num2 == 0 {
	// 					fmt.Println("Error: Division by zero is not allowed.")
	// 					continue
	// 				}
	// 			 quotient := num1 / num2
	// 				fmt.Printf("Result: %.2f\n", quotient)
	// 			default:
	// 				fmt.Println("Invalid operation. Please try again.")
	// 			}
	// 		default:
	// 			fmt.Println("Invalid input. Please try again.")
	// 		}
	// 	}

	fmt.Print("Enter the height of the triangle: ")
	var height int
	if _, err := fmt.Scan(&height); err != nil {
		fmt.Println("Error reading input. Please try again.")
		return
	}

	printTriangle(height)
	// ========================================================
	// ⏰ TIME / MATH / STRING (EXAMPLES)
	// Uncomment to try
	// ========================================================

	// a := time.Now()
	// fmt.Println(a)

	// b := math.Cos(3)
	// fmt.Println(b)

	// var m string = "90"
	// var s = strings.Split(m, "")
	// fmt.Println(s)

	// ========================================================
	// 🔒 CONSTANTS
	// ========================================================

	// const Str string = "Ashish"
	// const age = 0

	// const (
	// 	Port = 5000
	// 	Host = "localhost"
	// )

	// ========================================================
	// 🔁 LOOPS (Go has only ONE loop: `for`)
	// ========================================================

	// ---------- Standard for loop ----------
	// count := 8
	// for i := 0; i < count; i++ {
	// 	if i == 3 {
	// 		continue // skip this iteration
	// 	}
	// 	fmt.Println(i)
	// }

	// ---------- While-style loop ----------
	// j := 0
	// for j <= 3 {
	// 	fmt.Println(j)
	// 	if j == 2 {
	// 		break // exit loop
	// 	}
	// 	j++
	// }

	// ---------- Infinite loop ----------
	// for {
	// 	fmt.Println("Running forever")
	// }

	// ---------- Range loop (like Python) ----------
	// for i := range 3 {
	// 	fmt.Println(i)
	// }

	// ========================================================
	// 🔀 CONDITIONAL STATEMENTS
	// ========================================================

	// age := 19
	// if age >= 18 {
	// 	fmt.Println("Eligible")
	// } else if age >= 12 {
	// 	fmt.Println("Child")
	// } else {
	// 	fmt.Println("Not Eligible")
	// }

	// ---------- Logical conditions ----------
	// user := "admin"
	// hasPermission := true

	// if user == "admin" && hasPermission {
	// 	fmt.Println("Admin Access")
	// }

	// ---------- Variable inside if ----------
	// if age := 15; age >= 18 {
	// 	fmt.Println("Eligible")
	// }

	// ========================================================
	// 🔁 SWITCH STATEMENTS
	// ========================================================

	// ---------- Normal switch ----------
	// i := 2
	// switch i {
	// case 1:
	// 	fmt.Println("One")
	// default:
	// 	fmt.Println("Other")
	// }

	// ---------- Multiple case switch ----------
	// switch time.Now().Weekday() {
	// case time.Saturday, time.Sunday:
	// 	fmt.Println("Weekend")
	// default:
	// 	fmt.Println("Workday")
	// }

	// ---------- Type Switch ----------
	// whoAmI := func(i interface{}) {
	// 	switch v := i.(type) {
	// 	case int:
	// 		fmt.Println("Integer")
	// 	case string:
	// 		fmt.Println("String")
	// 	case float64:
	// 		fmt.Println("Float")
	// 	case bool:
	// 		fmt.Println("Boolean")
	// 	default:
	// 		fmt.Println("Unknown type:", v)
	// 	}
	// }
	// whoAmI(10.89)

	// ========================================================
	// 📦 ARRAYS (Fixed Size)
	// ✔ Predictable
	// ✔ Memory Efficient
	// ✔ Constant Time Access
	// ========================================================

	// var nums [3]bool
	// nums[0] = true
	// fmt.Println(nums)

	// nums := [3]int{1, 2, 3}
	// fmt.Println(nums)

	// nums := [2][2]int{{1, 2}, {3, 4}}
	// fmt.Println(nums)

	// ========================================================
	// 🧩 SLICES (Dynamic & Most Used)
	// ========================================================

	// ---------- Nil slice ----------
	// var nums []int
	// fmt.Println(nums)

	// ---------- Using make ----------
	// nums := make([]int, 0, 2)
	// nums = append(nums, 1)
	// fmt.Println(nums)

	// ---------- Copy slice ----------
	// nums := []int{2}
	// nums2 := make([]int, len(nums))
	// copy(nums2, nums)
	// fmt.Println(nums, nums2)

	// ---------- Slice operator ----------
	// nums := []int{1, 2, 3, 4}
	// fmt.Println(nums[0:2]) // [1,2]

	// ---------- Slice comparison ----------
	// nums1 := []int{1, 2, 3, 4}
	// nums2 := []int{1, 2, 3, 4}
	// fmt.Println(slices.Equal(nums1, nums2))

	// ========================================================
	// 🗺️ MAPS (Key-Value Pairs)
	// Similar to: hash (JS), object (JS), dict (Python)
	// ========================================================

	// ✔ Fast lookups (O(1) average)
	// ✔ Keys must be comparable (string, int, bool, etc.)
	// ✔ Values can be of any type

	// --------------------------------------------------------
	// 🔹 Creating a map using make()
	// Syntax: make(map[keyType]valueType)
	// --------------------------------------------------------

	// m := make(map[string]string) // map[key]value
	// m["name"] = "hello"
	// m["area"] = "bhi"

	// delete(m, "name") // removes a specific key
	// clear(m)          // removes all key-value pairs

	// fmt.Println(m["name"]) // returns value or zero value if key not found

	// --------------------------------------------------------
	// 🔹 Creating a map with initial values (Literal syntax)
	// --------------------------------------------------------

	// m := map[string]int{
	// 	"price": 10,
	// 	"day":   17,
	// }

	// --------------------------------------------------------
	// 🔹 Checking if a key exists
	// Go provides the "comma ok" idiom
	// --------------------------------------------------------

	// value, ok := m["day"] // ok = true if key exists

	// fmt.Println(value)

	// if ok {
	// 	fmt.Println("Key exists")
	// } else {
	// 	fmt.Println("Key does not exist")
	// }

	// --------------------------------------------------------
	// 🔹 Iterating over a map
	// Order is NOT guaranteed in Go maps
	// --------------------------------------------------------

	// for key, value := range m {
	// 	fmt.Println(key, "=>", value)
	// }

	// --------------------------------------------------------
	// 🔹 Comparing maps (Go 1.21+)
	// Uses the slices / maps utility package
	// --------------------------------------------------------

	// m1 := map[string]int{"a": 1, "b": 2}
	// m2 := map[string]int{"a": 1, "b": 2}

	// fmt.Println(maps.Equal(m1, m2)) // true

	// --------------------------------------------------------
	// ⚠️ Important Notes
	// --------------------------------------------------------
	// ❌ Maps are NOT thread-safe by default
	// ❌ Map iteration order is random
	// ✔ Zero value of a map is nil
	// ✔ Writing to a nil map causes panic

}
