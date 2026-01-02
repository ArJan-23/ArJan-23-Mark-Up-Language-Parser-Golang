
# Mark-Up Language Parser in Golang.

## Usage: 

````go
package main
import (
	"fmt"
	"mulp/mulp"
)

func main() {
	var data string = `
		<div class="main">
			<div class="tools"></div>
			<input id="inp" autocomplete="off"/>
			<div id="submit-button"> add</div>
			<div id="block-list"></div>
		</div> 
	`
	d:= mulp.MULD{}
	d.Data = mulp.Parse(&data)
	fmt.Println(d,"\n")
	fmt.Println(mulp.Stringify(&d.Data))
}
````

## Types:

````go
type Prop struct{Name string; Value string} // Properties
````

````go
type Tag struct{
  Name, InnerText string
  Props []Prop
  Children []Tag
  Type byte 
}
````

````go
type MULD struct{Data []Tag} // Mark-Up Language Data Structure
````


