package main

import (
	"fmt"
	"net/http"
)

func main(){
	urls := []string{"https://google.com", "https://githbub.com", "https://youtube.com"}
	for i := range len(urls) {
		response, err := http.Get(urls[i])
		if err != nil {
			fmt.Println(urls[i], "n'est pas accessible.")
			continue
		}
		defer response.Body.Close()

		switch response.StatusCode {
			case 200:
				fmt.Println(urls[i], "est en ligne.")
			default:
				fmt.Println(urls[i], "a répondu avec le code: ", response.StatusCode)
		}
	}
}
