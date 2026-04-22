package model

import "time"

// Article — материал блога (HTML в body_html).
type Article struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Title     string    `json:"title" gorm:"not null"`
	BodyHTML  string    `json:"body_html" gorm:"type:text"`
	SrcImg    string    `json:"src_img"` // обложка статьи
	Published bool      `json:"published" gorm:"index;default:false"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
