package main

import (
	"fmt"
	"os"
	"bufio"
	"strings"
	"io"
)

//return input doc, output, and word searching for
func ReadTerminal(command []string)(string, string, string) {
	input := command[0]
	output := command[1]
	word := ""
	if len(command) == 3{
		word = command[2]
	}
	return input, output, word
}

func IsLetter(ch rune) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z')
}

func SplitPunc(str string) []string {
	var pieces []string
	current := ""
	for _, ch := range str {
		if IsLetter(ch) || ch == '\'' {
			current += string(ch)
		} else if current != "" {
			pieces = append(pieces, current)
			current = ""
		}
	}
	if current != "" {
		pieces = append(pieces, current)
	}
	return pieces
}

func SplitWord(str string) []string {
	var words []string
	for _, piece := range SplitPunc(str) {
		current := ""
		for i := 0; i < len(piece); i++ {
			ch := piece[i]
			// an apostrophe next to another apostrophe is a separator
			if ch == '\'' && ((i+1 < len(piece) && piece[i+1] == '\'') || (i > 0 && piece[i-1] == '\'')) {
				current = strings.Trim(current, "'")
				if current != "" {
					words = append(words, current)
				}
				current = ""
			} else {
				current += string(ch)
			}
		}
		current = strings.Trim(current, "'")
		if current != "" {
			words = append(words, current)
		}
	}
	return words
}

//split the file into slices of lines and individual words without punctuation
func ReadInput(inputSource string)([]string,[]string){
	file, err := os.Open(inputSource)
	if err != nil{
		fmt.Println("Failed to read the file:", err)
		return nil, nil
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	//read lines
	var words []string
	var lines []string
	for scanner.Scan(){
		//split into lines
		line := scanner.Text()
		lines = append(lines, line)

		//split into words
		word := strings.Fields(line)
		
		for _, s := range word {
			str := strings.ToLower(strings.Trim(s, ".,!?;:\"'()[]{}-_1234567890*:;=$%@#^>/"))
			if str == "" {
				continue
			}
			words = append(words, SplitWord(str)...)
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Println("Failed to read the file:", err)
	}
	return lines, words
}

func WriteOutput(w io.Writer, sortedWordCount []string, wordCount map[string]int){
	
	for _, key := range sortedWordCount{
		fmt.Fprintf(w,"%s: %d\n", key, wordCount[key])
	}
}

func UniqueWords(words []string)([]string){
	
	var newWords []string
	for _, word := range words{
		exist := false
		for _, existing := range newWords{
			if word == existing{
				exist = true
				break
			}
		}
		if !exist{
			newWords = append(newWords, word)
		}
	}
	return newWords
}

//count the occurrence of each word in the file, in lowercase
func CountWords(words []string)(map[string]int){
	//make all the words lower case
	counts := make(map[string]int, len(words))
	for _, v := range words{
		counts[v]++
	}
	return counts
}

//return a slice of all the positions of appearances and amount of appearance
func SearchKeyword(wordCount map[string]int, keyword string, lines []string) []string {
	var position []string
	for i, line := range lines {
		offset := 0 // where the current s starts in the line
		for _, s := range strings.Split(line, " ") {
			lower := strings.ToLower(s)
			trimmed := strings.Trim(lower, ".,!?;:\"'()[]{}-_1234567890*:;=$%@#^>/")

			if trimmed != "" {
				// where the trimmed text begins inside s
				trimStart := strings.Index(lower, trimmed)

				tracker := 0 // moves forward so repeated words get their own position
				for _, w := range SplitWord(trimmed) {
					ind := strings.Index(trimmed[tracker:], w)
					start := tracker + ind
					tracker = start + len(w)

					if w == keyword {
						pos := offset + trimStart + start + 1
						position = append(position, fmt.Sprintf("Ln %d Pos %d", i+1, pos))
					}
				}
			}
			offset += len(s) + 1
		}
	}
	return position
}

//return sorted keys
func SortMap(count map[string]int, keys []string) []string {
	for i := 0; i < len(keys)-1; i++ {
		for j := 0; j < len(keys)-1-i; j++ {
			if count[keys[j]] < count[keys[j+1]] || (count[keys[j]] == count[keys[j+1]] && keys[j] > keys[j+1]) {
				keys[j], keys[j+1] = keys[j+1], keys[j]
			}
		}
	}
	return keys
}

func ValidWord(s string) bool {
	if s == "" || s[0] == '\'' || s[len(s)-1] == '\'' {
		return false
	}
	if strings.Contains(s, "''") {
		return false
	}
	for _, ch := range s {
		if !IsLetter(ch) && ch != '\'' {
			return false
		}
	}
	return true
}

func main(){
	//takes terminal commands
	command := os.Args[1:]
	input, output, search := ReadTerminal(command)

	//split sentences in file to each words
	lines, words := ReadInput(input) //slice of lines in file, slice of words in file
	
	//count the appearance of each word in a map, sorted alphebetically
	wordCount := CountWords(words) 
	
	uniqWord := UniqueWords(words)

	sortedWordCount := SortMap(wordCount, uniqWord)
	
	if output != "stdout"{
		outputFile, err := os.Create(output)
		if err != nil{
			fmt.Println("Failed to output to the file", err)
			return
		}
		defer outputFile.Close()
		WriteOutput(outputFile, sortedWordCount, wordCount)
	}else{
		WriteOutput(os.Stdout, sortedWordCount, wordCount)
	}

	//print the position and occurance of the keyword
	search = strings.ToLower(search)
	keywordAppearance := wordCount[search]
	var position []string

	if !ValidWord(search){
		fmt.Printf("\"%s\" is not a word. ", search)
	}else if keywordAppearance == 1{
		fmt.Printf("The word \"%s\" appears %d time:\n", search, keywordAppearance)
		position = SearchKeyword(wordCount, search, lines)
		for i, p := range position {
			fmt.Printf("%d) %s\n", i+1, p)
		}
	}else if keywordAppearance == 0{
		fmt.Printf("The word \"%s\" appears %d times.\n", search, keywordAppearance)
	}else {
		position = SearchKeyword(wordCount, search, lines)
		fmt.Printf("The word \"%s\" appears %d times:\n", search, keywordAppearance)
		for i, p := range position {
			fmt.Printf("%d) %s\n", i+1, p)
		}
	}

}
	
	
	


