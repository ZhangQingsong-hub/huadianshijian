package controllers

import (
	"net/http"

	"huadianshijian/config"
	"huadianshijian/middleware"
	"huadianshijian/models"
	"huadianshijian/utils"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type RegisterInput struct {
	Phone      string `json:"phone" binding:"required"`
	Username   string `json:"username" binding:"required"`
	Password   string `json:"password" binding:"required,min=6"`
	CaptchaID  string `json:"captcha_id" binding:"required"`
	CaptchaAns string `json:"captcha_ans" binding:"required"`
}

type LoginInput struct {
	Phone      string `json:"phone" binding:"required"`
	Password   string `json:"password" binding:"required"`
	CaptchaID  string `json:"captcha_id" binding:"required"`
	CaptchaAns string `json:"captcha_ans" binding:"required"`
}

func Register(c *gin.Context) {
	var input RegisterInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.BadRequest(c, "请填写完整信息，密码至少6位")
		return
	}

	// Validate captcha
	if !Captcha.Validate(input.CaptchaID, input.CaptchaAns) {
		utils.BadRequest(c, "验证码错误或已过期")
		return
	}

	// Check if phone already exists
	var existing models.User
	if err := config.DB.Where("phone = ?", input.Phone).First(&existing).Error; err == nil {
		utils.BadRequest(c, "该手机号已注册")
		return
	}

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	user := models.User{
		Phone:        input.Phone,
		Username:     input.Username,
		PasswordHash: string(hashedPassword),
		Role:         "user",
	}

	if err := config.DB.Create(&user).Error; err != nil {
		utils.ServerError(c, "注册失败，请重试")
		return
	}

	utils.Success(c, gin.H{"message": "注册成功"})
}

func Login(c *gin.Context) {
	var input LoginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.BadRequest(c, "请输入手机号和密码")
		return
	}

	// Validate captcha
	if !Captcha.Validate(input.CaptchaID, input.CaptchaAns) {
		utils.BadRequest(c, "验证码错误或已过期")
		return
	}

	var user models.User
	if err := config.DB.Where("phone = ?", input.Phone).First(&user).Error; err != nil {
		utils.BadRequest(c, "手机号或密码错误")
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)); err != nil {
		utils.BadRequest(c, "手机号或密码错误")
		return
	}

	token, err := middleware.GenerateToken(user.ID, user.Phone, user.Role)
	if err != nil {
		utils.ServerError(c, "生成token失败")
		return
	}

	utils.Success(c, gin.H{
		"token":    token,
		"role":     user.Role,
		"username": user.Username,
	})
}

func GetProfile(c *gin.Context) {
	userID := c.GetUint("user_id")
	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		utils.NotFound(c, "用户不存在")
		return
	}
	utils.Success(c, user)
}

func UpdateProfile(c *gin.Context) {
	userID := c.GetUint("user_id")
	var input struct {
		Username string `json:"username"`
		Avatar   string `json:"avatar"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.BadRequest(c, "参数错误")
		return
	}

	updates := map[string]interface{}{}
	if input.Username != "" {
		updates["username"] = input.Username
	}
	if input.Avatar != "" {
		updates["avatar"] = input.Avatar
	}

	config.DB.Model(&models.User{}).Where("id = ?", userID).Updates(updates)
	utils.Success(c, gin.H{"message": "更新成功"})
}

func CheckAdmin(c *gin.Context) {
	phone := c.Query("phone")
	var user models.User
	if err := config.DB.Where("phone = ? AND role = ?", phone, "admin").First(&user).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 200, "data": gin.H{"is_admin": false}})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": gin.H{"is_admin": true}})
}
