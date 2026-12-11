package model

import "time"

type User struct {
	ID       int64
	Name     string
	Username string
}

type Customer struct {
	ID        int64
	Name      string
	Phone     string
	Address   string
	Note      string
	CreatedAt time.Time
}

type Service struct {
	ID       int64
	Name     string
	Category string
	Speed    string
	Unit     string
	Price    int64
	Duration int
	Active   bool
}

type Machine struct {
	ID        int64
	Name      string
	Purchased time.Time
	Price     int64
	Status    string
}

type OrderItem struct {
	ServiceID   int64
	ServiceName string
	Unit        string
	Quantity    float64
	Price       int64
	Subtotal    int64
}

type StatusEvent struct {
	Status string
	At     time.Time
	User   string
}

type Payment struct {
	PaidAt   time.Time
	Method   string
	Amount   int64
	Note     string
	Recorder string
}

type ExpenseCategory struct {
	ID   int64
	Name string
}

type Expense struct {
	ID          int64
	CategoryID  int64
	Category    string
	MachineID   int64
	MachineName string
	Recorder    string
	Date        time.Time
	Description string
	Amount      int64
}

type Order struct {
	ID            int64
	Number        string
	CustomerID    int64
	CustomerName  string
	CustomerPhone string
	CustomerAddr  string
	CreatedBy     string
	CreatedAt     time.Time
	EstimatedAt   time.Time
	FinishedAt    *time.Time
	Delivery      string
	DeliveryAddr  string
	Status        string
	Note          string
	Total         int64
	Paid          int64
	Items         []OrderItem
	History       []StatusEvent
	Payments      []Payment
}

type Dashboard struct {
	IncomeToday   int64
	ExpensesToday int64
	Unfinished    int
	Ready         int
	Unpaid        int
	RecentOrders  []Order
}

type ReportSummary struct {
	Income         int64
	CashIncome     int64
	TransferIncome int64
	Expenses       int64
	Net            int64
}

type PaymentReport struct {
	Date         time.Time
	OrderNumber  string
	CustomerName string
	Method       string
	Amount       int64
}

type ExpenseCategoryReport struct {
	Category string
	Count    int
	Total    int64
}

type ServiceReport struct {
	Name     string
	Unit     string
	Quantity float64
	Revenue  int64
}

type OutstandingReport struct {
	Order
	Services string
}

type CustomerReport struct {
	Name       string
	OrderCount int
	Spent      int64
	LastOrder  time.Time
}

type MachineReport struct {
	Name           string
	Status         string
	Purchased      *time.Time
	PurchasePrice  int64
	ServiceCount   int
	ServiceTotal   int64
	ServiceRatio   float64
	CanEvaluate    bool
	Recommendation string
}

type Reports struct {
	From              string
	To                string
	MachineThreshold  int64
	Summary           ReportSummary
	Payments          []PaymentReport
	ExpenseCategories []ExpenseCategoryReport
	Services          []ServiceReport
	Outstanding       []OutstandingReport
	Customers         []CustomerReport
	Machines          []MachineReport
}
