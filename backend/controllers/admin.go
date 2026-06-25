package controllers

import (
	"fmt"
	"log"
	"path/filepath"
	"time"

	"huadianshijian/config"
	"huadianshijian/models"
	"huadianshijian/utils"

	"github.com/gin-gonic/gin"
)

// ==================== Dashboard ====================

func GetDashboard(c *gin.Context) {
	var todayRevenue float64
	var todayOrders, newUsers, lowStock, pendingOrders int64

	today := time.Now().Format("2006-01-02")
	todayStart := today + " 00:00:00"
	todayEnd := today + " 23:59:59"
	yesterdayStart := time.Now().AddDate(0, 0, -1).Format("2006-01-02") + " 00:00:00"
	yesterdayEnd := time.Now().AddDate(0, 0, -1).Format("2006-01-02") + " 23:59:59"

	// Today revenue (paid orders)
	config.DB.Model(&models.Order{}).
		Where("status >= 1 AND status != 5 AND paid_at BETWEEN ? AND ?", todayStart, todayEnd).
		Select("COALESCE(SUM(total_amount), 0)").Scan(&todayRevenue)

	// Yesterday revenue for growth calculation
	var yesterdayRevenue float64
	config.DB.Model(&models.Order{}).
		Where("status >= 1 AND status != 5 AND paid_at BETWEEN ? AND ?", yesterdayStart, yesterdayEnd).
		Select("COALESCE(SUM(total_amount), 0)").Scan(&yesterdayRevenue)

	// Revenue growth %
	var revenueGrowth float64
	if yesterdayRevenue > 0 {
		revenueGrowth = ((todayRevenue - yesterdayRevenue) / yesterdayRevenue) * 100
	}

	// Today orders (count orders created today regardless of status)
	config.DB.Model(&models.Order{}).Where("created_at BETWEEN ? AND ?", todayStart, todayEnd).Count(&todayOrders)

	// Pending orders
	config.DB.Model(&models.Order{}).Where("status = 0").Count(&pendingOrders)

	// New users today
	config.DB.Model(&models.User{}).Where("role = 'user' AND created_at BETWEEN ? AND ?", todayStart, todayEnd).Count(&newUsers)

	// Low stock (< 10)
	config.DB.Model(&models.Flower{}).Where("stock < 10 AND status = 1").Count(&lowStock)

	utils.Success(c, gin.H{
		"today_revenue":  todayRevenue,
		"today_orders":   todayOrders,
		"pending_orders": pendingOrders,
		"new_users":      newUsers,
		"low_stock":      lowStock,
		"revenue_growth": revenueGrowth,
	})
}

func GetDashboardCharts(c *gin.Context) {
	// 7-day revenue trend (single GROUP BY query)
	sevenDaysAgo := time.Now().AddDate(0, 0, -6).Format("2006-01-02")
	log.Printf("DEBUG GetDashboardCharts: sevenDaysAgo=%s", sevenDaysAgo)
	type DailyRow struct {
		Date   string  `json:"date"`
		Amount float64 `json:"amount"`
	}
	var rows []DailyRow
	config.DB.Model(&models.Order{}).
		Select("DATE_FORMAT(DATE(COALESCE(paid_at, created_at)), '%Y-%m-%d') AS date, COALESCE(SUM(total_amount), 0) AS amount").
		Where("status != 5 AND COALESCE(paid_at, created_at) >= ?", sevenDaysAgo).
		Group("DATE_FORMAT(DATE(COALESCE(paid_at, created_at)), '%Y-%m-%d')").
		Order("date ASC").
		Scan(&rows)
		log.Printf("DEBUG revenue rows count: %d, rows: %+v", len(rows), rows)

	// Fill in missing days with 0
	revenueDays := make([]string, 7)
	revenueValues := make([]float64, 7)
	dayMap := map[string]float64{}
	for _, r := range rows {
		dayMap[r.Date] = r.Amount
	}
	for i := 0; i < 7; i++ {
		date := time.Now().AddDate(0, 0, -6+i).Format("2006-01-02")
		revenueDays[i] = date[5:] // "06-17" format
		revenueValues[i] = dayMap[date]
	}

	// Top 5 flowers by total sales quantity (from order_items, not static sales_count)
	type FlowerSale struct {
		Name  string `json:"name"`
		Value int    `json:"value"`
	}
	var topFlowers []FlowerSale
	config.DB.Model(&models.OrderItem{}).
		Select("flower_name AS name, SUM(quantity) AS value").
		Joins("JOIN orders ON orders.id = order_items.order_id").
		Where("orders.status != 5").
		Group("flower_name").
		Order("value DESC").
		Limit(5).Scan(&topFlowers)

	utils.Success(c, gin.H{
		"revenue_days":   revenueDays,
		"revenue_values": revenueValues,
		"top_flowers":    topFlowers,
	})
}

// ==================== Admin Flower Management ====================

func AdminGetFlowers(c *gin.Context) {
	var flowers []models.Flower
	config.DB.Order("created_at DESC").Find(&flowers)
	for i := range flowers {
		var cat models.Category
		if err := config.DB.Select("name").First(&cat, flowers[i].CategoryID).Error; err == nil {
			flowers[i].CategoryName = cat.Name
		}
	}
	utils.Success(c, flowers)
}

func AdminCreateFlower(c *gin.Context) {
	var flower models.Flower
	if err := c.ShouldBindJSON(&flower); err != nil {
		utils.BadRequest(c, "请填写完整信息")
		return
	}
	config.DB.Create(&flower)
	utils.Success(c, flower)
}

func AdminUpdateFlower(c *gin.Context) {
	id := c.Param("id")
	var flower models.Flower
	if err := config.DB.First(&flower, id).Error; err != nil {
		utils.NotFound(c, "花卉不存在")
		return
	}
	c.ShouldBindJSON(&flower)
	config.DB.Save(&flower)
	utils.Success(c, flower)
}

func AdminDeleteFlower(c *gin.Context) {
	id := c.Param("id")
	config.DB.Delete(&models.Flower{}, id)
	utils.Success(c, gin.H{"message": "删除成功"})
}

func AdminToggleFlowerStatus(c *gin.Context) {
	id := c.Param("id")
	var input struct {
		Status uint8 `json:"status"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.BadRequest(c, "参数错误")
		return
	}
	config.DB.Model(&models.Flower{}).Where("id = ?", id).Update("status", input.Status)
	utils.Success(c, gin.H{"message": "状态更新成功"})
}

// ==================== Admin Category Management ====================

func AdminGetCategories(c *gin.Context) {
	var cats []models.Category
	config.DB.Order("sort_order ASC").Find(&cats)
	utils.Success(c, cats)
}

func AdminCreateCategory(c *gin.Context) {
	var cat models.Category
	if err := c.ShouldBindJSON(&cat); err != nil {
		utils.BadRequest(c, "请填写分类名称")
		return
	}
	config.DB.Create(&cat)
	utils.Success(c, cat)
}

func AdminUpdateCategory(c *gin.Context) {
	id := c.Param("id")
	var cat models.Category
	if err := config.DB.First(&cat, id).Error; err != nil {
		utils.NotFound(c, "分类不存在")
		return
	}
	c.ShouldBindJSON(&cat)
	config.DB.Save(&cat)
	utils.Success(c, cat)
}

func AdminDeleteCategory(c *gin.Context) {
	id := c.Param("id")
	config.DB.Delete(&models.Category{}, id)
	utils.Success(c, gin.H{"message": "删除成功"})
}

// ==================== Admin Order Management ====================

func AdminGetOrders(c *gin.Context) {
	var orders []models.Order
	config.DB.Order("created_at DESC").Find(&orders)
	for i := range orders {
		var items []models.OrderItem
		config.DB.Where("order_id = ?", orders[i].ID).Find(&items)
		orders[i].Items = items
		orders[i].StatusText = models.GetStatusText(orders[i].Status)

		var user models.User
		if err := config.DB.Select("username, phone").First(&user, orders[i].UserID).Error; err == nil {
			orders[i].Username = user.Username
			orders[i].UserPhone = user.Phone
		}
	}
	utils.Success(c, orders)
}

func AdminShipOrder(c *gin.Context) {
	id := c.Param("id")
	var input struct {
		ExpressCompany string `json:"express_company"`
		ExpressNo      string `json:"express_no"`
	}
	if err := c.ShouldBindJSON(&input); err != nil || input.ExpressNo == "" {
		utils.BadRequest(c, "请填写快递单号")
		return
	}

	var order models.Order
	if err := config.DB.First(&order, id).Error; err != nil {
		utils.NotFound(c, "订单不存在")
		return
	}
	if order.Status != models.OrderStatusPaid {
		utils.BadRequest(c, "只能对已付款订单发货")
		return
	}

	now := time.Now()
	config.DB.Model(&order).Updates(map[string]interface{}{
		"status":           models.OrderStatusShipped,
		"express_company":  input.ExpressCompany,
		"express_no":       input.ExpressNo,
		"shipped_at":       &now,
	})
	utils.Success(c, gin.H{"message": "发货成功"})
}

func AdminCancelOrder(c *gin.Context) {
	id := c.Param("id")
	var order models.Order
	if err := config.DB.First(&order, id).Error; err != nil {
		utils.NotFound(c, "订单不存在")
		return
	}
	if order.Status == models.OrderStatusShipped || order.Status == models.OrderStatusCompleted || order.Status == models.OrderStatusReviewed || order.Status == models.OrderStatusCancelled {
		utils.BadRequest(c, "该订单状态无法取消")
		return
	}

	tx := config.DB.Begin()
	tx.Model(&order).Update("status", models.OrderStatusCancelled)
	var items []models.OrderItem
	tx.Where("order_id = ?", order.ID).Find(&items)
	for _, item := range items {
		tx.Model(&models.Flower{}).Where("id = ?", item.FlowerID).
			UpdateColumn("stock", config.DB.Raw("stock + ?", item.Quantity))
	}
	tx.Commit()

	utils.Success(c, gin.H{"message": "订单已取消并退款"})
}

// ==================== Admin User Management ====================

func AdminGetUsers(c *gin.Context) {
	var users []models.User
	config.DB.Where("role = 'user'").Order("created_at DESC").Find(&users)
	utils.Success(c, users)
}

func AdminUpdateUser(c *gin.Context) {
	id := c.Param("id")
	var user models.User
	if err := config.DB.First(&user, id).Error; err != nil {
		utils.NotFound(c, "用户不存在")
		return
	}

	var input struct {
		Username    *string `json:"username"`
		Phone       *string `json:"phone"`
		Points      *int    `json:"points"`
		MemberLevel *uint8  `json:"member_level"`
		AddPoints   *int    `json:"add_points"` // 赠送积分（正数增加，负数扣减）
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.BadRequest(c, "参数错误")
		return
	}

	updates := map[string]interface{}{}
	if input.Username != nil {
		updates["username"] = *input.Username
	}
	if input.Phone != nil {
		updates["phone"] = *input.Phone
	}
	if input.Points != nil {
		updates["points"] = *input.Points
		updates["member_level"] = calcMemberLevel(*input.Points)
	}
	if input.MemberLevel != nil {
		updates["member_level"] = *input.MemberLevel
	}
	if input.AddPoints != nil {
		newPoints := user.Points + *input.AddPoints
		if newPoints < 0 {
			newPoints = 0
		}
		updates["points"] = newPoints
		updates["member_level"] = calcMemberLevel(newPoints)
	}

	if len(updates) > 0 {
		config.DB.Model(&user).Updates(updates)
	}
	// Refetch
	config.DB.First(&user, id)
	utils.Success(c, user)
}

// ==================== Admin Review Management ====================

func AdminGetReviews(c *gin.Context) {
	var reviews []models.Review
	config.DB.Order("created_at DESC").Find(&reviews)
	for i := range reviews {
		var user models.User
		if err := config.DB.Select("username").First(&user, reviews[i].UserID).Error; err == nil {
			reviews[i].Username = user.Username
		}
	}
	utils.Success(c, reviews)
}

func AdminDeleteReview(c *gin.Context) {
	id := c.Param("id")
	config.DB.Delete(&models.Review{}, id)
	utils.Success(c, gin.H{"message": "删除成功"})
}

// ==================== Upload ====================

func UploadImage(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		utils.BadRequest(c, "请选择文件")
		return
	}

	ext := filepath.Ext(file.Filename)
	filename := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	path := "uploads/" + filename

	if err := c.SaveUploadedFile(file, path); err != nil {
		utils.ServerError(c, "上传失败")
		return
	}

	utils.Success(c, gin.H{
		"url": "/" + path,
	})
}
