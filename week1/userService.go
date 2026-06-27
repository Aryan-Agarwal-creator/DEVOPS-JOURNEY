package main

import (
	"fmt";
	"encoding/json";
	"net/http";
)

type User struct {
	ID int `json:"id"`
	NAME string `json:"name"`
	EMAIL string `json:"email"`
}

var users = []User{
	{ID : 1,
	NAME: "Aryan Agarwal",
	EMAIL: "aryanagarwal7612@gmail.com",
	},
	{ID : 2 ,
	NAME: "Rashi Bajpai",
	EMAIL: "bajpairashi1404@gmail.com",
	},

}

func getUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func heathCheck(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, `{"status":"ok","service":"user-service"}`)
}

func main() {
	http.HandleFunc("/users",getUsers)
	http.HandleFunc("/health",heathCheck)
	fmt.Println("User service running on :8080") 
	http.ListenAndServe(":8080", nil)	
}
