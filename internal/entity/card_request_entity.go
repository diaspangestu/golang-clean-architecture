package entity

import "time"

type CardRequest struct {
	ID             uint64     `gorm:"primaryKey;autoIncrement;column:id"`
	ReffID         string     `gorm:"column:reff_id"`
	IDCardType     uint       `gorm:"column:id_card_type"`
	AccountNumber  string     `gorm:"column:account_number"`
	CardNumber     *string    `gorm:"column:card_number"`
	CIF            string     `gorm:"column:cif"`
	Name           string     `gorm:"column:name"`
	Address1       *string    `gorm:"column:address1"`
	Address2       *string    `gorm:"column:address2"`
	City           *string    `gorm:"column:city"`
	Province       *string    `gorm:"column:province"`
	PostalCode     *string    `gorm:"column:postal_code"`
	MotherName     string     `gorm:"column:mother_name"`
	PhoneNumber    *string    `gorm:"column:phone_number"`
	IDType         *string    `gorm:"column:id_type"`
	IDNumber       string     `gorm:"column:id_number"`
	Gender         *string    `gorm:"column:gender"`
	MaritalStatus  *string    `gorm:"column:marital_status"`
	Birthdate      time.Time  `gorm:"column:birthdate"`
	Employer       *string    `gorm:"column:employer"`
	Status         string     `gorm:"column:status"`
	SendAddress    *string    `gorm:"column:send_address"`
	SendKel        *string    `gorm:"column:send_kel"`
	SendKec        *string    `gorm:"column:send_kec"`
	SendCity       string     `gorm:"column:send_city"`
	SendProvince   string     `gorm:"column:send_province"`
	SendPostalCode string     `gorm:"column:send_postal_code"`
	Expedition     *string    `gorm:"column:expedition"`
	Receipt        *string    `gorm:"column:receipt"`
	CreatedBy      string     `gorm:"column:created_by"`
	SentAt         *time.Time `gorm:"column:sent_at"`
	ActivatedBy    *string    `gorm:"column:activated_by"`
	ActivatedAt    *time.Time `gorm:"column:activated_at"`
	CreatedAt      *time.Time `gorm:"column:created_at"`
	UpdatedAt      *time.Time `gorm:"column:updated_at"`
}

func (CardRequest) TableName() string {
	return "card_requests"
}
