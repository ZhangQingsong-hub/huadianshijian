package config

import (
	"fmt"
	"log"
	"math/rand"
	"time"

	"huadianshijian/models"
	"golang.org/x/crypto/bcrypt"
)

func AutoMigrateAndSeed() {
	// Auto migrate all models
	err := DB.AutoMigrate(
		&models.User{},
		&models.Category{},
		&models.Flower{},
		&models.Address{},
		&models.CartItem{},
		&models.Order{},
		&models.OrderItem{},
		&models.Review{},
	)
	if err != nil {
		log.Fatalf("Auto migration failed: %v", err)
	}
	log.Println("Database migrated successfully")

	// Seed admin user: 张青松 / 18272813432 / 88888888
	var adminCount int64
	DB.Model(&models.User{}).Where("role = ?", "admin").Count(&adminCount)
	if adminCount == 0 {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("88888888"), bcrypt.DefaultCost)
		admin := models.User{
			Username:     "张青松",
			PasswordHash: string(hashedPassword),
			Phone:        "18272813432",
			Role:         "admin",
		}
		DB.Create(&admin)
		log.Println("Admin user seeded: 张青松 / 18272813432")
	}

	// Seed hierarchical categories (parent + child subcategories)
	var catCount int64
	DB.Model(&models.Category{}).Count(&catCount)
	if catCount == 0 {
		// Parent categories (create individually so IDs are populated)
		love := models.Category{Name: "爱情鲜花", Description: "表达爱意与浪漫", SortOrder: 1}
		grat := models.Category{Name: "感恩祝福", Description: "表达感恩与温馨祝福", SortOrder: 2}
		cele := models.Category{Name: "庆祝道贺", Description: "庆祝开业、乔迁、升职", SortOrder: 3}
		ever := models.Category{Name: "永生花礼", Description: "永不凋谢的永恒之爱", SortOrder: 4}
		bouq := models.Category{Name: "精致花束", Description: "混搭设计款花束", SortOrder: 5}
		bask := models.Category{Name: "开业花篮", Description: "大气开业庆典花篮", SortOrder: 6}
		DB.Create(&love)
		DB.Create(&grat)
		DB.Create(&cele)
		DB.Create(&ever)
		DB.Create(&bouq)
		DB.Create(&bask)

		// Child subcategories
		c1 := models.Category{Name: "红玫瑰花束", Description: "经典红玫瑰，热烈深情", ParentID: &love.ID, SortOrder: 1}
		c2 := models.Category{Name: "粉玫瑰花束", Description: "温柔粉色，初恋般的心动", ParentID: &love.ID, SortOrder: 2}
		c3 := models.Category{Name: "白玫瑰花束", Description: "纯洁无瑕的爱", ParentID: &love.ID, SortOrder: 3}
		c4 := models.Category{Name: "康乃馨花篮", Description: "感恩母爱，温馨祝福", ParentID: &grat.ID, SortOrder: 1}
		c5 := models.Category{Name: "向日葵花束", Description: "阳光正能量，前程似锦", ParentID: &grat.ID, SortOrder: 2}
		c6 := models.Category{Name: "百合花束", Description: "百年好合，高雅祝福", ParentID: &grat.ID, SortOrder: 3}
		c7 := models.Category{Name: "郁金香花束", Description: "高贵优雅，节日庆贺", ParentID: &cele.ID, SortOrder: 1}
		c8 := models.Category{Name: "混搭庆典花束", Description: "多品种搭配，喜庆热闹", ParentID: &cele.ID, SortOrder: 2}
		c9 := models.Category{Name: "永生玫瑰花盒", Description: "恒久保存的浪漫", ParentID: &ever.ID, SortOrder: 1}
		c10 := models.Category{Name: "永生花相框", Description: "装饰与送礼两相宜", ParentID: &ever.ID, SortOrder: 2}
		c11 := models.Category{Name: "韩式小清新花束", Description: "韩式风格精致小花束", ParentID: &bouq.ID, SortOrder: 1}
		c12 := models.Category{Name: "轻奢混搭花束", Description: "进口花材高级感花束", ParentID: &bouq.ID, SortOrder: 2}
		c13 := models.Category{Name: "开业庆典花篮", Description: "传统大气开业花篮", ParentID: &bask.ID, SortOrder: 1}
		c14 := models.Category{Name: "商务花篮", Description: "简约商务风花篮", ParentID: &bask.ID, SortOrder: 2}
		DB.Create(&c1)
		DB.Create(&c2)
		DB.Create(&c3)
		DB.Create(&c4)
		DB.Create(&c5)
		DB.Create(&c6)
		DB.Create(&c7)
		DB.Create(&c8)
		DB.Create(&c9)
		DB.Create(&c10)
		DB.Create(&c11)
		DB.Create(&c12)
		DB.Create(&c13)
		DB.Create(&c14)

		// Seed flowers (assigned to leaf subcategories)
		flowers := []models.Flower{
			{Name: "红玫瑰花束", CategoryID: c1.ID, MainImage: "/static/flowers/rose-red.jpg", Price: 299, Meaning: "热烈而深情的爱意，送给最爱的TA", Stock: 100, Status: 1, IsRecommended: 1},
			{Name: "粉玫瑰花束", CategoryID: c2.ID, MainImage: "/static/flowers/rose-pink.jpg", Price: 269, Meaning: "温柔的喜欢，如初恋般心动", Stock: 80, Status: 1, IsRecommended: 1},
			{Name: "白玫瑰花束", CategoryID: c3.ID, MainImage: "/static/flowers/rose-white.jpg", Price: 329, Meaning: "纯洁无瑕，我心中只有你", Stock: 60, Status: 1, IsRecommended: 0},
			{Name: "粉色康乃馨花篮", CategoryID: c4.ID, MainImage: "/static/flowers/carnation-pink.jpg", Price: 199, Meaning: "感恩有您，愿您永远美丽幸福", Stock: 80, Status: 1, IsRecommended: 1},
			{Name: "向日葵阳光花束", CategoryID: c5.ID, MainImage: "/static/flowers/sunflower.jpg", Price: 169, Meaning: "愿你的每一天都充满阳光与希望", Stock: 120, Status: 1, IsRecommended: 1},
			{Name: "白百合花束", CategoryID: c6.ID, MainImage: "/static/flowers/lily-white.jpg", Price: 259, Meaning: "纯洁高雅，百年好合", Stock: 60, Status: 1, IsRecommended: 0},
			{Name: "紫色郁金香花束", CategoryID: c7.ID, MainImage: "/static/flowers/tulip-purple.jpg", Price: 329, Meaning: "高贵优雅，永恒的祝福", Stock: 50, Status: 1, IsRecommended: 0},
			{Name: "混搭庆典花束", CategoryID: c8.ID, MainImage: "/static/flowers/mixed-celebration.jpg", Price: 399, Meaning: "节日庆典，喜悦与祝福的完美表达", Stock: 40, Status: 1, IsRecommended: 0},
			{Name: "永生玫瑰花盒", CategoryID: c9.ID, MainImage: "/static/flowers/preserved-rose.jpg", Price: 399, Meaning: "永不凋谢的爱，永恒不变的心意", Stock: 40, Status: 1, IsRecommended: 1},
			{Name: "永生花相框摆件", CategoryID: c10.ID, MainImage: "/static/flowers/preserved-frame.jpg", Price: 259, Meaning: "将美好定格在时光里", Stock: 30, Status: 1, IsRecommended: 0},
			{Name: "韩式小清新花束", CategoryID: c11.ID, MainImage: "/static/flowers/korean-bouquet.jpg", Price: 159, Meaning: "简约而不简单的小美好", Stock: 90, Status: 1, IsRecommended: 0},
			{Name: "轻奢设计师花束", CategoryID: c12.ID, MainImage: "/static/flowers/luxury-bouquet.jpg", Price: 499, Meaning: "用最精致的搭配，送给最特别的人", Stock: 50, Status: 1, IsRecommended: 0},
			{Name: "开业大吉花篮", CategoryID: c13.ID, MainImage: "/static/flowers/opening-basket.jpg", Price: 599, Meaning: "祝开业大吉，生意兴隆，财源广进", Stock: 30, Status: 1, IsRecommended: 1},
			{Name: "商务庆典花篮", CategoryID: c14.ID, MainImage: "/static/flowers/business-basket.jpg", Price: 799, Meaning: "高端商务风范，气场全开", Stock: 20, Status: 1, IsRecommended: 0},
		}
		DB.Create(&flowers)
		log.Println("Hierarchical categories and flowers seeded (20 categories, 14 flowers)")
	}

	// Seed test user for demo orders
	var testUser models.User
	if err := DB.Where("phone = ?", "13800001111").First(&testUser).Error; err != nil {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("88888888"), bcrypt.DefaultCost)
		testUser = models.User{
			Username:     "测试用户",
			PasswordHash: string(hashedPassword),
			Phone:        "13800001111",
			Role:         "user",
			Points:       500,
		}
		DB.Create(&testUser)
		log.Println("Test user seeded: 测试用户 / 13800001111")
	}

	// Seed demo orders (last 7 days) if none exist
	var orderCount int64
	DB.Model(&models.Order{}).Count(&orderCount)
	if orderCount == 0 {
		var flowers []models.Flower
		DB.Where("status = 1").Find(&flowers)
		if len(flowers) > 0 {
			now := time.Now()
			rng := rand.New(rand.NewSource(now.UnixNano()))
			for dayOffset := 6; dayOffset >= 0; dayOffset-- {
				orderDate := now.AddDate(0, 0, -dayOffset)
				// 1-3 orders per day
				numOrders := rng.Intn(3) + 1
				for o := 0; o < numOrders; o++ {
					paidTime := orderDate.Add(time.Duration(rng.Intn(12)+8) * time.Hour)
					status := uint8(1) // paid
					if dayOffset <= 1 {
						status = uint8(rng.Intn(3) + 1) // paid/shipped/completed
					}
					totalAmount := float64(0)
					var items []models.OrderItem
					numItems := rng.Intn(3) + 1
					for i := 0; i < numItems; i++ {
						f := flowers[rng.Intn(len(flowers))]
						qty := rng.Intn(3) + 1
						item := models.OrderItem{
							FlowerID:   f.ID,
							FlowerName: f.Name,
							Quantity:   qty,
							Price:      f.Price,
						}
						totalAmount += f.Price * float64(qty)
						items = append(items, item)
					}
					order := models.Order{
						OrderNo:         fmt.Sprintf("DEMO%s%02d%02d", orderDate.Format("20060102"), rng.Intn(100), o),
						UserID:          testUser.ID,
						AddressSnapshot: `{"name":"测试用户","phone":"13800001111","address":"北京市朝阳区测试路100号"}`,
						DeliveryDate:    orderDate.Format("2006-01-02"),
						GreetingMsg:     "测试订单，祝开心~",
						TotalAmount:     totalAmount,
						Status:          status,
						PaidAt:          &paidTime,
						CreatedAt:       orderDate,
						Items:           items,
					}
					DB.Create(&order)
				}
			}
			log.Println("Demo orders seeded for last 7 days")
		}
	}
}
