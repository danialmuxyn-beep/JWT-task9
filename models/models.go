package models

import "gorm.io/gorm"

type Task struct {
	gorm.Model
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status" gorm:"default:'pending'"`
	DueDate     string `json:"due_date"`
}

type Category struct {
	gorm.Model
	Name        string `json:"name"`
	Description string `json:"description"`
}

type Project struct {
	gorm.Model
	Name        string `json:"name"`
	Description string `json:"description"`
	Deadline    string `json:"deadline"`
}

type Note struct {
	gorm.Model
	Title   string `json:"title"`
	Content string `json:"content"`
}

type User struct {
	gorm.Model
	Email    string `json:"email" gorm:"unique"`
	Password string `json:"password"`
	Role     string `json:"role" gorm:"default:'user'"`
}
