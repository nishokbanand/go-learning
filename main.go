package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"os"
)

//GO has GC and memory management but unlike java where it needs a jvm that manages it (it costs huge memory). It has a runtime in every executable
//that takes of gc and has small memory footprint.

func main() {
	/* fallthrough()
	os := "Mac OS X"
	var creater string
	switch os {
	case "Mac OS X":
		fmt.Println("here")
		fallthrough
	case "Mac OS":
		fmt.Println("here")
		fallthrough
	case "mac":
		creater = "steve"
	}
	fmt.Println(creater)*/
	// fmt.Printf("hello %s\n", os.Args[1:])
	/* result := strings.Join([]string{"nishok", "anand"}, "hello")
	strings.Join adds seperator between the elements
	fmt.Println(hello.SayHello(os.Args[1:]))*/

	/* a := 2
	 b := 3.2
	 fmt.Printf("a: %10T %[1]v\n", a)
	8 is the column length
	[1] is the 2nd parameter which in this case is a
	[0] parameter is the printf statement
	 fmt.Printf("b: %10T %[1]v\n", b)
	// var val int
	// fmt.Fscanf(os.Stdin, "hell %d", &val)
	// fmt.Fprint(os.Stderr, val)
	*/

	/*strings are immutable,
	s:= "hello" here s is a descriptor,
	type string struct{
	 pointer to data
	 length
	}
	u can concatinate strings because it will create a new copy of the original string and squash the new value and point to it
	 but u can't do s[0] = 'a'
	replace a word
	// split := strings.Split(os.Args[1], "matt")
	// result := strings.Join(split, "ed")
	// fmt.Println(result)
	*/

	/*Arrays
	when you have an array a := [3]int{1,2,3} || a:= [...]int{1,2,3} here ... is replaced by the length of whatever we give in initializer.
	and try to copy b = a, unlike string where descriptor could just point to the original, arrays make a copy.(which could be costly)
	thats why we use slices
	//an example of array is that for des initial vector we use a 64 length array
	*/

	/*Slices
			slices are more like strings,
			type slice struct{
			data *pointer to the array
			length
			capacity
		}
		when you try to assign b := a (where a is slice), we only get the descriptor copied and so both a and b point to the same data,
		and when b is changed, so does a


		There is a difference between a nil slice and a empty slice.
		nil slice returns null as it has no storage allocated
		but an empty slice returns [] as it has storage but no values in it
		var []nil_slice
		empty_slice = make([],0,5) //length 0,capacity 5
		so if you do
		if (slice == nil) //to check if the slice is empty or not
		it is wrong because it could be an empty slice.
		so do this, if (len(slice)==0)
		you can append to a nil slice. it will get storage and get values copied into it.

	WTF moment:
		1)a := [3]int{0,1,2}
		b := a[:1]

		fmt.Println("a = ",a) // a = [0,1,2]
		fmt.Println("b = ",b) // b = [0]

		when i do
		c := b[0:2]
		fmt.Println("c = ",c) // c = [0,1]
		fmt.Println(len(c), cap(c)) // 2 , 3
		fmt.Println(len(b), cap(b)) // 1 , 3

	// how did this happen, because when i do a slice of a, the capacity gets copied.
	// so b has a length of 1 and capacity of 3.
	so to get out of this, use the capacity when you make a slice or
		d := a[0:1:1] // length and capacity (i,j,k) => j-i (len) => k-i => capacity
		fmt.Println(len(d), cap(d)) // 1,1

		2) it is better not to point to a value in a slice because if the slice gets reallocated and grows beyond capacity, it may be in a different address.
			So, the var pointing to the value becomes a stale pointer.
	*/

	/* slices vs arrays
	slice								Array
	variable length						length fixed at compile time
	passed by referenece				passed by value
	cannot be comparable				can be comparable (==)
	cannot be used as mapkeys			can be used as map keys (as we can compare them)
	has append,copy helper				-
	mostly used in func paramters		mostly used as psuedo constants
	*/
	// a := [2]int{1, 2}
	// b := []int{}
	// b = a[0:2]
	// b[0] = 10
	// fmt.Println(a)
	// fmt.Println(b)
	//a noice way to change values of an array is to create a slice out of it and change the slice

	/*maps
		internally hashtables
		u can read from an empty or nil map but can't write to a nil map
	maps are passed by reference, so can't copy but we can update
	keys for maps should have == or != operaters satisfied (strings,numbers,arrays) CAN'T USE SLICES or MAPS
	maps can't be comparable but we can compare it to nil

	// var p map[string]int      //nil, no storage
	// m := make(map[string]int) //no-nil, but empty
	// fmt.Println(m["hello"])   //0
	// fmt.Println(p["hello"])   //0
	// // p["hello"] = 1            // cant do this because the map has no storage
	// m["hello"] = 1 // we can do this because we have space
	// if c, ok := m["hello"]; ok {
	// 	fmt.Println(c)
	// 	//do something
	// }

	you cannot get the address of the value in a map, because when you insert or delete a value in map, it can re-arrange itself
	since its a hashtable. when you try to access it , it may not be  a danglin pointer but it can point to a out of scope map value

	so when you have a map[...]struct{} u generally create it to be a pointer
	map[...]*struct{}.

	This is done because it is the safest way to access values in a map, //go issue 3117




	//example
	get a list of words and sort them by the occurence
	words := make(map[string]int)
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Split(bufio.ScanWords)
	for scanner.Scan() {
		words[scanner.Text()]++
	}
	fmt.Println(words)
	type kv struct {
		k string
		v int
	}
	ss := []kv{}
	for k, v := range words {
		ss = append(ss, kv{k, v})
	}
	sort.Slice(ss, func(i, j int) bool { //this is an example of closure.
		return ss[i].v > ss[j].v
	})
	for _, v := range ss {
		fmt.Println(v)
	}
	*/
	// items := [][2]byte{{1, 2}, {3, 4}, {5, 6}}
	// a := [][]byte{}
	// for _, item := range items {
	// 	// c := make([]byte, 0, len(item))
	// 	// copy(c, item[:])
	// 	a = append(a, item[:])
	// }
	// fmt.Println(a)
	var resp1, resp2 responsewrapper
	if err := json.Unmarshal([]byte(j1), &resp1); err != nil {
		log.Fatal(err)
	}
	// fmt.Printf("%#v", resp1.response)
	if err := json.Unmarshal([]byte(j2), &resp2); err != nil {
		log.Fatal(err)
	}
	// fmt.Printf("%#v", resp2.response)
}

//this works because unmarshal.json usually takes the value's UnmarshalJSON method, here being responsewrapper

func (resp *responsewrapper) UnmarshalJSON(b []byte) (err error) {
	var raw map[string]interface{}
	err = json.Unmarshal(b, &resp.response)
	err = json.Unmarshal(b, &raw)
	switch resp.Item {
	case "album":
		inner, ok := raw["album"].(map[string]interface{})
		if ok {
			if album, ok := inner["title"].(string); ok {
				resp.Album = album
			}
		}
	case "song":
		inner, ok := raw["song"].(map[string]interface{})
		if ok {
			if title, ok := inner["title"].(string); ok {
				resp.Title = title
			}
			if artist, ok := inner["artist"].(string); ok {
				resp.Artist = artist
			}
		}
	}
	return err
}

type response struct {
	Item   string `json:"item"`
	Album  string
	Title  string
	Artist string
}
type responsewrapper struct {
	response
}

var j1 = `{
	"item":"album",
	"album": {"title":"dark side of the moon"}
}`
var j2 = `{
	"item":"song",
	"song": {"title":"Bella Donna","artist":"Stevie Nicks"}
}`

/*
enums:
	there is no specific keyword in go. u generally use it as const.
	type greetings int
	const (
		hello words = iota
		hi
		hola
		annyeoonghaseyo
	)
	iota is a magic operator in go , it increments its value automatically from 0. (block scoped)
	to ignore the 0 value,we generally assign _ greeting s= iota
*/

/*
reflection:

	for an interface{}, it can accept anything but sometimes we need to get the exact type of it.
	so we use reflection (downcasting).
	example:
*/
func decodeer(filename string) []string {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println(err)
	}
	decoder := json.NewDecoder(file)
	var ccstring []string
	decoder.Decode(&ccstring)
	return ccstring
}
func Filter() {
	failedCodes := decodeer("/Users/nb18/Library/CloudStorage/OneDrive-UHG/Desktop/failedClientCodes.json")
	present_config := decodeer("/Users/nb18/Library/CloudStorage/OneDrive-UHG/Desktop/present_config.json")
	expired := decodeer("/Users/nb18/Library/CloudStorage/OneDrive-UHG/Desktop/expired.json")
	present_config = append(present_config, expired...)
	codemap := make(map[string]struct{})
	fmt.Println(len(failedCodes))
	fmt.Println(len(present_config))
	for _, exp := range present_config {
		codemap[exp] = struct{}{}
	}
	resultFile, _ := os.OpenFile("notfound.json", os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0644)
	writer := bufio.NewWriter(resultFile)
	// var result []string
	for _, code := range failedCodes {
		if _, found := codemap[code]; !found {
			writer.WriteString(code + "\n")
			// result = append(result, code)
		}
	}
	writer.Flush()
	// fmt.Println(len(result))
	defer resultFile.Close()
}
