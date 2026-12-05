package repository

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func Now() time.Time { return time.Now().UTC() }

func NewObjectID() bson.ObjectID { return bson.NewObjectID() }

func ObjectIDFromHex(id string) (bson.ObjectID, error) { return bson.ObjectIDFromHex(id) }

func FindByID[T any](ctx context.Context, col *mongo.Collection, id bson.ObjectID) (T, error) {
	var v T
	err := col.FindOne(ctx, bson.M{"_id": id}).Decode(&v)
	return v, err
}

func DeleteByID(ctx context.Context, col *mongo.Collection, id bson.ObjectID) error {
	res, err := col.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return mongo.ErrNoDocuments
	}
	return nil
}

func ListAll[T any](ctx context.Context, col *mongo.Collection, filter bson.M, sort bson.D) ([]T, error) {
	if filter == nil {
		filter = bson.M{}
	}
	if sort == nil {
		sort = bson.D{{Key: "createdAt", Value: -1}}
	}
	cur, err := col.Find(ctx, filter, options.Find().SetSort(sort))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var out []T
	if err := cur.All(ctx, &out); err != nil {
		return nil, err
	}
	if out == nil {
		out = []T{}
	}
	return out, nil
}
