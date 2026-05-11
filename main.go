package main
import ("fmt";"os";"regexp";"strings")
var re = regexp.MustCompile(`[^a-z0-9]+`)
func main() {
	if len(os.Args) < 2 { fmt.Fprintln(os.Stderr, "Usage: slug-cli <text>"); os.Exit(1) }
	s := strings.Join(os.Args[1:], " ")
	s = strings.ToLower(s)
	s = re.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	fmt.Println(s)
}
