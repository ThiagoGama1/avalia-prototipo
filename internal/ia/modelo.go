package ia

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"google.golang.org/genai"
)

// Modelo é qualquer coisa que recebe o prompt e devolve o texto da resposta.
// O resto do pipeline não sabe qual provedor está por trás.
type Modelo interface {
	Nome() string
	Exemplo() bool
	Gerar(ctx context.Context, produtoID, sistema, pedido string, schema map[string]any) (string, error)
}

// ModeloPadrao é o alias do Gemini Flash mais recente, disponível no plano gratuito.
const ModeloPadrao = "gemini-flash-latest"

// Gemini chama a API do Google Gemini.
type Gemini struct {
	cliente *genai.Client
	modelo  string
}

// NovoGemini cria o cliente com a chave informada.
func NovoGemini(ctx context.Context, chave, modelo string) (*Gemini, error) {
	if modelo == "" {
		modelo = ModeloPadrao
	}
	c, err := genai.NewClient(ctx, &genai.ClientConfig{APIKey: chave, Backend: genai.BackendGeminiAPI})
	if err != nil {
		return nil, fmt.Errorf("criando cliente Gemini: %w", err)
	}
	return &Gemini{cliente: c, modelo: modelo}, nil
}

func (g *Gemini) Nome() string  { return g.modelo }
func (g *Gemini) Exemplo() bool { return false }

func (g *Gemini) Gerar(ctx context.Context, _, sistema, pedido string, schema map[string]any) (string, error) {
	cfg := &genai.GenerateContentConfig{
		SystemInstruction:  genai.NewContentFromText(sistema, genai.RoleUser),
		ResponseMIMEType:   "application/json",
		ResponseJsonSchema: schema,
	}
	resp, err := g.cliente.Models.GenerateContent(ctx, g.modelo, genai.Text(pedido), cfg)
	if err != nil {
		var apiErr genai.APIError
		if errors.As(err, &apiErr) {
			return "", fmt.Errorf("API do Gemini respondeu %d (%s): %s", apiErr.Code, apiErr.Status, apiErr.Message)
		}
		return "", fmt.Errorf("chamando Gemini: %w", err)
	}
	texto := resp.Text()
	if texto == "" {
		motivo := "sem candidatos"
		if len(resp.Candidates) > 0 {
			motivo = string(resp.Candidates[0].FinishReason)
		}
		return "", fmt.Errorf("Gemini devolveu resposta vazia (%s)", motivo)
	}
	return texto, nil
}

// Fixture devolve uma resposta de exemplo salva em disco. É usada quando
// não há chave de API, para o pipeline e o site funcionarem mesmo assim.
type Fixture struct {
	Pasta string
}

func (f Fixture) Nome() string  { return "exemplo" }
func (f Fixture) Exemplo() bool { return true }

func (f Fixture) Gerar(_ context.Context, produtoID, _, _ string, _ map[string]any) (string, error) {
	caminho := filepath.Join(f.Pasta, "exemplo-"+produtoID+".json")
	b, err := os.ReadFile(caminho)
	if err != nil {
		return "", fmt.Errorf("sem resposta de exemplo para %s (%s)", produtoID, caminho)
	}
	return string(b), nil
}
