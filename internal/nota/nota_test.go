package nota

import (
	"strings"
	"testing"
	"time"

	"github.com/ThiagoGama1/avalia-prototipo/internal/dados"
)

var ref = time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC)

var produtos = []dados.Produto{
	{ID: "p1", Marca: "Marca A", CreatorsAtivos: []int{20, 18}},
	{ID: "p2", Marca: "Marca A", CreatorsAtivos: []int{5, 4}},
	{ID: "p3", Marca: "Marca Pequena", CreatorsAtivos: []int{4, 4}},
}

var confirmada = []dados.Confirmacao{{Marca: "Marca A", Data: "2026-11-27", Causa: "problema_de_entrega"}}

func report(autor, data string) dados.Texto {
	return dados.Texto{ProdutoID: "p1", Origem: dados.OrigemReport, Autor: autor, Data: data}
}

func saida(autor, data, opcao string) dados.Texto {
	return dados.Texto{ProdutoID: "p2", Origem: dados.OrigemRespostaSaida, Autor: autor, Data: data, Opcao: opcao}
}

// três creators diferentes, misturando report e resposta de saída
var tresCreators = []dados.Texto{
	report("cr-1", "2026-11-20"),
	report("cr-2", "2026-11-22"),
	saida("cr-3", "2026-11-25", "compradores_reclamando"),
}

func TestTresCreatorsComConfirmacaoViraAtencao(t *testing.T) {
	n := Calcular("Marca A", produtos, tresCreators, confirmada, ref)
	if n.Nivel != Atencao {
		t.Fatalf("esperado atenção: %+v", n)
	}
	if n.Motivo != "Problema de entrega confirmado em 27/11. 3 creators relataram nos últimos 30 dias." {
		t.Fatalf("motivo: %q", n.Motivo)
	}
	if n.Relatores != 3 || n.CreatorsAtivos != 22 || n.Causa != "problema_de_entrega" || n.ConfirmadoEm != "2026-11-27" {
		t.Fatalf("campos: %+v", n)
	}
}

func TestTresCreatorsSemConfirmacaoContinuaBoa(t *testing.T) {
	n := Calcular("Marca A", produtos, tresCreators, nil, ref)
	if n.Nivel != Boa || n.Causa != "" {
		t.Fatalf("sem confirmação de Operações a nota não muda: %+v", n)
	}
}

func TestMesmoCreatorTresVezesNaoViraAtencao(t *testing.T) {
	textos := []dados.Texto{
		report("cr-1", "2026-11-20"),
		report("cr-1", "2026-11-22"),
		saida("cr-1", "2026-11-25", "marca_sem_suporte"),
	}
	n := Calcular("Marca A", produtos, textos, confirmada, ref)
	if n.Nivel != Boa || n.Relatores != 1 {
		t.Fatalf("um creator sozinho não pode derrubar a marca: %+v", n)
	}
}

func TestUmReportSozinhoNuncaMudaANota(t *testing.T) {
	n := Calcular("Marca A", produtos, []dados.Texto{report("cr-1", "2026-11-26")}, confirmada, ref)
	if n.Nivel != Boa {
		t.Fatalf("esperado boa: %+v", n)
	}
}

func TestMarcaComPoucosCreators(t *testing.T) {
	textos := []dados.Texto{
		{ProdutoID: "p3", Origem: dados.OrigemReport, Autor: "cr-1", Data: "2026-11-20"},
		{ProdutoID: "p3", Origem: dados.OrigemReport, Autor: "cr-2", Data: "2026-11-21"},
		{ProdutoID: "p3", Origem: dados.OrigemReport, Autor: "cr-3", Data: "2026-11-22"},
	}
	confs := []dados.Confirmacao{{Marca: "Marca Pequena", Data: "2026-11-26", Causa: "marca_sem_suporte"}}
	n := Calcular("Marca Pequena", produtos, textos, confs, ref)
	if n.Nivel != PoucosDados || n.Rotulo != "Poucos dados" {
		t.Fatalf("esperado poucos dados: %+v", n)
	}
	if n.Motivo != "Só 4 creators ativos divulgam esta marca. A nota aparece a partir de 5." {
		t.Fatalf("motivo: %q", n.Motivo)
	}
}

func TestRelatoForaDaJanelaNaoConta(t *testing.T) {
	textos := []dados.Texto{
		report("cr-1", "2026-10-28"), // 30 dias antes da referência: fora
		report("cr-2", "2026-11-20"),
		report("cr-3", "2026-11-22"),
	}
	n := Calcular("Marca A", produtos, textos, confirmada, ref)
	if n.Nivel != Boa || n.Relatores != 2 {
		t.Fatalf("relato fora da janela não pode contar: %+v", n)
	}
	// um dia depois, ainda dentro da janela, passa a contar
	textos[0].Data = "2026-10-29"
	if n := Calcular("Marca A", produtos, textos, confirmada, ref); n.Nivel != Atencao {
		t.Fatalf("relato no limite da janela deveria contar: %+v", n)
	}
}

func TestConfirmacaoAntigaOuDeOutraMarcaNaoVale(t *testing.T) {
	antiga := []dados.Confirmacao{{Marca: "Marca A", Data: "2026-09-10", Causa: "problema_de_entrega"}}
	outra := []dados.Confirmacao{{Marca: "Marca B", Data: "2026-11-27", Causa: "problema_de_entrega"}}
	futura := []dados.Confirmacao{{Marca: "Marca A", Data: "2026-11-28", Causa: "problema_de_entrega"}}
	for nome, confs := range map[string][]dados.Confirmacao{"antiga": antiga, "outra marca": outra, "futura": futura} {
		if n := Calcular("Marca A", produtos, tresCreators, confs, ref); n.Nivel != Boa {
			t.Errorf("confirmação %s não deveria valer: %+v", nome, n)
		}
	}
}

func TestMotivoPessoalETicketNaoContam(t *testing.T) {
	textos := []dados.Texto{
		report("cr-1", "2026-11-20"),
		report("cr-2", "2026-11-21"),
		saida("cr-3", "2026-11-22", "motivo_pessoal"),
		{ProdutoID: "p1", Origem: dados.OrigemTicket, Autor: "comprador", Data: "2026-11-23"},
	}
	if n := Calcular("Marca A", produtos, textos, confirmada, ref); n.Nivel != Boa || n.Relatores != 2 {
		t.Fatalf("motivo pessoal e ticket não são relato de problema: %+v", n)
	}
}

func TestNotaNuncaMostraQuemRelatou(t *testing.T) {
	n := Calcular("Marca A", produtos, tresCreators, confirmada, ref)
	for _, autor := range []string{"cr-1", "cr-2", "cr-3"} {
		if strings.Contains(n.Motivo, autor) {
			t.Fatalf("motivo expõe o autor %s: %q", autor, n.Motivo)
		}
	}
}

func TestDadosSimulados(t *testing.T) {
	b, err := dados.Carregar("../../dados/simulados.json")
	if err != nil {
		t.Fatal(err)
	}
	r, _ := b.Referencia()
	got := map[string]string{}
	for _, n := range CalcularTodas(b, r) {
		got[n.Marca] = n.Nivel
	}
	want := map[string]string{
		"Aurora Cosméticos": Atencao, "Vértice Nutrição": Boa, "Brisa Hair": Boa,
		"Lúmen Dermo": Boa, "Orvalho Natural": Boa, "Maré Skin": Boa, "Ipê Botânica": PoucosDados,
	}
	for m, w := range want {
		if got[m] != w {
			t.Errorf("%s: got %q, want %q", m, got[m], w)
		}
	}
}
