package main

import "fmt"

/*packages
should be a tree, cannot have cycles
can have a init function that executes before main
*/

/*
named typing
type x int
var a x
a = 12
b := 13 //int
a = b //wont match even though x has underlying int struct
a = x(b)//ok
*/

/* precedence of operations
There are only 5 level of precedence other than that its all left->right
1)Operators like multiplication:
	* / % << >> & &^
	b ^ b -> ^ is xor
	b &^ b -> ^ is not
	^b -> not

2) Operators like addition:
	+ - | ^
3) Comparision Operators:
	== != < <= > >=
4) Logical And:
	&&
5) Logical OR:
	||
*/

/*
parameter passed by value: numbers,boolean,arrays,structs

parameters passed by reference: &x,maps,slices,channels,strinsg(but they are immutable)

Actually all parameters are passed by value, if the thing that gets copied is a pointer or a descriptor,then the shared backing store(array,hashtable etc.)
can be changed through it. Thats why we think it as passed by "reference".
*/

/*defer function :
defer works in function scope not block scope.
for ex:
	func main(){
		for i:=0;i<=5;i++{
			if fs,err := os.Open(a.txt);err!=nil{
				defer fs.close()
			}
			//defer wont close the file as soon as i exit if loop, it exits after the main function
		}
	}
Its a double edged sword, so use when necessary.

defer's parameters are copied by value.
*/

/*
closure:

	a inner function closes over the outer function. closure is a runtime thing, the closure is not tht function that is inside, its the values its returned
	ex:
		func fib() func()int{
			a,b :=0,1
			return func()int{
				a,b = b,a+b
				return b
			}
		}
	here the anonymous function needs the values of a and b , so it is passed as reference and the value returned (b) is needed.
	when you do f := fib()
	here f is the closure because for fib to execute , it needs two things
		fib => env -> values of &a and &b
		    => function -> that does the actual logic
	also if you do g:= fib() and call f(),g(),f(),f(),g() they return the constant value because f has a copy of a and b and g has a copy of a and b.
	so in heap there exists two a and b.
	Each instance uses the same reference to the closed variable unless u pass it as a parameter or by creating a new variable within loop iteration.
	an actual example is in main.go
*/
func test() {
	for i := 0; i < 4; i++ {
		fmt.Printf("%d @ %p\n", i, &i)
	}
	//prints out 0 @ 0xc123012312
	//prints out 1 @ 0xc123012312
	//prints out 2 @ 0xc123012312
	//prints out 3 @ 0xc123012312
	//because i value just changes and its address remains the same.
	//but what if
	s := make([]func(), 4)
	for i := 0; i < 4; i++ {
		s[i] = func() {
			fmt.Printf("%d @ %p\n", i, &i)
		}
	}
	for i := 0; i < 4; i++ {
		s[i]()
	}
	//prints out 4 @ 0xc123012312
	//prints out 4 @ 0xc123012312
	//prints out 4 @ 0xc123012312
	//prints out 4 @ 0xc123012312
	//this is because here i is passed as reference and i's value changes to 4 before exiting our for condition and that value is used
	//but what if
	t := make([]func(), 4)
	for i := 0; i < 4; i++ {
		j := i //closure capture
		t[i] = func() {
			fmt.Printf("%d @ %p\n", j, &i)
		}
	}
	for i := 0; i < 4; i++ {
		t[i]()
	}
	//prints out 0 @ 0xc123012312
	//prints out 1 @ 0xc123012234
	//prints out 2 @ 0xc1230982312
	//prints out 3 @ 0xc12312398809
	//this is beacuse everytime the for loop runs it creates a new var j which has no relation to i and its value is stored.
}

/*
for loop:
for i,thing := range things{}
here thing is a copy, if you change the value, it wont be reflected.So,use the index if you wanna change it.
//before go1.22 , thing was a pointer to value, so it changes its value through the loop.
*/

/*
Interfaces:
	method declarations should be in the same package where the interface is declared, so it allows a package importing the type to know all the methods
	at compile time.
	But we can extend them in a new package through embedding.
	an interface has 2 things,
	->value or pointer of some type
	->pointer to type information so the correct actual method can be identified.
	an interface is truly nil if both the type and ptr are nil
	error is an interface
	an empty interface is satisfied by anything interface{}
	thats why fmt.Prinf(f string,args ...interface{}) we can print anything that is passed (int,struct,bool)
	however to find the actualy type we need to use reflection.
*/

/*
Composition:
	type Pair struct{
	Path string
	Hash string
	}
	type PairLength struct{
	Pair
	Length int
	}
	p := PairLength{Path{"ssadf","/adsasd"},123}
	fmt.Println(p.Path,p.Length) // you dont need to say p.Pair.Path or something
	because when you emmbed a struct inside a struct the values of the innerstruct gets "promoted".
	it applies to methods also.
	Even if the embedded struct is pointer to something, its methods and variables are still promoted.
*/

/*
Error:
	An interface
	type error interface{
	func Error() string
	}
	we can compare it to nil , to find out if we have made an error.
	we can create custom Errors by implementing Error()
	errors.Is (err,os.ErrPermission) -> checks the value of err
	errors.As -> checks if the type is similar
*/

/*
Currying:
	Currying takes a function and reduces its argument count by one
	(one argument gets bound and a new function is returned)
	for eg:
		func Add(a,b int) int{
			return a+b
		}
		func AddtoA(a int) func(int) int{
			return func(b int) int{
				return Add(a,b)
		}
		addTo1 := AddtoA(1)
		fmt.Println(Add(1,2) == addto1(2))

	In a sense, method values are two pointer functions
	func(a point) distance( q point) int{
	return a.x - q.x + a.y - q.y;
	}
*/

/*
variable parameter Length:
	func hello(x int, y ...int){}
	only the last paramter can be varaible. because as you know if there are multiple we can know which one belongs to which.
	arr := []int{1,2,3}
	you canot do hello(1,arr) but hello(1,arr...) here ... is spread or unpack.
*/
