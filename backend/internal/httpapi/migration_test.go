package httpapi_test

import (
	"context"
	"testing"

	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/platform/ids"
	"github.com/oficina-mecanica/web/internal/repository"
	"github.com/oficina-mecanica/web/internal/service"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func TestMigrationFromSingleCompany(t *testing.T) {
	ctx := context.Background()
	db, closeDB, err := repository.Connect(ctx, mongoURI, "test_"+ids.New())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Drop(ctx); _ = closeDB(ctx) })

	// Banco da versão anterior: sem empresa, com os índices antigos e o contador global.
	must := func(_ any, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(db.Collection("users").InsertOne(ctx, bson.M{"_id": "u", "email": "dono@example.com", "role": "owner", "active": true}))
	must(db.Collection("work_orders").InsertOne(ctx, bson.M{"_id": "o", "number": 7, "deletedAt": nil}))
	must(db.Collection("counters").InsertOne(ctx, bson.M{"_id": "work_order_number", "seq": 7}))
	must(db.Collection("work_orders").Indexes().CreateOne(ctx, mongo.IndexModel{Keys: bson.D{{Key: "number", Value: 1}}, Options: options.Index().SetUnique(true)}))
	must(db.Collection("cash_registers").Indexes().CreateOne(ctx, mongo.IndexModel{Keys: bson.D{{Key: "status", Value: 1}},
		Options: options.Index().SetUnique(true).SetName("single_open_register")}))

	must(db.Collection("cash_movements").InsertOne(ctx, bson.M{"_id": "m", "workOrderId": "o", "type": "entrada", "amountCents": 100}))
	must(db.Collection("cash_movements").Indexes().CreateOne(ctx, mongo.IndexModel{Keys: bson.D{{Key: "workOrderId", Value: 1}}, Options: options.Index().
		SetUnique(true).SetPartialFilterExpression(bson.M{"workOrderId": bson.M{"$exists": true}})}))

	store := repository.NewStore(db)
	svc := service.New(store)
	for i, want := range []bool{true, false} {
		migrated, err := svc.Migrate(ctx)
		if err != nil || migrated != want {
			t.Fatalf("run %d: migrated=%v err=%v", i, migrated, err)
		}
	}
	if err := store.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}

	companies, err := svc.ListCompanies(ctx)
	if err != nil || len(companies) != 1 {
		t.Fatalf("companies = %v %v", companies, err)
	}
	tenant := domain.WithActor(ctx, domain.Actor{CompanyID: companies[0].ID})
	if _, err := store.Orders.Get(tenant, "o"); err != nil {
		t.Errorf("order: %v", err)
	}
	if _, err := store.Members.Get(tenant, "u"); err != nil {
		t.Errorf("user: %v", err)
	}
	// Uma OS passa a aceitar vários pagamentos.
	if err := store.Movements.Insert(tenant, domain.CashMovement{ID: "m2", WorkOrderID: "o"}); err != nil {
		t.Errorf("second payment: %v", err)
	}
	if n, err := store.NextNumber(tenant, "work_order_number"); err != nil || n != 8 {
		t.Errorf("number = %d %v", n, err)
	}
}
