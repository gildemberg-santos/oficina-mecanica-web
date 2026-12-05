package repository

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type Product struct {
	ID             bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Code           string        `bson:"code" json:"code"`
	Description    string        `bson:"description" json:"description"`
	StockQty       float64       `bson:"stockQty" json:"stockQty"`
	MinStockQty    float64       `bson:"minStockQty" json:"minStockQty"`
	CostCents      int64         `bson:"costCents" json:"costCents"`
	SalePriceCents int64         `bson:"salePriceCents" json:"salePriceCents"`
	Active         bool          `bson:"active" json:"active"`
	CreatedAt      interface{}   `bson:"createdAt" json:"createdAt"`
	UpdatedAt      interface{}   `bson:"updatedAt" json:"updatedAt"`
}

type ProductRepository struct{ col *mongo.Collection }

func NewProductRepository(db *mongo.Database) *ProductRepository {
	return &ProductRepository{col: db.Collection("products")}
}
func (r *ProductRepository) List(ctx context.Context, q string, lowStock bool) ([]Product, error) {
	filter := bson.M{}
	if q != "" {
		filter["description"] = bson.M{"$regex": q, "$options": "i"}
	}
	if lowStock {
		filter["minStockQty"] = bson.M{"$gt": 0}
		filter["$expr"] = bson.M{"$lte": []string{"$stockQty", "$minStockQty"}}
	}
	return ListAll[Product](ctx, r.col, filter, bson.D{{Key: "description", Value: 1}})
}
func (r *ProductRepository) Get(ctx context.Context, id bson.ObjectID) (Product, error) {
	return FindByID[Product](ctx, r.col, id)
}
func (r *ProductRepository) Create(ctx context.Context, p Product) (Product, error) {
	p.ID = NewObjectID()
	p.CreatedAt = Now()
	p.UpdatedAt = Now()
	if !p.Active {
		p.Active = true
	}
	_, err := r.col.InsertOne(ctx, p)
	return p, err
}
func (r *ProductRepository) Update(ctx context.Context, id bson.ObjectID, p Product) (Product, error) {
	p.UpdatedAt = Now()
	_, err := r.col.UpdateByID(ctx, id, bson.M{"$set": bson.M{"code": p.Code, "description": p.Description, "stockQty": p.StockQty, "minStockQty": p.MinStockQty, "costCents": p.CostCents, "salePriceCents": p.SalePriceCents, "active": p.Active, "updatedAt": p.UpdatedAt}})
	if err != nil {
		return p, err
	}
	return r.Get(ctx, id)
}
func (r *ProductRepository) Delete(ctx context.Context, id bson.ObjectID) error {
	return DeleteByID(ctx, r.col, id)
}
func (r *ProductRepository) AdjustStock(ctx context.Context, id bson.ObjectID, delta float64) error {
	_, err := r.col.UpdateByID(ctx, id, bson.M{"$inc": bson.M{"stockQty": delta}, "$set": bson.M{"updatedAt": Now()}})
	return err
}
