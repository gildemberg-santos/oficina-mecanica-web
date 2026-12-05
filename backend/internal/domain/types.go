package domain

import "time"

type MoneyCents int64

type Role string

const (
	RoleOwner    Role = "owner"
	RoleOperator Role = "operator"
)

type WorkOrderStatus string

const (
	WorkOrderStatusOpen       WorkOrderStatus = "aberto"
	WorkOrderStatusInProgress WorkOrderStatus = "em_andamento"
	WorkOrderStatusWaiting    WorkOrderStatus = "aguardando_peca"
	WorkOrderStatusReady      WorkOrderStatus = "pronto"
	WorkOrderStatusDelivered  WorkOrderStatus = "entregue"
	WorkOrderStatusCancelled  WorkOrderStatus = "cancelado"
)

type WorkOrderType string

const (
	WorkOrderTypeBudget  WorkOrderType = "orcamento"
	WorkOrderTypeService WorkOrderType = "servico"
)

type WorkOrderItemType string

const (
	WorkOrderItemProduct WorkOrderItemType = "product"
	WorkOrderItemService WorkOrderItemType = "service"
)

type CashMovementType string

const (
	CashMovementIn  CashMovementType = "entrada"
	CashMovementOut CashMovementType = "saida"
)

type PaymentMethod string

const (
	PaymentCash   PaymentMethod = "dinheiro"
	PaymentCredit PaymentMethod = "credito"
	PaymentDebit  PaymentMethod = "debito"
	PaymentPix    PaymentMethod = "pix"
	PaymentBoleto PaymentMethod = "boleto"
)

type Client struct {
	ID        string    `json:"id" bson:"_id,omitempty"`
	Name      string    `json:"name" bson:"name"`
	Document  string    `json:"document" bson:"document"`
	Phone     string    `json:"phone" bson:"phone"`
	WhatsApp  string    `json:"whatsapp" bson:"whatsapp"`
	Email     string    `json:"email" bson:"email"`
	Address   string    `json:"address" bson:"address"`
	CreatedAt time.Time `json:"createdAt" bson:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt" bson:"updatedAt"`
}

type Vehicle struct {
	ID        string    `json:"id" bson:"_id,omitempty"`
	ClientID  string    `json:"clientId" bson:"clientId"`
	Plate     string    `json:"plate" bson:"plate"`
	Model     string    `json:"model" bson:"model"`
	Brand     string    `json:"brand" bson:"brand"`
	Year      int       `json:"year" bson:"year"`
	Color     string    `json:"color" bson:"color"`
	Mileage   int       `json:"mileage" bson:"mileage"`
	CreatedAt time.Time `json:"createdAt" bson:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt" bson:"updatedAt"`
}

type Product struct {
	ID             string     `json:"id" bson:"_id,omitempty"`
	Code           string     `json:"code" bson:"code"`
	Description    string     `json:"description" bson:"description"`
	StockQty       float64    `json:"stockQty" bson:"stockQty"`
	MinStockQty    float64    `json:"minStockQty" bson:"minStockQty"`
	CostCents      MoneyCents `json:"costCents" bson:"costCents"`
	SalePriceCents MoneyCents `json:"salePriceCents" bson:"salePriceCents"`
	Active         bool       `json:"active" bson:"active"`
	CreatedAt      time.Time  `json:"createdAt" bson:"createdAt"`
	UpdatedAt      time.Time  `json:"updatedAt" bson:"updatedAt"`
}

type Service struct {
	ID          string     `json:"id" bson:"_id,omitempty"`
	Description string     `json:"description" bson:"description"`
	PriceCents  MoneyCents `json:"priceCents" bson:"priceCents"`
	Active      bool       `json:"active" bson:"active"`
	CreatedAt   time.Time  `json:"createdAt" bson:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt" bson:"updatedAt"`
}

type WorkOrderItem struct {
	Type           WorkOrderItemType `json:"type" bson:"type"`
	RefID          string            `json:"refId" bson:"refId"`
	Description    string            `json:"description" bson:"description"`
	Quantity       float64           `json:"quantity" bson:"quantity"`
	UnitPriceCents MoneyCents        `json:"unitPriceCents" bson:"unitPriceCents"`
	TotalCents     MoneyCents        `json:"totalCents" bson:"totalCents"`
}

type WorkOrder struct {
	ID         string          `json:"id" bson:"_id,omitempty"`
	Number     int64           `json:"number" bson:"number"`
	ClientID   string          `json:"clientId" bson:"clientId"`
	VehicleID  *string         `json:"vehicleId,omitempty" bson:"vehicleId,omitempty"`
	Status     WorkOrderStatus `json:"status" bson:"status"`
	Type       WorkOrderType   `json:"type" bson:"type"`
	OpenedAt   time.Time       `json:"openedAt" bson:"openedAt"`
	ClosedAt   *time.Time      `json:"closedAt,omitempty" bson:"closedAt,omitempty"`
	Mileage    int             `json:"mileage" bson:"mileage"`
	Notes      string          `json:"notes" bson:"notes"`
	Items      []WorkOrderItem `json:"items" bson:"items"`
	TotalCents MoneyCents      `json:"totalCents" bson:"totalCents"`
	CreatedBy  string          `json:"createdBy" bson:"createdBy"`
	CreatedAt  time.Time       `json:"createdAt" bson:"createdAt"`
	UpdatedAt  time.Time       `json:"updatedAt" bson:"updatedAt"`
}
