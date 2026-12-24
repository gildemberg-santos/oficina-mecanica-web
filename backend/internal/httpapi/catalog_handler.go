package httpapi

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/service"
)

// crud registra as cinco rotas de um cadastro. In é o corpo aceito na escrita.
func crud[T, In any](r chi.Router, path string,
	list func(*http.Request, domain.Page) (domain.List[T], error),
	get func(context.Context, string) (T, error),
	save func(context.Context, string, In) (T, error),
	remove func(context.Context, string) error,
) {
	r.Get(path, listHandler(list))
	r.Get(path+"/{id}", func(w http.ResponseWriter, r *http.Request) {
		v, err := get(r.Context(), chi.URLParam(r, "id"))
		respond(w, r, http.StatusOK, v, err)
	})
	r.Post(path, withBody(func(w http.ResponseWriter, r *http.Request, in In) {
		v, err := save(r.Context(), "", in)
		respond(w, r, http.StatusCreated, v, err)
	}))
	r.Put(path+"/{id}", withBody(func(w http.ResponseWriter, r *http.Request, in In) {
		v, err := save(r.Context(), chi.URLParam(r, "id"), in)
		respond(w, r, http.StatusOK, v, err)
	}))
	r.Delete(path+"/{id}", func(w http.ResponseWriter, r *http.Request) {
		noContent(w, r, remove(r.Context(), chi.URLParam(r, "id")))
	})
}

// Os corpos são DTOs próprios: id e datas nunca vêm do cliente.
type clientRequest struct {
	Name     string `json:"name"`
	Document string `json:"document"`
	Phone    string `json:"phone"`
	WhatsApp string `json:"whatsapp"`
	Email    string `json:"email"`
	Address  string `json:"address"`
}

type vehicleRequest struct {
	ClientID string `json:"clientId"`
	Plate    string `json:"plate"`
	Model    string `json:"model"`
	Brand    string `json:"brand"`
	Year     int    `json:"year"`
	Color    string `json:"color"`
	Mileage  int    `json:"mileage"`
}

type productGroupRequest struct {
	Name     string `json:"name"`
	ParentID string `json:"parentId"`
	Prefix   string `json:"prefix"`
}

type productRequest struct {
	GroupID     string `json:"groupId"`
	Code        string `json:"code"`
	Description string `json:"description"`
	// StockQty é o estoque inicial, aceito só na criação.
	StockQty       *float64          `json:"stockQty"`
	MinStockQty    float64           `json:"minStockQty"`
	CostCents      domain.MoneyCents `json:"costCents"`
	SalePriceCents domain.MoneyCents `json:"salePriceCents"`
}

type serviceRequest struct {
	Description string            `json:"description"`
	PriceCents  domain.MoneyCents `json:"priceCents"`
}

type stockRequest struct {
	Type     string  `json:"type"`
	Quantity float64 `json:"quantity"`
	Reason   string  `json:"reason"`
}

func (a *api) catalogRoutes(r chi.Router) {
	s := a.svc
	crud(r, "/clients",
		func(r *http.Request, page domain.Page) (domain.List[domain.Client], error) {
			q := r.URL.Query()
			return s.ListClients(r.Context(), q.Get("q"), q.Get("withWorkOrders") == "true", page)
		},
		s.GetClient,
		func(ctx context.Context, id string, in clientRequest) (domain.Client, error) {
			return s.SaveClient(ctx, id, domain.Client{Name: in.Name, Document: in.Document, Phone: in.Phone,
				WhatsApp: in.WhatsApp, Email: in.Email, Address: in.Address})
		},
		s.DeleteClient)
	crud(r, "/vehicles",
		func(r *http.Request, page domain.Page) (domain.List[domain.Vehicle], error) {
			q := r.URL.Query()
			return s.ListVehicles(r.Context(), service.VehicleFilter{ClientID: q.Get("clientId"), Q: q.Get("q"), InShop: q.Get("inShop") == "true"}, page)
		},
		s.GetVehicle,
		func(ctx context.Context, id string, in vehicleRequest) (domain.Vehicle, error) {
			return s.SaveVehicle(ctx, id, domain.Vehicle{ClientID: in.ClientID, Plate: in.Plate, Model: in.Model,
				Brand: in.Brand, Year: in.Year, Color: in.Color, Mileage: in.Mileage})
		},
		s.DeleteVehicle)
	crud(r, "/products",
		func(r *http.Request, page domain.Page) (domain.List[domain.Product], error) {
			q := r.URL.Query()
			return s.ListProducts(r.Context(), service.ProductFilter{Q: q.Get("q"), GroupID: q.Get("groupId"), LowStock: q.Get("lowStock") == "true"}, page)
		},
		s.GetProduct,
		func(ctx context.Context, id string, in productRequest) (domain.Product, error) {
			p := domain.Product{GroupID: in.GroupID, Code: in.Code, Description: in.Description, MinStockQty: in.MinStockQty,
				CostCents: in.CostCents, SalePriceCents: in.SalePriceCents}
			if in.StockQty != nil {
				if id != "" {
					return p, domain.Invalid("O estoque só muda por movimentação")
				}
				p.StockQty = *in.StockQty
			}
			return s.SaveProduct(ctx, id, p)
		},
		s.DeleteProduct)
	crud(r, "/product-groups",
		func(r *http.Request, page domain.Page) (domain.List[domain.ProductGroup], error) {
			return s.ListProductGroups(r.Context(), r.URL.Query().Get("q"), page)
		},
		s.GetProductGroup,
		func(ctx context.Context, id string, in productGroupRequest) (domain.ProductGroup, error) {
			return s.SaveProductGroup(ctx, id, domain.ProductGroup{Name: in.Name, ParentID: in.ParentID, Prefix: in.Prefix})
		},
		s.DeleteProductGroup)
	crud(r, "/services",
		func(r *http.Request, page domain.Page) (domain.List[domain.Service], error) {
			return s.ListServices(r.Context(), r.URL.Query().Get("q"), page)
		},
		s.GetService,
		func(ctx context.Context, id string, in serviceRequest) (domain.Service, error) {
			return s.SaveService(ctx, id, domain.Service{Description: in.Description, PriceCents: in.PriceCents})
		},
		s.DeleteService)

	r.Get("/catalog-items", func(w http.ResponseWriter, r *http.Request) {
		v, err := s.SearchItems(r.Context(), r.URL.Query().Get("q"))
		respond(w, r, http.StatusOK, v, err)
	})
	r.Get("/products/{id}/stock-movements", func(w http.ResponseWriter, r *http.Request) {
		v, err := s.StockMovements(r.Context(), chi.URLParam(r, "id"))
		respond(w, r, http.StatusOK, v, err)
	})
	r.Post("/products/{id}/stock-movements", withBody(func(w http.ResponseWriter, r *http.Request, in stockRequest) {
		v, err := s.MoveStock(r.Context(), chi.URLParam(r, "id"), in.Type, in.Quantity, in.Reason)
		respond(w, r, http.StatusCreated, v, err)
	}))
}
