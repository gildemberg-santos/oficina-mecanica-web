package domain

// Funcionalidades que o administrador da plataforma liga e desliga (ADR 0013): uma chave geral e, por empresa,
// uma exceção que vence a geral. Sem nada gravado, tudo fica ligado.

const (
	FeatureApprovalLink = "approval_link"
	FeatureInspection   = "inspection"
	FeatureWhatsApp     = "whatsapp"
	FeatureReceivables  = "receivables"
)

// Feature é uma funcionalidade opcional. O essencial do sistema não entra aqui: fica sempre ligado.
type Feature struct {
	Key         string `json:"key"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// Features é a lista completa, na ordem da tela.
var Features = []Feature{
	{FeatureApprovalLink, "Aprovação por link", "Página para o cliente aprovar o orçamento pelo celular."},
	{FeatureInspection, "Vistoria de entrada", "Estado do veículo e fotos na chegada."},
	{FeatureWhatsApp, "Mensagens por WhatsApp", "Avisos da OS com a mensagem pronta para o cliente."},
	{FeatureReceivables, "Contas a receber", "Entrega a prazo, com parcelas e vencimentos."},
}

// KnownFeature diz se a chave está na lista.
func KnownFeature(key string) bool {
	for _, f := range Features {
		if f.Key == key {
			return true
		}
	}
	return false
}

// FeatureOn decide por uma empresa: a exceção dela, depois a chave geral e, sem nenhuma, ligada.
func FeatureOn(key string, general, company map[string]bool) bool {
	if on, ok := company[key]; ok {
		return on
	}
	if on, ok := general[key]; ok {
		return on
	}
	return true
}
