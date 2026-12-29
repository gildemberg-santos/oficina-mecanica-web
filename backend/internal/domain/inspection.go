package domain

import (
	"slices"
	"time"
)

const (
	InspectionOK      = "ok"
	InspectionDamaged = "avaria"
	InspectionMissing = "ausente"

	// MaxInspectionPhotos limita as fotos de uma OS.
	MaxInspectionPhotos = 12
)

var (
	// InspectionItems são os itens conferidos na entrada do veículo; os nomes ficam na tela.
	InspectionItems = []string{"lataria", "para_choques", "vidros", "farois", "pneus", "painel", "interior", "som",
		"estepe", "macaco", "triangulo", "documento"}
	InspectionStates = []string{InspectionOK, InspectionDamaged, InspectionMissing}
	// FuelLevels vai da reserva ao tanque cheio.
	FuelLevels = []string{"reserva", "um_quarto", "meio", "tres_quartos", "cheio"}
)

// ValidInspectionItem informa se o código é de um item da vistoria.
func ValidInspectionItem(code string) bool { return slices.Contains(InspectionItems, code) }

// Inspection é a vistoria de entrada, gravada dentro da OS. As imagens ficam em InspectionImage.
type Inspection struct {
	// Fuel e os itens ausentes da lista são os que não foram conferidos.
	Fuel       string            `bson:"fuel" json:"fuel"`
	Items      []InspectionItem  `bson:"items" json:"items"`
	Belongings string            `bson:"belongings" json:"belongings"`
	Notes      string            `bson:"notes" json:"notes"`
	Photos     []InspectionPhoto `bson:"photos" json:"photos"`
	// UpdatedAt é a versão do checklist, que as fotos não mudam; nulo quando só há fotos.
	UpdatedAt *time.Time `bson:"updatedAt" json:"updatedAt"`
}

type InspectionItem struct {
	Code  string `bson:"code" json:"code"`
	State string `bson:"state" json:"state"`
	Note  string `bson:"note" json:"note"`
}

// InspectionPhoto descreve uma foto; Item é vazio nas fotos gerais do veículo.
type InspectionPhoto struct {
	ID        string    `bson:"id" json:"id"`
	Item      string    `bson:"item" json:"item"`
	CreatedAt time.Time `bson:"createdAt" json:"createdAt"`
}

// InspectionImage é o JPEG de uma foto. Fica fora da OS, que é lida nas listagens.
type InspectionImage struct {
	Owned       `bson:",inline"`
	ID          string    `bson:"_id"`
	WorkOrderID string    `bson:"workOrderId"`
	Data        []byte    `bson:"data"`
	CreatedAt   time.Time `bson:"createdAt"`
}
