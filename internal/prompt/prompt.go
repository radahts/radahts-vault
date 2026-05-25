package prompt

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"golang.org/x/term"
)

// String demande une chaîne à l'utilisateur avec une valeur par défaut.
func String(label, def string) string {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print(label)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	if input == "" {
		return def
	}
	return input
}

// Password demande un mot de passe (masqué si possible).
func Password(label string) string {
	fmt.Print(label)
	fd := int(os.Stdin.Fd())
	if term.IsTerminal(fd) {
		bytePassword, err := term.ReadPassword(fd)
		fmt.Println()
		if err == nil {
			return string(bytePassword)
		}
	}
	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	return strings.TrimSpace(input)
}

// Int demande un entier dans une plage.
func Int(label string, min, max int) int {
	for {
		input := String(label, "")
		n, err := strconv.Atoi(input)
		if err == nil && n >= min && n <= max {
			return n
		}
		fmt.Printf("Veuillez entrer un nombre entre %d et %d\n", min, max)
	}
}
