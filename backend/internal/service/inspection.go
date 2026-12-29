package service

import (
	"bytes"
	"context"
	"image/jpeg"
	"slices"
	"time"

	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/repository"
)

const (
	// maxPhotoBytes contém o espaço no banco: 12 fotos ocupam no máximo 6 MB por OS.
	maxPhotoBytes = 500 << 10
	// maxPhotoSide limita largura e altura da foto, em pixels, para não decodificar imagens enormes.
	maxPhotoSide = 1600
)

// InspectionInput traz o checklist inteiro. UpdatedAt é a versão que a tela carregou (nulo na
// primeira vez): se outra pessoa gravou depois dela, a gravação é recusada.
type InspectionInput struct {
	Fuel       string                  `json:"fuel"`
	Items      []domain.InspectionItem `json:"items"`
	Belongings string                  `json:"belongings"`
	Notes      string                  `json:"notes"`
	UpdatedAt  *time.Time              `json:"updatedAt"`
}

func (in *InspectionInput) validate() error {
	if in.Fuel != "" && !slices.Contains(domain.FuelLevels, in.Fuel) {
		return domain.Invalid("Nível de combustível inválido")
	}
	if err := clean(500, &in.Belongings, &in.Notes); err != nil {
		return err
	}
	seen := map[string]bool{}
	for i := range in.Items {
		it := &in.Items[i]
		if !domain.ValidInspectionItem(it.Code) || seen[it.Code] {
			return domain.Invalid("Item da vistoria inválido ou repetido")
		}
		seen[it.Code] = true
		if !slices.Contains(domain.InspectionStates, it.State) {
			return domain.Invalid("Situação do item da vistoria inválida")
		}
		if err := clean(200, &it.Note); err != nil {
			return err
		}
	}
	return nil
}

func validPhoto(data []byte) error {
	if len(data) > maxPhotoBytes {
		return domain.Invalid("A foto deve ter até %d KB", maxPhotoBytes>>10)
	}
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return domain.Invalid("A foto deve ser uma imagem JPEG")
	}
	if cfg.Width > maxPhotoSide || cfg.Height > maxPhotoSide {
		return domain.Invalid("A foto deve ter até %d pixels de largura e de altura", maxPhotoSide)
	}
	if _, err := jpeg.Decode(bytes.NewReader(data)); err != nil {
		return domain.Invalid("A foto está corrompida")
	}
	return nil
}

func inspectionSnapshot(i domain.Inspection) map[string]any {
	damaged := 0
	for _, it := range i.Items {
		if it.State == domain.InspectionDamaged {
			damaged++
		}
	}
	return map[string]any{"items": len(i.Items), "damaged": damaged, "photos": len(i.Photos)}
}

// SaveInspection grava o checklist da vistoria, mantendo as fotos.
func (s *Service) SaveInspection(ctx context.Context, orderID string, in InspectionInput) (WorkOrderView, error) {
	if err := in.validate(); err != nil {
		return WorkOrderView{}, err
	}
	return s.changeInspection(ctx, orderID, "inspection_update", func(_ context.Context, i *domain.Inspection) error {
		current := i.UpdatedAt
		if (current == nil) != (in.UpdatedAt == nil) || (current != nil && !current.Equal(*in.UpdatedAt)) {
			return domain.Conflict("A vistoria foi alterada por outra pessoa. Recarregue antes de salvar")
		}
		now := s.now()
		i.Fuel, i.Belongings, i.Notes, i.UpdatedAt = in.Fuel, in.Belongings, in.Notes, &now
		i.Items = append([]domain.InspectionItem{}, in.Items...)
		return nil
	})
}

// AddInspectionPhoto acrescenta uma foto à vistoria; item vazio é uma foto geral do veículo.
func (s *Service) AddInspectionPhoto(ctx context.Context, orderID, item string, data []byte) (WorkOrderView, error) {
	if item != "" && !domain.ValidInspectionItem(item) {
		return WorkOrderView{}, domain.Invalid("Item da vistoria inválido")
	}
	if err := validPhoto(data); err != nil {
		return WorkOrderView{}, err
	}
	return s.changeInspection(ctx, orderID, "inspection_photo_add", func(tx context.Context, i *domain.Inspection) error {
		if len(i.Photos) >= domain.MaxInspectionPhotos {
			return domain.Conflict("A vistoria já tem o máximo de %d fotos", domain.MaxInspectionPhotos)
		}
		photo := domain.InspectionPhoto{ID: s.newID(), Item: item, CreatedAt: s.now()}
		i.Photos = append(i.Photos, photo)
		return s.store.Images.Insert(tx, domain.InspectionImage{ID: photo.ID, WorkOrderID: orderID, Data: data, CreatedAt: photo.CreatedAt})
	})
}

func (s *Service) DeleteInspectionPhoto(ctx context.Context, orderID, photoID string) (WorkOrderView, error) {
	return s.changeInspection(ctx, orderID, "inspection_photo_delete", func(tx context.Context, i *domain.Inspection) error {
		at := slices.IndexFunc(i.Photos, func(p domain.InspectionPhoto) bool { return p.ID == photoID })
		if at < 0 {
			return domain.ErrNotFound
		}
		i.Photos = slices.Delete(i.Photos, at, at+1)
		return s.store.Images.Delete(tx, photoID)
	})
}

// InspectionPhoto devolve o JPEG de uma foto da OS.
func (s *Service) InspectionPhoto(ctx context.Context, orderID, photoID string) ([]byte, error) {
	if _, err := s.activeOrder(ctx, orderID); err != nil {
		return nil, err
	}
	image, err := s.store.Images.FindOne(ctx, repository.Filter{"_id": photoID, "workOrderId": orderID})
	return image.Data, err
}

// changeInspection altera a vistoria em uma transação. Gravações simultâneas disputam o documento
// da OS e são repetidas, o que mantém o limite de fotos. O updatedAt da OS não muda: ele é a versão
// do orçamento que o cliente avaliou, e a vistoria não altera itens nem valores.
func (s *Service) changeInspection(ctx context.Context, orderID, action string,
	apply func(context.Context, *domain.Inspection) error,
) (WorkOrderView, error) {
	err := s.store.WithTx(ctx, func(tx context.Context) error {
		o, err := s.activeOrder(tx, orderID)
		if err != nil {
			return err
		}
		if domain.IsFinal(o.Status) {
			return domain.Conflict("A vistoria de uma OS finalizada não pode ser alterada")
		}
		inspection := domain.Inspection{Items: []domain.InspectionItem{}, Photos: []domain.InspectionPhoto{}}
		if o.Inspection != nil {
			inspection = *o.Inspection
		}
		before := inspectionSnapshot(inspection)
		if err := apply(tx, &inspection); err != nil {
			return err
		}
		if err := s.store.Orders.Update(tx, repository.Filter{"_id": orderID}, repository.Filter{"inspection": inspection}); err != nil {
			return err
		}
		return s.store.Audit.Insert(tx, s.auditEntry(tx, "work_order", orderID, action, before, inspectionSnapshot(inspection)))
	})
	if err != nil {
		return WorkOrderView{}, err
	}
	return s.GetWorkOrder(ctx, orderID)
}
