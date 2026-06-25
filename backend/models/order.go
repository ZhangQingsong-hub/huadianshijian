package models

import "time"

type Order struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	OrderNo         string    `gorm:"size:32;uniqueIndex;not null" json:"order_no"`
	UserID          uint      `gorm:"index;not null" json:"user_id"`
	AddressSnapshot string    `gorm:"type:text" json:"address_snapshot"`
	DeliveryDate    string    `gorm:"type:date" json:"delivery_date"`
	GreetingMsg     string    `gorm:"size:500;default:''" json:"greeting_msg"`
	TotalAmount     float64   `gorm:"type:decimal(10,2);not null" json:"total_amount"`
	PointsUsed      int       `gorm:"default:0" json:"points_used"`
	Status          uint8     `gorm:"default:0" json:"status"`
	ExpressCompany  string    `gorm:"size:50;default:''" json:"express_company"`
	ExpressNo       string    `gorm:"size:50;default:''" json:"express_no"`
	PaidAt          *time.Time `json:"paid_at,omitempty"`
	ShippedAt       *time.Time `json:"shipped_at,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
	// joined
	Items      []OrderItem `gorm:"foreignKey:OrderID" json:"items,omitempty"`
	Username   string      `gorm:"-" json:"username,omitempty"`
	UserPhone  string      `gorm:"-" json:"user_phone,omitempty"`
	StatusText string      `gorm:"-" json:"status_text,omitempty"`
}

func (Order) TableName() string {
	return "orders"
}

// Status constants
const (
	OrderStatusPending    uint8 = 0 // 待付款
	OrderStatusPaid       uint8 = 1 // 待发货
	OrderStatusShipped    uint8 = 2 // 待收货
	OrderStatusCompleted  uint8 = 3 // 已完成
	OrderStatusReviewed   uint8 = 4 // 已评价
	OrderStatusCancelled  uint8 = 5 // 已取消
)

func GetStatusText(status uint8) string {
	switch status {
	case OrderStatusPending:
		return "待付款"
	case OrderStatusPaid:
		return "待发货"
	case OrderStatusShipped:
		return "待收货"
	case OrderStatusCompleted:
		return "已完成"
	case OrderStatusReviewed:
		return "已评价"
	case OrderStatusCancelled:
		return "已取消"
	default:
		return "未知"
	}
}
