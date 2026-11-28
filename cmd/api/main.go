package main

import (
	"github.com/gin-gonic/gin"
	"github.com/kodehost/books-api/internal/books"
)

func main() {
	router := gin.Default()
	books.RegisterRoutes(router)
	_ = router.Run(":8080")
}
