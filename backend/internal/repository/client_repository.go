package repository

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type Client struct {
	ID        bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Name      string        `bson:"name" json:"name"`
	Document  string        `bson:"document" json:"document"`
	Phone     string        `bson:"phone" json:"phone"`
	WhatsApp  string        `bson:"whatsapp" json:"whatsapp"`
	Email     string        `bson:"email" json:"email"`
	Address   string        `bson:"address" json:"address"`
	CreatedAt interface{}   `bson:"createdAt" json:"createdAt"`
	UpdatedAt interface{}   `bson:"updatedAt" json:"updatedAt"`
}

type ClientRepository struct{ col *mongo.Collection }

func NewClientRepository(db *mongo.Database) *ClientRepository {
	return &ClientRepository{col: db.Collection("clients")}
}
func (r *ClientRepository) EnsureIndexes(ctx context.Context) error {
	_, err := r.col.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "name", Value: 1}}},
		{Keys: bson.D{{Key: "createdAt", Value: -1}}},
	})
	return err
}
func (r *ClientRepository) List(ctx context.Context, q string) ([]Client, error) {
	filter := bson.M{}
	if q != "" {
		filter["name"] = bson.M{"$regex": q, "$options": "i"}
	}
	return ListAll[Client](ctx, r.col, filter, bson.D{{Key: "createdAt", Value: -1}})
}
func (r *ClientRepository) Get(ctx context.Context, id bson.ObjectID) (Client, error) {
	return FindByID[Client](ctx, r.col, id)
}
func (r *ClientRepository) Create(ctx context.Context, c Client) (Client, error) {
	c.ID = NewObjectID()
	c.CreatedAt = Now()
	c.UpdatedAt = Now()
	_, err := r.col.InsertOne(ctx, c)
	return c, err
}
func (r *ClientRepository) Update(ctx context.Context, id bson.ObjectID, c Client) (Client, error) {
	c.UpdatedAt = Now()
	_, err := r.col.UpdateByID(ctx, id, bson.M{"$set": bson.M{
		"name": c.Name, "document": c.Document, "phone": c.Phone, "whatsapp": c.WhatsApp,
		"email": c.Email, "address": c.Address, "updatedAt": c.UpdatedAt,
	}})
	if err != nil {
		return c, err
	}
	return r.Get(ctx, id)
}
func (r *ClientRepository) Delete(ctx context.Context, id bson.ObjectID) error {
	return DeleteByID(ctx, r.col, id)
}
