package asciiart

import (
	"errors"
	"os"
	"strings"
)

func LoadBanner(filename string) (map[rune][]string, error) {
	if !strings.HasSuffix(filename, ".txt") {
		filename += ".txt"
	}
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	if len(data) == 0 {
		return nil, errors.New("banner file is empty")
	}
	lines := strings.Split(string(data), "\n")
	banner := make(map[rune][]string)

	for i := 0; i < 95; i++ {
		char := rune(32 + i)
		start := i*9 + 1
		if start+8 > len(lines) {
			return nil, errors.New("incomlete banner file")
		}
		banner[char] = lines[start : start+8]
	}
	return banner, nil
}
