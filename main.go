package main

import "fmt"

func main() {

	// 1. Initialize
	urlMaps := map[string]string{
		"amazon":   "https://amazon.com",
		"google":   "https://google.com",
		"facebook": "https://facebook.com",
	}
	fmt.Println("===Q1===")
	fmt.Println(urlMaps)

	// 2. Access value
	fmt.Println("===Q2===")
	fmt.Println(urlMaps["amazon"])

	// 3. Mutate Value
	fmt.Println("===Q3===")
	urlMaps["amazon"] = "https://404.com"
	fmt.Println(urlMaps)

	// 4. Add Value
	fmt.Println("===Q4===")
	urlMaps["nvidia"] = "https://nvidia.com"
	fmt.Println(urlMaps)

	// 5. Remove Key / Value Pair
	fmt.Println("===Q5===")
	delete(urlMaps, "nvidia")
	fmt.Println(urlMaps)

	// 6. Make
	fmt.Println("===Q6===")
	itemsMap := make(map[string]string, 3)
	fmt.Println("Initialization:", itemsMap)
	itemsMap["0"] = "Item1"
	itemsMap["1"] = "Item2"
	itemsMap["2"] = "Item3"
	itemsMap["3"] = "Item4"
	fmt.Println("After modifications", itemsMap)

	// 7. For
	fmt.Println("===Q7===")
	for key, value := range itemsMap {
		fmt.Println("Key:", key)
		fmt.Println("Value:", value)
	}
}
