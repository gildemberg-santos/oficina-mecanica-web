package repository

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type CashRegister struct {
	ID                  bson.ObjectID  `bson:"_id,omitempty" json:"id"`
	OpenedAt            interface{}    `bson:"openedAt" json:"openedAt"`
	ClosedAt            interface{}    `bson:"closedAt,omitempty" json:"closedAt,omitempty"`
	OpeningBalanceCents int64          `bson:"openingBalanceCents" json:"openingBalanceCents"`
	ClosingBalanceCents int64          `bson:"closingBalanceCents" json:"closingBalanceCents"`
	OpenedBy            bson.ObjectID  `bson:"openedBy,omitempty" json:"openedBy,omitempty"`
	ClosedBy            *bson.ObjectID `bson:"closedBy,omitempty" json:"closedBy,omitempty"`
	Status              string         `bson:"status" json:"status"`
}

type CashMovement struct {
	ID             bson.ObjectID  `bson:"_id,omitempty" json:"id"`
	CashRegisterID bson.ObjectID  `bson:"cashRegisterId" json:"cashRegisterId"`
	Type           string         `bson:"type" json:"type"`
	Category       string         `bson:"category" json:"category"`
	Description    string         `bson:"description" json:"description"`
	AmountCents    int64          `bson:"amountCents" json:"amountCents"`
	PaymentMethod  string         `bson:"paymentMethod" json:"paymentMethod"`
	WorkOrderID    *bson.ObjectID `bson:"workOrderId,omitempty" json:"workOrderId,omitempty"`
	CreatedAt      interface{}    `bson:"createdAt" json:"createdAt"`
}

type CashRepository struct {
	registers *mongo.Collection
	movements *mongo.Collection
}

func NewCashRepository(db *mongo.Database) *CashRepository {
	return &CashRepository{registers: db.Collection("cash_registers"), movements: db.Collection("cash_movements")}
}

func (r *CashRepository) GetOpen(ctx context.Context) (*CashRegister, error) {
	var c CashRegister
	err := r.registers.FindOne(ctx, bson.M{"status": "open"}).Decode(&c)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &c, nil
}

func (r *CashRepository) Open(ctx context.Context, openingBalanceCents int64, openedBy bson.ObjectID) (CashRegister, error) {
	c := CashRegister{ID: NewObjectID(), OpenedAt: Now(), OpeningBalanceCents: openingBalanceCents, OpenedBy: openedBy, Status: "open"}
	_, err := r.registers.InsertOne(ctx, c)
	return c, err
}

func (r *CashRepository) Close(ctx context.Context, id bson.ObjectID, closingBalanceCents int64, closedBy bson.ObjectID) error {
	_, err := r.registers.UpdateByID(ctx, id, bson.M{"$set": bson.M{"status": "closed", "closedAt": Now(), "closingBalanceCents": closingBalanceCents, "closedBy": closedBy}})
	return err
}

func (r *CashRepository) List(ctx context.Context) ([]CashRegister, error) {
	return ListAll[CashRegister](ctx, r.registers, bson.M{}, bson.D{{Key: "openedAt", Value: -1}})
}

func (r *CashRepository) Get(ctx context.Context, id bson.ObjectID) (CashRegister, error) {
	return FindByID[CashRegister](ctx, r.registers, id)
}

func (r *CashRepository) AddMovement(ctx context.Context, m CashMovement) (CashMovement, error) {
	m.ID = NewObjectID()
	m.CreatedAt = Now()
	_, err := r.movements.InsertOne(ctx, m)
	return m, err
}

func (r *CashRepository) ListMovements(ctx context.Context, cashRegisterID bson.ObjectID) ([]CashMovement, error) {
	return ListAll[CashMovement](ctx, r.movements, bson.M{"cashRegisterId": cashRegisterID}, bson.D{{Key: "createdAt", Value: 1}})
}

func (r *CashRepository) SumByType(ctx context.Context, cashRegisterID bson.ObjectID) (entries int64, exits int64, err error) {
	movs, err := r.ListMovements(ctx, cashRegisterID)
	if err != nil {
		return 0, 0, err
	}
	for _, m := range movs {
		if m.Type == "entrada" {
			entries += m.AmountCents
		} else {
			exits += m.AmountCents
		}
	}
	return entries, exits, nil
}

func (r *CashRepository) GetMovement(ctx context.Context, id bson.ObjectID) (CashMovement, error) {
	return FindByID[CashMovement](ctx, r.movements, id)
}
func (r *CashRepository) UpdateMovement(ctx context.Context, id bson.ObjectID, m CashMovement) (CashMovement, error) {
	_, err := r.movements.UpdateByID(ctx, id, bson.M{"$set": bson.M{"type": m.Type, "category": m.Category, "description": m.Description, "amountCents": m.AmountCents, "paymentMethod": m.PaymentMethod}})
	if err != nil {
		return m, err
	}
	return r.GetMovement(ctx, id)
}
func (r *CashRepository) DeleteMovement(ctx context.Context, id bson.ObjectID) error {
	return DeleteByID(ctx, r.movements, id)
}
