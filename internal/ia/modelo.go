package ia

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"google.golang.org/genai"
)

// Modelo é qualquer coisa que recebe o prompt e devolve o texto da resposta.
// O resto do pipeline não sabe qual provedor está por trás.
type Modelo interface {
	Nome() string
	Exemplo() bool
	Gerar(ctx context.Context, produtoID, sistema, pedido string, schema map[string]any) (string, error)
}

// Gemini chama a API do Google Gemini. Se nenhum modelo for informado (ou o
// informado não existir para a chave), consulta a lista de modelos da API e
// escolhe o Flash estável mais recente. Os nomes mudam com frequência, então
// é melhor perguntar à API do que fixar um nome no código.
type Gemini struct {
	cliente *genai.Client
	modelo  string
}

// NovoGemini cria o cliente com a chave informada. modelo pode ser vazio.
func NovoGemini(ctx context.Context, chave, modelo string) (*Gemini, error) {
	c, err := genai.NewClient(ctx, &genai.ClientConfig{APIKey: chave, Backend: genai.BackendGeminiAPI})
	if err != nil {
		return nil, fmt.Errorf("criando cliente Gemini: %w", err)
	}
	return &Gemini{cliente: c, modelo: modelo}, nil
}

func (g *Gemini) Nome() string {
	if g.modelo == "" {
		return "gemini (automático)"
	}
	return g.modelo
}
func (g *Gemini) Exemplo() bool { return false }

// ListarModelos devolve os modelos que aceitam generateContent para esta chave.
func (g *Gemini) ListarModelos(ctx context.Context) ([]string, error) {
	var nomes []string
	for m, err := range g.cliente.Models.All(ctx) {
		if err != nil {
			return nil, fmt.Errorf("listando modelos: %w", descreverErro(err))
		}
		for _, acao := range m.SupportedActions {
			if acao == "generateContent" {
				nomes = append(nomes, strings.TrimPrefix(m.Name, "models/"))
				break
			}
		}
	}
	return nomes, nil
}

// resolverModelo escolhe um modelo pela lista da API.
func (g *Gemini) resolverModelo(ctx context.Context) error {
	nomes, err := g.ListarModelos(ctx)
	if err != nil {
		return err
	}
	escolhido := EscolherFlash(nomes)
	if escolhido == "" {
		return fmt.Errorf("nenhum modelo Flash disponível para esta chave (modelos: %s)", strings.Join(nomes, ", "))
	}
	log.Printf("modelo escolhido pela lista da API: %s", escolhido)
	g.modelo = escolhido
	return nil
}

func (g *Gemini) Gerar(ctx context.Context, _, sistema, pedido string, schema map[string]any) (string, error) {
	if g.modelo == "" {
		if err := g.resolverModelo(ctx); err != nil {
			return "", err
		}
	}
	cfg := &genai.GenerateContentConfig{
		SystemInstruction:  genai.NewContentFromText(sistema, genai.RoleUser),
		ResponseMIMEType:   "application/json",
		ResponseJsonSchema: schema,
	}
	resp, err := g.cliente.Models.GenerateContent(ctx, g.modelo, genai.Text(pedido), cfg)
	var apiErr genai.APIError
	if err != nil && errors.As(err, &apiErr) && apiErr.Code == 404 {
		log.Printf("modelo %s não encontrado; consultando a lista de modelos", g.modelo)
		if errRes := g.resolverModelo(ctx); errRes != nil {
			return "", errRes
		}
		resp, err = g.cliente.Models.GenerateContent(ctx, g.modelo, genai.Text(pedido), cfg)
	}
	if err != nil {
		return "", descreverErro(err)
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

func descreverErro(err error) error {
	var apiErr genai.APIError
	if errors.As(err, &apiErr) {
		return fmt.Errorf("API do Gemini respondeu %d (%s): %s", apiErr.Code, apiErr.Status, apiErr.Message)
	}
	return fmt.Errorf("chamando Gemini: %w", err)
}

var (
	reVersao = regexp.MustCompile(`gemini-(\d+(?:\.\d+)?)`)
	// variantes que não servem para texto ou são instáveis
	excluirSempre = []string{"lite", "image", "tts", "live", "audio", "embedding", "thinking", "8b"}
	instaveis     = []string{"preview", "exp"}
)

// EscolherFlash escolhe o Gemini Flash de maior versão, preferindo os estáveis.
func EscolherFlash(nomes []string) string {
	melhor := func(permitirInstavel bool) string {
		var cand []string
		for _, n := range nomes {
			if !strings.HasPrefix(n, "gemini-") || !strings.Contains(n, "flash") || contemAlgum(n, excluirSempre) {
				continue
			}
			if !permitirInstavel && contemAlgum(n, instaveis) {
				continue
			}
			cand = append(cand, n)
		}
		sort.SliceStable(cand, func(i, j int) bool {
			vi, vj := versao(cand[i]), versao(cand[j])
			if vi != vj {
				return vi > vj
			}
			return len(cand[i]) < len(cand[j]) // "gemini-2.5-flash" antes de "gemini-2.5-flash-001"
		})
		if len(cand) == 0 {
			return ""
		}
		return cand[0]
	}
	if n := melhor(false); n != "" {
		return n
	}
	return melhor(true)
}

func versao(nome string) float64 {
	m := reVersao.FindStringSubmatch(nome)
	if m == nil {
		return 0
	}
	v, _ := strconv.ParseFloat(m[1], 64)
	return v
}

func contemAlgum(s string, partes []string) bool {
	for _, p := range partes {
		if strings.Contains(s, p) {
			return true
		}
	}
	return false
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
