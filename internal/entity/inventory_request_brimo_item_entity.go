package entity

import "time"

type InventoryRequestBrimoItem struct {
	ID                 uint       `gorm:"primaryKey;autoIncrement;column:id"`
	InventoryRequestID uint       `gorm:"column:inventory_request_id"`
	ReffID             string     `gorm:"column:reff_id"`
	RequestAt          *time.Time `gorm:"column:request_at"`
	AccountNumber      string     `gorm:"column:account_number"`
	CardNumber         *string    `gorm:"column:card_number"`
	CIF                string     `gorm:"column:cif"`
	Name               string     `gorm:"column:name"`
	Address1           *string    `gorm:"column:address1"`
	Address2           *string    `gorm:"column:address2"`
	City               *string    `gorm:"column:city"`
	Province           *string    `gorm:"column:province"`
	PostalCode         *string    `gorm:"column:postal_code"`
	MotherName         string     `gorm:"column:mother_name"`
	PhoneNumber        *string    `gorm:"column:phone_number"`
	IDType             *string    `gorm:"column:id_type"`
	IDNumber           string     `gorm:"column:id_number"`
	Gender             *string    `gorm:"column:gender"`
	MaritalStatus      *string    `gorm:"column:marital_status"`
	Birthdate          time.Time  `gorm:"column:birthdate"`
	Employer           *string    `gorm:"column:employer"`
	SendAddress        *string    `gorm:"column:send_address"`
	SendKel            *string    `gorm:"column:send_kel"`
	SendKec            *string    `gorm:"column:send_kec"`
	SendCity           string     `gorm:"column:send_city"`
	SendProvince       string     `gorm:"column:send_province"`
	SendPostalCode     string     `gorm:"column:send_postal_code"`
	Status             *string    `gorm:"column:status"`
	Expedition         *string    `gorm:"column:expedition"`
	Receipt            *string    `gorm:"column:receipt"`
	ReceiptStatus      *string    `gorm:"column:receipt_status"`
	BarcodedAt         *time.Time `gorm:"column:barcoded_at"`
	SentAt             *time.Time `gorm:"column:sent_at"`
	StatusGenerate     *string    `gorm:"column:status_generate"`
	Message            *string    `gorm:"column:message"`
	CreatedAt          *time.Time `gorm:"column:created_at"`
	UpdatedAt          *time.Time `gorm:"column:updated_at"`
	ReceivedAt         *time.Time `gorm:"column:received_at"`
	ReturCounter       *int       `gorm:"column:retur_counter"`
	CourierBarcode     *string    `gorm:"column:courier_barcode"`
}

func (InventoryRequestBrimoItem) TableName() string {
	return "inventory_request_brimo_items"
}
