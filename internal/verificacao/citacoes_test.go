package verificacao

import (
	"testing"
	"unicode/utf16"

	"github.com/ThiagoGama1/avalia-prototipo/internal/relatorio"
)

var textos = map[string]string{
	"saida-01":  "três seguidoras me cobraram que o pedido não chegou depois de 20 dias",
	"report-02": "pedidos da minha audiência sem código de rastreio",
	"ticket-03": "O sérum é ótimo, mas a entrega está demorando demais",
}

func ev(id, trecho string) relatorio.Evidencia {
	return relatorio.Evidencia{Categoria: relatorio.ProblemaDeEntrega, IDOrigem: id, TrechoExato: trecho}
}

// fatia recorta s usando índices UTF-16, como o frontend faz em JS.
func fatia(s string, ini, fim int) string {
	u := utf16.Encode([]rune(s))
	return string(utf16.Decode(u[ini:fim]))
}

func TestNormalizar(t *testing.T) {
	if got := Normalizar("  O  Sérum\té\nÓTIMO "); got != "o sérum é ótimo" {
		t.Fatalf("got %q", got)
	}
}

func TestCitacaoExataEConferida(t *testing.T) {
	evs := []relatorio.Evidencia{ev("saida-01", "o pedido não chegou depois de 20 dias")}
	c := Conferir(evs, textos)
	if c.Conferidas != 1 || evs[0].Verificacao != relatorio.Conferido {
		t.Fatalf("esperado conferido: %+v", evs[0])
	}
	if got := fatia(textos["saida-01"], *evs[0].Inicio, *evs[0].Fim); got != "o pedido não chegou depois de 20 dias" {
		t.Fatalf("posição errada: %q", got)
	}
	if Status(c) != relatorio.StatusLiberado {
		t.Fatal("relatório deveria estar liberado")
	}
}

func TestIgnoraMaiusculasEspacosEAspas(t *testing.T) {
	evs := []relatorio.Evidencia{ev("ticket-03", "  “A ENTREGA   está\ndemorando”  ")}
	Conferir(evs, textos)
	if evs[0].Verificacao != relatorio.Conferido {
		t.Fatalf("esperado conferido: %+v", evs[0])
	}
	if got := fatia(textos["ticket-03"], *evs[0].Inicio, *evs[0].Fim); got != "a entrega está demorando" {
		t.Fatalf("posição errada: %q", got)
	}
}

func TestCitacaoInventadaEBarrada(t *testing.T) {
	evs := []relatorio.Evidencia{
		ev("saida-01", "o pedido não chegou depois de 20 dias"),
		ev("ticket-03", "o sérum causou alergia em várias clientes"),
	}
	c := Conferir(evs, textos)
	if evs[1].Verificacao != relatorio.NaoEncontrado || evs[1].Inicio != nil {
		t.Fatalf("citação inventada deveria ser não encontrada: %+v", evs[1])
	}
	if c.Total != 2 || c.Conferidas != 1 {
		t.Fatalf("contagem errada: %+v", c)
	}
	if Status(c) != relatorio.StatusBloqueado {
		t.Fatal("uma citação inventada deve bloquear o relatório")
	}
}

func TestTrechoRealNoIDErradoEBarrado(t *testing.T) {
	// o trecho existe, mas em report-02, não em saida-01
	evs := []relatorio.Evidencia{ev("saida-01", "sem código de rastreio")}
	Conferir(evs, textos)
	if evs[0].Verificacao != relatorio.NaoEncontrado {
		t.Fatalf("trecho atribuído ao id errado deveria falhar: %+v", evs[0])
	}
}

func TestIDInexistente(t *testing.T) {
	evs := []relatorio.Evidencia{ev("ticket-99", "qualquer coisa")}
	Conferir(evs, textos)
	if evs[0].Verificacao != relatorio.NaoEncontrado || evs[0].MotivoFalha == "" {
		t.Fatalf("id inexistente deveria falhar com motivo: %+v", evs[0])
	}
}

func TestTrechoVazioOuParafraseado(t *testing.T) {
	evs := []relatorio.Evidencia{
		ev("saida-01", "   "),
		ev("saida-01", "seguidoras cobraram o pedido que não chegou"), // paráfrase
		ev("ticket-03", "o serum e otimo"),                            // sem acento
	}
	c := Conferir(evs, textos)
	if c.Conferidas != 0 {
		t.Fatalf("vazio, paráfrase e texto sem acento não podem passar: %+v", evs)
	}
}

func TestSemEvidenciasFicaLiberado(t *testing.T) {
	if Status(Conferir(nil, textos)) != relatorio.StatusLiberado {
		t.Fatal("sem citações não há o que bloquear")
	}
}
