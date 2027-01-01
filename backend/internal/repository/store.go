// Package repository concentra a persistência no MongoDB.
package repository

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"strings"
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
// Coleções de empresa (scoped) filtram e gravam sempre a empresa do contexto e
// recusam a operação quando não há uma.
type Collection[T any] struct {
	col    *mongo.Collection
	scoped bool
}

// company devolve a empresa da operação.
func company(ctx context.Context) (string, error) {
	id := domain.ActorFrom(ctx).CompanyID
	if id == "" {
		return "", domain.ErrForbidden
	}
	return id, nil
}

// scope acrescenta a empresa ao filtro, sem alterar o original.
func scope(ctx context.Context, filter Filter) (Filter, error) {
	id, err := company(ctx)
	if err != nil {
		return nil, err
	}
	out := Filter{}
	maps.Copy(out, filter)
	out["companyId"] = id
	return out, nil
}

func (c Collection[T]) filter(ctx context.Context, filter Filter) (Filter, error) {
	if !c.scoped {
		return filter, nil
	}
	return scope(ctx, filter)
}

func (c Collection[T]) Insert(ctx context.Context, doc T) error {
	if c.scoped {
		id, err := company(ctx)
		if err != nil {
			return err
		}
		owned, ok := any(&doc).(interface{ SetCompanyID(string) })
		if !ok {
			return fmt.Errorf("%T não pertence a uma empresa", doc)
		}
		owned.SetCompanyID(id)
	}
	_, err := c.col.InsertOne(ctx, doc)
	return translate(err)
}

func (c Collection[T]) FindOne(ctx context.Context, filter Filter) (T, error) {
	var v T
	filter, err := c.filter(ctx, filter)
	if err != nil {
		return v, err
	}
	err = c.col.FindOne(ctx, filter).Decode(&v)
	return v, translate(err)
}

func (c Collection[T]) Get(ctx context.Context, id string) (T, error) {
	return c.FindOne(ctx, Filter{"_id": id})
}

// Find lista documentos; sort usa "campo" (crescente) ou "-campo" (decrescente).
func (c Collection[T]) Find(ctx context.Context, filter Filter, sort string) ([]T, error) {
	return c.find(ctx, filter, sort, domain.Page{})
}

// FindPage lista uma página e conta o total do filtro.
func (c Collection[T]) FindPage(ctx context.Context, filter Filter, sort string, page domain.Page) (domain.List[T], error) {
	items, err := c.find(ctx, filter, sort, page)
	out := domain.List[T]{Items: items, Total: int64(len(items))}
	if err != nil || page.Size == 0 {
		return out, err
	}
	out.Total, err = c.Count(ctx, filter)
	return out, err
}

func (c Collection[T]) find(ctx context.Context, filter Filter, sort string, page domain.Page) ([]T, error) {
	filter, err := c.filter(ctx, filter)
	if err != nil {
		return nil, err
	}
	opts := options.Find()
	// A ordenação em português só vale para textos; nas demais consultas ela
	// impediria o uso dos índices.
	if sort == "name" || sort == "description" || sort == "plate" {
		opts.SetCollation(&options.Collation{Locale: "pt", Strength: 1})
	}
	if sort != "" {
		dir := 1
		if sort[0] == '-' {
			dir, sort = -1, sort[1:]
		}
		opts.SetSort(bson.D{{Key: sort, Value: dir}, {Key: "_id", Value: dir}})
	}
	if page.Size > 0 {
		opts.SetSkip(int64(page.Number-1) * int64(page.Size)).SetLimit(int64(page.Size))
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
	filter, err := c.filter(ctx, filter)
	if err != nil {
		return 0, err
	}
	return c.col.CountDocuments(ctx, filter)
}

// Update aplica $set ao primeiro documento que casar com o filtro.
func (c Collection[T]) Update(ctx context.Context, filter Filter, set Filter) error {
	filter, err := c.filter(ctx, filter)
	if err != nil {
		return err
	}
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
	filter, err := c.filter(ctx, Filter{"_id": id})
	if err != nil {
		return err
	}
	res, err := c.col.DeleteOne(ctx, filter)
	if err != nil {
		return translate(err)
	}
	if res.DeletedCount == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (c Collection[T]) DeleteMany(ctx context.Context, filter Filter) error {
	filter, err := c.filter(ctx, filter)
	if err != nil {
		return err
	}
	_, err = c.col.DeleteMany(ctx, filter)
	return translate(err)
}

// Aggregate roda as etapas somente sobre os documentos do filtro (nas coleções de empresa,
// sempre os da empresa do contexto) e grava o resultado em out.
func (c Collection[T]) Aggregate(ctx context.Context, filter Filter, stages []Filter, out any) error {
	filter, err := c.filter(ctx, filter)
	if err != nil {
		return err
	}
	cur, err := c.col.Aggregate(ctx, append([]Filter{{"$match": filter}}, stages...))
	if err != nil {
		return translate(err)
	}
	return translate(cur.All(ctx, out))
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

// maxSearchWords limita o custo de uma busca.
const maxSearchWords = 8

// accents lista as variações aceitas de cada letra. As maiúsculas são explícitas para não
// depender de como o banco trata acentos sem diferenciar maiúsculas.
var accents = map[rune]string{
	'a': "aáàâãäÁÀÂÃÄ", 'e': "eéèêëÉÈÊË", 'i': "iíìîïÍÌÎÏ", 'o': "oóòôõöÓÒÔÕÖ", 'u': "uúùûüÚÙÛÜ", 'c': "cçÇ",
}

// ContainsWords exige que cada palavra do texto apareça em algum dos campos, em qualquer
// ordem e sem diferenciar maiúsculas ou acentos. Texto vazio não filtra.
func ContainsWords(text string, fields ...string) Filter {
	words := strings.Fields(strings.ToLower(text))
	if len(words) == 0 {
		return Filter{}
	}
	all := []Filter{}
	for _, word := range words[:min(len(words), maxSearchWords)] {
		var pattern strings.Builder
		for _, r := range word {
			pattern.WriteString(letterPattern(r))
		}
		some := []Filter{}
		for _, f := range fields {
			some = append(some, Filter{f: bson.M{"$regex": pattern.String(), "$options": "i"}})
		}
		all = append(all, Filter{"$or": some})
	}
	return Filter{"$and": all}
}

func letterPattern(r rune) string {
	for _, variants := range accents {
		if strings.ContainsRune(variants, r) {
			return "[" + variants + "]"
		}
	}
	return regexp.QuoteMeta(string(r))
}

// EqualFold monta um filtro de igualdade sem diferenciar maiúsculas.
func EqualFold(text string) bson.M {
	return bson.M{"$regex": "^" + regexp.QuoteMeta(text) + "$", "$options": "i"}
}

// Store reúne as coleções do sistema.
type Store struct {
	db *mongo.Database

	// Globais: usadas na autenticação e na administração da plataforma.
	Companies Collection[domain.Company]
	Users     Collection[domain.User]
	Sessions  Collection[domain.Session]
	Settings  Collection[domain.Setting]

	// Da empresa do contexto.
	Members     Collection[domain.User]
	Clients     Collection[domain.Client]
	Vehicles    Collection[domain.Vehicle]
	Products    Collection[domain.Product]
	Groups      Collection[domain.ProductGroup]
	Services    Collection[domain.Service]
	Orders      Collection[domain.WorkOrder]
	Registers   Collection[domain.CashRegister]
	Movements   Collection[domain.CashMovement]
	Stock       Collection[domain.StockMovement]
	Receivables Collection[domain.Receivable]
	Audit       Collection[domain.AuditLog]
	Logos       Collection[domain.CompanyLogo]
	Images      Collection[domain.InspectionImage]
}

func global[T any](db *mongo.Database, name string) Collection[T] {
	return Collection[T]{col: db.Collection(name)}
}

func scoped[T any](db *mongo.Database, name string) Collection[T] {
	return Collection[T]{col: db.Collection(name), scoped: true}
}

func NewStore(db *mongo.Database) *Store {
	return &Store{
		db:          db,
		Companies:   global[domain.Company](db, "companies"),
		Users:       global[domain.User](db, "users"),
		Sessions:    global[domain.Session](db, "sessions"),
		Settings:    global[domain.Setting](db, "settings"),
		Members:     scoped[domain.User](db, "users"),
		Clients:     scoped[domain.Client](db, "clients"),
		Vehicles:    scoped[domain.Vehicle](db, "vehicles"),
		Products:    scoped[domain.Product](db, "products"),
		Groups:      scoped[domain.ProductGroup](db, "product_groups"),
		Services:    scoped[domain.Service](db, "services"),
		Orders:      scoped[domain.WorkOrder](db, "work_orders"),
		Registers:   scoped[domain.CashRegister](db, "cash_registers"),
		Movements:   scoped[domain.CashMovement](db, "cash_movements"),
		Stock:       scoped[domain.StockMovement](db, "stock_movements"),
		Receivables: scoped[domain.Receivable](db, "receivables"),
		Audit:       scoped[domain.AuditLog](db, "audit_logs"),
		Logos:       scoped[domain.CompanyLogo](db, "company_logos"),
		Images:      scoped[domain.InspectionImage](db, "inspection_images"),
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
		return nil, nil, fmt.Errorf("sem conexão com o MongoDB: confira usuário e senha da MONGO_URI e, no Atlas, o IP em Network Access: %w", err)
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

// OrderByApprovalToken acha a OS pelo hash do token do link do cliente. É a única leitura de OS
// sem empresa no contexto: como numa sessão, o token é que diz de qual empresa se trata.
func (s *Store) OrderByApprovalToken(ctx context.Context, hash string) (domain.WorkOrder, error) {
	var o domain.WorkOrder
	err := s.Orders.col.FindOne(ctx, Filter{"approvalLink.tokenHashes": hash, "deletedAt": nil}).Decode(&o)
	return o, translate(err)
}

// NextNumber devolve o próximo número sequencial da empresa.
func (s *Store) NextNumber(ctx context.Context, name string) (int64, error) {
	id, err := company(ctx)
	if err != nil {
		return 0, err
	}
	var doc struct {
		Seq int64 `bson:"seq"`
	}
	err = s.db.Collection("counters").FindOneAndUpdate(ctx, bson.M{"_id": counterID(id, name)}, bson.M{"$inc": bson.M{"seq": 1}},
		options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After)).Decode(&doc)
	return doc.Seq, err
}

func counterID(companyID, name string) string { return companyID + ":" + name }

// LockRegister marca um caixa aberto dentro da transação, serializando as
// operações concorrentes sobre ele. filter vazio trava o caixa aberto atual.
func (s *Store) LockRegister(ctx context.Context, filter Filter) (domain.CashRegister, error) {
	query := Filter{"status": domain.RegisterOpen}
	for k, v := range filter {
		query[k] = v
	}
	var reg domain.CashRegister
	query, err := scope(ctx, query)
	if err != nil {
		return reg, err
	}
	err = s.Registers.col.FindOneAndUpdate(ctx, query, bson.M{"$inc": bson.M{"revision": 1}}).Decode(&reg)
	return reg, translate(err)
}

// AdjustStock soma delta ao estoque, mantendo 3 casas decimais.
func (s *Store) AdjustStock(ctx context.Context, productID string, delta float64, at time.Time) error {
	filter, err := scope(ctx, Filter{"_id": productID})
	if err != nil {
		return err
	}
	res, err := s.Products.col.UpdateOne(ctx, filter, mongo.Pipeline{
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
	// keys monta o índice sempre prefixado pela empresa.
	keys := func(fields ...string) bson.D {
		d := bson.D{{Key: "companyId", Value: 1}}
		for _, f := range fields {
			d = append(d, bson.E{Key: f, Value: 1})
		}
		return d
	}
	indexes := map[*mongo.Collection][]mongo.IndexModel{
		s.Users.col: {{Keys: bson.D{{Key: "email", Value: 1}}, Options: unique()}, {Keys: keys()}},
		s.Sessions.col: {
			{Keys: bson.D{{Key: "tokenHash", Value: 1}}, Options: unique()},
			{Keys: bson.D{{Key: "userId", Value: 1}}},
			{Keys: bson.D{{Key: "expiresAt", Value: 1}}, Options: options.Index().SetExpireAfterSeconds(0)},
		},
		s.Clients.col:  {{Keys: keys("name")}},
		s.Vehicles.col: {{Keys: keys("clientId")}, {Keys: keys("plate")}},
		s.Products.col: {
			{Keys: keys("description")},
			// Parcial: peças anteriores ao SKU não têm o campo.
			{Keys: keys("sku"), Options: unique().SetPartialFilterExpression(bson.M{"sku": bson.M{"$gt": ""}})},
			{Keys: keys("groupId")},
		},
		s.Groups.col:   {{Keys: keys("code"), Options: unique()}, {Keys: keys("parentId")}},
		s.Services.col: {{Keys: keys("description")}},
		s.Logos.col:    {{Keys: keys(), Options: unique()}},
		s.Images.col:   {{Keys: keys("workOrderId")}},
		s.Orders.col: {
			{Keys: keys("number"), Options: unique()},
			{Keys: keys("clientId")},
			{Keys: keys("status", "createdAt")},
			// Dashboard: fechadas no mês e criadas hoje.
			{Keys: keys("closedAt")},
			{Keys: keys("createdAt")},
			// Sem a empresa: é o token que a identifica.
			{Keys: bson.D{{Key: "approvalLink.tokenHashes", Value: 1}}, Options: options.Index().SetSparse(true)},
		},
		s.Registers.col: {{Keys: keys(), Options: unique().
			SetName("single_open_register_per_company").SetPartialFilterExpression(bson.M{"status": domain.RegisterOpen})}},
		s.Movements.col: {
			{Keys: keys("cashRegisterId")},
			{Keys: keys("createdAt")},
			{Keys: keys("workOrderId")},
			{Keys: keys("receivableId")},
			{Keys: keys("feeOf")},
		},
		s.Receivables.col: {{Keys: keys("workOrderId")}, {Keys: keys("dueDate")}},
		s.Stock.col:       {{Keys: keys("productId")}},
		s.Audit.col:       {{Keys: keys("createdAt")}},
	}
	for col, models := range indexes {
		if _, err := col.Indexes().CreateMany(ctx, models); err != nil {
			return err
		}
	}
	return nil
}
