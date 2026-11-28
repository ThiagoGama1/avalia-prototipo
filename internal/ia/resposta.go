package ia

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/ThiagoGama1/avalia-prototipo/internal/relatorio"
)

// Interpretar converte o texto do modelo em Analise e valida o conteúdo.
// Qualquer problema vira erro; quem chama decide o que fazer (o pipeline não quebra).
func Interpretar(bruto string) (*relatorio.Analise, error) {
	limpo := tirarCercaDeCodigo(bruto)
	if limpo == "" {
		return nil, errors.New("resposta vazia")
	}
	var a relatorio.Analise
	if err := json.Unmarshal([]byte(limpo), &a); err != nil {
		return nil, fmt.Errorf("JSON mal formado: %w", err)
	}
	if err := Validar(&a); err != nil {
		return nil, err
	}
	return &a, nil
}

// Validar confere o formato além do que o schema garante: listas fechadas,
// campos obrigatórios e coerência mínima entre causa e evidências.
func Validar(a *relatorio.Analise) error {
	var erros []string
	add := func(f string, args ...any) { erros = append(erros, fmt.Sprintf(f, args...)) }

	if len(a.CausaPrincipal) == 0 {
		add("causa_principal vazia")
	}
	for _, c := range a.CausaPrincipal {
		if !relatorio.Contem(relatorio.Categorias, c) {
			add("causa_principal com categoria fora da lista: %q", c)
		}
	}
	if !relatorio.Contem(relatorio.Confiancas, a.Confianca) {
		add("confianca inválida: %q", a.Confianca)
	}
	inconclusivo := len(a.CausaPrincipal) == 1 && a.CausaPrincipal[0] == relatorio.Inconclusivo
	if len(a.Evidencias) == 0 && !inconclusivo {
		add("nenhuma evidência para sustentar a causa")
	}
	for i, e := range a.Evidencias {
		if !relatorio.Contem(relatorio.Categorias, e.Categoria) {
			add("evidencias[%d]: categoria fora da lista: %q", i, e.Categoria)
		}
		if strings.TrimSpace(e.TrechoExato) == "" {
			add("evidencias[%d]: trecho_exato vazio", i)
		}
		if strings.TrimSpace(e.IDOrigem) == "" {
			add("evidencias[%d]: id_origem vazio", i)
		}
	}
	for i, d := range a.Descartado {
		if !relatorio.Contem(relatorio.Categorias, d.Categoria) {
			add("descartado[%d]: categoria fora da lista: %q", i, d.Categoria)
		}
	}
	if len(a.AcoesSugeridas) == 0 {
		add("acoes_sugeridas vazia")
	}
	for i, ac := range a.AcoesSugeridas {
		if !relatorio.Contem(relatorio.Areas, ac.Area) {
			add("acoes_sugeridas[%d]: área inválida: %q", i, ac.Area)
		}
		if strings.TrimSpace(ac.Acao) == "" {
			add("acoes_sugeridas[%d]: ação vazia", i)
		}
	}
	if len(erros) > 0 {
		return fmt.Errorf("resposta fora do formato: %s", strings.Join(erros, "; "))
	}
	return nil
}

// tirarCercaDeCodigo remove ```json ... ``` caso o modelo embrulhe a resposta.
func tirarCercaDeCodigo(s string) string {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "```") {
		return s
	}
	s = strings.TrimPrefix(s, "```")
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[i+1:]
	}
	return strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(s), "```"))
}
