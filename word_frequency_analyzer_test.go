package main

import (
	"os"
	"strings"
	"testing"

	//"fmt"
	"log"
)

func TestLowerMain(t *testing.T) {

	data := []byte("truth truth truth\nhello_hello\n\n1bye yes''Yes\n@ppl'e truth once\napp'1apple")
	err := os.WriteFile("test_input.txt", data, 0644)
	if err != nil {
   		log.Fatal(err)
	}
	tests := []struct {
		name string
		keyword string
		inputFile string
		outputFile string
	}{
		{"not word", "'p@ple", "test_input.txt", "test_output.txt"},
		{"not found", "haha", "error_file", "test_output.txt"},
		{"found once", "once", "test_input.txt", "test_output.txt"},
		{"found multiple", "truth", "test_input.txt", "stdout"},
		{"bad output", "truth",  "test_input.txt", "no_such_folder/out.txt"},
	}
	for _, test := range tests{
		os.Args[1] = test.inputFile
		os.Args[2] = test.outputFile
		keyword := test.keyword
		os.Args[3] = keyword
		os.Args = os.Args[:4]
		main()
	}
}
func TestReadInput(t *testing.T){
	ReadInput("no_file.txt")
	big := []byte(strings.Repeat("err", 1000000))
	err := os.WriteFile("Error.txt", big, 0644)
	if err != nil {
   		log.Fatal(err)
	}
	ReadInput("Error.txt")

}
func TestValidWords(t *testing.T){
	ValidWord("double''apostrophe")
	ValidWord("norma!punc")
}

