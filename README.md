# Struct in GO

## Struct Note
1. When defining a struct in a package that is meant to be exported:
```go
type User struct {
	firstName string
	lastName  string
	birthdate string
	createdAt time.Time
}
```
* User has its first letter capitalized.
* If you would like to acesss the field such as firstName, lastName and birthdate, their first letter should also be capitalized.

2. How to access a field value in a `struct`?
```go
var normalUser User = {
    firstName: "Weng Ti",
    lastName: "Wong",
    birthdate: "06/08/2000",
}

// Modify the user name
normalUser.firstName = "Jackson"
```

3. Shortcut to access a field value in a `struct`
* When the `struct` is in the pointer form, it can be accessed as such: 
    * `normalUser.firstName` or `(*normalUser).firstName`
    * Both are workable because go handles de-referencing for `struct` automatically.

4. Create a `method` for `struct`
```go
func (u *User) ClearName() {
	u.firstName = ""
	u.lastName = ""
}
```
* `(u *User)` is basically a shortcut of passing the `struct` that the `method` belongs to as one of the parameter
* Therefore, by passing a pointer instead of the variable, it allows direct mutation.

5. Embedded Struct - Initialization 1
```go
type Admin struct {
	email    string
	password string
	User
}

func NewAdmin(userFirstName, userLastName, userBirthdate string) (Admin, error) {
	if userFirstName == "" || userLastName == "" || userBirthdate == "" {
		return Admin{}, errors.New("First Name, Last Name and Birth Date cannot be empty.")
	}

	return Admin{
		email:    "example.com",
		password: "123456",
		User: User{
			firstName: userFirstName,
			lastName:  userLastName,
			birthdate: userBirthdate,
			createdAt: time.Now(),
		},
	}, nil
}
```
* By passing the type of `User` directly, it inherits all the field and methods from the `User`

6. Embedded Struct - Initialization 2
```go
type Admin struct {
	email    string
	password string
	User User
}
```
* It can also be initialized this way but later on when we need to access the field value inherited from the `User`, we have to something like `normalAdmin.User.firstName`
* Meanwhile, with initialization 1, it can be shortened to `normalAdmin.firstName`


## Miscellaneous with `Scan`
1. Limitation with `fmt.Scan()`
* Stop at white space, any value afterwards are stored in buffer that will be immediately scanned by the next call.
* Does not stop the input when enter is hit

2. Limitation with `fmt.Scanf()`
* Stop the input when the enter is hit
* But still breaks input by whitespaces

3. Solution:

```go
import "bufio"

var scanner = bufio.NewScanner(os.Stdin)

func getInput(inputText string) string {
    fmt.Printf("%s: ", inputText)
    scanner.Scan()
    return strings.TrimSpace(scanner.Text())
}
```


