package repository

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type AuditLog struct {
	ID        bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Entity    string        `bson:"entity" json:"entity"`
	EntityID  string        `bson:"entityId" json:"entityId"`
	Action    string        `bson:"action" json:"action"`
	ActorID   string        `bson:"actorId" json:"actorId"`
	Before    any           `bson:"before,omitempty" json:"before,omitempty"`
	After     any           `bson:"after,omitempty" json:"after,omitempty"`
	Metadata  any           `bson:"metadata,omitempty" json:"metadata,omitempty"`
	CreatedAt interface{}   `bson:"createdAt" json:"createdAt"`
}

type AuditRepository struct{ col *mongo.Collection }

func NewAuditRepository(db *mongo.Database) *AuditRepository {
	return &AuditRepository{col: db.Collection("audit_logs")}
}
func (r *AuditRepository) Add(ctx context.Context, log AuditLog) {
	log.ID = NewObjectID()
	log.CreatedAt = Now()
	_, _ = r.col.InsertOne(ctx, log)
}
func (r *AuditRepository) List(ctx context.Context, entity string) ([]AuditLog, error) {
	filter := bson.M{}
	if entity != "" {
		filter["entity"] = entity
	}
	return ListAll[AuditLog](ctx, r.col, filter, bson.D{{Key: "createdAt", Value: -1}})
}
