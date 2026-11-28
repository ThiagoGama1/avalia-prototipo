// Package verificacao confere se cada trecho citado pelo modelo existe
// de verdade no texto original indicado. É a trava contra citação inventada.
package verificacao

import (
	"strings"
	"unicode"
	"unicode/utf16"

	"github.com/ThiagoGama1/avalia-prototipo/internal/relatorio"
)

// aspas que o modelo às vezes coloca em volta do trecho. Removê-las não
// permite inventar nada: o conteúdo entre elas ainda precisa existir.
const aspas = "\"'“”‘’«»"

// normalizado guarda o texto em minúsculas com espaços colapsados e,
// para cada rune do resultado, a posição da rune correspondente no original.
type normalizado struct {
	runas    []rune
	original []int
}

func normalizar(s string) normalizado {
	var n normalizado
	espacoPendente := false
	for i, r := range []rune(s) {
		if unicode.IsSpace(r) {
			espacoPendente = len(n.runas) > 0
			continue
		}
		if espacoPendente {
			n.runas = append(n.runas, ' ')
			n.original = append(n.original, i-1)
			espacoPendente = false
		}
		n.runas = append(n.runas, unicode.ToLower(r))
		n.original = append(n.original, i)
	}
	return n
}

// Normalizar devolve s em minúsculas, sem espaços nas pontas e com
// sequências de espaço reduzidas a um só.
func Normalizar(s string) string { return string(normalizar(s).runas) }

// Localizar procura trecho em texto após normalizar os dois. Devolve a posição
// no texto original em unidades UTF-16 (compatível com índices de string em JS).
func Localizar(texto, trecho string) (inicio, fim int, ok bool) {
	agulha := Normalizar(strings.Trim(strings.TrimSpace(trecho), aspas))
	if agulha == "" {
		return 0, 0, false
	}
	n := normalizar(texto)
	idx := strings.Index(string(n.runas), agulha)
	if idx < 0 {
		return 0, 0, false
	}
	ini := len([]rune(string(n.runas)[:idx]))
	tam := len([]rune(agulha))
	origRunas := []rune(texto)
	a := n.original[ini]
	b := n.original[ini+tam-1] + 1
	return utf16Len(origRunas[:a]), utf16Len(origRunas[:b]), true
}

func utf16Len(rs []rune) int { return len(utf16.Encode(rs)) }

// Conferir marca cada evidência como conferida ou não encontrada, olhando
// apenas o texto do id_origem citado. Devolve o resumo da contagem.
func Conferir(evidencias []relatorio.Evidencia, textos map[string]string) relatorio.Citacoes {
	c := relatorio.Citacoes{Total: len(evidencias)}
	for i := range evidencias {
		e := &evidencias[i]
		e.Inicio, e.Fim, e.MotivoFalha = nil, nil, ""
		texto, existe := textos[e.IDOrigem]
		if !existe {
			e.Verificacao = relatorio.NaoEncontrado
			e.MotivoFalha = "id_origem não existe nos dados"
			continue
		}
		ini, fim, ok := Localizar(texto, e.TrechoExato)
		if !ok {
			e.Verificacao = relatorio.NaoEncontrado
			e.MotivoFalha = "trecho não aparece no texto de " + e.IDOrigem
			continue
		}
		e.Verificacao = relatorio.Conferido
		e.Inicio, e.Fim = &ini, &fim
		c.Conferidas++
	}
	return c
}

// Status é bloqueado se qualquer citação não foi conferida.
func Status(c relatorio.Citacoes) string {
	if c.Conferidas < c.Total {
		return relatorio.StatusBloqueado
	}
	return relatorio.StatusLiberado
}
