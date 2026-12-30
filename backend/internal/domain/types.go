// Package domain contém entidades, enums e regras puras.
package domain

import (
	"context"
	"slices"
	"time"
)

const (
	// RoleAdmin administra a plataforma e não pertence a nenhuma empresa.
	RoleAdmin    = "platform_admin"
	RoleOwner    = "owner"
	RoleOperator = "operator"

	StatusOpen       = "aberto"
	StatusInProgress = "em_andamento"
	StatusWaiting    = "aguardando_peca"
	StatusReady      = "pronto"
	StatusDelivered  = "entregue"
	StatusCancelled  = "cancelado"

	TypeBudget  = "orcamento"
	TypeService = "servico"

	BudgetApproved = "aprovado"
	BudgetPartial  = "aprovado_parcial"
	BudgetRefused  = "recusado"

	ItemProduct = "produto"
	ItemService = "servico"

	MovementIn  = "entrada"
	MovementOut = "saida"

	PaymentCash = "dinheiro"

	RegisterOpen   = "open"
	RegisterClosed = "closed"

	StockIn     = "entrada"
	StockOut    = "saida"
	StockAdjust = "ajuste" // só em registros antigos, de quando a edição do cadastro mudava o estoque

	CategoryServiceSale  = "Venda de Serviço"
	CategoryWithdrawal   = "Retirada"
	CategoryContribution = "Aporte"
	CategoryOrderPayment = "Pagamento OS"
	CategoryCardFee      = "Taxa de Cartão"
	CategoryRefund       = "Devolução"

	ReceivableOpen    = "aberta"
	ReceivableOverdue = "vencida"
	ReceivablePaid    = "paga"
)

var (
	Statuses       = []string{StatusOpen, StatusInProgress, StatusWaiting, StatusReady, StatusDelivered, StatusCancelled}
	PaymentMethods = []string{PaymentCash, "credito", "debito", "pix", "boleto"}
	CashCategories = []string{CategoryServiceSale, "Venda de Peça", CategoryOrderPayment, "Despesa Operacional", "Compra de Peças",
		CategoryCardFee, CategoryRefund, CategoryWithdrawal, CategoryContribution, "Outros"}
	PendingStatuses = []string{StatusOpen, StatusInProgress, StatusWaiting}

	transitions = map[string][]string{
		StatusOpen:       {StatusInProgress, StatusCancelled},
		StatusInProgress: {StatusWaiting, StatusReady, StatusCancelled},
		StatusWaiting:    {StatusInProgress, StatusReady, StatusCancelled},
		StatusReady:      {StatusDelivered, StatusCancelled},
	}
)

// CanTransition informa se a OS pode passar de from para to.
func CanTransition(from, to string) bool { return slices.Contains(transitions[from], to) }

// AffectsResult informa se a categoria conta como faturamento ou despesa. Aporte e
// retirada movem o caixa, mas são dinheiro do dono, não resultado da oficina.
func AffectsResult(category string) bool {
	return category != CategoryContribution && category != CategoryWithdrawal
}

// IsFinal informa se a OS não pode mais ser alterada.
func IsFinal(status string) bool { return status == StatusDelivered || status == StatusCancelled }

// Company é uma oficina; todos os dados operacionais pertencem a uma.
type Company struct {
	CardFees CardFees `bson:"cardFees" json:"cardFees"`

	ID        string    `bson:"_id" json:"id"`
	Name      string    `bson:"name" json:"name"`
	Document  string    `bson:"document" json:"document"`
	Phone     string    `bson:"phone" json:"phone"`
	Address   string    `bson:"address" json:"address"`
	Active    bool      `bson:"active" json:"active"`
	CreatedAt time.Time `bson:"createdAt" json:"createdAt"`
	UpdatedAt time.Time `bson:"updatedAt" json:"updatedAt"`

	// LogoID muda a cada envio; vazio quando a empresa não tem logo.
	LogoID string `bson:"logoId" json:"logoId"`

	// Features são as exceções da empresa à chave geral de cada funcionalidade (ADR 0013); só o administrador as vê.
	Features map[string]bool `bson:"features,omitempty" json:"-"`
}

// CompanyLogo é a imagem PNG impressa na OS. Fica fora de Company, que é lida a cada requisição.
type CompanyLogo struct {
	Owned     `bson:",inline"`
	ID        string    `bson:"_id"`
	Data      []byte    `bson:"data"`
	CreatedAt time.Time `bson:"createdAt"`
}

// CardFees são as taxas da maquininha, em centésimos de por cento (250 = 2,50%).
type CardFees struct {
	CreditBps int64 `bson:"creditBps" json:"creditBps"`
	DebitBps  int64 `bson:"debitBps" json:"debitBps"`
}

// Fee calcula a taxa sobre um recebimento, arredondando meio centavo para cima.
func (f CardFees) Fee(paymentMethod string, amount MoneyCents) MoneyCents {
	bps := int64(0)
	switch paymentMethod {
	case "credito":
		bps = f.CreditBps
	case "debito":
		bps = f.DebitBps
	}
	return (amount*bps + 5000) / 10000
}

// Owned marca documentos de uma empresa. O repositório preenche e filtra o campo.
type Owned struct {
	CompanyID string `bson:"companyId,omitempty" json:"-"`
}

func (o *Owned) SetCompanyID(id string) { o.CompanyID = id }

type User struct {
	Owned        `bson:",inline"`
	ID           string     `bson:"_id" json:"id"`
	Name         string     `bson:"name" json:"name"`
	Email        string     `bson:"email" json:"email"`
	PasswordHash string     `bson:"passwordHash" json:"-"`
	Role         string     `bson:"role" json:"role"`
	Active       bool       `bson:"active" json:"active"`
	CreatedAt    time.Time  `bson:"createdAt" json:"createdAt"`
	UpdatedAt    time.Time  `bson:"updatedAt" json:"updatedAt"`
	LastLoginAt  *time.Time `bson:"lastLoginAt,omitempty" json:"lastLoginAt,omitempty"`
}

type Session struct {
	ID            string    `bson:"_id"`
	UserID        string    `bson:"userId"`
	TokenHash     string    `bson:"tokenHash"`
	CSRFHash      string    `bson:"csrfHash"`
	CreatedAt     time.Time `bson:"createdAt"`
	ExpiresAt     time.Time `bson:"expiresAt"`
	IdleExpiresAt time.Time `bson:"idleExpiresAt"`
	// ActingCompanyID marca a sessão em que o administrador acessa uma empresa como owner.
	ActingCompanyID string `bson:"actingCompanyId,omitempty"`
}

type Client struct {
	Owned     `bson:",inline"`
	ID        string    `bson:"_id" json:"id"`
	Name      string    `bson:"name" json:"name"`
	Document  string    `bson:"document" json:"document"`
	Phone     string    `bson:"phone" json:"phone"`
	WhatsApp  string    `bson:"whatsapp" json:"whatsapp"`
	Email     string    `bson:"email" json:"email"`
	Address   string    `bson:"address" json:"address"`
	CreatedAt time.Time `bson:"createdAt" json:"createdAt"`
	UpdatedAt time.Time `bson:"updatedAt" json:"updatedAt"`
}

type Vehicle struct {
	Owned     `bson:",inline"`
	ID        string    `bson:"_id" json:"id"`
	ClientID  string    `bson:"clientId" json:"clientId"`
	Plate     string    `bson:"plate" json:"plate"`
	Model     string    `bson:"model" json:"model"`
	Brand     string    `bson:"brand" json:"brand"`
	Year      int       `bson:"year" json:"year"`
	Color     string    `bson:"color" json:"color"`
	Mileage   int       `bson:"mileage" json:"mileage"`
	CreatedAt time.Time `bson:"createdAt" json:"createdAt"`
	UpdatedAt time.Time `bson:"updatedAt" json:"updatedAt"`
}

// ProductGroup agrupa peças em até dois níveis: grupo e subgrupo.
type ProductGroup struct {
	Owned `bson:",inline"`
	ID    string `bson:"_id" json:"id"`
	Name  string `bson:"name" json:"name"`
	// ParentID é o grupo principal; vazio quando este é o principal.
	ParentID string `bson:"parentId" json:"parentId"`
	Prefix   string `bson:"prefix" json:"prefix"`
	// Code é o caminho até o grupo (FIL ou FIL-OLE) e inicia o SKU das peças dele.
	Code      string    `bson:"code" json:"code"`
	CreatedAt time.Time `bson:"createdAt" json:"createdAt"`
	UpdatedAt time.Time `bson:"updatedAt" json:"updatedAt"`
}

type Product struct {
	Owned `bson:",inline"`
	ID    string `bson:"_id" json:"id"`
	// SKU é o "código interno" da tela: vai do grupo até a peça (FIL-OLE-0001). Só o servidor
	// o define; vazio apenas em cadastros anteriores a ele.
	SKU     string `bson:"sku" json:"sku"`
	GroupID string `bson:"groupId" json:"groupId"`
	// Code é livre: código do fabricante ou de barras.
	Code           string     `bson:"code" json:"code"`
	Description    string     `bson:"description" json:"description"`
	StockQty       float64    `bson:"stockQty" json:"stockQty"`
	MinStockQty    float64    `bson:"minStockQty" json:"minStockQty"`
	CostCents      MoneyCents `bson:"costCents" json:"costCents"`
	SalePriceCents MoneyCents `bson:"salePriceCents" json:"salePriceCents"`
	CreatedAt      time.Time  `bson:"createdAt" json:"createdAt"`
	UpdatedAt      time.Time  `bson:"updatedAt" json:"updatedAt"`
}

// LowStock segue a regra: estoque <= mínimo, apenas quando há mínimo definido.
func (p Product) LowStock() bool { return p.MinStockQty > 0 && p.StockQty <= p.MinStockQty }

type Service struct {
	Owned       `bson:",inline"`
	ID          string     `bson:"_id" json:"id"`
	Description string     `bson:"description" json:"description"`
	PriceCents  MoneyCents `bson:"priceCents" json:"priceCents"`
	CreatedAt   time.Time  `bson:"createdAt" json:"createdAt"`
	UpdatedAt   time.Time  `bson:"updatedAt" json:"updatedAt"`
}

type WorkOrderItem struct {
	Type           string     `bson:"type" json:"type"`
	RefID          string     `bson:"refId" json:"refId"`
	SKU            string     `bson:"sku,omitempty" json:"sku,omitempty"`
	Description    string     `bson:"description" json:"description"`
	Quantity       float64    `bson:"quantity" json:"quantity"`
	UnitPriceCents MoneyCents `bson:"unitPriceCents" json:"unitPriceCents"`
	TotalCents     MoneyCents `bson:"totalCents" json:"totalCents"`
	// CostCents é o custo unitário da peça; ausente em serviços e em OS antigas.
	CostCents *MoneyCents `bson:"costCents,omitempty" json:"costCents,omitempty"`
}

// BudgetDecision é a resposta do cliente ao orçamento.
type BudgetDecision struct {
	Result string    `bson:"result" json:"result"`
	At     time.Time `bson:"at" json:"at"`
	By     string    `bson:"by" json:"by"`
	// Note registra como o cliente respondeu, por exemplo "por WhatsApp".
	Note string `bson:"note" json:"note"`
	// QuotedTotalCents é o total orçado, antes de retirar os itens recusados.
	QuotedTotalCents MoneyCents `bson:"quotedTotalCents" json:"quotedTotalCents"`
	// Online indica que o próprio cliente respondeu, pelo link; By fica vazio.
	Online bool `bson:"online,omitempty" json:"online,omitempty"`
}

// ApprovalLink permite ao cliente responder a uma versão do orçamento sem login. Os tokens
// ficam só como hash; gerar de novo para a mesma versão mantém os links já enviados.
type ApprovalLink struct {
	TokenHashes []string  `bson:"tokenHashes" json:"-"`
	CreatedAt   time.Time `bson:"createdAt" json:"createdAt"`
	CreatedBy   string    `bson:"createdBy" json:"-"`
	// OrderUpdatedAt é a versão que o cliente avalia; editar o orçamento invalida o link.
	OrderUpdatedAt time.Time `bson:"orderUpdatedAt" json:"orderUpdatedAt"`
}

type WorkOrder struct {
	Owned      `bson:",inline"`
	ID         string          `bson:"_id" json:"id"`
	Number     int64           `bson:"number" json:"number"`
	ClientID   string          `bson:"clientId" json:"clientId"`
	VehicleID  string          `bson:"vehicleId" json:"vehicleId"`
	Status     string          `bson:"status" json:"status"`
	Type       string          `bson:"type" json:"type"`
	OpenedAt   time.Time       `bson:"openedAt" json:"openedAt"`
	ClosedAt   *time.Time      `bson:"closedAt" json:"closedAt"`
	Mileage    int             `bson:"mileage" json:"mileage"`
	Notes      string          `bson:"notes" json:"notes"`
	Items      []WorkOrderItem `bson:"items" json:"items"`
	TotalCents MoneyCents      `bson:"totalCents" json:"totalCents"`
	// ValidUntil é o último dia de validade do orçamento (AAAA-MM-DD no fuso da operação).
	ValidUntil string `bson:"validUntil,omitempty" json:"validUntil,omitempty"`
	// Decision e RefusedItems só existem depois da resposta do cliente ao orçamento.
	Decision     *BudgetDecision `bson:"decision,omitempty" json:"decision,omitempty"`
	RefusedItems []WorkOrderItem `bson:"refusedItems,omitempty" json:"refusedItems,omitempty"`
	// ApprovalLink é o acesso do cliente ao orçamento; ausente enquanto não houver link.
	ApprovalLink *ApprovalLink `bson:"approvalLink,omitempty" json:"approvalLink,omitempty"`
	// Messages guarda o último envio ao cliente, por tipo de mensagem.
	Messages map[string]OrderMessage `bson:"messages,omitempty" json:"messages,omitempty"`
	// Inspection é a vistoria de entrada; ausente enquanto não houver checklist nem foto.
	Inspection *Inspection `bson:"inspection,omitempty" json:"inspection,omitempty"`
	CreatedBy  string      `bson:"createdBy" json:"createdBy"`
	CreatedAt  time.Time   `bson:"createdAt" json:"createdAt"`
	UpdatedAt  time.Time   `bson:"updatedAt" json:"updatedAt"`
	DeletedAt  *time.Time  `bson:"deletedAt" json:"-"`
}

// PendingBudget informa se a OS é um orçamento à espera da resposta do cliente.
func (o WorkOrder) PendingBudget() bool { return o.Type == TypeBudget && o.Status == StatusOpen }

type CashRegister struct {
	Owned               `bson:",inline"`
	ID                  string     `bson:"_id" json:"id"`
	Status              string     `bson:"status" json:"status"`
	OpenedAt            time.Time  `bson:"openedAt" json:"openedAt"`
	ClosedAt            *time.Time `bson:"closedAt" json:"closedAt"`
	OpeningBalanceCents MoneyCents `bson:"openingBalanceCents" json:"openingBalanceCents"`
	ClosingBalanceCents MoneyCents `bson:"closingBalanceCents" json:"closingBalanceCents"`
	// Conferência da gaveta no fechamento; ausente em caixas abertos ou antigos.
	ExpectedCashCents *MoneyCents `bson:"expectedCashCents,omitempty" json:"expectedCashCents,omitempty"`
	CountedCashCents  *MoneyCents `bson:"countedCashCents,omitempty" json:"countedCashCents,omitempty"`
	DifferenceCents   *MoneyCents `bson:"differenceCents,omitempty" json:"differenceCents,omitempty"`
	OpenedBy          string      `bson:"openedBy" json:"openedBy"`
	ClosedBy          string      `bson:"closedBy" json:"closedBy"`
}

type CashMovement struct {
	Owned          `bson:",inline"`
	ID             string     `bson:"_id" json:"id"`
	CashRegisterID string     `bson:"cashRegisterId" json:"cashRegisterId"`
	Type           string     `bson:"type" json:"type"`
	Category       string     `bson:"category" json:"category"`
	Description    string     `bson:"description" json:"description"`
	AmountCents    MoneyCents `bson:"amountCents" json:"amountCents"`
	PaymentMethod  string     `bson:"paymentMethod" json:"paymentMethod"`
	// WorkOrderID liga o pagamento (ou a devolução) à OS; o valor pago é a soma deles.
	WorkOrderID string `bson:"workOrderId,omitempty" json:"workOrderId,omitempty"`
	// ReceivableID identifica a parcela quitada pelo pagamento.
	ReceivableID string `bson:"receivableId,omitempty" json:"receivableId,omitempty"`
	// FeeOf liga a taxa de cartão ao pagamento que a gerou.
	FeeOf     string    `bson:"feeOf,omitempty" json:"feeOf,omitempty"`
	CreatedAt time.Time `bson:"createdAt" json:"createdAt"`
}

// Receivable é uma parcela (ou fiado) de uma OS entregue. O valor recebido não é gravado
// aqui: é sempre a soma dos movimentos de caixa ligados a ela.
type Receivable struct {
	Owned       `bson:",inline"`
	ID          string     `bson:"_id" json:"id"`
	WorkOrderID string     `bson:"workOrderId" json:"workOrderId"`
	OrderNumber int64      `bson:"orderNumber" json:"orderNumber"`
	ClientID    string     `bson:"clientId" json:"clientId"`
	Installment int        `bson:"installment" json:"installment"`
	Count       int        `bson:"count" json:"count"`
	DueDate     string     `bson:"dueDate" json:"dueDate"` // AAAA-MM-DD no fuso da operação
	AmountCents MoneyCents `bson:"amountCents" json:"amountCents"`
	CreatedAt   time.Time  `bson:"createdAt" json:"createdAt"`
	UpdatedAt   time.Time  `bson:"updatedAt" json:"updatedAt"`
}

type StockMovement struct {
	Owned       `bson:",inline"`
	ID          string    `bson:"_id" json:"id"`
	ProductID   string    `bson:"productId" json:"productId"`
	Type        string    `bson:"type" json:"type"`
	Quantity    float64   `bson:"quantity" json:"quantity"`
	Reason      string    `bson:"reason" json:"reason"`
	WorkOrderID string    `bson:"workOrderId,omitempty" json:"workOrderId,omitempty"`
	CreatedAt   time.Time `bson:"createdAt" json:"createdAt"`
}

type AuditLog struct {
	Owned    `bson:",inline"`
	ID       string `bson:"_id" json:"id"`
	Entity   string `bson:"entity" json:"entity"`
	EntityID string `bson:"entityId" json:"entityId"`
	Action   string `bson:"action" json:"action"`
	ActorID  string `bson:"actorId" json:"actorId"`
	// ByAdmin indica que foi o administrador da plataforma, de fora da empresa.
	ByAdmin   bool           `bson:"byAdmin,omitempty" json:"byAdmin,omitempty"`
	Before    map[string]any `bson:"before,omitempty" json:"before,omitempty"`
	After     map[string]any `bson:"after,omitempty" json:"after,omitempty"`
	CreatedAt time.Time      `bson:"createdAt" json:"createdAt"`
}

// Actor é o usuário que executa a operação.
type Actor struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
	// CompanyID define os dados que a operação enxerga; vazio para o administrador.
	CompanyID string `json:"-"`
	// Impersonating indica o administrador da plataforma acessando a empresa como owner.
	Impersonating bool `json:"impersonating,omitempty"`
}

type actorKey struct{}

func WithActor(ctx context.Context, a Actor) context.Context {
	return context.WithValue(ctx, actorKey{}, a)
}

func ActorFrom(ctx context.Context) Actor {
	a, _ := ctx.Value(actorKey{}).(Actor)
	return a
}

// Setting é um valor da instalação, fora de qualquer empresa.
type Setting struct {
	ID    string `bson:"_id"`
	Value string `bson:"value"`
}
