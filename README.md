# philms
A very simple CLI app to fetch some basic lists from TMDb.  More features on the way...!

## Steps to run
- Clone this repository.
- In your terminal, run `go mod tidy`.  This is to resolve the dependencies.
- Create an account on TMDB & copy the API key into `api-key.sh` in the same directory.  There is no other easy way to do this since TMDb doesn't allow a commercial API for free - even for a small set of users, otherwise, I would have loved to host this on a small server.
- Then run the `run.sh` script.  This application takes in the arguments as the *type* of list to fetch: popular/now playing/top rated/upcoming.  Some of these lists also change based on the region of the users.  However, as of now this application only fetches from the US region.  If you're confident, change it from within the code.  I'll be adding this feature too soon.

https://roadmap.sh/projects/tmdb-cli

