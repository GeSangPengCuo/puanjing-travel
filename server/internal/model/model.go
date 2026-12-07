package model

import "time"

type User struct {
    ID        uint64    `gorm:"primaryKey" json:"id"`
    Username  string    `gorm:"size:50;uniqueIndex" json:"username"`
    Password  string    `gorm:"size:100" json:"-"`
    Phone     string    `gorm:"size:20" json:"phone"`
    Nickname  string    `gorm:"size:50" json:"nickname"`
    Role      int8      `json:"role"`
    Status    int8      `json:"status"`
    CreatedAt time.Time `gorm:"column:create_time" json:"create_time"`
    UpdatedAt time.Time `gorm:"column:update_time" json:"update_time"`
}

func (User) TableName() string { return "user" }

type Scenery struct {
    ID          uint64    `gorm:"primaryKey" json:"id"`
    Name        string    `gorm:"size:100" json:"name"`
    Location    string    `gorm:"size:100" json:"location"`
    Description string    `gorm:"type:text" json:"description"`
    CoverURL    string    `gorm:"column:cover_url;size:255" json:"cover_url"`
    Price       float64   `json:"price"`
    Stock       int       `json:"stock"`
    Status      int8      `json:"status"`
    CreatedAt   time.Time `gorm:"column:create_time" json:"create_time"`
    UpdatedAt   time.Time `gorm:"column:update_time" json:"update_time"`
}

func (Scenery) TableName() string { return "scenery" }

type News struct {
    ID          uint64    `gorm:"primaryKey" json:"id"`
    Title       string    `gorm:"size:100" json:"title"`
    Summary     string    `gorm:"size:255" json:"summary"`
    Content     string    `gorm:"type:text" json:"content"`
    CoverURL    string    `gorm:"column:cover_url;size:255" json:"cover_url"`
    PublishTime time.Time `gorm:"column:publish_time" json:"publish_time"`
    Status      int8      `json:"status"`
    CreatedAt   time.Time `gorm:"column:create_time" json:"create_time"`
    UpdatedAt   time.Time `gorm:"column:update_time" json:"update_time"`
}

func (News) TableName() string { return "news" }

type Flight struct {
    ID         uint64    `gorm:"primaryKey" json:"id"`
    Route      string    `gorm:"size:100" json:"route"`
    FlightNo   string    `gorm:"column:flight_no;size:20" json:"flight_no"`
    Airline    string    `gorm:"size:50" json:"airline"`
    DepartTime time.Time `gorm:"column:depart_time" json:"depart_time"`
    ArriveTime time.Time `gorm:"column:arrive_time" json:"arrive_time"`
    Price      float64   `json:"price"`
    Tax        float64   `json:"tax"`
    Stock      int       `json:"stock"`
    Status     int8      `json:"status"`
    CreatedAt  time.Time `gorm:"column:create_time" json:"create_time"`
    UpdatedAt  time.Time `gorm:"column:update_time" json:"update_time"`
}

func (Flight) TableName() string { return "flight" }

type Order struct {
    ID           uint64    `gorm:"primaryKey" json:"id"`
    OrderNo      string    `gorm:"size:32;uniqueIndex" json:"order_no"`
    UserID       uint64    `gorm:"column:user_id;index" json:"user_id"`
    OrderType    int8      `gorm:"column:order_type" json:"order_type"`
    ItemID       uint64    `gorm:"column:item_id" json:"item_id"`
    ItemName     string    `gorm:"column:item_name;size:100" json:"item_name"`
    TravelerName string    `gorm:"column:traveler_name;size:50" json:"traveler_name"`
    IDCard       string    `gorm:"column:id_card;size:18" json:"id_card"`
    Phone        string    `gorm:"column:phone;size:20" json:"phone"`
    TravelDate   string    `gorm:"column:travel_date;type:date" json:"travel_date"`
    Amount       float64   `json:"amount"`
    Status       int8      `json:"status"`
    Remark       string    `gorm:"size:255" json:"remark"`
    CreatedAt    time.Time `gorm:"column:create_time" json:"create_time"`
    UpdatedAt    time.Time `gorm:"column:update_time" json:"update_time"`
}

func (Order) TableName() string { return "orders" }

type Feedback struct {
    ID        uint64    `gorm:"primaryKey" json:"id"`
    UserID    *uint64   `gorm:"column:user_id" json:"user_id"`
    Nickname  string    `gorm:"size:50" json:"nickname"`
    Content   string    `gorm:"type:text" json:"content"`
    CreatedAt time.Time `gorm:"column:create_time" json:"create_time"`
}

func (Feedback) TableName() string { return "feedback" }