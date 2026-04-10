package handlers

import (
	"net/http"
	"ecohub/database"
	"ecohub/models"
	"github.com/gin-gonic/gin"
)

func GetPoints(c *gin.Context) {
	var points []models.SafePoint
	database.DB.Find(&points)
	c.JSON(http.StatusOK, points)
}

func CreatePoint(c *gin.Context) {
	var input models.SafePoint
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "error"})
		return
	}
	database.DB.Create(&input)
	c.JSON(http.StatusCreated, input)
}

func GetPoint(c *gin.Context) {
	var point models.SafePoint
	if err := database.DB.First(&point, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "error"})
		return
	}
	c.JSON(http.StatusOK, point)
}

func UpdatePoint(c *gin.Context) {
	var point models.SafePoint
	if err := database.DB.First(&point, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "error"})
		return
	}
	var input models.SafePoint
	c.ShouldBindJSON(&input)
	database.DB.Model(&point).Updates(input)
	c.JSON(http.StatusOK, point)
}

func DeletePoint(c *gin.Context) {
	database.DB.Delete(&models.SafePoint{}, c.Param("id"))
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func GetShagymdar(c *gin.Context) {
	var shagymdar []models.Shagym
	database.DB.Find(&shagymdar)
	c.JSON(http.StatusOK, shagymdar)
}

func CreateShagym(c *gin.Context) {
	var input models.Shagym
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "error"})
		return
	}
	database.DB.Create(&input)
	c.JSON(http.StatusCreated, input)
}

func GetIscaralar(c *gin.Context) {
	var iscaralar []models.EcoIscara
	database.DB.Find(&iscaralar)
	c.JSON(http.StatusOK, iscaralar)
}

func CreateIscara(c *gin.Context) {
	var input models.EcoIscara
	c.ShouldBindJSON(&input)
	database.DB.Create(&input)
	c.JSON(http.StatusCreated, input)
}

func GetNews(c *gin.Context) {
	var news []models.Janaq
	database.DB.Find(&news)
	c.JSON(http.StatusOK, news)
}
