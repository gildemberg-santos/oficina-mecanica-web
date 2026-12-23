package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/oficina-mecanica/web/internal/domain"
)

// Sem empresa no contexto, nenhuma coleção de empresa é acessível. A verificação
// acontece antes de qualquer acesso ao banco, por isso o teste não precisa dele.
func TestScopedOperationsRequireCompany(t *testing.T) {
	c := Collection[domain.Client]{scoped: true}
	ctx := context.Background()
	_, findErr := c.Find(ctx, Filter{}, "")
	_, pageErr := c.FindPage(ctx, Filter{}, "", domain.Page{Number: 1, Size: 10})
	_, getErr := c.Get(ctx, "x")
	_, countErr := c.Count(ctx, Filter{})
	for name, err := range map[string]error{
		"find": findErr, "findPage": pageErr, "get": getErr, "count": countErr,
		"insert": c.Insert(ctx, domain.Client{}), "update": c.Update(ctx, Filter{}, Filter{}),
		"delete": c.Delete(ctx, "x"), "deleteMany": c.DeleteMany(ctx, Filter{}),
	} {
		if !errors.Is(err, domain.ErrForbidden) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestScopeDoesNotChangeTheOriginalFilter(t *testing.T) {
	ctx := domain.WithActor(context.Background(), domain.Actor{CompanyID: "c1"})
	original := Filter{"companyId": "outra"}
	got, err := scope(ctx, original)
	if err != nil || got["companyId"] != "c1" || original["companyId"] != "outra" {
		t.Fatalf("got %v, original %v, err %v", got, original, err)
	}
}
