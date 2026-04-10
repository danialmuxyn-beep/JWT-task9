package handlers

import (
	"net/http"
	"todoapi/database"
	"todoapi/models"
	"github.com/gin-gonic/gin"
)

func GetTasks(c *gin.Context) {
	var tasks []models.Task
	database.DB.Find(&tasks)
	c.JSON(http.StatusOK, tasks)
}

func CreateTask(c *gin.Context) {
	var input models.Task
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "error"})
		return
	}
	database.DB.Create(&input)
	c.JSON(http.StatusCreated, input)
}

func GetTask(c *gin.Context) {
	var task models.Task
	if err := database.DB.First(&task, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "error"})
		return
	}
	c.JSON(http.StatusOK, task)
}

func UpdateTask(c *gin.Context) {
	var task models.Task
	if err := database.DB.First(&task, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "error"})
		return
	}
	var input models.Task
	c.ShouldBindJSON(&input)
	database.DB.Model(&task).Updates(input)
	c.JSON(http.StatusOK, task)
}

func DeleteTask(c *gin.Context) {
	database.DB.Delete(&models.Task{}, c.Param("id"))
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func GetCategories(c *gin.Context) {
	var categories []models.Category
	database.DB.Find(&categories)
	c.JSON(http.StatusOK, categories)
}

func CreateCategory(c *gin.Context) {
	var input models.Category
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "error"})
		return
	}
	database.DB.Create(&input)
	c.JSON(http.StatusCreated, input)
}

func GetProjects(c *gin.Context) {
	var projects []models.Project
	database.DB.Find(&projects)
	c.JSON(http.StatusOK, projects)
}

func CreateProject(c *gin.Context) {
	var input models.Project
	c.ShouldBindJSON(&input)
	database.DB.Create(&input)
	c.JSON(http.StatusCreated, input)
}

func GetNotes(c *gin.Context) {
	var notes []models.Note
	database.DB.Find(&notes)
	c.JSON(http.StatusOK, notes)
}
