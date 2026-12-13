package sprint

func AlphabetMastery(n int) string {
	letters:=""
		for i:=0; i < n; i++{
		letters += string(rune('a'+i))
		}	
	return letters
}
