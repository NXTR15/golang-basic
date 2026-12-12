package shortener

type MemoryStore struct {
	data map[string]Link
}

// Constructor for Golang
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		data: make(map[string]Link),
	}
}

func (store *MemoryStore) Create(link Link) error {
	store.data[link.Code] = link
	return nil
}

func (store *MemoryStore) Find(code string) (Link, error) {
	link, ok := store.data[code]
	if !ok {
		return link, ErrNotFound
	}

	return link, nil
}
