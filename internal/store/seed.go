package store

import (
"fmt"
"inventory-app/internal/models"
"time"
)

func SeedDemoData() {
now := time.Now()

products := []models.Product{
{ID: "P001", SKU: "SKU-001", Name: "Wheat Flour Premium 10kg", Category: "Grocery", Unit: "Bag", PurchaseRate: 420, SaleRate: 500, GodownMin: 50, ShopMin: 10, IdealShopStock: 40, Status: "Active"},
{ID: "P002", SKU: "SKU-002", Name: "Sunflower Oil 1L", Category: "Grocery", Unit: "Bottle", PurchaseRate: 150, SaleRate: 180, GodownMin: 30, ShopMin: 5, IdealShopStock: 20, Status: "Active"},
{ID: "P003", SKU: "SKU-003", Name: "Surf Excel 500g", Category: "FMCG", Unit: "Pack", PurchaseRate: 95, SaleRate: 115, GodownMin: 40, ShopMin: 8, IdealShopStock: 30, Status: "Active"},
{ID: "P004", SKU: "SKU-004", Name: "Dettol Antiseptic 250ml", Category: "Chemical", Unit: "Bottle", PurchaseRate: 85, SaleRate: 105, GodownMin: 25, ShopMin: 5, IdealShopStock: 15, Status: "Active"},
{ID: "P005", SKU: "SKU-005", Name: "Basmati Rice 5kg", Category: "Grocery", Unit: "Bag", PurchaseRate: 380, SaleRate: 450, GodownMin: 60, ShopMin: 12, IdealShopStock: 45, Status: "Active"},
{ID: "P006", SKU: "SKU-006", Name: "Colgate Toothpaste 200g", Category: "FMCG", Unit: "Tube", PurchaseRate: 68, SaleRate: 85, GodownMin: 50, ShopMin: 10, IdealShopStock: 35, Status: "Active"},
{ID: "P007", SKU: "SKU-007", Name: "Tata Salt 1kg", Category: "Grocery", Unit: "Pack", PurchaseRate: 22, SaleRate: 28, GodownMin: 80, ShopMin: 20, IdealShopStock: 60, Status: "Active"},
{ID: "P008", SKU: "SKU-008", Name: "Fevicol SH 200g", Category: "Chemical", Unit: "Tube", PurchaseRate: 45, SaleRate: 58, GodownMin: 20, ShopMin: 4, IdealShopStock: 12, Status: "Active"},
}
for _, p := range products {
GlobalStore.AddProduct(p)
}

GlobalStore.Batches = []models.Batch{
{ID: "B001", ProductID: "P001", BatchNo: "WF-2024-01", MFGDate: now.AddDate(0, -3, 0), ExpiryDate: now.AddDate(0, 9, 0), PurchaseRate: 420, SaleRate: 500},
{ID: "B002", ProductID: "P001", BatchNo: "WF-2024-02", MFGDate: now.AddDate(0, -1, 0), ExpiryDate: now.AddDate(0, 11, 0), PurchaseRate: 430, SaleRate: 510},
{ID: "B003", ProductID: "P002", BatchNo: "SO-2024-01", MFGDate: now.AddDate(0, -2, 0), ExpiryDate: now.AddDate(0, 10, 0), PurchaseRate: 150, SaleRate: 180},
{ID: "B004", ProductID: "P003", BatchNo: "SE-2024-01", MFGDate: now.AddDate(0, -1, 0), ExpiryDate: now.AddDate(0, 5, 0), PurchaseRate: 95, SaleRate: 115},
{ID: "B005", ProductID: "P004", BatchNo: "DT-2024-01", MFGDate: now.AddDate(0, -4, 0), ExpiryDate: now.AddDate(0, 0, 18), PurchaseRate: 85, SaleRate: 105},
{ID: "B006", ProductID: "P005", BatchNo: "RB-2024-01", MFGDate: now.AddDate(0, -2, 0), ExpiryDate: now.AddDate(0, 10, 0), PurchaseRate: 380, SaleRate: 450},
{ID: "B007", ProductID: "P006", BatchNo: "CT-2024-01", MFGDate: now.AddDate(0, -1, 0), ExpiryDate: now.AddDate(0, 11, 0), PurchaseRate: 68, SaleRate: 85},
{ID: "B008", ProductID: "P007", BatchNo: "TS-2024-01", MFGDate: now.AddDate(0, -2, 0), ExpiryDate: now.AddDate(1, 2, 0), PurchaseRate: 22, SaleRate: 28},
{ID: "B009", ProductID: "P008", BatchNo: "FC-2024-01", MFGDate: now.AddDate(0, -1, 0), ExpiryDate: now.AddDate(0, 7, 0), PurchaseRate: 45, SaleRate: 58},
{ID: "B010", ProductID: "P002", BatchNo: "SO-2024-02", MFGDate: now.AddDate(-1, 0, 0), ExpiryDate: now.AddDate(0, 0, 9), PurchaseRate: 145, SaleRate: 175},
}

GlobalStore.Stock = []models.StockItem{
{ProductID: "P001", BatchID: "B001", Location: "Godown", Rack: "G1-R1", Quantity: 80},
{ProductID: "P001", BatchID: "B002", Location: "Godown", Rack: "G1-R1", Quantity: 60},
{ProductID: "P002", BatchID: "B003", Location: "Godown", Rack: "G1-R2", Quantity: 45},
{ProductID: "P002", BatchID: "B010", Location: "Godown", Rack: "G1-R2", Quantity: 20},
{ProductID: "P003", BatchID: "B004", Location: "Godown", Rack: "G2-R1", Quantity: 55},
{ProductID: "P004", BatchID: "B005", Location: "Godown", Rack: "G2-R2", Quantity: 30},
{ProductID: "P005", BatchID: "B006", Location: "Godown", Rack: "G3-R1", Quantity: 70},
{ProductID: "P006", BatchID: "B007", Location: "Godown", Rack: "G3-R2", Quantity: 40},
{ProductID: "P007", BatchID: "B008", Location: "Godown", Rack: "G4-R1", Quantity: 100},
{ProductID: "P008", BatchID: "B009", Location: "Godown", Rack: "G4-R2", Quantity: 25},
{ProductID: "P001", BatchID: "B001", Location: "Shop", Rack: "S1-A1", Quantity: 8},
{ProductID: "P002", BatchID: "B003", Location: "Shop", Rack: "S1-A2", Quantity: 6},
{ProductID: "P003", BatchID: "B004", Location: "Shop", Rack: "S1-B1", Quantity: 12},
{ProductID: "P004", BatchID: "B005", Location: "Shop", Rack: "S1-B2", Quantity: 3},
{ProductID: "P005", BatchID: "B006", Location: "Shop", Rack: "S2-A1", Quantity: 15},
{ProductID: "P006", BatchID: "B007", Location: "Shop", Rack: "S2-A2", Quantity: 10},
{ProductID: "P007", BatchID: "B008", Location: "Shop", Rack: "S2-B1", Quantity: 25},
{ProductID: "P008", BatchID: "B009", Location: "Shop", Rack: "S2-B2", Quantity: 4},
}

GlobalStore.Purchases = []models.Purchase{
{ID: "PO001", PurchaseNo: "PO-2026-001", Date: now.AddDate(0, 0, -10), Vendor: "National Traders", InvoiceNo: "NT-5521", PaymentStatus: "Paid", TotalAmount: 52500, PaidAmount: 52500, Items: []models.PurchaseItem{{ProductID: "P001", BatchNo: "WF-2024-01", Quantity: 100, PurchaseRate: 420}, {ProductID: "P002", BatchNo: "SO-2024-01", Quantity: 50, PurchaseRate: 150}}},
{ID: "PO002", PurchaseNo: "PO-2026-002", Date: now.AddDate(0, 0, -7), Vendor: "Star Distributors", InvoiceNo: "SD-8823", PaymentStatus: "Credit", TotalAmount: 38500, PaidAmount: 0, Items: []models.PurchaseItem{{ProductID: "P003", BatchNo: "SE-2024-01", Quantity: 80, PurchaseRate: 95}, {ProductID: "P006", BatchNo: "CT-2024-01", Quantity: 60, PurchaseRate: 68}}},
{ID: "PO003", PurchaseNo: "PO-2026-003", Date: now.AddDate(0, 0, -5), Vendor: "Bharat Suppliers", InvoiceNo: "BS-3301", PaymentStatus: "Partial", TotalAmount: 28500, PaidAmount: 15000, Items: []models.PurchaseItem{{ProductID: "P004", BatchNo: "DT-2024-01", Quantity: 40, PurchaseRate: 85}, {ProductID: "P005", BatchNo: "RB-2024-01", Quantity: 50, PurchaseRate: 380}}},
{ID: "PO004", PurchaseNo: "PO-2026-004", Date: now.AddDate(0, 0, -3), Vendor: "National Traders", InvoiceNo: "NT-5540", PaymentStatus: "Paid", TotalAmount: 12600, PaidAmount: 12600, Items: []models.PurchaseItem{{ProductID: "P007", BatchNo: "TS-2024-01", Quantity: 200, PurchaseRate: 22}, {ProductID: "P008", BatchNo: "FC-2024-01", Quantity: 80, PurchaseRate: 45}}},
{ID: "PO005", PurchaseNo: "PO-2026-005", Date: now.AddDate(0, 0, -1), Vendor: "City Wholesale", InvoiceNo: "CW-1105", PaymentStatus: "Credit", TotalAmount: 21700, PaidAmount: 0, Items: []models.PurchaseItem{{ProductID: "P001", BatchNo: "WF-2024-02", Quantity: 50, PurchaseRate: 430}}},
}

GlobalStore.Transfers = []models.Transfer{
{ID: "T001", TransferNo: "TRF-2026-001", Date: now.AddDate(0, 0, -8), From: "Godown", To: "Shop", Status: "Received", Items: []models.TransferItem{{ProductID: "P001", BatchID: "B001", Quantity: 20}, {ProductID: "P002", BatchID: "B003", Quantity: 10}}},
{ID: "T002", TransferNo: "TRF-2026-002", Date: now.AddDate(0, 0, -4), From: "Godown", To: "Shop", Status: "Sent", Items: []models.TransferItem{{ProductID: "P003", BatchID: "B004", Quantity: 15}, {ProductID: "P005", BatchID: "B006", Quantity: 20}}},
{ID: "T003", TransferNo: "TRF-2026-003", Date: now.AddDate(0, 0, -1), From: "Godown", To: "Shop", Status: "Packed", Items: []models.TransferItem{{ProductID: "P001", BatchID: "B002", Quantity: 25}, {ProductID: "P007", BatchID: "B008", Quantity: 30}}},
}

GlobalStore.Invoices = []models.Invoice{
{ID: "INV001", InvoiceNo: "INV-2026-001", Date: now.AddDate(0, 0, -9), Customer: "Raj Retail Store", BillType: "B2B", PaymentType: "UPI", TotalAmount: 8500, PaidAmount: 8500, Items: []models.InvoiceItem{{ProductID: "P001", BatchID: "B001", Quantity: 10, Rate: 500}, {ProductID: "P002", BatchID: "B003", Quantity: 20, Rate: 180}}},
{ID: "INV002", InvoiceNo: "INV-2026-002", Date: now.AddDate(0, 0, -7), Customer: "Krishna Gen. Stores", BillType: "B2B", PaymentType: "Credit", TotalAmount: 15600, PaidAmount: 0, Items: []models.InvoiceItem{{ProductID: "P001", BatchID: "B001", Quantity: 20, Rate: 500}, {ProductID: "P005", BatchID: "B006", Quantity: 8, Rate: 450}}},
{ID: "INV003", InvoiceNo: "INV-2026-003", Date: now.AddDate(0, 0, -5), Customer: "Suresh Mart", BillType: "B2B", PaymentType: "Partial", TotalAmount: 9800, PaidAmount: 5000, Items: []models.InvoiceItem{{ProductID: "P003", BatchID: "B004", Quantity: 30, Rate: 115}, {ProductID: "P006", BatchID: "B007", Quantity: 40, Rate: 85}}},
{ID: "INV004", InvoiceNo: "INV-2026-004", Date: now.AddDate(0, 0, -3), Customer: "Walk-in Customer", BillType: "B2C", PaymentType: "Cash", TotalAmount: 1240, PaidAmount: 1240, Items: []models.InvoiceItem{{ProductID: "P007", BatchID: "B008", Quantity: 5, Rate: 28}, {ProductID: "P004", BatchID: "B005", Quantity: 10, Rate: 105}}},
{ID: "INV005", InvoiceNo: "INV-2026-005", Date: now.AddDate(0, 0, -1), Customer: "Ganesh Provisions", BillType: "B2B", PaymentType: "Credit", TotalAmount: 18500, PaidAmount: 0, Items: []models.InvoiceItem{{ProductID: "P001", BatchID: "B001", Quantity: 15, Rate: 500}, {ProductID: "P005", BatchID: "B006", Quantity: 15, Rate: 450}, {ProductID: "P002", BatchID: "B003", Quantity: 20, Rate: 180}}},
{ID: "INV006", InvoiceNo: "INV-2026-006", Date: now, Customer: "Walk-in Customer", BillType: "B2C", PaymentType: "UPI", TotalAmount: 2650, PaidAmount: 2650, Items: []models.InvoiceItem{{ProductID: "P006", BatchID: "B007", Quantity: 10, Rate: 85}, {ProductID: "P008", BatchID: "B009", Quantity: 15, Rate: 58}, {ProductID: "P004", BatchID: "B005", Quantity: 10, Rate: 105}}},
}

GlobalStore.Expenses = []models.Expense{
{ID: "E001", Date: now.AddDate(0, 0, -15), Category: "Rent", PaidTo: "Building Owner", Amount: 15000, PaymentMode: "Bank Transfer", Notes: "Monthly rent"},
{ID: "E002", Date: now.AddDate(0, 0, -12), Category: "Transport", PaidTo: "Shiv Transport", Amount: 2500, PaymentMode: "Cash", Notes: "Delivery charges"},
{ID: "E003", Date: now.AddDate(0, 0, -10), Category: "Utilities", PaidTo: "Electric Board", Amount: 3200, PaymentMode: "UPI", Notes: "Electricity bill"},
{ID: "E004", Date: now.AddDate(0, 0, -7), Category: "Salaries", PaidTo: "Staff Accounts", Amount: 25000, PaymentMode: "Bank Transfer", Notes: "Monthly salaries"},
{ID: "E005", Date: now.AddDate(0, 0, -5), Category: "Maintenance", PaidTo: "Fix-It Services", Amount: 1800, PaymentMode: "Cash", Notes: "AC repair"},
{ID: "E006", Date: now.AddDate(0, 0, -3), Category: "Transport", PaidTo: "Gopal Transporter", Amount: 1500, PaymentMode: "Cash", Notes: "Goods delivery"},
{ID: "E007", Date: now.AddDate(0, 0, -2), Category: "Office Supplies", PaidTo: "Stationary Mart", Amount: 850, PaymentMode: "Cash", Notes: "Packing materials"},
{ID: "E008", Date: now.AddDate(0, 0, -1), Category: "Transport", PaidTo: "Shiv Transport", Amount: 1200, PaymentMode: "Cash", Notes: "Godown to shop"},
}

employees := []string{"Ramesh Kumar", "Sunil Sharma", "Priya Devi", "Anil Verma", "Meena Singh", "Rajesh Yadav", "Sunita Patel"}
statuses := []string{"Present", "Present", "Present", "Present", "Present", "Present", "Absent"}
advances := []float64{0, 0, 1000, 0, 500, 0, 0}
remarks := []string{"", "", "Medical", "", "Personal", "", ""}
for i, emp := range employees {
GlobalStore.Attendances = append(GlobalStore.Attendances, models.Attendance{
ID: fmt.Sprintf("ATT%02d", i+1), Employee: emp, Date: now,
Status: statuses[i], Advance: advances[i], Remarks: remarks[i],
})
}
}
