// Package whatsapp envia mensagens de modelo pela API oficial (WhatsApp Cloud API, da Meta).
package whatsapp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/oficina-mecanica/web/internal/domain"
)

const DefaultBaseURL = "https://graph.facebook.com/v23.0"

// templates são os nomes dos modelos cadastrados na Meta, com os textos do ADR 0010.
var templates = map[string]string{
	domain.MessageBudget: "oficina_orcamento",
	domain.MessageReady:  "oficina_veiculo_pronto",
}

type Client struct {
	endpoint string
	token    string
	http     *http.Client
}

func New(baseURL, phoneNumberID, token string) *Client {
	return &Client{endpoint: baseURL + "/" + url.PathEscape(phoneNumberID) + "/messages", token: token,
		http: &http.Client{Timeout: 15 * time.Second}}
}

type parameter struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// Send pede o envio. Sem erro, a Meta aceitou a mensagem; a entrega não é confirmada aqui.
// Os erros não repetem o texto da resposta, que pode conter o número do cliente.
func (c *Client) Send(ctx context.Context, m domain.OutgoingMessage) error {
	template, ok := templates[m.Kind]
	if !ok {
		return fmt.Errorf("whatsapp: sem modelo para %q", m.Kind)
	}
	params := make([]parameter, len(m.Params))
	for i, p := range m.Params {
		params[i] = parameter{Type: "text", Text: p}
	}
	body, err := json.Marshal(map[string]any{
		"messaging_product": "whatsapp",
		"recipient_type":    "individual",
		"to":                m.To,
		"type":              "template",
		"template": map[string]any{
			"name":       template,
			"language":   map[string]string{"code": "pt_BR"},
			"components": []map[string]any{{"type": "body", "parameters": params}},
		},
	})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	var out struct {
		Messages []struct {
			ID string `json:"id"`
		} `json:"messages"`
		Error struct {
			Code int `json:"code"`
		} `json:"error"`
	}
	decodeErr := json.NewDecoder(io.LimitReader(res.Body, 1<<16)).Decode(&out)
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("whatsapp: http %d, código %d", res.StatusCode, out.Error.Code)
	}
	if decodeErr != nil || len(out.Messages) == 0 || out.Messages[0].ID == "" {
		return fmt.Errorf("whatsapp: resposta sem o id da mensagem")
	}
	return nil
}
