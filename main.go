package main

import "fmt"

func main() {

	// 1) Create a new array (!) that contains three hobbies you have
	// 		Output (print) that array in the command line.
	hobbies := [3]string{"Coding", "Jogging", "Reading"}
	fmt.Println("===Q1===")
	fmt.Println(hobbies)

	// 2) Also output more data about that array:
	//		- The first element (standalone)
	//		- The second and third element combined as a new list
	fmt.Println("===Q2===")
	fmt.Println(hobbies[0])
	fmt.Println(hobbies[1:])

	// 3) Create a slice based on the (1) element that contains the first and second elements.
	//		Create that slice in two different ways (i.e. create two slices in the end)
	mainHobbies := hobbies[:2]

	fmt.Println("===Q3===")
	fmt.Println(mainHobbies)

	// 4) Re-slice the slice from (3) and change it to contain the second
	//		and last element of the original array.
	fmt.Println("===Q4===")
	fmt.Println("Length of mainHobbies:", len(mainHobbies))
	fmt.Println("Capabilities of mainHobbies:", cap(mainHobbies))
	fmt.Println(mainHobbies[1:3])

	// 5) Create a "dynamic array" that contains your course goals (at least 2 goals)
	courseGoals := []string{"learn go", "improve go"}
	fmt.Println("===Q5===")
	fmt.Println(courseGoals)

	// 6) Set the second goal to a different one AND then add a third goal to that existing dynamic array
	courseGoals[1] = "learn python"
	courseGoals = append(courseGoals, "improve go")
	fmt.Println("===Q6===")
	fmt.Println(courseGoals)

	// 7) Bonus: Create a "Product" struct with title, id, price and create a
	//		dynamic list of products (at least 2 products).
	//		Then add a third product to the existing list of products.
	type Product struct {
		id    string
		title string
		price float64
	}

	productSlices := []Product{
		{
			id:    "1",
			title: "Product 1",
			price: 39.99,
		},
		{
			id:    "2",
			title: "Product 2",
			price: 69.99,
		},
	}

	fmt.Println("===Q7===")
	fmt.Println(productSlices)

	// Q8 Unpack a array / slice
	additionalProducts := []Product{
		{
			id:    "3",
			title: "Product 3",
			price: 49.99,
		},
		{
			id:    "4",
			title: "Product 4",
			price: 79.99,
		},
	}
	productSlices = append(productSlices, additionalProducts...)

	fmt.Println("===Q8===")
	fmt.Println(productSlices)

	// Q9 Make
	fmt.Println("===Q9===")
	items := make([]string, 2, 5)
	fmt.Println("Before Modification:", items)

	items[0] = "Item 1"
	items[1] = "Item 2"
	fmt.Println("After Modification:", items)

	items = append(items, "Item 3")
	fmt.Println("Expanding beyond length: ", items)

	fmt.Println("Capabilities:", cap(items))
	fmt.Println("Selection beyond length till capabilities:", items[0:5])

	// Q10 for
	fmt.Println("===Q10===")
	for index, value := range items {
		fmt.Println("Index:", index)
		fmt.Println("Value:", value)
	}

}
