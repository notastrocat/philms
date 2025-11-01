package main

import (
	"fmt"
	"os"

	"github.com/cyruzin/golang-tmdb"
)

var (
	baseURL string
	tmdbClient *tmdb.Client
)

func InitClient() bool {
	var err error
	tmdbClient, err = tmdb.Init(os.Getenv("API_KEY"))
	if err != nil {
		fmt.Println(err)
	}

	// tmdbClient.SetAlternateBaseURL()

	baseURL = tmdbClient.GetBaseURL()

	return true
}

func Search(query string) {
	options := make(map[string]string)
	options["language"] = "en-US"
	// options["region"] = "US"

	res, err := tmdbClient.GetSearchMulti(query, options)
	if err != nil {
		fmt.Println(err)
		return
	}

	if res != nil {
		fmt.Println()
		for _, v := range res.Results {
			switch v.MediaType {
			case "movie":
				var releaseDate string
				if v.ReleaseDate != "" {
					releaseDate = v.ReleaseDate[0:4]
				}
				fmt.Printf("Movie: %s (%s)\n", v.Title, releaseDate)
			case "tv":
				var firstAirDate string
				if v.FirstAirDate != "" {
					firstAirDate = v.FirstAirDate[0:4]
				}
				fmt.Printf("TV Show: %s (%s)\n", v.Name, firstAirDate)
			case "person":
				fmt.Printf("Person: %s\n", v.Name)
			default:
				fmt.Printf("Other: %s\n", v.MediaType)
			}
		}
	} else {
		fmt.Println("No results found.")
	}
}

func GetMovie(movieID int) {
	movie, err := tmdbClient.GetMovieDetails(movieID, nil)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Printf("%s (%s)", movie.Title, movie.ReleaseDate[0:4])
	fmt.Println(movie.Tagline)
}

func Populars() {
	options := make(map[string]string)
	options["region"] = "US"
	res, err := tmdbClient.GetMoviePopular(nil)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(InfoStyle.Render("Popular Movies: -"))
	for _, v := range res.Results {
		fmt.Printf("Movie: %s (%s)\n", v.Title, v.ReleaseDate[0:4])
	}
}

func NowPlaying() {
	options := make(map[string]string)
	options["region"] = "US"
	res, err := tmdbClient.GetMovieNowPlaying(nil)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(InfoStyle.Render("Now Playing Movies: -"))
	for _, v := range res.Results {
		fmt.Printf("Movie: %s (%s)\n", v.Title, v.ReleaseDate[0:4])
	}
}

func TopRated() {
	options := make(map[string]string)
	options["region"] = "US"
	res, err := tmdbClient.GetMovieTopRated(nil)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(InfoStyle.Render("Top Rated Movies: -"))
	for _, v := range res.Results {
		fmt.Printf("Movie: %s (%s)\n", v.Title, v.ReleaseDate[0:4])
	}
}

func Upcoming() {
	options := make(map[string]string)
	options["region"] = "US"
	res, err := tmdbClient.GetMovieUpcoming(options)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(InfoStyle.Render("Upcoming Movies: -"))
	for _, v := range res.Results {
		fmt.Printf("Movie: %s (%s)\n", v.Title, v.ReleaseDate[0:4])
	}
}
