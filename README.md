# Go Routines
* Allow you to execute code in parallel

1. How to create a go routine?
```go
package main

import (
	"fmt"
	"time"
)

func greet(text string) {
	fmt.Println(text)
}

func slowGreet(text string) {
	time.Sleep(3 * time.Second)
	fmt.Println(text)
}

func main() {
	go greet("Hello")
	go greet("How are you?")
	go slowGreet("I hope... you are... doing ... fine")
	go greet("See you again!")
}

```
* As noticed, go routine has the following characteristics:
    * The function can still return a value, but will not be received when that function becomes a go routine (with a `go` keyword attached to it.)
    * When this code is executed, the code ends immediately. This is because in this form, despite go routines are created, it is not tracked. Therefore, after dispatched, the `main()` ends immediately and hence end the program.

2. To properly wait for the go routines to be completed - using channel: `chan`
```go
package main

import (
	"fmt"
	"time"
)

func greet(text string, done chan bool) {
	fmt.Println(text)
	done <- true
}

func slowGreet(text string, done chan bool) {
	time.Sleep(3 * time.Second)
	fmt.Println(text)
	done <- true
}

func main() {
	doneChan := make(chan bool)

	go greet("Hello", doneChan)
	go greet("How are you?", doneChan)
	go slowGreet("I hope... you are... doing ... fine", doneChan)
	go greet("See you again!", doneChan)

	<-doneChan
}

```

* Creating a channel: `doneChan := make(chan bool)`
* Pass them as a parameter to the go routine function
* Inside each function, when it ends, sends a value to the channel: `done <- true` (not limited to `bool`)
* In the function that creates the go routines, listen to when a message is sent `<-doneChan`
* However, since there are 4 go routines, when we listen once, the program ends immediately when one of the ends.

3. Handle multiple channels
```go
package main

import (
	"fmt"
	"time"
)

func greet(text string, done chan bool) {
	fmt.Println(text)
	done <- true
}

func slowGreet(text string, done chan bool) {
	time.Sleep(3 * time.Second)
	fmt.Println(text)
	done <- true
}

func main() {
	doneChans := make([]chan bool, 4)

	doneChans[0] = make(chan bool)
	go greet("Hello", doneChans[0])

	doneChans[1] = make(chan bool)
	go greet("How are you?", doneChans[1])

	doneChans[2] = make(chan bool)
	go slowGreet("I hope... you are... doing ... fine", doneChans[2])

	doneChans[3] = make(chan bool)
	go greet("See you again!", doneChans[3])

	for idx := range doneChans {
		<-doneChans[idx]
	}
}

```
* Alternatively, you can also simply just call 4 times of `doneChan` without forming a slice / array.

4. Handle Multiple Channel - when you know which go routine will end last
```go
package main

import (
	"fmt"
	"time"
)

func greet(text string, done chan bool) {

	fmt.Println(text)
	done <- true
}

func slowGreet(text string, done chan bool) {

	time.Sleep(3 * time.Second)
	fmt.Println(text)
	done <- true
	close(done)
}

func main() {
	done := make(chan bool)

	go greet("Hello", done)

	go greet("How are you?", done)

	go slowGreet("I hope... you are... doing ... fine", done)

	go greet("See you again!", done)

	for range done {
	}

}
```

* still need to send a message to the channel within each go routine `done <- true`
* for the one that you know will end last, you can do `close(done)`
* in the function that calls the go routine, you still need to listen to this channel otherwise the program ends immediately - `for range done {}`

5. How to handle errors in go routines using `select and case`
```go
package main

import (
	"errors"
	"fmt"
	"time"
)

func greet(text string, done chan bool, errChan chan error) {
	if text == "Hello" {
		errChan <- errors.New("Hello is not allowed!")
		return
	}

	fmt.Println(text)
	done <- true
}

func slowGreet(text string, done chan bool, errChan chan error) {

	time.Sleep(3 * time.Second)
	if text == "Hello" {
		errChan <- errors.New("Hello is not allowed!")
		return
	}
	fmt.Println(text)
	done <- true
}

func main() {
	doneChans := make([]chan bool, 4)
	errChans := make([]chan error, 4)

	doneChans[0] = make(chan bool)
	errChans[0] = make(chan error)
	go greet("Hello", doneChans[0], errChans[0])

	doneChans[1] = make(chan bool)
	errChans[1] = make(chan error)
	go greet("How are you?", doneChans[1], errChans[1])

	doneChans[2] = make(chan bool)
	errChans[2] = make(chan error)
	go slowGreet("I hope... you are... doing ... fine", doneChans[2], errChans[2])

	doneChans[3] = make(chan bool)
	errChans[3] = make(chan error)
	go greet("See you again!", doneChans[3], errChans[3])

	for idx := range doneChans {
		select {
		case err := <-errChans[idx]:
			if err != nil {
				fmt.Println(err)
			}
		case <-doneChans[idx]:
			fmt.Print("Done!")
		// default:
		// 	fmt.Print("No messages transmitted to the channel.")

		}
	}
}
```
* each time when a message is sent back, it checks which channel is that and execute that correspondingly.
* **IMPORTANT**, if the `select` has a default, it will not wait for go routine to finish and send a message. Instead, it will just execute the default code block.

6. `defer` - only execute that function when the wrapping function are finished (in the manner of First In Last Out)
```go
package main

import (
	"fmt"
)

func greet(text string) {
	fmt.Println(text)
}

func endingGreet(text string) {
	fmt.Println(text)
}

func main() {
	greet("Hi")
	defer endingGreet("Bye bye!")
	defer endingGreet("Bye bye bye!")
	defer endingGreet("Bye bye bye bye!")
	greet("You though this is the end?")

}

```

* Output:
```
Hi
You though this is the end?
Bye bye bye bye!
Bye bye bye!
Bye bye!
```