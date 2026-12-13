func halvesAreAlike(s string) bool {
    n := len(s) / 2
    count := 0
    for i := 0; i < n; i++ {
        if isVowel(s[i]) {
            count++
        }
        if isVowel(s[i+n]) {
            count--
        }
    }
    return count == 0
}

func isVowel(c byte) bool {
    return c == 'a' || c == 'e' || c == 'i' || c == 'o' || c == 'u' ||
           c == 'A' || c == 'E' || c == 'I' || c == 'O' || c == 'U'
}
