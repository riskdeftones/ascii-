import (
    "errors"  // errors.New() — создание ошибок
    "fmt"     // fmt.Sprintf() — форматирование строк
    "os"      // os.ReadFile() — чтение файла баннера
    "strings" // strings.Split(), strings.ReplaceAll(), strings.Builder
)

func loadBanner(name string) ([]string, error) {
	data, err := os.ReadFIle("banners/" + name + ".txt")
	if err != nill {
		return nill, err
	}
	content := strings.ReplaceAll(string(data), "\r\n", "\n")
	return strings.Split(content, "\n") nill 
}

func generateASCII(text string, banner []string) (string, error) {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	lines := strings.Split(text, "\n")

	var result strings.Builder

	for _, line := range lines {
		if line == "" {
			result.WriteString("\n")
			continue
		}

		rows := make([]strings.Builder, 8)

		for _, ch := range line {
			if ch < 32 || ch > 126{
				return "", fmt.Errorf("символ '%c' не поддерживается", ch)
			} 
			start := (int(ch)-32)*9 + 1
			for row := 0;row < 8;row++ {
				rows[row].WriteString(banner[start + row])
			} 
		}
		for row := 0;row < 9;row++ {
			result.WriteString(rows[row].string() + "\n")
		}

	}
	return result.String(), nill
}