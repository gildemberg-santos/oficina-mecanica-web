package repository

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type StockMovement struct {
	ID          bson.ObjectID  `bson:"_id,omitempty" json:"id"`
	ProductID   bson.ObjectID  `bson:"productId" json:"productId"`
	Type        string         `bson:"type" json:"type"` // in|out|adjust
	Quantity    float64        `bson:"quantity" json:"quantity"`
	Reason      string         `bson:"reason" json:"reason"`
	WorkOrderID *bson.ObjectID `bson:"workOrderId,omitempty" json:"workOrderId,omitempty"`
	CreatedAt   interface{}    `bson:"createdAt" json:"createdAt"`
}

type StockRepository struct{ col *mongo.Collection }

func NewStockRepository(db *mongo.Database) *StockRepository {
	return &StockRepository{col: db.Collection("stock_movements")}
}
func (r *StockRepository) Add(ctx context.Context, m StockMovement) error {
	m.ID = NewObjectID()
	m.CreatedAt = Now()
	_, err := r.col.InsertOne(ctx, m)
	return err
}
func (r *StockRepository) ListByProduct(ctx context.Context, productID bson.ObjectID) ([]StockMovement, error) {
	return ListAll[StockMovement](ctx, r.col, bson.M{"productId": productID}, bson.D{{Key: "createdAt", Value: -1}})
}
