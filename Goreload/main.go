// package main

// import (
// 	"fmt"
// 	"strconv"
// 	"strings"

// )

// func Hex(s string) string {
// 	val, _ := strconv.ParseInt(s, 16, 64)
// 	return strconv.FormatInt(val, 10)
// }

// func Bin(s string) string {
// 	val, _ := strconv.ParseInt(s, 2, 64)
// 	return strconv.FormatInt(val, 10)
// }

// func up(s string) string {
// 	return strings.ToUpper(s)
// }

// func low(s string) string {
// 	return strings.ToLower(s)
// }

// func capWord(s string) string {
// 	if len(s) == 0 {
// 		return s
// 	}

// 	return strings.ToUpper(string(s[0])) + s[1:]
// }

// func fixPunctuation(text string) string {
// 	punct := []string{".", ",", "!", "?", ":", ";"}

// 	for _, p := range punct {
// 		text = strings.ReplaceAll(text, " "+p, p)
// 	}

// 	return strings.Join(strings.Fields(text), " ")
// }

// func process(text string) string {
// 	words := strings.Fields(text)
// 	var result []string

// 	for i := 0; i < len(words); i++ {
// 		word := words[i]

// 		switch word {

// 		case "(cap)":
// 			if len(result) > 0 {
// 				result[len(result)-1] = capWord(result[len(result)-1])
// 			}

// 		case "(up)":
// 			if len(result) > 0 {
// 				result[len(result)-1] = up(result[len(result)-1])
// 			}

// 		case "(low)":
// 			if len(result) > 0 {
// 				result[len(result)-1] = low(result[len(result)-1])
// 			}

// 		case "(hex)":
// 			if len(result) > 0 {
// 				result[len(result)-1] = Hex(result[len(result)-1])
// 			}

// 		case "(bin)":
// 			if len(result) > 0 {
// 				result[len(result)-1] = Bin(result[len(result)-1])
// 			}

// 		default:
// 			result = append(result, word)
// 		}
// 	}

// 	final := strings.Join(result, " ")
// 	final = fixPunctuation(final)

// 	return final
// }

// func main() {
// 	text := "welcome to abuja, (cap) it is 1E (hex) meters long !"
// 	fmt.Println(process(text))
// }
package main
import (
	"fmt"
	"strings" 
	"strconv"
)
func Hex(s string) string {
	val, _ := strconv.ParseInt(s, 16, 64)
	return strconv.FormatInt(val, 10)
}
func Bin(s string) string {
	val, _ := strconv.ParseInt(s, 2, 64)
	return strconv.FormatInt(val,10)
}
func Up(s string) string {
	return strings.ToUpper(s)
}
func low(s string) string {
	return strings.ToLower(s)
}
func Cap(s string) string {
	if len(s) == 0 {
		return s
	}
	return strings.ToUpper(string(s[0])) + s[1:]
}
func fixpunctuation(text string) string {
	punct := []string{".", ".", "!"}


		for _, p := range punct {
		   text = strings.ReplaceAll(text, ""+p, p)
	}
	return strings.Join(strings.Fields(text), "")

}
func process(text string) string {
      words := strings.Fields(text)
	  var result []string

	  for i := 0; 1 < len(words); i++ {
		word := words[i]

      switch word {

        case "(cap)":
			if len(result) > 0 {
				result[len(result)-1] = Cap(result[len(result)-1])
			}
		case "(up)":
			if len(result) > 0 {
				result[len(result)-1] = Up(result[len(result)-1])
			}	
		case "(low)":
			if len(result) > 0 {
				result [len(result)-1] = low(result[len(result)-1])
			}
		case "(hex)":
			if len(result) > 0 {
				result[len(result)-1] = Hex(result[len(result)-1])
			}
			case "(bin)":
				if len(result) > 0 {
					result[len(result)-1] = Bin(result[len(result)-1])
			}	
				
				default:
				result = append(result, word)
	    }
    }
        final := strings.Join(result, "")
        final = fixpunctuation(final)

        return final 
}
   func main() {
	text := "welcome to abuja (cao), it is 1E (hex) meters long !"
	fmt.Println(process(text))
   }

package main
import (
	"string"
)
func Article(s string) string {
	words := strings.Fields(s)

	for i := 0; i < len(words)-1; i++ {

		if (words[i] == "a" || words[i] == "A") && IsVowel(words[i+1][0]) {
			words[i] += "n"
		}
	}
	return strings.Join(words, " ")
}
func IsVowel(b byte) bool {
	switch b {
	case 'a', 'e', 'i', 'o', 'u', 'A', 'E', 'I', 'O', 'U':
		return true
	}
	return false
}
func main(){
	myString := "let's a apple"

	fmt.Println("output: ",Article(myString))
}

func cap(s string) string {
	if len(s) == 0 {
		return s
	}
	return strings.ToUpper(string (s[0])) + s[1:]
}
func fixpunctuation(text string) string {
	punct:= []string(",", ".", "/", "!")

	for _, p := range punct {
		text strings.ReplaceAll(text ""+p,p)
	}
	return strings.Jion(strings.Fields)
	}

}