package controllers

import (
	"huadianshijian/config"
	"huadianshijian/models"
	"huadianshijian/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetFlowers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	categoryID := c.Query("category")
	keyword := c.Query("keyword")
	sort := c.DefaultQuery("sort", "default")
	status := c.DefaultQuery("status", "1") // default only show listed

	if page < 1 {
		page = 1
	}
	if size < 1 || size > 50 {
		size = 10
	}

	db := config.DB.Model(&models.Flower{}).Where("status = ?", status)

	if categoryID != "" {
		catID, _ := strconv.Atoi(categoryID)
		// Check if this is a parent category (has children)
		var childCount int64
		config.DB.Model(&models.Category{}).Where("parent_id = ?", catID).Count(&childCount)
		if childCount > 0 {
			// Get all child IDs
			var childIDs []uint
			config.DB.Model(&models.Category{}).Where("parent_id = ?", catID).Pluck("id", &childIDs)
			childIDs = append(childIDs, uint(catID))
			db = db.Where("category_id IN ?", childIDs)
		} else {
			db = db.Where("category_id = ?", categoryID)
		}
	}
	if keyword != "" {
		db = db.Where("name LIKE ? OR meaning LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	switch sort {
	case "price_asc":
		db = db.Order("price ASC")
	case "price_desc":
		db = db.Order("price DESC")
	case "sales", "sales_desc":
		db = db.Order("sales_count DESC")
	default:
		db = db.Order("created_at DESC")
	}

	var total int64
	db.Count(&total)

	var flowers []models.Flower
	db.Offset((page - 1) * size).Limit(size).Find(&flowers)

	// Fill category name
	for i := range flowers {
		var cat models.Category
		if err := config.DB.Select("name").First(&cat, flowers[i].CategoryID).Error; err == nil {
			flowers[i].CategoryName = cat.Name
		}
	}

	utils.Success(c, gin.H{
		"list":  flowers,
		"total": total,
		"page":  page,
		"size":  size,
	})
}

func GetFlowerDetail(c *gin.Context) {
	id := c.Param("id")
	var flower models.Flower
	if err := config.DB.First(&flower, id).Error; err != nil {
		utils.NotFound(c, "花卉不存在")
		return
	}

	var cat models.Category
	if err := config.DB.Select("name").First(&cat, flower.CategoryID).Error; err == nil {
		flower.CategoryName = cat.Name
	}

	utils.Success(c, flower)
}

func GetRecommendedFlowers(c *gin.Context) {
	var flowers []models.Flower
	config.DB.Where("status = 1 AND is_recommended = 1").Order("created_at DESC").Find(&flowers)

	for i := range flowers {
		var cat models.Category
		if err := config.DB.Select("name").First(&cat, flowers[i].CategoryID).Error; err == nil {
			flowers[i].CategoryName = cat.Name
		}
	}

	utils.Success(c, flowers)
}

func GetCategories(c *gin.Context) {
	// Return parent categories with their children nested
	var parents []models.Category
	config.DB.Where("parent_id IS NULL").Order("sort_order ASC").Find(&parents)
	for i := range parents {
		var children []models.Category
		config.DB.Where("parent_id = ?", parents[i].ID).Order("sort_order ASC").Find(&children)
		parents[i].Children = children
	}
	utils.Success(c, parents)
}
