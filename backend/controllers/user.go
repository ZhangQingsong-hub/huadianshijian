package controllers

import (
	"encoding/json"
	"fmt"
	"time"

	"huadianshijian/config"
	"huadianshijian/models"
	"huadianshijian/utils"

	"github.com/gin-gonic/gin"
)

// ==================== 地址管理 ====================

func GetAddresses(c *gin.Context) {
	userID := c.GetUint("user_id")
	var addresses []models.Address
	config.DB.Where("user_id = ?", userID).Order("is_default DESC, created_at DESC").Find(&addresses)
	utils.Success(c, addresses)
}

func CreateAddress(c *gin.Context) {
	userID := c.GetUint("user_id")
	var addr models.Address
	if err := c.ShouldBindJSON(&addr); err != nil {
		utils.BadRequest(c, "请填写完整地址信息")
		return
	}
	if addr.RecipientName == "" || addr.Phone == "" || addr.Province == "" || addr.City == "" || addr.District == "" || addr.Detail == "" {
		utils.BadRequest(c, "请填写完整的地址信息（收件人、电话、省市、区、详细地址）")
		return
	}
	addr.UserID = userID

	// Ensure only one default: if this is first address or marked as default, clear old defaults
	var count int64
	config.DB.Model(&models.Address{}).Where("user_id = ?", userID).Count(&count)
	if count == 0 {
		addr.IsDefault = true
	} else if addr.IsDefault {
		config.DB.Model(&models.Address{}).Where("user_id = ?", userID).Update("is_default", false)
	}

	config.DB.Create(&addr)
	utils.Success(c, addr)
}

func UpdateAddress(c *gin.Context) {
	userID := c.GetUint("user_id")
	id := c.Param("id")
	var addr models.Address
	if err := config.DB.Where("id = ? AND user_id = ?", id, userID).First(&addr).Error; err != nil {
		utils.NotFound(c, "地址不存在")
		return
	}

	var input map[string]interface{}
	c.ShouldBindJSON(&input)
	// Only allow specific fields to be updated (matching JSON field names)
	allowed := map[string]bool{"name": true, "phone": true, "province": true, "city": true, "district": true, "detail": true, "is_default": true}
	updates := map[string]interface{}{}
	for k, v := range input {
		if allowed[k] {
			updates[k] = v
		}
	}
	if len(updates) == 0 {
		utils.BadRequest(c, "没有可更新的字段")
		return
	}

	// If setting as default, clear old defaults (handle both bool and number)
	if _, ok := updates["is_default"]; ok {
		isDefault := false
		switch val := updates["is_default"].(type) {
		case float64:
			isDefault = val == 1
		case bool:
			isDefault = val
		}
		if isDefault {
			config.DB.Model(&models.Address{}).Where("user_id = ?", userID).Update("is_default", false)
		}
	}

	config.DB.Model(&addr).Updates(updates)
	config.DB.First(&addr, id)
	utils.Success(c, addr)
}

func DeleteAddress(c *gin.Context) {
	userID := c.GetUint("user_id")
	id := c.Param("id")
	if err := config.DB.Where("id = ? AND user_id = ?", id, userID).Delete(&models.Address{}).Error; err != nil {
		utils.ServerError(c, "删除失败")
		return
	}
	utils.Success(c, gin.H{"message": "删除成功"})
}

func SetDefaultAddress(c *gin.Context) {
	userID := c.GetUint("user_id")
	id := c.Param("id")

	// Verify address exists and belongs to user
	var addr models.Address
	if err := config.DB.Where("id = ? AND user_id = ?", id, userID).First(&addr).Error; err != nil {
		utils.NotFound(c, "地址不存在")
		return
	}

	config.DB.Model(&models.Address{}).Where("user_id = ?", userID).Update("is_default", false)
	result := config.DB.Model(&models.Address{}).Where("id = ? AND user_id = ?", id, userID).Update("is_default", true)
	if result.RowsAffected == 0 {
		utils.ServerError(c, "设置失败")
		return
	}
	utils.Success(c, gin.H{"message": "设置成功"})
}

// ==================== 购物车 ====================

func GetCart(c *gin.Context) {
	userID := c.GetUint("user_id")
	var items []models.CartItem
	config.DB.Where("user_id = ?", userID).Order("created_at DESC").Find(&items)

	for i := range items {
		var flower models.Flower
		if err := config.DB.First(&flower, items[i].FlowerID).Error; err == nil {
			items[i].FlowerName = flower.Name
			items[i].FlowerImage = flower.MainImage
			items[i].Price = flower.Price
			items[i].Stock = flower.Stock
		}
	}

	utils.Success(c, items)
}

func AddToCart(c *gin.Context) {
	userID := c.GetUint("user_id")
	var input struct {
		FlowerID uint `json:"flower_id"`
		Quantity int  `json:"quantity"`
	}
	if err := c.ShouldBindJSON(&input); err != nil || input.FlowerID == 0 {
		utils.BadRequest(c, "参数错误")
		return
	}
	if input.Quantity < 1 {
		input.Quantity = 1
	}

	// Check flower exists and in stock
	var flower models.Flower
	if err := config.DB.First(&flower, input.FlowerID).Error; err != nil || flower.Status == 0 {
		utils.BadRequest(c, "花卉不存在或已下架")
		return
	}

	// Check if already in cart
	var existing models.CartItem
	if err := config.DB.Where("user_id = ? AND flower_id = ?", userID, input.FlowerID).First(&existing).Error; err == nil {
		existing.Quantity += input.Quantity
		config.DB.Save(&existing)
		utils.Success(c, gin.H{"message": "已更新购物车数量"})
		return
	}

	item := models.CartItem{UserID: userID, FlowerID: input.FlowerID, Quantity: input.Quantity}
	config.DB.Create(&item)
	utils.Success(c, gin.H{"message": "已加入购物车"})
}

func UpdateCartItem(c *gin.Context) {
	userID := c.GetUint("user_id")
	id := c.Param("id")
	var input struct {
		Quantity int `json:"quantity"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.BadRequest(c, "参数错误")
		return
	}

	var item models.CartItem
	if err := config.DB.Where("id = ? AND user_id = ?", id, userID).First(&item).Error; err != nil {
		utils.NotFound(c, "购物车项不存在")
		return
	}

	if input.Quantity > 0 {
		item.Quantity = input.Quantity
		config.DB.Save(&item)
	} else {
		config.DB.Delete(&item)
	}
	utils.Success(c, item)
}

func DeleteCartItem(c *gin.Context) {
	userID := c.GetUint("user_id")
	id := c.Param("id")
	config.DB.Where("id = ? AND user_id = ?", id, userID).Delete(&models.CartItem{})
	utils.Success(c, gin.H{"message": "删除成功"})
}

func ClearCart(c *gin.Context) {
	userID := c.GetUint("user_id")
	config.DB.Where("user_id = ?", userID).Delete(&models.CartItem{})
	utils.Success(c, gin.H{"message": "购物车已清空"})
}

// ==================== 订单 ====================

func CreateOrder(c *gin.Context) {
	userID := c.GetUint("user_id")
	var input struct {
		AddressID    uint   `json:"address_id"`
		DeliveryDate string `json:"delivery_date"`
		GreetingMsg  string `json:"greeting_msg"`
		CartItemIDs  []uint `json:"cart_item_ids"`
		UsePoints    int    `json:"use_points"` // 使用的积分数（100积分=1元）
	}
	if err := c.ShouldBindJSON(&input); err != nil || len(input.CartItemIDs) == 0 {
		utils.BadRequest(c, "请选择要购买的商品")
		return
	}

	// Validate address
	var addr models.Address
	if err := config.DB.Where("id = ? AND user_id = ?", input.AddressID, userID).First(&addr).Error; err != nil {
		utils.BadRequest(c, "收货地址不存在")
		return
	}

	// Get cart items (scoped by user_id)
	var cartItems []models.CartItem
	config.DB.Where("id IN ? AND user_id = ?", input.CartItemIDs, userID).Find(&cartItems)
	if len(cartItems) == 0 {
		utils.BadRequest(c, "购物车商品不存在")
		return
	}

	// Begin transaction
	tx := config.DB.Begin()

	var totalAmount float64
	var orderItems []models.OrderItem

	for _, ci := range cartItems {
		var flower models.Flower
		if err := tx.First(&flower, ci.FlowerID).Error; err != nil || flower.Status == 0 {
			tx.Rollback()
			utils.BadRequest(c, fmt.Sprintf("商品「%s」已下架或不存在", flower.Name))
			return
		}
		if flower.Stock < ci.Quantity {
			tx.Rollback()
			utils.BadRequest(c, fmt.Sprintf("「%s」库存不足，当前库存: %d", flower.Name, flower.Stock))
			return
		}
		tx.Model(&flower).Update("stock", flower.Stock-ci.Quantity)
		tx.Model(&flower).Update("sales_count", flower.SalesCount+ci.Quantity)

		orderItems = append(orderItems, models.OrderItem{
			FlowerID:    flower.ID,
			FlowerName:  flower.Name,
			FlowerImage: flower.MainImage,
			Quantity:    ci.Quantity,
			Price:       flower.Price,
		})
		totalAmount += flower.Price * float64(ci.Quantity)
	}

	// Points discount: 100 points = 1 yuan
	pointsDiscount := 0.0
	pointsUsed := 0
	if input.UsePoints > 0 {
		var user models.User
		if err := tx.First(&user, userID).Error; err == nil {
			pointsUsed = input.UsePoints
			if pointsUsed > user.Points {
				pointsUsed = user.Points
			}
			pointsDiscount = float64(pointsUsed) / 100.0
			if pointsDiscount > totalAmount {
				pointsDiscount = totalAmount
				pointsUsed = int(totalAmount * 100)
			}
			if pointsUsed > 0 {
				tx.Model(&user).Updates(map[string]interface{}{
					"points":       user.Points - pointsUsed,
					"member_level": calcMemberLevel(user.Points - pointsUsed),
				})
			}
		}
	}

	// Snapshot address (safe JSON)
	addrData := map[string]string{
		"recipient_name": addr.RecipientName,
		"phone":          addr.Phone,
		"province":       addr.Province,
		"city":           addr.City,
		"district":       addr.District,
		"detail":         addr.Detail,
	}
	addrJSON, _ := json.Marshal(addrData)
	addrSnapshot := string(addrJSON)

	// Order number with nanosecond to avoid collision
	now := time.Now()
	orderNo := fmt.Sprintf("HDSJ%s%09d%d", now.Format("20060102150405"), now.Nanosecond(), userID)

	order := models.Order{
		OrderNo:         orderNo,
		UserID:          userID,
		AddressSnapshot: addrSnapshot,
		DeliveryDate:    input.DeliveryDate,
		GreetingMsg:     input.GreetingMsg,
		TotalAmount:     totalAmount - pointsDiscount,
		PointsUsed:      pointsUsed,
		Status:          models.OrderStatusPending,
	}

	if err := tx.Create(&order).Error; err != nil {
		tx.Rollback()
		utils.ServerError(c, "创建订单失败")
		return
	}

	for i := range orderItems {
		orderItems[i].OrderID = order.ID
	}
	tx.Create(&orderItems)

	// Remove cart items (scoped by user_id)
	tx.Where("id IN ? AND user_id = ?", input.CartItemIDs, userID).Delete(&models.CartItem{})

	tx.Commit()

	order.Items = orderItems
	utils.Success(c, order)
}

func GetOrders(c *gin.Context) {
	userID := c.GetUint("user_id")
	var orders []models.Order
	config.DB.Where("user_id = ?", userID).Order("created_at DESC").Find(&orders)

	for i := range orders {
		var items []models.OrderItem
		config.DB.Where("order_id = ?", orders[i].ID).Find(&items)
		orders[i].Items = items
		orders[i].StatusText = models.GetStatusText(orders[i].Status)
	}

	utils.Success(c, orders)
}

func GetOrderDetail(c *gin.Context) {
	userID := c.GetUint("user_id")
	id := c.Param("id")
	var order models.Order
	if err := config.DB.Where("id = ? AND user_id = ?", id, userID).First(&order).Error; err != nil {
		utils.NotFound(c, "订单不存在")
		return
	}
	var items []models.OrderItem
	config.DB.Where("order_id = ?", order.ID).Find(&items)
	order.Items = items
	order.StatusText = models.GetStatusText(order.Status)

	utils.Success(c, order)
}

func CancelOrder(c *gin.Context) {
	userID := c.GetUint("user_id")
	id := c.Param("id")
	var order models.Order
	if err := config.DB.Where("id = ? AND user_id = ?", id, userID).First(&order).Error; err != nil {
		utils.NotFound(c, "订单不存在")
		return
	}
	if order.Status != models.OrderStatusPending {
		utils.BadRequest(c, "只能取消待付款的订单")
		return
	}

	tx := config.DB.Begin()
	tx.Model(&order).Update("status", models.OrderStatusCancelled)
	// Restore stock
	var items []models.OrderItem
	tx.Where("order_id = ?", order.ID).Find(&items)
	for _, item := range items {
		tx.Model(&models.Flower{}).Where("id = ?", item.FlowerID).
			UpdateColumn("stock", config.DB.Raw("stock + ?", item.Quantity))
	}
	tx.Commit()

	utils.Success(c, gin.H{"message": "订单已取消"})
}

func ConfirmReceived(c *gin.Context) {
	userID := c.GetUint("user_id")
	id := c.Param("id")
	var order models.Order
	if err := config.DB.Where("id = ? AND user_id = ?", id, userID).First(&order).Error; err != nil {
		utils.NotFound(c, "订单不存在")
		return
	}
	if order.Status != models.OrderStatusShipped {
		utils.BadRequest(c, "该订单状态无法确认收货")
		return
	}
	config.DB.Model(&order).Update("status", models.OrderStatusCompleted)
	utils.Success(c, gin.H{"message": "已确认收货"})
}

func PayOrder(c *gin.Context) {
	userID := c.GetUint("user_id")
	id := c.Param("id")

	tx := config.DB.Begin()

	var order models.Order
	if err := tx.Where("id = ? AND user_id = ?", id, userID).First(&order).Error; err != nil {
		tx.Rollback()
		utils.NotFound(c, "订单不存在")
		return
	}
	if order.Status != models.OrderStatusPending {
		tx.Rollback()
		utils.BadRequest(c, "该订单无法支付")
		return
	}

	now := time.Now()
	tx.Model(&order).Updates(map[string]interface{}{
		"status":  models.OrderStatusPaid,
		"paid_at": &now,
	})

	// Add points (1 yuan = 1 point)
	var user models.User
	tx.First(&user, userID)
	pointsToAdd := int(order.TotalAmount)
	if pointsToAdd < 0 {
		pointsToAdd = 0
	}
	newPoints := user.Points + pointsToAdd
	tx.Model(&user).Updates(map[string]interface{}{
		"points":       newPoints,
		"member_level": calcMemberLevel(newPoints),
	})

	tx.Commit()
	utils.Success(c, gin.H{"message": "支付成功"})
}

func calcMemberLevel(points int) uint8 {
	switch {
	case points >= 5000:
		return 3
	case points >= 2000:
		return 2
	case points >= 500:
		return 1
	default:
		return 0
	}
}

// ==================== 评价 ====================

func CreateReview(c *gin.Context) {
	userID := c.GetUint("user_id")
	orderID := c.Param("id")
	var input struct {
		FlowerID uint   `json:"flower_id"`
		Rating   uint8  `json:"rating"`
		Content  string `json:"content"`
	}
	if err := c.ShouldBindJSON(&input); err != nil || input.Rating < 1 || input.Rating > 5 {
		utils.BadRequest(c, "请提供有效评分(1-5)")
		return
	}

	var order models.Order
	if err := config.DB.Where("id = ? AND user_id = ?", orderID, userID).First(&order).Error; err != nil {
		utils.NotFound(c, "订单不存在")
		return
	}
	if order.Status != models.OrderStatusCompleted {
		utils.BadRequest(c, "只能评价已完成的订单")
		return
	}

	review := models.Review{
		OrderID:  order.ID,
		UserID:   userID,
		FlowerID: input.FlowerID,
		Rating:   input.Rating,
		Content:  input.Content,
	}
	config.DB.Create(&review)

	// Update order status to reviewed
	config.DB.Model(&order).Update("status", models.OrderStatusReviewed)

	utils.Success(c, gin.H{"message": "评价成功"})
}

func GetMyReviews(c *gin.Context) {
	userID := c.GetUint("user_id")
	var reviews []models.Review
	config.DB.Where("user_id = ?", userID).Order("created_at DESC").Find(&reviews)
	utils.Success(c, reviews)
}
