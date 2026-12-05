package repository

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type ServiceItem struct {
	ID          bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Description string        `bson:"description" json:"description"`
	PriceCents  int64         `bson:"priceCents" json:"priceCents"`
	Active      bool          `bson:"active" json:"active"`
	CreatedAt   interface{}   `bson:"createdAt" json:"createdAt"`
	UpdatedAt   interface{}   `bson:"updatedAt" json:"updatedAt"`
}
type ServiceRepository struct{ col *mongo.Collection }

func NewServiceRepository(db *mongo.Database) *ServiceRepository {
	return &ServiceRepository{col: db.Collection("services")}
}
func (r *ServiceRepository) List(ctx context.Context, q string) ([]ServiceItem, error) {
	filter := bson.M{}
	if q != "" {
		filter["description"] = bson.M{"$regex": q, "$options": "i"}
	}
	return ListAll[ServiceItem](ctx, r.col, filter, bson.D{{Key: "description", Value: 1}})
}
func (r *ServiceRepository) Get(ctx context.Context, id bson.ObjectID) (ServiceItem, error) {
	return FindByID[ServiceItem](ctx, r.col, id)
}
func (r *ServiceRepository) Create(ctx context.Context, s ServiceItem) (ServiceItem, error) {
	s.ID = NewObjectID()
	s.CreatedAt = Now()
	s.UpdatedAt = Now()
	s.Active = true
	_, err := r.col.InsertOne(ctx, s)
	return s, err
}
func (r *ServiceRepository) Update(ctx context.Context, id bson.ObjectID, s ServiceItem) (ServiceItem, error) {
	s.UpdatedAt = Now()
	_, err := r.col.UpdateByID(ctx, id, bson.M{"$set": bson.M{"description": s.Description, "priceCents": s.PriceCents, "active": s.Active, "updatedAt": s.UpdatedAt}})
	if err != nil {
		return s, err
	}
	return r.Get(ctx, id)
}
func (r *ServiceRepository) Delete(ctx context.Context, id bson.ObjectID) error {
	return DeleteByID(ctx, r.col, id)
}
