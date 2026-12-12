package shortener

import "errors"

var ErrNotFound = errors.New("Link tidak ditemukan!")

// Dataclass
type Link struct {
	Code string
	URL  string
}

// Interface Link
type Store interface {
	Save(link Link) error
	Find(code string) (Link, error)
}

// Getter method
func (link Link) GetShortURL() string {
	return "https://short.en/" + link.Code
}
