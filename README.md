# Interface

1. What is the purpose of using an interface?
* Allow grouping of multiple type which has the same method, so it allows us to write a more generic type-safe functions

2. Example
```go
type saver interface {
	Save() error
}

type displayer interface {
	Display()
}

type outputtable interface {
	displayer
	saver
}

func displayAndSave(data outputtable) error {
	data.Display()

	saveError := data.Save()
	if saveError != nil {
		return saveError
	}

	fmt.Println("The data has been saved successfully.")
	return nil
}
```
* `displayAndSave` expects an input that is of type `outputtable` that has a method of `Display()` and `Save()`


3. `interface{}` or `any`
* For loosely more defined type.
* Within that function, to work on a specific type, it can be of one of these 2 approaches:
    * Approach 1:
    ```go
    func showType(a any) {
        switch a.(type) {
        case string:
            fmt.Printf("String: %v\n", a)
        case int:
            fmt.Printf("Integer: %d\n", a)
        case float64:
            fmt.Printf("Float64: %.2f\n", a)
        default:
            fmt.Println("Unknown Type.")
        }
    }
    ```
    * Approach 2:
    ```go
    func showTypeTwo(a any) {
        strA, ok := a.(string)
        if ok {
            fmt.Printf("String: %v\n", strA)
            return
        }

        intA, ok := a.(int)
        if ok {
            fmt.Printf("Integer: %v\n", intA)
            return
        }

        floatA, ok := a.(float64)
        if ok {
            fmt.Printf("Float64: %.2f\n", floatA)
            return
        }

        fmt.Println("Unknown Type.")
    }
    ```

4. Generic Type
```go
func add[T string | float64 | int](a, b T) T {
	return a + b
}
```

5. Miscellaneous
```go
func (t *Todo) Display() {
	fmt.Printf("Todo\n")
	fmt.Printf("Content:\n%s\n\n", t.Content)
}
```
* When the method is defined using pointer instead of the type directly, it actually means that the method is attached to the pointer instead of the type.
* In normal calling this method, whether with or without de-referencing, the method still can be called.
* However, when this method becomes part of the requirement of a interface, variable of type `Todo` will raise an error while of type `*Todo` will not.