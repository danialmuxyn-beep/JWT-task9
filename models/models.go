package models

import "gorm.io/gorm"

type SafePoint struct {
	gorm.Model
	Name      string  `json:"atauy"`
	Address   string  `json:"meken_zhay"`
	Category  string  `json:"sanaty"`
	Latitude  float64 `json:"lat"`
	Longitude float64 `json:"long"`
}

type Shagym struct {
	gorm.Model
	Title       string `json:"taqyryby"`
	Description string `json:"sipattamasy"`
	Sender      string `json:"zhiberushi"`
	Status      string `json:"status" gorm:"default:'qarastyryluda'"`
}

type EcoIscara struct {
	gorm.Model
	Title       string `json:"atauy"`
	Description string `json:"sipattamasy"`
	Date        string `json:"uagyty"`
	Place       string `json:"ornyl"`
}

type Janaq struct {
	gorm.Model
	Title   string `json:"taqyryby"`
	Content string `json:"mazmuni"`
}

type User struct {
	gorm.Model
	Email    string `json:"email" gorm:"unique"`
	Password string `json:"password"`
	Role     string `json:"role" gorm:"default:'user'"`
}
