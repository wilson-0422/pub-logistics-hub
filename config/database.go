package config

import (
	"database/sql"
	"fmt"
	"html/template"
	"log"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"golang.org/x/crypto/bcrypt"
)

var DB *sql.DB

func InitDB() *sql.DB {
	db, err := sql.Open("sqlite3", "./logistics.db")
	if err != nil {
		log.Fatal(err)
	}
	createTables(db)
	DB = db
	return db
}

func createTables(db *sql.DB) {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			username TEXT NOT NULL UNIQUE,
			password TEXT NOT NULL,
			role TEXT NOT NULL DEFAULT 'operator',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS waybills (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			waybill_no TEXT NOT NULL UNIQUE,
			sender TEXT NOT NULL,
			receiver TEXT NOT NULL,
			origin TEXT NOT NULL,
			destination TEXT NOT NULL,
			weight REAL NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'pending',
			vehicle_id INTEGER,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS vehicles (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			plate_number TEXT NOT NULL UNIQUE,
			type TEXT NOT NULL,
			capacity REAL NOT NULL DEFAULT 0,
			driver TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'idle',
			current_location TEXT NOT NULL DEFAULT '',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS routes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			origin TEXT NOT NULL,
			destination TEXT NOT NULL,
			distance REAL NOT NULL DEFAULT 0,
			estimated_time TEXT NOT NULL DEFAULT '',
			waypoints TEXT NOT NULL DEFAULT '',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS deliveries (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			waybill_id INTEGER NOT NULL,
			delivered_at DATETIME,
			receiver_name TEXT NOT NULL DEFAULT '',
			signature TEXT NOT NULL DEFAULT '',
			notes TEXT NOT NULL DEFAULT '',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS settlements (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			waybill_id INTEGER NOT NULL,
			amount REAL NOT NULL DEFAULT 0,
			payment_method TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'pending',
			settled_at DATETIME,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
	}
	for _, s := range statements {
		if _, err := db.Exec(s); err != nil {
			log.Fatalf("Failed to create table: %v", err)
		}
	}
}

func SeedData(db *sql.DB) {
	var count int
	db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if count > 0 {
		return
	}

	log.Println("Seeding database...")

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	db.Exec("INSERT INTO users (username, password, role) VALUES (?, ?, ?)", "admin", string(hashedPassword), "admin")

	vehicles := []struct {
		plate, vtype, driver, status, location string
		capacity                               float64
	}{
		{"京A12345", "重型卡车", "张伟", "idle", "北京仓库", 20.0},
		{"京B67890", "中型货车", "李强", "dispatched", "天津中转站", 10.0},
		{"沪C11111", "轻型货车", "王刚", "idle", "上海仓库", 5.0},
		{"粤D22222", "重型卡车", "赵磊", "dispatched", "广州仓库", 20.0},
		{"川E33333", "中型货车", "陈明", "idle", "成都仓库", 10.0},
		{"鄂F44444", "轻型货车", "刘洋", "maintenance", "武汉仓库", 5.0},
		{"浙G55555", "重型卡车", "周杰", "idle", "杭州仓库", 20.0},
		{"苏H66666", "中型货车", "吴鹏", "dispatched", "南京仓库", 10.0},
	}
	for _, v := range vehicles {
		db.Exec("INSERT INTO vehicles (plate_number, type, capacity, driver, status, current_location) VALUES (?,?,?,?,?,?)",
			v.plate, v.vtype, v.capacity, v.driver, v.status, v.location)
	}

	routes := []struct {
		origin, dest, estTime, waypoints string
		distance                         float64
	}{
		{"北京", "上海", "12小时", "天津-济南-南京", 1200.0},
		{"北京", "广州", "24小时", "武汉-长沙", 2200.0},
		{"上海", "成都", "20小时", "南京-武汉-重庆", 1900.0},
		{"广州", "深圳", "2小时", "东莞", 140.0},
		{"成都", "重庆", "3小时", "内江", 340.0},
		{"武汉", "杭州", "8小时", "合肥-南京", 800.0},
	}
	for _, r := range routes {
		db.Exec("INSERT INTO routes (origin, destination, distance, estimated_time, waypoints) VALUES (?,?,?,?,?)",
			r.origin, r.dest, r.distance, r.estTime, r.waypoints)
	}

	waybills := []struct {
		no, sender, receiver, origin, dest, status string
		weight                                     float64
		vehicleID                                  int
	}{
		{"WB2024010001", "北京电子科技有限公司", "上海贸易集团", "北京", "上海", "in_transit", 15.5, 1},
		{"WB2024010002", "广州服装厂", "北京百货商场", "广州", "北京", "pending", 8.0, 0},
		{"WB2024010003", "成都食品公司", "重庆超市连锁", "成都", "重庆", "delivered", 3.2, 5},
		{"WB2024010004", "上海机械制造", "广州港务局", "上海", "广州", "in_transit", 18.0, 4},
		{"WB2024010005", "武汉汽车配件", "杭州电动车厂", "武汉", "杭州", "pending", 6.5, 0},
		{"WB2024010006", "深圳科技公司", "成都研究院", "深圳", "成都", "in_transit", 2.0, 2},
		{"WB2024010007", "北京医药集团", "武汉中心医院", "北京", "武汉", "delivered", 1.5, 1},
		{"WB2024010008", "南京教育用品", "上海学校", "南京", "上海", "pending", 4.0, 0},
		{"WB2024010009", "杭州茶叶公司", "北京茶庄", "杭州", "北京", "in_transit", 0.8, 7},
		{"WB2024010010", "广州家具厂", "成都家居市场", "广州", "成都", "pending", 25.0, 0},
		{"WB2024010011", "重庆钢铁集团", "上海建筑公司", "重庆", "上海", "in_transit", 20.0, 8},
		{"WB2024010012", "天津化工公司", "深圳电子厂", "天津", "深圳", "pending", 10.0, 0},
		{"WB2024010013", "长沙食品加工", "武汉批发市场", "长沙", "武汉", "delivered", 7.0, 2},
		{"WB2024010014", "郑州纺织厂", "南京服装城", "郑州", "南京", "in_transit", 12.0, 8},
		{"WB2024010015", "合肥电器公司", "广州家电卖场", "合肥", "广州", "pending", 9.0, 0},
	}
	for _, w := range waybills {
		now := time.Now().Format("2006-01-02 15:04:05")
		db.Exec("INSERT INTO waybills (waybill_no, sender, receiver, origin, destination, weight, status, vehicle_id, created_at, updated_at) VALUES (?,?,?,?,?,?,?,?,?,?)",
			w.no, w.sender, w.receiver, w.origin, w.dest, w.weight, w.status, w.vehicleID, now, now)
	}

	deliveries := []struct {
		waybillID    int
		deliveredAt  string
		receiverName string
		signature    string
		notes        string
	}{
		{3, "2024-01-15 14:30:00", "李经理", "已签收", "货物完好"},
		{7, "2024-01-16 09:20:00", "王主任", "已签收", "冷链运输正常"},
		{13, "2024-01-17 16:45:00", "张老板", "代签", "已与收件人电话确认"},
		{1, "2024-01-18 11:00:00", "陈总", "已签收", "提前到达"},
		{4, "2024-01-19 08:30:00", "赵主管", "已签收", "需叉车卸货"},
		{9, "2024-01-20 15:15:00", "刘店长", "已签收", "包装完好"},
		{11, "2024-01-21 10:00:00", "周工", "已签收", "重量核实无误"},
		{6, "2024-01-22 13:45:00", "吴经理", "代签", "收件人出差"},
		{14, "2024-01-23 17:30:00", "黄总", "已签收", "分批交付"},
		{5, "2024-01-24 09:00:00", "孙主任", "已签收", "配件齐全"},
	}
	for _, d := range deliveries {
		db.Exec("INSERT INTO deliveries (waybill_id, delivered_at, receiver_name, signature, notes) VALUES (?,?,?,?,?)",
			d.waybillID, d.deliveredAt, d.receiverName, d.signature, d.notes)
	}

	settlements := []struct {
		waybillID     int
		amount        float64
		paymentMethod string
		status        string
		settledAt     string
	}{
		{3, 450.00, "银行转账", "completed", "2024-01-16 10:00:00"},
		{7, 280.00, "在线支付", "completed", "2024-01-17 09:00:00"},
		{13, 520.00, "银行转账", "completed", "2024-01-18 11:00:00"},
		{1, 1800.00, "月结", "pending", ""},
		{4, 2200.00, "在线支付", "completed", "2024-01-20 14:00:00"},
		{9, 150.00, "现金", "completed", "2024-01-21 09:30:00"},
		{11, 3500.00, "月结", "pending", ""},
		{6, 680.00, "银行转账", "processing", ""},
	}
	for _, s := range settlements {
		var settledAt interface{}
		if s.settledAt != "" {
			settledAt = s.settledAt
		}
		db.Exec("INSERT INTO settlements (waybill_id, amount, payment_method, status, settled_at) VALUES (?,?,?,?,?)",
			s.waybillID, s.amount, s.paymentMethod, s.status, settledAt)
	}

	log.Println("Database seeded successfully.")
}

func TemplateFuncs() template.FuncMap {
	return template.FuncMap{
		"fmtFloat": func(f float64, prec int) string {
			return fmt.Sprintf(fmt.Sprintf("%%.%df", prec), f)
		},
		"statusLabel": func(status string) string {
			labels := map[string]string{
				"pending":     "待处理",
				"in_transit":  "运输中",
				"delivered":   "已送达",
				"cancelled":   "已取消",
				"idle":        "空闲",
				"dispatched":  "已调度",
				"maintenance": "维修中",
				"completed":   "已完成",
				"processing":  "处理中",
			}
			if label, ok := labels[status]; ok {
				return label
			}
			return status
		},
		"statusClass": func(status string) string {
			classes := map[string]string{
				"pending":     "warning",
				"in_transit":  "info",
				"delivered":   "success",
				"cancelled":   "danger",
				"idle":        "success",
				"dispatched":  "info",
				"maintenance": "warning",
				"completed":   "success",
				"processing":  "info",
			}
			if class, ok := classes[status]; ok {
				return class
			}
			return "secondary"
		},
	}
}
