package repository

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type Vehicle struct {
	ID        bson.ObjectID `bson:"_id,omitempty" json:"id"`
	ClientID  bson.ObjectID `bson:"clientId" json:"clientId"`
	Plate     string        `bson:"plate" json:"plate"`
	Model     string        `bson:"model" json:"model"`
	Brand     string        `bson:"brand" json:"brand"`
	Year      int           `bson:"year" json:"year"`
	Color     string        `bson:"color" json:"color"`
	Mileage   int           `bson:"mileage" json:"mileage"`
	CreatedAt interface{}   `bson:"createdAt" json:"createdAt"`
	UpdatedAt interface{}   `bson:"updatedAt" json:"updatedAt"`
}
type VehicleRepository struct{ col *mongo.Collection }

func NewVehicleRepository(db *mongo.Database) *VehicleRepository {
	return &VehicleRepository{col: db.Collection("vehicles")}
}
func (r *VehicleRepository) List(ctx context.Context, clientID string, plate string) ([]Vehicle, error) {
	filter := bson.M{}
	if clientID != "" {
		if oid, err := ObjectIDFromHex(clientID); err == nil {
			filter["clientId"] = oid
		}
	}
	if plate != "" {
		filter["plate"] = bson.M{"$regex": plate, "$options": "i"}
	}
	return ListAll[Vehicle](ctx, r.col, filter, bson.D{{Key: "createdAt", Value: -1}})
}
func (r *VehicleRepository) Get(ctx context.Context, id bson.ObjectID) (Vehicle, error) {
	return FindByID[Vehicle](ctx, r.col, id)
}
func (r *VehicleRepository) Create(ctx context.Context, v Vehicle) (Vehicle, error) {
	v.ID = NewObjectID()
	v.CreatedAt = Now()
	v.UpdatedAt = Now()
	_, err := r.col.InsertOne(ctx, v)
	return v, err
}
func (r *VehicleRepository) Update(ctx context.Context, id bson.ObjectID, v Vehicle) (Vehicle, error) {
	v.UpdatedAt = Now()
	_, err := r.col.UpdateByID(ctx, id, bson.M{"$set": bson.M{"clientId": v.ClientID, "plate": v.Plate, "model": v.Model, "brand": v.Brand, "year": v.Year, "color": v.Color, "mileage": v.Mileage, "updatedAt": v.UpdatedAt}})
	if err != nil {
		return v, err
	}
	return r.Get(ctx, id)
}
func (r *VehicleRepository) Delete(ctx context.Context, id bson.ObjectID) error {
	return DeleteByID(ctx, r.col, id)
}
