package main

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Part struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	Quantity  int    `json:"quantity"`
	Price     int    `json:"price"`
	Threshold int    `json:"threshold"`
}

type WorkOrder struct {
	ID          int    `json:"id"`
	Customer    string `json:"customer"`
	Phone       string `json:"phone"`
	BikeDesc    string `json:"bike_desc"`
	FaultDesc   string `json:"fault_desc"`
	Status      string `json:"status"`
	CreatedAt   string `json:"created_at"`
	TotalIncome int    `json:"total_income"`
}

type OrderPart struct {
	ID         int `json:"id"`
	OrderID    int `json:"order_id"`
	PartID     int `json:"part_id"`
	PartName   string `json:"part_name"`
	Quantity   int `json:"quantity"`
	UnitPrice  int `json:"unit_price"`
	TotalPrice int `json:"total_price"`
}

type MonthlyStats struct {
	OrderCount int `json:"order_count"`
	TotalIncome int `json:"total_income"`
}

var db *sql.DB

var ValidPartTypes = map[string]bool{
	"刹车":   true,
	"变速":   true,
	"车轮":   true,
	"车架":   true,
	"传动":   true,
	"其他":   true,
}

var ValidOrderStatuses = map[string]bool{
	"待修":     true,
	"修理中":   true,
	"等待零件": true,
	"已完成":   true,
}

var StatusOrder = map[string]int{
	"待修":     0,
	"修理中":   1,
	"等待零件": 2,
	"已完成":   3,
}

func ValidatePartType(partType string) error {
	if !ValidPartTypes[partType] {
		return fmt.Errorf("无效的零件类型: %s，有效类型: 刹车、变速、车轮、车架、传动、其他", partType)
	}
	return nil
}

func ValidateOrderStatus(status string) error {
	if !ValidOrderStatuses[status] {
		return fmt.Errorf("无效的工单状态: %s，有效状态: 待修、修理中、等待零件、已完成", status)
	}
	return nil
}

func ValidateStatusTransition(currentStatus, newStatus string) error {
	if err := ValidateOrderStatus(currentStatus); err != nil {
		return err
	}
	if err := ValidateOrderStatus(newStatus); err != nil {
		return err
	}
	if StatusOrder[newStatus] < StatusOrder[currentStatus] {
		return fmt.Errorf("状态只能向后推进，不能从 %s 回退到 %s", currentStatus, newStatus)
	}
	return nil
}

func InitDB() error {
	var err error
	db, err = sql.Open("sqlite3", "./bikerepair.db")
	if err != nil {
		return err
	}

	if err = db.Ping(); err != nil {
		return err
	}

	if err = createTables(); err != nil {
		return err
	}

	log.Println("Database initialized successfully")
	return nil
}

func createTables() error {
	stmt := `
	CREATE TABLE IF NOT EXISTS parts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		type TEXT NOT NULL,
		quantity INTEGER NOT NULL DEFAULT 0,
		price INTEGER NOT NULL DEFAULT 0,
		threshold INTEGER NOT NULL DEFAULT 0
	);

	CREATE TABLE IF NOT EXISTS work_orders (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		customer TEXT NOT NULL,
		phone TEXT NOT NULL,
		bike_desc TEXT,
		fault_desc TEXT,
		status TEXT NOT NULL DEFAULT '待修',
		created_at TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS order_parts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		order_id INTEGER NOT NULL,
		part_id INTEGER NOT NULL,
		quantity INTEGER NOT NULL,
		unit_price INTEGER NOT NULL,
		FOREIGN KEY (order_id) REFERENCES work_orders(id),
		FOREIGN KEY (part_id) REFERENCES parts(id)
	);
	`
	_, err := db.Exec(stmt)
	return err
}

func GetAllParts() ([]Part, error) {
	rows, err := db.Query("SELECT id, name, type, quantity, price, threshold FROM parts ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	parts := []Part{}
	for rows.Next() {
		var p Part
		err := rows.Scan(&p.ID, &p.Name, &p.Type, &p.Quantity, &p.Price, &p.Threshold)
		if err != nil {
			return nil, err
		}
		parts = append(parts, p)
	}
	return parts, nil
}

func GetLowStockParts() ([]Part, error) {
	rows, err := db.Query("SELECT id, name, type, quantity, price, threshold FROM parts WHERE quantity < threshold ORDER BY quantity ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	parts := []Part{}
	for rows.Next() {
		var p Part
		err := rows.Scan(&p.ID, &p.Name, &p.Type, &p.Quantity, &p.Price, &p.Threshold)
		if err != nil {
			return nil, err
		}
		parts = append(parts, p)
	}
	return parts, nil
}

func CreatePart(p *Part) error {
	if err := ValidatePartType(p.Type); err != nil {
		return err
	}
	result, err := db.Exec(
		"INSERT INTO parts (name, type, quantity, price, threshold) VALUES (?, ?, ?, ?, ?)",
		p.Name, p.Type, p.Quantity, p.Price, p.Threshold,
	)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	p.ID = int(id)
	return nil
}

func UpdatePart(p *Part) error {
	if err := ValidatePartType(p.Type); err != nil {
		return err
	}
	_, err := db.Exec(
		"UPDATE parts SET name=?, type=?, quantity=?, price=?, threshold=? WHERE id=?",
		p.Name, p.Type, p.Quantity, p.Price, p.Threshold, p.ID,
	)
	return err
}

func DeletePart(id int) error {
	_, err := db.Exec("DELETE FROM parts WHERE id=?", id)
	return err
}

func GetAllOrders() ([]WorkOrder, error) {
	rows, err := db.Query(`
		SELECT wo.id, wo.customer, wo.phone, wo.bike_desc, wo.fault_desc, wo.status, wo.created_at,
		       COALESCE(SUM(op.quantity * op.unit_price), 0) as total_income
		FROM work_orders wo
		LEFT JOIN order_parts op ON wo.id = op.order_id
		GROUP BY wo.id
		ORDER BY wo.id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := []WorkOrder{}
	for rows.Next() {
		var o WorkOrder
		err := rows.Scan(&o.ID, &o.Customer, &o.Phone, &o.BikeDesc, &o.FaultDesc, &o.Status, &o.CreatedAt, &o.TotalIncome)
		if err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}
	return orders, nil
}

func CreateOrder(o *WorkOrder) error {
	if err := ValidateOrderStatus(o.Status); err != nil {
		return err
	}
	o.CreatedAt = time.Now().Format("2006-01-02 15:04:05")
	result, err := db.Exec(
		"INSERT INTO work_orders (customer, phone, bike_desc, fault_desc, status, created_at) VALUES (?, ?, ?, ?, ?, ?)",
		o.Customer, o.Phone, o.BikeDesc, o.FaultDesc, o.Status, o.CreatedAt,
	)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	o.ID = int(id)
	return nil
}

func UpdateOrderStatus(id int, newStatus string) error {
	if err := ValidateOrderStatus(newStatus); err != nil {
		return err
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var currentStatus string
	err = tx.QueryRow("SELECT status FROM work_orders WHERE id=?", id).Scan(&currentStatus)
	if err != nil {
		return err
	}

	if err := ValidateStatusTransition(currentStatus, newStatus); err != nil {
		return err
	}

	_, err = tx.Exec("UPDATE work_orders SET status=? WHERE id=?", newStatus, id)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func GetOrderParts(orderID int) ([]OrderPart, error) {
	rows, err := db.Query(`
		SELECT op.id, op.order_id, op.part_id, p.name, op.quantity, op.unit_price, op.quantity * op.unit_price
		FROM order_parts op
		JOIN parts p ON op.part_id = p.id
		WHERE op.order_id = ?
	`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	parts := []OrderPart{}
	for rows.Next() {
		var op OrderPart
		err := rows.Scan(&op.ID, &op.OrderID, &op.PartID, &op.PartName, &op.Quantity, &op.UnitPrice, &op.TotalPrice)
		if err != nil {
			return nil, err
		}
		parts = append(parts, op)
	}
	return parts, nil
}

func AddOrderPart(orderID, partID, quantity int) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var price int
	err = tx.QueryRow("SELECT price FROM parts WHERE id=?", partID).Scan(&price)
	if err != nil {
		return err
	}

	_, err = tx.Exec(
		"INSERT INTO order_parts (order_id, part_id, quantity, unit_price) VALUES (?, ?, ?, ?)",
		orderID, partID, quantity, price,
	)
	if err != nil {
		return err
	}

	result, err := tx.Exec(
		"UPDATE parts SET quantity = quantity - ? WHERE id=? AND quantity >= ?",
		quantity, partID, quantity,
	)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return fmt.Errorf("库存不足，无法扣减 %d 件", quantity)
	}

	return tx.Commit()
}

func RemoveOrderPart(id int) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var partID, quantity int
	err = tx.QueryRow("SELECT part_id, quantity FROM order_parts WHERE id=?", id).Scan(&partID, &quantity)
	if err != nil {
		return err
	}

	_, err = tx.Exec("DELETE FROM order_parts WHERE id=?", id)
	if err != nil {
		return err
	}

	_, err = tx.Exec("UPDATE parts SET quantity = quantity + ? WHERE id=?", quantity, partID)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func GetMonthlyStats() (MonthlyStats, error) {
	now := time.Now()
	firstDay := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local).Format("2006-01-02")
	lastDay := time.Date(now.Year(), now.Month()+1, 1, 0, 0, 0, 0, time.Local).Format("2006-01-02")

	var stats MonthlyStats
	err := db.QueryRow(`
		SELECT COUNT(DISTINCT wo.id), COALESCE(SUM(op.quantity * op.unit_price), 0)
		FROM work_orders wo
		LEFT JOIN order_parts op ON wo.id = op.order_id
		WHERE wo.created_at >= ? AND wo.created_at < ? AND wo.status = '已完成'
	`, firstDay, lastDay).Scan(&stats.OrderCount, &stats.TotalIncome)
	return stats, err
}
