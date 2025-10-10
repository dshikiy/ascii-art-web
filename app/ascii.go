package ascii

import (
	"io/ioutil"
	"net/http"
	"strings"
)

func CreateOutput(output, file []byte, word string, m int) []byte {
	if m == 8 {
		return output
	}

	for j := 0; j < len(word); j++ {
		numOfNl := 0
		a := int(word[j]-32)*9 + 2 + m

		for i := 0; i < len(file); i++ {
			if file[i] == 13 {
				continue
			}
			if file[i] == 10 {
				numOfNl++
			} else if numOfNl == a-1 {
				output = append(output, file[i])
			} else if numOfNl == a {
				break
			}
		}
	}

	output = append(output, '\n')
	return CreateOutput(output, file, word, m+1)
}

func AsciiOutput(input, font string) (string, int) {
	file, err := ioutil.ReadFile("./banners/" + font + ".txt")
	if err != nil {
		return "", http.StatusInternalServerError
	}

	lines := strings.Split(input, "\n")

	var output []byte
	for _, line := range lines {
		if line == "" {
			output = append(output, '\n')
			continue
		}
		output = CreateOutput(output, file, line, 0)
	}

	return string(output), http.StatusOK
}
