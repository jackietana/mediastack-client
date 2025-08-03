# mediastack-client
Http-client for The mediastack API.
```go
func main() {
	// init http-client
	mediastackClient, err := mediastack.NewClient(time.Second * 10)
	if err != nil {
		log.Fatal(err)
	}

	// ping API without api key
	result, err := mediastackClient.Ping(URL)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result)

	// retrieve a list of news
	news, err := mediastackClient.GetNews(URL + "/news")
	if err != nil {
		log.Fatal(err)
	}
	for _, n := range news {
		fmt.Println(n.Info())
	}

	// retieve a list of sources
	sources, err := mediastackClient.GetSources(URL + "/sources")
	if err != nil {
		log.Fatal(err)
	}
	for _, s := range sources {
		fmt.Println(s.Info())
	}

	// retrieve a random news item
	newsItem, err := mediastackClient.GetRandomNews(URL + "/news")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(newsItem.Info())

	// retieve a random source item
	source, err := mediastackClient.GetRandomSource(URL + "/sources")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(source.Info())
}
```