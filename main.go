package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
)
func main(){
	port :=flag.Int("port",3000, "port to run proxy on")
	origin :=flag.String("origin","","origin server url")
	clearCache :=flag.Bool("clear-cache",false, "clear cache")
	flag.Parse()


	if *clearCache{
		fmt.Println("cache cleared")
		return
	}

	if *origin==""{
	fmt.Println("Error: --origin is required")
		os.Exit(1)
	}
	http.HandleFunc("/",func(w http.ResponseWriter,r *http.Request){
		targetURL :=*origin + r.URL.RequestURI()
		req, err := http.NewRequest(
			r.Method,
			targetURL,
			r.Body,

		)
		if err !=nil{
			http.Error(w , err.Error(),http.StatusInternalServerError)
			return
		}
		req.Header = r.Header.Clone()
		Client :=&http.Client{}
		resp, err :=Client.Do(req)

			if err != nil{
				http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()
		for Key, value :=range resp.Header{
			for _,v :=range value{
				w.Header().Add(Key,v)
			}
		}
		w.WriteHeader(resp.StatusCode)
		body, err := io.ReadAll(resp.Body)
		if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Write(body)

	})
	address := fmt.Sprintf(":%d", *port)

	fmt.Println("Starting caching proxy")
	fmt.Println("Listening on", address)

	err := http.ListenAndServe(address, nil)
	if err != nil {
		fmt.Println("Server error:", err)
	}
}