package main

type Tree struct {
	ID          uint         `json:"id" gorm:"primaryKey"`
	Name        string       `json:"name"`
	Nodes       []Node       `json:"nodes"`
	Connections []Connection `json:"connections"`
}

type Node struct {
	ID       uint    `json:"id" gorm:"primaryKey"`
	TreeID   uint    `json:"treeId"`
	Title    string  `json:"title"`
	ImageURL string  `json:"imageUrl"`
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
}

type Connection struct {
	ID       uint `json:"id" gorm:"primaryKey"`
	TreeID   uint `json:"treeId"`
	FromNode uint `json:"fromNode"`
	ToNode   uint `json:"toNode"`
}
