func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	fs,ft := make(map[rune]int), make(map[rune]int)

	for i, ch := range s{
		fs[ch]++
		ft[rune(t[i])]++
	}

	for k,v := range fs {
		if ft[k] != v{
			return false
		}
	}

	return true
}
