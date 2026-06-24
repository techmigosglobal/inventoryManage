# Godown-to-Shop Inventory Management Demo

This is a Go-based desktop application built for demo and presentation purposes. It implements the core functionality described in the PRD, including:

- **Dashboard**: Real-time business overview with KPI cards (Godown/Shop stock, receivables, etc.).
- **Product Master**: Manage product identity, SKU, and pricing.
- **Godown Stock**: Location-wise stock tracking with batch and rack details.
- **Shop Stock**: Retail inventory management with replenishment suggestions.
- **Stock Transfer**: Controlled movement of goods from Godown to Shop.
- **In-Memory Store**: Fully functional demo state that resets on restart (no backend required).

## Technical Details
- **Language**: Go
- **UI Framework**: Fyne (Cross-platform GUI)
- **Architecture**: Internal models with a thread-safe in-memory data store.

## How to Run
The application has been built for Linux (64-bit). You can run the binary directly:
`./inventory-app-demo`

## Project Structure
- `cmd/main.go`: Application entry point and navigation shell.
- `internal/models/`: Core business entities.
- `internal/store/`: In-memory data management and demo seeding.
- `internal/ui/`: Modular UI screen implementations.
