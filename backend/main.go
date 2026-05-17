package main

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var db *gorm.DB

func main() {
	var err error

	db, err = gorm.Open(sqlite.Open("database.db"), &gorm.Config{})

	if err != nil {
		panic("failed to connect database")
	}

	db.AutoMigrate(&Tree{}, &Node{}, &Connection{})

	r := gin.Default()

	r.Use(cors.Default())

	r.GET("/trees", GetTrees)
	r.GET("/trees/:id", GetTree)
	r.POST("/trees", CreateTree)
	r.PUT("/trees/:id", UpdateTree)
	r.DELETE("/trees/:id", DeleteTree)

	r.Run(":8080")
}
