package main

import (
	"net/http"
	"sync"
)

func main() {
	var urls = []string{
		"http://google.com",
		"http://somesite.com",
		"http://non-existent.domain.tld",
		"https://ya.ru",
		"http://ya.ru",
		"http://ёёёё",
	}

	ch := make(chan string)
	wg := &sync.WaitGroup{}

	for _, url := range urls {
		wg.Add(1)
		go checkUrl(url, ch, wg)
	}

	go func() {
		wg.Wait()
		close(ch)
	}()

	for result := range ch {
		println(result)
	}

}

func checkUrl(url string, ch chan string, wg *sync.WaitGroup) {
	defer wg.Done()
	r, e := http.Get(url)
	if e != nil {
		ch <- url + "is error" + e.Error()
	} else {
		if r.StatusCode != 200 {
			ch <- url + "is not 200"
		} else {
			ch <- url + "is ok"
		}
	}
}
