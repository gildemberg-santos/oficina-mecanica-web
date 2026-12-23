package repository

import (
	"context"
	"errors"
	"slices"

	"github.com/oficina-mecanica/web/internal/domain"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// MigrateToCompanies converte um banco de instalação única: os dados sem empresa
// passam para company. Deve rodar antes de EnsureIndexes e pode ser repetida.
func (s *Store) MigrateToCompanies(ctx context.Context, company domain.Company) (bool, error) {
	// Índices antigos que impediriam duas empresas de ter a OS nº 1 ou um caixa aberto, ou
	// mais de um pagamento por OS.
	for col, name := range map[*mongo.Collection]string{s.Orders.col: "number_1", s.Registers.col: "single_open_register",
		s.Movements.col: "workOrderId_1"} {
		var cmdErr mongo.CommandError
		err := col.Indexes().DropOne(ctx, name)
		// 26: coleção inexistente; 27: índice inexistente.
		if err != nil && !(errors.As(err, &cmdErr) && slices.Contains([]int32{26, 27}, cmdErr.Code)) {
			return false, err
		}
	}

	collections := []*mongo.Collection{s.Clients.col, s.Vehicles.col, s.Products.col, s.Services.col, s.Orders.col,
		s.Registers.col, s.Movements.col, s.Stock.col, s.Audit.col, s.Users.col}
	orphan := bson.M{"companyId": bson.M{"$exists": false}, "role": bson.M{"$ne": domain.RoleAdmin}}
	pending := false
	for _, col := range collections {
		n, err := col.CountDocuments(ctx, orphan, options.Count().SetLimit(1))
		if err != nil {
			return false, err
		}
		pending = pending || n > 0
	}
	if !pending {
		return false, nil
	}

	// Uma execução interrompida já pode ter criado a empresa.
	existing, err := s.Companies.FindOne(ctx, Filter{})
	switch {
	case err == nil:
		company = existing
	case errors.Is(err, domain.ErrNotFound):
		if err := s.Companies.Insert(ctx, company); err != nil {
			return false, err
		}
	default:
		return false, err
	}

	counters := s.db.Collection("counters")
	var old struct {
		Seq int64 `bson:"seq"`
	}
	err = counters.FindOne(ctx, bson.M{"_id": "work_order_number"}).Decode(&old)
	if err == nil {
		if _, err := counters.UpdateOne(ctx, bson.M{"_id": counterID(company.ID, "work_order_number")},
			bson.M{"$max": bson.M{"seq": old.Seq}}, options.UpdateOne().SetUpsert(true)); err != nil {
			return false, err
		}
	} else if !errors.Is(err, mongo.ErrNoDocuments) {
		return false, err
	}

	for _, col := range collections {
		if _, err := col.UpdateMany(ctx, orphan, bson.M{"$set": bson.M{"companyId": company.ID}}); err != nil {
			return false, err
		}
	}
	return true, nil
}
