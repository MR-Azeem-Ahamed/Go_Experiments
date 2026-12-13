package sprint

//import "fmt"

func BalanceOut(arr []bool) []bool {
	count_T:= 0
	count_F:= 0

	for _,a := range arr {

		if a {
			count_T++
		} else {
			count_F++
		}
	}	
	if count_T > count_F {
		diffrence := count_T - count_F
		for i := 0; i < diffrence; i++ {
			arr = append(arr, false)
		}

	} else if count_F > count_T {
		diffrence := count_F - count_T
		for i := 0; i < diffrence; i++ {
			arr = append(arr, true)
		}

	}	
	return arr
}

/*func main() {

	fmt.Println(BalanceOut([]bool{true, false, false, false}))
	/*{
		for _,i:= range BalanceOut([]bool{true, false, false, false}) {
			println(i)  // this section is needed to print with out a package eg: fmt
			} */ 
			
		
//}

