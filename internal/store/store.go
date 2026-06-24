package store

import (
	"inventory-app/internal/models"
	"sync"
	"time"
)

// DataStore is the central in-memory data store (thread-safe).
type DataStore struct {
	mu          sync.RWMutex
	Products    []models.Product
	Batches     []models.Batch
	Stock       []models.StockItem
	Purchases   []models.Purchase
	Transfers   []models.Transfer
	Invoices    []models.Invoice
	Expenses    []models.Expense
	Attendances []models.Attendance
}

func NewDataStore() *DataStore {
	return &DataStore{
		Products: []models.Product{}, Batches: []models.Batch{},
		Stock: []models.StockItem{}, Purchases: []models.Purchase{},
		Transfers: []models.Transfer{}, Invoices: []models.Invoice{},
		Expenses: []models.Expense{}, Attendances: []models.Attendance{},
	}
}

var GlobalStore = NewDataStore()

// ── Products ─────────────────────────────────────────────────────────────────

func (s *DataStore) AddProduct(p models.Product) {
	s.mu.Lock(); defer s.mu.Unlock()
	s.Products = append(s.Products, p)
}
func (s *DataStore) UpdateProduct(p models.Product) {
	s.mu.Lock(); defer s.mu.Unlock()
	for i := range s.Products {
		if s.Products[i].ID == p.ID { s.Products[i] = p; return }
	}
}
func (s *DataStore) GetProducts() []models.Product {
	s.mu.RLock(); defer s.mu.RUnlock()
	out := make([]models.Product, len(s.Products)); copy(out, s.Products); return out
}
func (s *DataStore) FindProductByID(id string) *models.Product {
	s.mu.RLock(); defer s.mu.RUnlock()
	for i := range s.Products { if s.Products[i].ID == id { p := s.Products[i]; return &p } }
	return nil
}
func (s *DataStore) GetProductName(id string) string {
	s.mu.RLock(); defer s.mu.RUnlock()
	for _, p := range s.Products { if p.ID == id { return p.Name } }
	return id
}

// ── Batches ──────────────────────────────────────────────────────────────────

func (s *DataStore) AddBatch(b models.Batch) {
	s.mu.Lock(); defer s.mu.Unlock()
	s.Batches = append(s.Batches, b)
}
func (s *DataStore) GetBatchesForProduct(pid string) []models.Batch {
	s.mu.RLock(); defer s.mu.RUnlock()
	var out []models.Batch
	for _, b := range s.Batches { if b.ProductID == pid { out = append(out, b) } }
	return out
}
func (s *DataStore) GetExpiringBatches(days int) []models.Batch {
	s.mu.RLock(); defer s.mu.RUnlock()
	dl := time.Now().AddDate(0, 0, days)
	var out []models.Batch
	for _, b := range s.Batches { if b.ExpiryDate.Before(dl) { out = append(out, b) } }
	return out
}
func (s *DataStore) FindBatchByID(id string) *models.Batch {
	s.mu.RLock(); defer s.mu.RUnlock()
	for i := range s.Batches { if s.Batches[i].ID == id { b := s.Batches[i]; return &b } }
	return nil
}

// ── Stock ─────────────────────────────────────────────────────────────────────

func (s *DataStore) GetAllStock() []models.StockItem {
	s.mu.RLock(); defer s.mu.RUnlock()
	out := make([]models.StockItem, len(s.Stock)); copy(out, s.Stock); return out
}
func (s *DataStore) GetStockByLocation(loc string) []models.StockItem {
	s.mu.RLock(); defer s.mu.RUnlock()
	var out []models.StockItem
	for _, item := range s.Stock { if item.Location == loc { out = append(out, item) } }
	return out
}
func (s *DataStore) GetGodownStockValue() float64 {
	s.mu.RLock(); defer s.mu.RUnlock()
	var total float64
	for _, item := range s.Stock {
		if item.Location == "Godown" {
			for _, b := range s.Batches {
				if b.ID == item.BatchID { total += float64(item.Quantity) * b.PurchaseRate; break }
			}
		}
	}
	return total
}
func (s *DataStore) GetShopStockValue() float64 {
	s.mu.RLock(); defer s.mu.RUnlock()
	var total float64
	for _, item := range s.Stock {
		if item.Location == "Shop" {
			for _, b := range s.Batches {
				if b.ID == item.BatchID { total += float64(item.Quantity) * b.SaleRate; break }
			}
		}
	}
	return total
}
func (s *DataStore) GetShopQty(pid string) int {
	s.mu.RLock(); defer s.mu.RUnlock()
	total := 0
	for _, item := range s.Stock { if item.ProductID == pid && item.Location == "Shop" { total += item.Quantity } }
	return total
}
func (s *DataStore) GetGodownQty(pid string) int {
	s.mu.RLock(); defer s.mu.RUnlock()
	total := 0
	for _, item := range s.Stock { if item.ProductID == pid && item.Location == "Godown" { total += item.Quantity } }
	return total
}
func (s *DataStore) GetLowStockProducts() []models.Product {
	s.mu.RLock(); defer s.mu.RUnlock()
	var out []models.Product
	for _, p := range s.Products {
		qty := 0
		for _, item := range s.Stock { if item.ProductID == p.ID && item.Location == "Shop" { qty += item.Quantity } }
		if qty < p.ShopMin { out = append(out, p) }
	}
	return out
}
func (s *DataStore) MoveStock(pid, bid, from, to string, qty int) {
	s.mu.Lock(); defer s.mu.Unlock()
	s.unsafeMoveStock(pid, bid, from, to, qty)
}
func (s *DataStore) unsafeMoveStock(pid, bid, from, to string, qty int) {
	for i := range s.Stock {
		if s.Stock[i].ProductID == pid && s.Stock[i].BatchID == bid && s.Stock[i].Location == from {
			if s.Stock[i].Quantity >= qty { s.Stock[i].Quantity -= qty }
			break
		}
	}
	for i := range s.Stock {
		if s.Stock[i].ProductID == pid && s.Stock[i].BatchID == bid && s.Stock[i].Location == to {
			s.Stock[i].Quantity += qty; return
		}
	}
	s.Stock = append(s.Stock, models.StockItem{ProductID: pid, BatchID: bid, Location: to, Quantity: qty})
}

// ── Purchases ────────────────────────────────────────────────────────────────

func (s *DataStore) AddPurchase(p models.Purchase) {
	s.mu.Lock(); defer s.mu.Unlock()
	s.Purchases = append(s.Purchases, p)
}
func (s *DataStore) GetPurchases() []models.Purchase {
	s.mu.RLock(); defer s.mu.RUnlock()
	out := make([]models.Purchase, len(s.Purchases)); copy(out, s.Purchases); return out
}
func (s *DataStore) GetTotalPayable() float64 {
	s.mu.RLock(); defer s.mu.RUnlock()
	var t float64
	for _, p := range s.Purchases { t += p.TotalAmount - p.PaidAmount }
	return t
}

// ── Transfers ────────────────────────────────────────────────────────────────

func (s *DataStore) AddTransfer(t models.Transfer) {
	s.mu.Lock(); defer s.mu.Unlock()
	s.Transfers = append(s.Transfers, t)
}
func (s *DataStore) GetTransfers() []models.Transfer {
	s.mu.RLock(); defer s.mu.RUnlock()
	out := make([]models.Transfer, len(s.Transfers)); copy(out, s.Transfers); return out
}
func (s *DataStore) UpdateTransferStatus(id, status string) {
	s.mu.Lock(); defer s.mu.Unlock()
	for i := range s.Transfers {
		if s.Transfers[i].ID == id {
			prev := s.Transfers[i].Status
			s.Transfers[i].Status = status
			if status == "Received" && prev != "Received" {
				for _, item := range s.Transfers[i].Items {
					s.unsafeMoveStock(item.ProductID, item.BatchID, "Godown", "Shop", item.Quantity)
				}
			}
			return
		}
	}
}

// ── Invoices ─────────────────────────────────────────────────────────────────

func (s *DataStore) AddInvoice(inv models.Invoice) {
	s.mu.Lock(); defer s.mu.Unlock()
	s.Invoices = append(s.Invoices, inv)
}
func (s *DataStore) GetInvoices() []models.Invoice {
	s.mu.RLock(); defer s.mu.RUnlock()
	out := make([]models.Invoice, len(s.Invoices)); copy(out, s.Invoices); return out
}
func (s *DataStore) RecordPayment(id string, amount float64) {
	s.mu.Lock(); defer s.mu.Unlock()
	for i := range s.Invoices {
		if s.Invoices[i].ID == id {
			s.Invoices[i].PaidAmount += amount
			if s.Invoices[i].PaidAmount >= s.Invoices[i].TotalAmount {
				s.Invoices[i].PaidAmount = s.Invoices[i].TotalAmount
				s.Invoices[i].PaymentType = "Cash"
			} else {
				s.Invoices[i].PaymentType = "Partial"
			}
			return
		}
	}
}
func (s *DataStore) GetTotalReceivable() float64 {
	s.mu.RLock(); defer s.mu.RUnlock()
	var t float64
	for _, inv := range s.Invoices { d := inv.TotalAmount - inv.PaidAmount; if d > 0 { t += d } }
	return t
}
func (s *DataStore) GetTodaySales() float64 {
	s.mu.RLock(); defer s.mu.RUnlock()
	today := time.Now().Format("2006-01-02"); var t float64
	for _, inv := range s.Invoices { if inv.Date.Format("2006-01-02") == today { t += inv.TotalAmount } }
	return t
}

// ── Expenses ─────────────────────────────────────────────────────────────────

func (s *DataStore) AddExpense(e models.Expense) {
	s.mu.Lock(); defer s.mu.Unlock()
	s.Expenses = append(s.Expenses, e)
}
func (s *DataStore) GetExpenses() []models.Expense {
	s.mu.RLock(); defer s.mu.RUnlock()
	out := make([]models.Expense, len(s.Expenses)); copy(out, s.Expenses); return out
}
func (s *DataStore) GetTodayExpenses() float64 {
	s.mu.RLock(); defer s.mu.RUnlock()
	today := time.Now().Format("2006-01-02"); var t float64
	for _, e := range s.Expenses { if e.Date.Format("2006-01-02") == today { t += e.Amount } }
	return t
}

// ── Attendance ────────────────────────────────────────────────────────────────

func (s *DataStore) AddAttendance(a models.Attendance) {
	s.mu.Lock(); defer s.mu.Unlock()
	s.Attendances = append(s.Attendances, a)
}
func (s *DataStore) GetAttendances() []models.Attendance {
	s.mu.RLock(); defer s.mu.RUnlock()
	out := make([]models.Attendance, len(s.Attendances)); copy(out, s.Attendances); return out
}
func (s *DataStore) GetTodayAttendance() []models.Attendance {
	s.mu.RLock(); defer s.mu.RUnlock()
	today := time.Now().Format("2006-01-02")
	var out []models.Attendance
	for _, a := range s.Attendances { if a.Date.Format("2006-01-02") == today { out = append(out, a) } }
	return out
}
