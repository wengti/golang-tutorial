# map

1. `make`
```
itemsMap := make(map[string]string, 3)
```
* Where 3 is the reserved length

2. `for ... range`
```go
for key, value := range itemsMap {
    fmt.Println("Key:", key)
    fmt.Println("Value:", value)
}
```
