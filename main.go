package main 
import(
	"fmt"
	"flag"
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

	fmt.Println("starting caching proxy")
	fmt.Println("port:",*port)
	fmt.Println("origin:",*origin)
}