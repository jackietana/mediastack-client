package main

import (
	"fmt"
	"log"
	"time"

	"github.com/jackietana/mediastack-client/mediastack"
)

const URL = "https://api.mediastack.com/v1"

func main() {
	mediastackClient, err := mediastack.NewClient(time.Second * 10)
	if err != nil {
		log.Fatal(err)
	}

	result, err := mediastackClient.Ping(URL)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)

	news, err := mediastackClient.GetNews(URL + "/news")
	if err != nil {
		log.Fatal(err)
	}
	for _, n := range news {
		fmt.Println(n.Info())
	}

	sources, err := mediastackClient.GetSources(URL + "/sources")
	if err != nil {
		log.Fatal(err)
	}
	for _, s := range sources {
		fmt.Println(s.Info())
	}

	source, err := mediastackClient.GetRandomSource(URL + "/sources")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(source.Info())

	newsItem, err := mediastackClient.GetRandomNews(URL + "/news")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(newsItem.Info())
}
