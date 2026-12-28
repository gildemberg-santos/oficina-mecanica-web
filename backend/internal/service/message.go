package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/oficina-mecanica/web/internal/domain"
	"github.com/oficina-mecanica/web/internal/repository"
)

// Messenger envia uma mensagem sem depender de quem atende. Sem erro, o provedor aceitou o envio.
type Messenger interface {
	Send(ctx context.Context, m domain.OutgoingMessage) error
}

const (
	// resendAfter é a espera para repetir um envio automático: cobre cliques duplos e duas pessoas ao mesmo tempo.
	resendAfter = time.Minute
	// maxItemsText limita a lista de itens, para o link abrir em qualquer aparelho.
	maxItemsText = 1500
	// Limites dos campos do modelo; o texto todo precisa caber em 1024 caracteres.
	maxParam, maxItemsParam = 60, 500
)

// autoTexts são os modelos do envio automático, iguais aos cadastrados no provedor (ADR 0010).
var autoTexts = map[string]string{
	domain.MessageBudget: "Olá, {{1}}! Aqui é da {{2}}. Seu orçamento nº {{3}}, {{4}}, ficou em {{5}} e vale até {{6}}. " +
		"Itens: {{7}}. Para aprovar ou tirar dúvidas, fale com a oficina pelo telefone {{8}}. Obrigado!",
	domain.MessageReady: "Olá, {{1}}! Aqui é da {{2}}. O serviço da OS nº {{3}}, {{4}}, está pronto e o veículo já pode ser retirado. " +
		"Saldo a pagar: {{5}}. Em caso de dúvida, fale com a oficina pelo telefone {{6}}. Obrigado!",
}

// UseMessenger liga o envio automático para uma empresa: o número contratado é dela e não fala
// em nome das outras. As demais seguem com o link.
func (s *Service) UseMessenger(companyID string, m Messenger) {
	s.messenger, s.messengerCompany = m, companyID
}

// MessagePreview é a mensagem que o cliente vai receber, para conferência antes do envio.
type MessagePreview struct {
	Kind    string `json:"kind"`
	Channel string `json:"channel"`
	To      string `json:"to"`
	Text    string `json:"text"`
	// URL abre a conversa com o texto pronto; só no canal link.
	URL string `json:"url,omitempty"`
	// UpdatedAt é a versão da OS usada no texto, exigida no envio.
	UpdatedAt time.Time `json:"updatedAt"`

	params []string
}

// PreviewMessage monta a mensagem da OS, sem registrar nem enviar nada.
func (s *Service) PreviewMessage(ctx context.Context, id, kind string) (MessagePreview, error) {
	p := MessagePreview{Kind: kind, Channel: domain.ChannelLink}
	if autoTexts[kind] == "" {
		return p, domain.Invalid("Tipo de mensagem inválido")
	}
	o, err := s.GetWorkOrder(ctx, id)
	if err != nil {
		return p, err
	}
	switch {
	case kind == domain.MessageBudget && !o.PendingBudget():
		return p, domain.Conflict("Esta OS não é um orçamento pendente")
	case kind == domain.MessageBudget && o.Expired:
		return p, domain.Conflict("Orçamento vencido. Atualize a validade antes de enviar")
	case kind == domain.MessageReady && o.Status != domain.StatusReady:
		return p, domain.Conflict("O aviso só pode ser enviado com a OS pronta")
	}
	c, err := s.store.Clients.Get(ctx, o.ClientID)
	if err != nil {
		return p, err
	}
	var ok bool
	if p.To, ok = c.MessageNumber(); !ok {
		return p, domain.Conflict("Informe o WhatsApp do cliente no cadastro, com DDD")
	}
	company, err := s.store.Companies.Get(ctx, domain.ActorFrom(ctx).CompanyID)
	if err != nil {
		return p, err
	}
	p.UpdatedAt = o.UpdatedAt
	if s.messenger != nil && s.messengerCompany == company.ID {
		// As respostas ao número do envio automático não chegam à equipe por aqui.
		if company.Phone == "" {
			return p, domain.Conflict("A empresa precisa de um telefone no cadastro para o envio automático")
		}
		p.Channel, p.params = domain.ChannelAuto, autoParams(o, kind, company)
		p.Text = fillTemplate(autoTexts[kind], p.params)
		return p, nil
	}
	p.Text = linkText(o, kind, company)
	p.URL = "https://wa.me/" + p.To + "?text=" + strings.ReplaceAll(url.QueryEscape(p.Text), "+", "%20")
	return p, nil
}

// SendMessage registra a abertura do link ou, com o envio automático ligado, envia a mensagem.
// updatedAt é a versão conferida na prévia. O registro não muda a versão da OS, para não
// invalidar a aprovação de um orçamento já avaliado.
func (s *Service) SendMessage(ctx context.Context, id, kind string, updatedAt time.Time) (WorkOrderView, error) {
	p, err := s.PreviewMessage(ctx, id, kind)
	if err != nil {
		return WorkOrderView{}, err
	}
	if !p.UpdatedAt.Equal(updatedAt) {
		return WorkOrderView{}, domain.Conflict("A OS foi alterada. Recarregue e confira a mensagem de novo")
	}
	m := domain.OrderMessage{Channel: p.Channel, Status: domain.MessageOpened, At: s.now(), By: domain.ActorFrom(ctx).ID,
		OrderUpdatedAt: p.UpdatedAt}
	if p.Channel == domain.ChannelAuto {
		err = s.sendAuto(ctx, id, p, m)
	} else {
		err = s.recordMessage(ctx, id, kind, m, repository.Filter{"_id": id, "deletedAt": nil, "updatedAt": p.UpdatedAt})
	}
	if err != nil {
		return WorkOrderView{}, err
	}
	return s.GetWorkOrder(ctx, id)
}

// sendAuto reserva o envio antes de chamar o provedor: duas requisições não mandam a mesma mensagem.
func (s *Service) sendAuto(ctx context.Context, id string, p MessagePreview, m domain.OrderMessage) error {
	field := "messages." + p.Kind
	m.Status = domain.MessageSending
	err := s.store.Orders.Update(ctx, repository.Filter{"_id": id, "deletedAt": nil, "updatedAt": p.UpdatedAt, "$or": []repository.Filter{
		{field + ".status": repository.Filter{"$nin": []string{domain.MessageSending, domain.MessageAccepted}}},
		{field + ".at": repository.Filter{"$lt": m.At.Add(-resendAfter)}},
	}}, repository.Filter{field: m})
	if errors.Is(err, domain.ErrNotFound) {
		return domain.Conflict("Esta mensagem acabou de ser enviada ou a OS mudou. Recarregue antes de repetir")
	} else if err != nil {
		return err
	}
	sendErr := s.messenger.Send(ctx, domain.OutgoingMessage{Kind: p.Kind, To: p.To, Params: p.params})
	m.Status = domain.MessageAccepted
	if sendErr != nil {
		m.Status = domain.MessageFailed
		slog.ErrorContext(ctx, "automatic message failed", "kind", p.Kind, "workOrderId", id, "err", sendErr)
	}
	// O resultado precisa ser gravado mesmo que quem pediu já tenha desistido.
	saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if err := s.recordMessage(saveCtx, id, p.Kind, m, repository.Filter{"_id": id, field + ".at": m.At}); err != nil {
		return err
	}
	if sendErr != nil {
		return domain.Conflict("O WhatsApp não confirmou o envio. Confira com o cliente antes de tentar de novo")
	}
	return nil
}

// recordMessage grava o último envio e a auditoria, sem o número nem o texto.
func (s *Service) recordMessage(ctx context.Context, id, kind string, m domain.OrderMessage, filter repository.Filter) error {
	return s.store.WithTx(ctx, func(tx context.Context) error {
		err := s.store.Orders.Update(tx, filter, repository.Filter{"messages." + kind: m})
		if errors.Is(err, domain.ErrNotFound) {
			return domain.Conflict("A OS foi alterada. Recarregue e confira a mensagem de novo")
		} else if err != nil {
			return err
		}
		return s.store.Audit.Insert(tx, s.auditEntry(tx, "work_order", id, "message", nil,
			map[string]any{"kind": kind, "channel": m.Channel, "status": m.Status}))
	})
}

func formatDay(date string) string {
	d, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return date
	}
	return d.Format("02/01/2006")
}

func formatQuantity(q float64) string {
	return strings.Replace(strconv.FormatFloat(q, 'f', -1, 64), ".", ",", 1)
}

// vehicleLabel descreve o veículo, como "Gol, placa ABC-1D23"; vazio quando a OS não tem um.
func vehicleLabel(o WorkOrderView) string {
	parts := []string{}
	if o.VehicleName != "" {
		parts = append(parts, o.VehicleName)
	}
	if plate := []rune(o.VehiclePlate); len(plate) == 7 {
		parts = append(parts, "placa "+string(plate[:3])+"-"+string(plate[3:]))
	} else if len(plate) > 0 {
		parts = append(parts, "placa "+o.VehiclePlate)
	}
	return strings.Join(parts, ", ")
}

// itemsText junta as linhas até o limite e diz quantos itens ficaram de fora, que seguem no total.
func itemsText(items []domain.WorkOrderItem, limit int, prefix, separator string) string {
	lines, size := []string{}, 0
	for i, item := range items {
		line := fmt.Sprintf("%s%s: %s × %s = %s", prefix, item.Description, formatQuantity(item.Quantity),
			formatMoney(item.UnitPriceCents), formatMoney(item.TotalCents))
		size += len([]rune(line + separator))
		if size > limit {
			lines = append(lines, fmt.Sprintf("%se mais %d no total do orçamento", prefix, len(items)-i))
			break
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, separator)
}

func linkText(o WorkOrderView, kind string, company domain.Company) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Olá, %s! Aqui é da %s.\n\n", o.ClientName, company.Name)
	vehicle := vehicleLabel(o)
	if kind == domain.MessageBudget {
		fmt.Fprintf(&b, "*Orçamento nº %d*\n", o.Number)
		if vehicle != "" {
			fmt.Fprintf(&b, "Veículo: %s\n", vehicle)
		}
		fmt.Fprintf(&b, "\n%s\n\n*Total: %s*\n", itemsText(o.Items, maxItemsText, "- ", "\n"), formatMoney(o.TotalCents))
		if o.ValidUntil != "" {
			fmt.Fprintf(&b, "Válido até %s.\n", formatDay(o.ValidUntil))
		}
		b.WriteString("\nPodemos fazer o serviço? Responda se aprova tudo ou só alguns itens.")
		return b.String()
	}
	fmt.Fprintf(&b, "O serviço da OS nº %d está pronto e o veículo já pode ser retirado.\n", o.Number)
	if vehicle != "" {
		fmt.Fprintf(&b, "Veículo: %s\n", vehicle)
	}
	if o.BalanceCents > 0 {
		fmt.Fprintf(&b, "*Saldo a pagar: %s*\n", formatMoney(o.BalanceCents))
	}
	if company.Address != "" {
		fmt.Fprintf(&b, "Endereço: %s\n", company.Address)
	}
	return strings.TrimSpace(b.String())
}

// autoParams preenche o modelo na ordem dos campos. O provedor recusa campo vazio ou com quebra de linha.
func autoParams(o WorkOrderView, kind string, company domain.Company) []string {
	vehicle := vehicleLabel(o)
	if vehicle == "" {
		vehicle = "sem veículo cadastrado"
	}
	params := []string{o.ClientName, company.Name, strconv.FormatInt(o.Number, 10), vehicle}
	if kind == domain.MessageReady {
		params = append(params, formatMoney(o.BalanceCents), company.Phone)
	} else {
		validity := "nova consulta" // orçamentos antigos não têm validade
		if o.ValidUntil != "" {
			validity = formatDay(o.ValidUntil)
		}
		params = append(params, formatMoney(o.TotalCents), validity, itemsText(o.Items, maxItemsParam-50, "", "; "), company.Phone)
	}
	for i, p := range params {
		limit := maxParam
		if kind == domain.MessageBudget && i == 6 {
			limit = maxItemsParam
		}
		text := []rune(strings.Join(strings.Fields(p), " "))
		if len(text) > limit {
			text = append(text[:limit-1], '…')
		}
		params[i] = string(text)
	}
	return params
}

func fillTemplate(text string, params []string) string {
	pairs := []string{}
	for i, p := range params {
		pairs = append(pairs, fmt.Sprintf("{{%d}}", i+1), p)
	}
	return strings.NewReplacer(pairs...).Replace(text)
}
