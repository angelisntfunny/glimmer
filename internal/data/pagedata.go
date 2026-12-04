package data

type MetaTag struct {
	Name    string
	Content string
}

type PageData struct {
	Text         string
	Hash         string
	Status       int
	MetaTags     []MetaTag
	CanonicalURL string
}
