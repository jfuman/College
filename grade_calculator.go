package main

import (
	"fmt"
	"math"
)

var lw float64 = 0.0
var lwCounts float64
var hw float64 = 0.0
var hwCounts float64
var quiz float64 = 0
var qCounts float64
var midterm []float64
var midtermAvg float64
var final float64 = 0
var finalCounts int
var honor float64 = 0
var honorCounts int
var wTotal float64 = 0
var assignments []string
var grades []float64


// round up the hundredth if the 4th digit is not 0
func round(n float64, c float64) float64 {
	thirdDec := int(n*1000+0.5) % 10
	fourthDec := int(n*10000+0.5) % 10
	if c == 0 {
		return n
	}
	if thirdDec >= 5 && fourthDec != 0 {
		return n + 0.005
	}
	return math.Abs(n - 0.001)
}

// find average for hw, lw, and quiz
// n is total grade point, c is number of assignments, t is total points of each assignments
func pctAvg(n float64, c float64, t float64) float64 {
	if c == 0 && n == 0 {
		return n
	} else {
		return (n / (c * t)) * 100
	}
}
//
func letterGrade (n float64)string {
	if n >= 89.5 {
		return "A"
	} else if n >= 79.5 {
		return "B"
	} else if n >= 69.5 {
		return "C"
	} else if n >= 59.5 {
		return "D"
	} else {
		return "F"
	}
}

func main() {

	//store all the inputs
	for {
		var tempAssignment string
		var tempGrade float64
		_, err := fmt.Scan(&tempAssignment, &tempGrade)

		if err != nil {
			break
		}

		assignments = append(assignments, tempAssignment)
		grades = append(grades, tempGrade)

	}

	//find all the total grade points
	for i := range assignments {
		//find each type of assignment and then find sum of grades for each type
		if assignments[i] == "lw" {
			lw += grades[i]
			lwCounts++

		} else if assignments[i] == "hw" {
			hw += grades[i]
			hwCounts++

		} else if assignments[i] == "quiz" {
			quiz += grades[i]
			qCounts++

		} else if assignments[i] == "midterm-exam" {
			midterm = append(midterm, grades[i])

		} else if assignments[i] == "honors-project" {
			honor = grades[i]
			honorCounts++

		} else if assignments[i] == "final-exam" {
			final += grades[i]
			finalCounts++
		}
	}

	//find midterm avg : half the lowest exam grade + sum of all other exam grades
	//divid by the amount of midterms - 0.5
	minMidterm := 100.00
	for i := range midterm {

		if midterm[i] < minMidterm {
			minMidterm = midterm[i]
		}
		midtermAvg += midterm[i]
	}
	midtermAvg = (midtermAvg - minMidterm*0.5) / (float64(len(midterm)) - 0.5)
	if len(midterm) == 0 {
		midtermAvg = 0
	}

	//find avg of each category using func pctAvg
	lw = pctAvg(lw, lwCounts, 10)
	hw = pctAvg(hw, hwCounts, 100)
	quiz = pctAvg(quiz, qCounts, 20)

	//cap hw average at 100
	if hw > 100 {
		hw = 100
	}

	//find the wAvg
	if honorCounts != 0 {
		wTotal = float64(hw*0.1 + lw*0.1 + quiz*0.15 + midtermAvg*0.36 + final*0.24 + honor*0.05)
	} else {
		wTotal = float64(hw*0.1 + lw*0.1 + quiz*0.20 + midtermAvg*0.36 + final*0.24)
	}
	
	//error outputs
	//final
	if finalCounts > 1 {
		fmt.Println("Error: too many final-exams.")
	} else if honorCounts > 1 {
		fmt.Println("Error: too many honors-projects.")
	} else {
		fmt.Println("summary:")
		fmt.Printf("%15s%7.2f\n", "homework:", round(hw, hwCounts))
		fmt.Printf("%15s%7.2f\n", "labwork:", round(lw, lwCounts))
		fmt.Printf("%15s%7.2f\n", "quizzes:", quiz)
		fmt.Printf("%15s%7.2f\n", "midterm exams:", midtermAvg)
		fmt.Printf("%15s%7.2f\n", "final exam:", final)
		if honorCounts != 0 {
			fmt.Printf("%15s%7.2f\n", "honors project:", honor)
		}
		fmt.Println("----------------------")
		fmt.Printf("%15s%7.2f\n", "weighted total:", wTotal)
		fmt.Printf("%15s%2s\n", "final letter grade:", letterGrade(wTotal))
	}

}
