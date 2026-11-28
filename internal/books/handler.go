package books

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// GetAlbums responds with the list of all albums as JSON.
func GetAlbumsHandler(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, GetAlbums())
}

// PostAlbum adds an album received in the request body.
func PostAlbumHandler(c *gin.Context) {
	var newAlbum Album

	if err := c.BindJSON(&newAlbum); err != nil {
		return
	}

	c.IndentedJSON(http.StatusCreated, PostAlbum(newAlbum))
}

// GetAlbumByIDHandler locates an album by its ID parameter.
func GetAlbumByIDHandler(c *gin.Context) {
	id := c.Param("id")

	if album, found := GetAlbumByID(id); found {
		c.IndentedJSON(http.StatusOK, album)
		return
	}
	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "album not found"})
}

// RegisterRoutes adds the album routes to a Gin engine.
func RegisterRoutes(router *gin.Engine) {
	router.GET("/albums", GetAlbumsHandler)
	router.GET("/albums/:id", GetAlbumByIDHandler)
	router.POST("/albums", PostAlbumHandler)
}
