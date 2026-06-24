package models

import "time"

type Product struct {
	ID             string  `json:"id"`
	SKU            string  `json:"sku"`
	Name           string  `json:"name"`
	Category       string  `json:"category"`
	Unit           string  `json:"unit"`
	PurchaseRate   float64 `json:"purchase_rate"`
	SaleRate       float64 `json:"sale_rate"`
	GodownMin      int     `json:"godown_min"`
	ShopMin        int     `json:"shop_min"`
	IdealShopStock int     `json:"ideal_shop_stock"`
	Status         string  `json:"status"` // Active, Deactivated
}

type Batch struct {
	ID           string    `json:"id"`
	ProductID    string    `json:"product_id"`
	BatchNo      string    `json:"batch_no"`
	MFGDate      time.Time `json:"mfg_date"`
	ExpiryDate   time.Time `json:"expiry_date"`
	PurchaseRate float64   `json:"purchase_rate"`
	SaleRate     float64   `json:"sale_rate"`
}

type StockItem struct {
	ProductID string `json:"product_id"`
	BatchID   string `json:"batch_id"`
	Location  string `json:"location"` // Godown, Shop
	Rack      string `json:"rack"`
	Quantity  int    `json:"quantity"`
}

type Purchase struct {
	ID            string         `json:"id"`
	PurchaseNo    string         `json:"purchase_no"`
	Date          time.Time      `json:"date"`
	Vendor        string         `json:"vendor"`
	InvoiceNo     string         `json:"invoice_no"`
	PaymentStatus string         `json:"payment_status"` // Paid, Credit, Partial
	TotalAmount   float64        `json:"total_amount"`
	PaidAmount    float64        `json:"paid_amount"`
	Items         []PurchaseItem `json:"items"`
}

type PurchaseItem struct {
	ProductID    string  `json:"product_id"`
	BatchNo      string  `json:"batch_no"`
	Quantity     int     `json:"quantity"`
	PurchaseRate float64 `json:"purchase_rate"`
}

type Transfer struct {
	ID         string         `json:"id"`
	TransferNo string         `json:"transfer_no"`
	Date       time.Time      `json:"date"`
	From       string         `json:"from"`
	To         string         `json:"to"`
	Status     string         `json:"status"` // Created, Packed, Sent, Received
	Items      []TransferItem `json:"items"`
}

type TransferItem struct {
	ProductID string `json:"product_id"`
	BatchID   string `json:"batch_id"`
	Quantity  int    `json:"quantity"`
}

type Invoice struct {
	ID          string        `json:"id"`
	InvoiceNo   string        `json:"invoice_no"`
	Date        time.Time     `json:"date"`
	Customer    string        `json:"customer"`
	BillType    string        `json:"bill_type"`    // B2B, B2C
	PaymentType string        `json:"payment_type"` // Cash, UPI, Credit, Partial
	TotalAmount float64       `json:"total_amount"`
	PaidAmount  float64       `json:"paid_amount"`
	Items       []InvoiceItem `json:"items"`
}

type InvoiceItem struct {
	ProductID string  `json:"product_id"`
	BatchID   string  `json:"batch_id"`
	Quantity  int     `json:"quantity"`
	Rate      float64 `json:"rate"`
}

type Expense struct {
	ID          string    `json:"id"`
	Date        time.Time `json:"date"`
	Category    string    `json:"category"`
	PaidTo      string    `json:"paid_to"`
	Amount      float64   `json:"amount"`
	PaymentMode string    `json:"payment_mode"`
	Notes       string    `json:"notes"`
}

type Attendance struct {
	ID       string    `json:"id"`
	Employee string    `json:"employee"`
	Date     time.Time `json:"date"`
	Status   string    `json:"status"` // Present, Absent, Half-day
	Advance  float64   `json:"advance"`
	Remarks  string    `json:"remarks"`
}
