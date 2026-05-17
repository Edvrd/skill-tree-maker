package main

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/http"
)

func GetTrees(c *gin.Context) {
	var trees []Tree

	db.Preload("Nodes").Preload("Connections").Find(&trees)

	c.JSON(http.StatusOK, trees)
}

func GetTree(c *gin.Context) {
	id := c.Param("id")

	var tree Tree

	result := db.Preload("Nodes").Preload("Connections").First(&tree, id)

	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Tree not found"})
		return
	}

	c.JSON(http.StatusOK, tree)
}
func CreateTree(c *gin.Context) {
	var tree Tree

	if err := c.BindJSON(&tree); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	db.Create(&tree)

	c.JSON(http.StatusCreated, tree)
}
func UpdateTree(c *gin.Context) {
	id := c.Param("id")

	var existing Tree

	if err := db.First(&existing, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Tree not found"})
		return
	}

	var updated Tree

	if err := c.BindJSON(&updated); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	db.Where("tree_id = ?", existing.ID).Delete(&Node{})
	db.Where("tree_id = ?", existing.ID).Delete(&Connection{})

	existing.Name = updated.Name
	existing.Nodes = updated.Nodes
	existing.Connections = updated.Connections

	db.Session(&gorm.Session{FullSaveAssociations: true}).Updates(&existing)

	c.JSON(http.StatusOK, existing)
}
func DeleteTree(c *gin.Context) {
	id := c.Param("id")

	db.Delete(&Tree{}, id)

	c.JSON(http.StatusOK, gin.H{"message": "Deleted"})
}
