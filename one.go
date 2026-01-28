package main

import (
	"encoding/json"
	"fmt"
	"reflect"
)

func find(ans interface{}, input string) {
	v := reflect.ValueOf(ans)
	t := reflect.TypeOf(ans)

	switch v.Kind() {

	case reflect.Map:
		fmt.Printf("%s Type: %v\n", input, t)

		for _, key := range v.MapKeys() {
			fmt.Printf("%sKey: %v\n", input+" ", key)
			find(v.MapIndex(key).Interface(), input+" ")
		}

	case reflect.Slice:
		fmt.Printf("%s Type: %v\n", input, t)

		for i := 0; i < v.Len(); i++ {
			fmt.Printf("%sIndex %d:\n", input+" ", i)
			find(v.Index(i).Interface(), input+" ")
		}

	default:
		fmt.Printf("%sType: %v | Value: %v\n", input, t, ans)
	}
}

func main() {
	inputStr := `{		
"name" : "Tolexo Online Pvt. Ltd",
"age_in_years" : 8.5,
"origin" : "Noida",
"head_office" : "Noida, Uttar Pradesh",
"address" : [
{
"street" : "91 Springboard",
"landmark" : "Axis Bank",
"city" : "Noida",
"pincode" : 201301,
"state" : "Uttar Pradesh"
},
{
"street" : "91 Springboard",
"landmark" : "Axis Bank",
"city" : "Noida",
"pincode" : 201301,
"state" : "Uttar Pradesh"
}
],
"sponsers" : {
"name" : "One"
},
"revenue" : "19.8 million$",
"no_of_employee" : 630,
"str_text" : ["one","two"],
"int_text" : [1,3,4]
}`

	var data interface{}

	err := json.Unmarshal([]byte(inputStr), &data)

	if err != nil {
		fmt.Println("Error Parsing JSON:", err)
		return
	}

	find(data, " ")

}
