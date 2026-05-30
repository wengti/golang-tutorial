# Slices and Array

1. How to initialize an array?
```go
hobbies := [3]string{"Coding", "Jogging", "Reading"}
```

2. How to initialize a slice from scratch?
```go
hobbies := []string{"Coding", "Jogging", "Reading"}
```

3. How to initialize a slice from an array?
```go
// From the first element to the last element when no index is given
// If index is given, it is from starting index to the ending index (ending index is excluded)
mainHobbies := hobbies[:]
```

3. What is the difference between an array or a slice?
* Array
    * When it is defined, it has a fixed length.
* Slice
    * It is essentially a pointer that points to part of an array.
    * Therefore, when you mutate any value in a slice, the same value in the original array also changes.
    * With slice, you dont need to specify length as go handles it automatically.
    * Whenever you change the size of the slice (by appending value to it), go automatically creates an array behind the scene and returns a slice of it for the user.

4. Concept of `len()` vs `cap()`
```go
hobbies := [3]string{"Coding", "Jogging", "Reading"}
mainHobbies := hobbies[:2]
fmt.Println("Length of mainHobbies:", len(mainHobbies))
fmt.Println("Capabilities of mainHobbies:", cap(mainHobbies))
```
* The length of `mainHobbies` will be 2.
* The capabilities of `mainHobbies` will be 3.
    * This is because it refers to part of the original array - `hobbies`. 
    * We first look at where this slice starts in the original array. Since this part starts at `"Coding"`, and to its right (with itself included), there are 3 elements, henceforth, it has a capabilities of 3.
    * Having this capabilities, although `mainHobbies` contain only `[Coding Jogging]`, the following syntax still work
    ```go
    fmt.Println(mainHobbies[1:3])
    ```
    * Where it will return `[Jogging Reading]`, however, the ending syntax must be explicit. (It cannot be `mainHobbies[1:]`)


5. Mutate and Append new values
```go
courseGoals := []string{"learn go", "improve go"}
courseGoals[1] = "learn python"
courseGoals = append(courseGoals, "improve go")
```
* append is only applicable to a slice. It will return a slice and therefore it needs to be reassigned back to itself.

6. A slice of struct
```go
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
```
* Since the struct type is declared in declaring the slice, inside the slice, for each entry, it no longer requires declaring the struct type before initializing them.

7. Unpacking a slice / array
```go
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
```

8. `make()`
```go
items := make([]string, 2, 5)
```
* This syntax essentially creating a slice that has 2 reserved nil value of the corresponding declared type (length of 2) and has a capability of 5.
* The advantage of this syntax is such that:
    - You may directly mutate the first 2 value. (as shown above)
    - You may select a slice that is beyond its length and until its capabilities(as shown above)
    - When you are trying to append a value that causes the slice to have a length of more than its capability then an array will be reinitialized in the background and then return the slice.
        * This is probably the biggest strength that reduce the need of constant reinitialization, useful when you know roughly the size of the slice that you'd need.

9. `for ... range`
```go
for index, value := range items {
    fmt.Println("Index:", index)
    fmt.Println("Value:", value)
}
```
