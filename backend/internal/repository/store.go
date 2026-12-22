// Package repository concentra a persistência no MongoDB.
package repository

import (
	"context"
	"errors"
	"regexp"
	"time"

	"github.com/oficina-mecanica/web/internal/domain"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

// Filter é um filtro de consulta.
type Filter = bson.M

// Collection oferece as operações comuns sobre documentos do tipo T.
type Collection[T any] struct{ col *mongo.Collection }

func (c Collection[T]) Insert(ctx context.Context, doc T) error {
	_, err := c.col.InsertOne(ctx, doc)
	return translate(err)
}

func (c Collection[T]) FindOne(ctx context.Context, filter Filter) (T, error) {
	var v T
	err := c.col.FindOne(ctx, filter).Decode(&v)
	return v, translate(err)
}

func (c Collection[T]) Get(ctx context.Context, id string) (T, error) {
	return c.FindOne(ctx, Filter{"_id": id})
}

// Find lista documentos; sort usa "campo" (crescente) ou "-campo" (decrescente).
func (c Collection[T]) Find(ctx context.Context, filter Filter, sort string) ([]T, error) {
	opts := options.Find().SetCollation(&options.Collation{Locale: "pt", Strength: 1})
	if sort != "" {
		dir := 1
		if sort[0] == '-' {
			dir, sort = -1, sort[1:]
		}
		opts.SetSort(bson.D{{Key: sort, Value: dir}, {Key: "_id", Value: dir}})
	}
	cur, err := c.col.Find(ctx, filter, opts)
	if err != nil {
		return nil, translate(err)
	}
	out := []T{}
	if err := cur.All(ctx, &out); err != nil {
		return nil, translate(err)
	}
	return out, nil
}

func (c Collection[T]) Count(ctx context.Context, filter Filter) (int64, error) {
	return c.col.CountDocuments(ctx, filter)
}

// Update aplica $set ao primeiro documento que casar com o filtro.
func (c Collection[T]) Update(ctx context.Context, filter Filter, set Filter) error {
	res, err := c.col.UpdateOne(ctx, filter, bson.M{"$set": set})
	if err != nil {
		return translate(err)
	}
	if res.MatchedCount == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (c Collection[T]) Delete(ctx context.Context, id string) error {
	res, err := c.col.DeleteOne(ctx, Filter{"_id": id})
	if err != nil {
		return translate(err)
	}
	if res.DeletedCount == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (c Collection[T]) DeleteMany(ctx context.Context, filter Filter) error {
	_, err := c.col.DeleteMany(ctx, filter)
	return translate(err)
}

// translate converte erros do driver em erros de domínio, preservando os demais
// (inclusive os rótulos que o driver usa para repetir transações).
func translate(err error) error {
	switch {
	case errors.Is(err, mongo.ErrNoDocuments):
		return domain.ErrNotFound
	case mongo.IsDuplicateKeyError(err):
		return domain.ErrConflict
	}
	return err
}

// Contains monta um filtro "contém", sem diferenciar maiúsculas, escapando o texto.
func Contains(text string) bson.M {
	return bson.M{"$regex": regexp.QuoteMeta(text), "$options": "i"}
}

// Store reúne as coleções do sistema.
type Store struct {
	db *mongo.Database

	Users     Collection[domain.User]
	Sessions  Collection[domain.Session]
	Clients   Collection[domain.Client]
	Vehicles  Collection[domain.Vehicle]
	Products  Collection[domain.Product]
	Services  Collection[domain.Service]
	Orders    Collection[domain.WorkOrder]
	Registers Collection[domain.CashRegister]
	Movements Collection[domain.CashMovement]
	Stock     Collection[domain.StockMovement]
	Audit     Collection[domain.AuditLog]
}

func NewStore(db *mongo.Database) *Store {
	return &Store{
		db:        db,
		Users:     Collection[domain.User]{db.Collection("users")},
		Sessions:  Collection[domain.Session]{db.Collection("sessions")},
		Clients:   Collection[domain.Client]{db.Collection("clients")},
		Vehicles:  Collection[domain.Vehicle]{db.Collection("vehicles")},
		Products:  Collection[domain.Product]{db.Collection("products")},
		Services:  Collection[domain.Service]{db.Collection("services")},
		Orders:    Collection[domain.WorkOrder]{db.Collection("work_orders")},
		Registers: Collection[domain.CashRegister]{db.Collection("cash_registers")},
		Movements: Collection[domain.CashMovement]{db.Collection("cash_movements")},
		Stock:     Collection[domain.StockMovement]{db.Collection("stock_movements")},
		Audit:     Collection[domain.AuditLog]{db.Collection("audit_logs")},
	}
}

// Connect abre a conexão e valida o primário.
func Connect(ctx context.Context, uri, dbName string) (*mongo.Database, func(context.Context) error, error) {
	client, err := mongo.Connect(options.Client().ApplyURI(uri).SetBSONOptions(&options.BSONOptions{DefaultDocumentM: true}))
	if err != nil {
		return nil, nil, err
	}
	pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := client.Ping(pingCtx, readpref.Primary()); err != nil {
		_ = client.Disconnect(context.Background())
		return nil, nil, err
	}
	return client.Database(dbName), client.Disconnect, nil
}

func (s *Store) Ping(ctx context.Context) error { return s.db.Client().Ping(ctx, readpref.Primary()) }

// WithTx executa fn em uma transação (exige replica set). O driver repete fn em
// conflitos de escrita, então fn deve ler o estado dentro da própria transação.
func (s *Store) WithTx(ctx context.Context, fn func(context.Context) error) error {
	session, err := s.db.Client().StartSession()
	if err != nil {
		return err
	}
	defer session.EndSession(ctx)
	_, err = session.WithTransaction(ctx, func(tx context.Context) (any, error) { return nil, fn(tx) })
	return err
}

// NextNumber devolve o próximo número sequencial.
func (s *Store) NextNumber(ctx context.Context, name string) (int64, error) {
	var doc struct {
		Seq int64 `bson:"seq"`
	}
	err := s.db.Collection("counters").FindOneAndUpdate(ctx, bson.M{"_id": name}, bson.M{"$inc": bson.M{"seq": 1}},
		options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After)).Decode(&doc)
	return doc.Seq, err
}

// LockRegister marca um caixa aberto dentro da transação, serializando as
// operações concorrentes sobre ele. filter vazio trava o caixa aberto atual.
func (s *Store) LockRegister(ctx context.Context, filter Filter) (domain.CashRegister, error) {
	query := Filter{"status": domain.RegisterOpen}
	for k, v := range filter {
		query[k] = v
	}
	var reg domain.CashRegister
	err := s.Registers.col.FindOneAndUpdate(ctx, query, bson.M{"$inc": bson.M{"revision": 1}}).Decode(&reg)
	return reg, translate(err)
}

// AdjustStock soma delta ao estoque, mantendo 3 casas decimais.
func (s *Store) AdjustStock(ctx context.Context, productID string, delta float64, at time.Time) error {
	res, err := s.Products.col.UpdateOne(ctx, bson.M{"_id": productID}, mongo.Pipeline{
		{{Key: "$set", Value: bson.M{
			"stockQty":  bson.M{"$round": bson.A{bson.M{"$add": bson.A{"$stockQty", delta}}, 3}},
			"updatedAt": at,
		}}},
	})
	if err != nil {
		return translate(err)
	}
	if res.MatchedCount == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// EnsureIndexes cria os índices; os únicos garantem regras de negócio.
func (s *Store) EnsureIndexes(ctx context.Context) error {
	unique := func() *options.IndexOptionsBuilder { return options.Index().SetUnique(true) }
	indexes := map[*mongo.Collection][]mongo.IndexModel{
		s.Users.col: {{Keys: bson.D{{Key: "email", Value: 1}}, Options: unique()}},
		s.Sessions.col: {
			{Keys: bson.D{{Key: "tokenHash", Value: 1}}, Options: unique()},
			{Keys: bson.D{{Key: "userId", Value: 1}}},
			{Keys: bson.D{{Key: "expiresAt", Value: 1}}, Options: options.Index().SetExpireAfterSeconds(0)},
		},
		s.Clients.col:  {{Keys: bson.D{{Key: "name", Value: 1}}}},
		s.Vehicles.col: {{Keys: bson.D{{Key: "clientId", Value: 1}}}, {Keys: bson.D{{Key: "plate", Value: 1}}}},
		s.Orders.col: {
			{Keys: bson.D{{Key: "number", Value: 1}}, Options: unique()},
			{Keys: bson.D{{Key: "clientId", Value: 1}}},
			{Keys: bson.D{{Key: "status", Value: 1}, {Key: "createdAt", Value: -1}}},
		},
		s.Registers.col: {{Keys: bson.D{{Key: "status", Value: 1}}, Options: unique().
			SetName("single_open_register").SetPartialFilterExpression(bson.M{"status": domain.RegisterOpen})}},
		s.Movements.col: {
			{Keys: bson.D{{Key: "cashRegisterId", Value: 1}}},
			{Keys: bson.D{{Key: "createdAt", Value: 1}}},
			{Keys: bson.D{{Key: "workOrderId", Value: 1}}, Options: unique().
				SetPartialFilterExpression(bson.M{"workOrderId": bson.M{"$exists": true}})},
		},
		s.Stock.col: {{Keys: bson.D{{Key: "productId", Value: 1}}}},
		s.Audit.col: {{Keys: bson.D{{Key: "createdAt", Value: -1}}}},
	}
	for col, models := range indexes {
		if _, err := col.Indexes().CreateMany(ctx, models); err != nil {
			return err
		}
	}
	return nil
}
