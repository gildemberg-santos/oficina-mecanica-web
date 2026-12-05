package repository

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type WorkOrderItem struct {
	Type           string  `bson:"type" json:"type"`
	RefID          string  `bson:"refId" json:"refId"`
	Description    string  `bson:"description" json:"description"`
	Quantity       float64 `bson:"quantity" json:"quantity"`
	UnitPriceCents int64   `bson:"unitPriceCents" json:"unitPriceCents"`
	TotalCents     int64   `bson:"totalCents" json:"totalCents"`
}

type WorkOrder struct {
	ID         bson.ObjectID   `bson:"_id,omitempty" json:"id"`
	Number     int64           `bson:"number" json:"number"`
	ClientID   bson.ObjectID   `bson:"clientId" json:"clientId"`
	VehicleID  *bson.ObjectID  `bson:"vehicleId,omitempty" json:"vehicleId,omitempty"`
	Status     string          `bson:"status" json:"status"`
	Type       string          `bson:"type" json:"type"`
	OpenedAt   interface{}     `bson:"openedAt" json:"openedAt"`
	ClosedAt   interface{}     `bson:"closedAt,omitempty" json:"closedAt,omitempty"`
	Mileage    int             `bson:"mileage" json:"mileage"`
	Notes      string          `bson:"notes" json:"notes"`
	Items      []WorkOrderItem `bson:"items" json:"items"`
	TotalCents int64           `bson:"totalCents" json:"totalCents"`
	CreatedBy  string          `bson:"createdBy,omitempty" json:"createdBy,omitempty"`
	CreatedAt  interface{}     `bson:"createdAt" json:"createdAt"`
	UpdatedAt  interface{}     `bson:"updatedAt" json:"updatedAt"`
}

type WorkOrderRepository struct {
	col      *mongo.Collection
	counters *mongo.Collection
}

func NewWorkOrderRepository(db *mongo.Database) *WorkOrderRepository {
	return &WorkOrderRepository{col: db.Collection("work_orders"), counters: db.Collection("counters")}
}

func (r *WorkOrderRepository) NextNumber(ctx context.Context) (int64, error) {
	res := r.counters.FindOneAndUpdate(ctx, bson.M{"_id": "work_order_number"},
		bson.M{"$inc": bson.M{"seq": 1}},
		options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After))
	var doc struct {
		Seq int64 `bson:"seq"`
	}
	if err := res.Decode(&doc); err != nil {
		return 0, err
	}
	return doc.Seq, nil
}

func (r *WorkOrderRepository) List(ctx context.Context, status, clientID string) ([]WorkOrder, error) {
	filter := bson.M{}
	if status != "" {
		filter["status"] = status
	}
	if clientID != "" {
		if oid, err := ObjectIDFromHex(clientID); err == nil {
			filter["clientId"] = oid
		}
	}
	return ListAll[WorkOrder](ctx, r.col, filter, bson.D{{Key: "createdAt", Value: -1}})
}
func (r *WorkOrderRepository) Get(ctx context.Context, id bson.ObjectID) (WorkOrder, error) {
	return FindByID[WorkOrder](ctx, r.col, id)
}
func (r *WorkOrderRepository) Create(ctx context.Context, wo WorkOrder) (WorkOrder, error) {
	wo.ID = NewObjectID()
	wo.CreatedAt = Now()
	wo.UpdatedAt = Now()
	wo.OpenedAt = Now()
	_, err := r.col.InsertOne(ctx, wo)
	return wo, err
}
func (r *WorkOrderRepository) Update(ctx context.Context, id bson.ObjectID, set bson.M) error {
	set["updatedAt"] = Now()
	_, err := r.col.UpdateByID(ctx, id, bson.M{"$set": set})
	return err
}
func (r *WorkOrderRepository) Delete(ctx context.Context, id bson.ObjectID) error {
	return DeleteByID(ctx, r.col, id)
}
