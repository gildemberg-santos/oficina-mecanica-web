package domain

import (
	"strings"
	"time"
)

const (
	MessageBudget = "orcamento"
	MessageReady  = "veiculo_pronto"

	// ChannelLink abre o WhatsApp de quem atende com a mensagem pronta; ChannelAuto envia pelo servidor.
	ChannelLink = "link"
	ChannelAuto = "automatico"

	// MessageOpened indica só que o WhatsApp foi aberto: pelo link não há como saber se a mensagem saiu.
	MessageOpened  = "aberta"
	MessageSending = "enviando"
	// MessageAccepted indica que o provedor aceitou a mensagem, não que o cliente a recebeu.
	MessageAccepted = "aceita"
	MessageFailed   = "falhou"
)

// OrderMessage é o último envio de um tipo de mensagem da OS.
type OrderMessage struct {
	Channel string    `bson:"channel" json:"channel"`
	Status  string    `bson:"status" json:"status"`
	At      time.Time `bson:"at" json:"at"`
	By      string    `bson:"by" json:"by"`
	// OrderUpdatedAt é a versão da OS que a mensagem descreve.
	OrderUpdatedAt time.Time `bson:"orderUpdatedAt" json:"orderUpdatedAt"`
}

// OutgoingMessage é uma mensagem para envio automático. Params preenche, na ordem, o modelo
// aprovado no provedor para o tipo Kind.
type OutgoingMessage struct {
	Kind   string
	To     string
	Params []string
}

// WhatsAppNumber converte o telefone do cadastro para o formato internacional, só com dígitos.
// Sem código do país, o número é do Brasil e precisa do DDD.
func WhatsAppNumber(raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	digits := strings.Map(func(r rune) rune {
		if r < '0' || r > '9' {
			return -1
		}
		return r
	}, raw)
	if strings.HasPrefix(raw, "+") && !strings.HasPrefix(digits, "55") {
		return digits, len(digits) >= 8 && len(digits) <= 15 && digits[0] != '0'
	}
	digits = strings.TrimLeft(digits, "0")
	// O tamanho separa o código do país do DDD 55.
	if len(digits) > 11 {
		var ok bool
		if digits, ok = strings.CutPrefix(digits, "55"); !ok {
			return "", false
		}
	}
	if len(digits) != 10 && len(digits) != 11 || digits[0] == '0' || digits[1] == '0' || len(digits) == 11 && digits[2] != '9' {
		return "", false
	}
	return "55" + digits, true
}

// MessageNumber escolhe o número do cliente: o WhatsApp ou, sem ele, o telefone, se for celular.
func (c Client) MessageNumber() (string, bool) {
	if c.WhatsApp != "" {
		return WhatsAppNumber(c.WhatsApp)
	}
	n, ok := WhatsAppNumber(c.Phone)
	return n, ok && (len(n) == 13 || !strings.HasPrefix(n, "55"))
}
