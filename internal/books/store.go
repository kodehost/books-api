package books

import "sync"

var (
	mu sync.RWMutex

	albums = []Album{
		{ID: "1", Title: "Blue Train", Artist: "John Coltrane", Price: 56.99},
		{ID: "2", Title: "Jeru", Artist: "Gerry Mulligan", Price: 17.99},
		{ID: "3", Title: "Sarah Vaughan and Clifford Brown", Artist: "Sarah Vaughan", Price: 39.99},
	}
)

// GetAlbums returns a copy of all albums.
func GetAlbums() []Album {
	mu.RLock()
	defer mu.RUnlock()

	result := make([]Album, len(albums))
	copy(result, albums)
	return result
}

// GetAlbumByID locates an album by ID.
func GetAlbumByID(id string) (Album, bool) {
	mu.RLock()
	defer mu.RUnlock()

	for _, album := range albums {
		if album.ID == id {
			return album, true
		}
	}
	return Album{}, false
}

// PostAlbum adds an album to the store and returns it.
func PostAlbum(album Album) Album {
	mu.Lock()
	defer mu.Unlock()

	albums = append(albums, album)
	return album
}
