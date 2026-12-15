package player

//go:generate go run ./gen_template
//go:generate go run ../../../cmd/ownframegen -in temp/spotify-view.html -out view_gen.go -pkg player -bind View -func RenderSpotify

// styles are concatenated in this order for the responsive theme.
var styles = []string{
	"base.css", "sidebar.css", "topbar.css", "greeting.css",
	"shelf.css", "tracklist.css", "profile.css", "nowbar.css",
	"search.css", "library.css", "liked.css", "browse.css",
	"radio.css", "queue.css", "motion.css",
}
