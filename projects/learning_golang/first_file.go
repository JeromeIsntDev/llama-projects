// comments are like c/++

/*
this is a multiline comment
*/

// defines the executable program's package; the "header" of this file
// 'main' package is required for the entry point 
package main

// imports formatted input and output
import "fmt"

// main: entry point of program
func main() {
	//Println: prints
	fmt.Println("Hello world!")

	/* identifiers/variables must follow these rules:
	1. must begin with Unicode letter or underscore (_)
	2. subsequent chars can include decimal digits, underscores and unicode letter
	3. identifiers are case sensitive
	4. keywords cannot be used as identifiers

	Notes: Acts similarly to C++ any; types are deduced at compile time.
	*/
	var someVar = "Hello again!"
	fmt.Println(someVar)

	// Notes: Acts similarly to C++ auto when using ':=' operator
	// _ used as a discard identifier (no idea wat it's used for)
	_, b := 5, 10
	fmt.Println(b)

	// "public" or exported identifiers have their first letter as capital
	// "private" or unexported identifiers have their first letter as non-capital
	var TotalPulls = 5000000
	var totalPulls = 4

	// Notes: there are only 25 keywords in GO wowza!
	// here they are:
	// [break] 		[case] 		[chan] 		[const] 		[continue]
	// [default] 	[defer] 	[else] 		[fallthrough] 	[for]
	// [func] 		[go] 		[goto] 		[if] 			[import]
	// [interface] 	[map] 		[package] 	[range] 		[return]
	// [select] 	[struct] 	[switch] 	[type] 			[var]

	// yes, i manually typed all of this, why?
	// cause i can :)

	// simple ahh for-loop
	for count := -1; count < 3; count++ {
		if count == 1 {
			fmt.Println(totalPulls + TotalPulls)
		}
	}

	// modern approach to loops if starting from zero
	for count := range 3 {
		if count == 1 {
			fmt.Println(totalPulls + TotalPulls)
		}
	}

	// Notes: the usual data types like int, int8/64 and unint versions
	// In-built aliases like byte for int8, rune for int32 and
	// uintptr to store int values like addresses
	/*
		floats: float32 and float64
		complex: real and imaginary numbers type sh*t, complex64 and complex128
		boolean: it's a boolean
		strings: no idea what to put here; they are immutable
		aggregate: fixed-size array and structs
		reference: pointers (yay), slice (a sequence of an array), map(unique keys),
			function, channel (events)
	*/
	type Chud struct {
		Name  string
		Games [3]string
	}

	someChud := Chud{
		Name:  "Jerome",
		Games: [3]string{"LoL", "BBCF", "DnD"},
	}

	fmt.Println("The Greatest Chud: ", someChud.Name)
	fmt.Println("Second Game: ", someChud.Games[1])

	hoursPlayed := map[string]int{
		"LoL":  5000,
		"BBCF": 50,
		"DnD":  3,
	}

	fmt.Println("Hours Played All: ", hoursPlayed)
	fmt.Println("Hours Played in LoL: ", hoursPlayed["LoL"])

	var rager Rager = Gamer{}
	fmt.Println("Gamer Rage: ", rager.Rage())
}

type Gamer struct{}

type Rager interface {
	Rage() string
}

func (Gamer) Rage() string {
	return "FAHHHHHHHH"
}
