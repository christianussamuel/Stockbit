package router

import "os"

var (
	OMDBAPIKEY = os.Getenv("OMDB_API_KEY")
	URL_FORMAT = "http://www.omdbapi.com/?apikey=%s&s=%s&page=%d"
)
