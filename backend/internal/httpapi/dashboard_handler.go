package httpapi

import (
	"context"
	"net/http"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type DashboardHandler struct{ db *mongo.Database }

func NewDashboardHandler(db *mongo.Database) *DashboardHandler { return &DashboardHandler{db: db} }

func (h *DashboardHandler) Summary(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	wo := h.db.Collection("work_orders")
	cashMov := h.db.Collection("cash_movements")
	products := h.db.Collection("products")
	clients := h.db.Collection("clients")
	vehicles := h.db.Collection("vehicles")

	count := func(filter bson.M) int64 { n, _ := wo.CountDocuments(ctx, filter); return n }
	productsCount, _ := products.CountDocuments(ctx, bson.M{})
	clientsCount, _ := clients.CountDocuments(ctx, bson.M{})
	vehiclesCount, _ := vehicles.CountDocuments(ctx, bson.M{})

	// Faturamento mês (entradas)
	now := time.Now().UTC()
	startMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	startDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	var monthIn, dayIn, monthOut int64
	cur, err := cashMov.Find(ctx, bson.M{"createdAt": bson.M{"$gte": startMonth}})
	if err == nil {
		defer cur.Close(ctx)
		for cur.Next(ctx) {
			var m struct {
				Type        string    `bson:"type"`
				AmountCents int64     `bson:"amountCents"`
				CreatedAt   time.Time `bson:"createdAt"`
			}
			if err := cur.Decode(&m); err == nil {
				if m.Type == "entrada" {
					monthIn += m.AmountCents
					if m.CreatedAt.After(startDay) || m.CreatedAt.Equal(startDay) {
						dayIn += m.AmountCents
					}
				}
				if m.Type == "saida" {
					monthOut += m.AmountCents
				}
			}
		}
	}

	lowStock, _ := products.CountDocuments(ctx, bson.M{"minStockQty": bson.M{"$gt": 0}, "$expr": bson.M{"$lte": bson.A{"$stockQty", "$minStockQty"}}})

	writeJSON(w, 200, map[string]any{"data": map[string]any{
		"openWorkOrders":           count(bson.M{"status": "aberto"}),
		"inProgressWorkOrders":     count(bson.M{"status": "em_andamento"}),
		"readyWorkOrders":          count(bson.M{"status": "pronto"}),
		"waitingPartsWorkOrders":   count(bson.M{"status": "aguardando_peca"}),
		"deliveredTodayWorkOrders": count(bson.M{"status": "entregue", "closedAt": bson.M{"$gte": startDay}}),
		"revenueDayCents":          dayIn,
		"revenueMonthCents":        monthIn,
		"expensesMonthCents":       monthOut,
		"totalClients":             clientsCount,
		"totalVehicles":            vehiclesCount,
		"totalProducts":            productsCount,
		"lowStockProducts":         lowStock,
	}})
}
