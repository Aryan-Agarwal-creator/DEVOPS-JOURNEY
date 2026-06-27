package main

import (
	"fmt";
	"encoding/json";
	"net/http";
	"strconv";
	"strings";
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

func getUserByID( w http.ResponseWriter, r *http.Request){
    w.Header().Set("Content-Type","application/json")
    parts := strings.Split(r.URL.Path,"/")
    
    if (len(parts)!=3){
        http.Error(w, "Invalid URL", http.StatusBadRequest)
        return
    }
    
    id,err := strconv.Atoi(parts[2])
    if (err!=nil){
        http.Error(w, "Invalid URL", http.StatusBadRequest)
        return
    }
    
    for _,user := range users{
        if (user.ID == id){
            json.NewEncoder(w).Encode(user)
            return
        }
    }
    http.Error (w,"User Not Found", http.StatusNotFound)
}

func getUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func heathCheck(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, `{"status":"ok","service":"user-service"}`)
	fmt.Fprintf(w, r)
	
}

func main() {
	http.HandleFunc("/users",getUsers)
	http.HandleFunc("/health",heathCheck)
	http.HandleFunc("/users/",getUserByID)
	fmt.Println("User service running on :8080") 
	http.ListenAndServe(":8080", nil)	
}
