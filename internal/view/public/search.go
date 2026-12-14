package public

// SearchPage shows what a search found, grouped by kind.
type SearchPage struct {
	Page

	Query    string // What was searched for, tidied.
	Searched bool   // False when there was nothing long enough to search for.
	Total    int
	Groups   []ResultGroup
}

// ResultGroup holds the results of one kind, such as hospitals.
type ResultGroup struct {
	Title   string
	Results []SearchResult
}

// SearchResult links to a page that matched.
type SearchResult struct {
	Name, Summary, Href string
}

// SearchTrail is the way from the home page to the search page.
var SearchTrail = []Link{{"Home", "/"}, {"Search", "/search"}}
