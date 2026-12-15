func capitalize(str string, index int) string {
	newStr := ""
	for i := 0; i < len(str); i++ {
		if index == i {
			newStr += strings.ToUpper(string(str[i]))
		} else {
			newStr += string(str[i])
		}
	}
	return newStr
}

fmt.Println(capitalize("hello this is javaScript", 6)) // hello This is javaScript
