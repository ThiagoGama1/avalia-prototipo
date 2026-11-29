// Tela 2: painel de Operações. Tudo aqui vem da regra estatística, sem IA.
import type { Contexto } from "../app.js";
import type { Painel, ProdutoPainel } from "../tipos.js";
import { graficoLinhas } from "../grafico.js";
import { dataCurta, diaMes, esc, icone, notaDa, pct, seloNota } from "../util.js";

const NO_GRAFICO = ["serum-aurora", "whey-vertice", "kit-brisa"];
const CORES: Record<string, { cor: string; tracejado?: boolean }> = {
  "serum-aurora": { cor: "#F96167" },
  "whey-vertice": { cor: "#1E2761" },
  "kit-brisa": { cor: "#8E96B8", tracejado: true },
};

export function renderOperacoes(raiz: HTMLElement, { painel }: Contexto): void {
  const alertas = painel.produtos.filter((p) => p.avaliacao.alerta);
  const semanaAtual = painel.semanas[painel.semanas.length - 1];
  const prm = painel.parametros;

  raiz.innerHTML = `
    <div class="titulo-tela">
      <div>
        <h1>Monitoramento de produtos</h1>
        <p class="sutil">Semana de ${dataCurta(semanaAtual)} · ${painel.produtos.length} produtos monitorados · ${alertas.length} ${alertas.length === 1 ? "alerta" : "alertas"}</p>
      </div>
      <p class="selo-conta">${icone.calc}<span><strong>Esta parte é uma conta, sem IA.</strong> Compara a semana atual com a média das ${prm.janela_semanas} anteriores e com a categoria. Dispara com queda de ${Math.round(prm.queda_minima * 100)}% ou mais e ${prm.fator_categoria}x maior que a da categoria, ou com ${prm.reports_minimos}+ reports em ${prm.dias_reports} dias.</span></p>
    </div>
    ${alertas.map((p) => cardAlerta(p, prm.reports_minimos)).join("") || `<div class="card"><p>Nenhum alerta nesta semana.</p></div>`}
    <div class="grade-ops">
      <section class="card">
        <div class="card-cabeca">
          <h2>Creators ativos por semana</h2>
          <div class="legenda">${NO_GRAFICO.map((id) => {
            const p = painel.produtos.find((x) => x.id === id)!;
            const c = CORES[id];
            return `<span><i class="${c.tracejado ? "tracejado" : ""}" style="--c:${c.cor}"></i>${esc(p.nome)}</span>`;
          }).join("")}</div>
        </div>
        <div id="grafico"></div>
      </section>
      <section class="card">
        <div class="card-cabeca"><h2>Produtos monitorados</h2></div>
        ${tabela(painel)}
      </section>
    </div>`;

  const series = NO_GRAFICO.map((id) => {
    const p = painel.produtos.find((x) => x.id === id)!;
    return { nome: p.nome, valores: p.serie, cor: CORES[id].cor, tracejado: CORES[id].tracejado, destaque: p.avaliacao.alerta };
  });
  graficoLinhas(raiz.querySelector("#grafico")!, painel.semanas.map(diaMes), series);
}

function cardAlerta(p: ProdutoPainel, reportsMinimos: number): string {
  const a = p.avaliacao, ind = p.indicadores;
  const gatilhos = [a.queda_anormal && "queda anormal de creators", a.reports_acima && "reports acima do limite"].filter(Boolean).join(" e ");
  return `
    <section class="card alerta">
      <div class="alerta-topo">
        <div class="alerta-info">
          <span class="etiqueta etiqueta-coral">${icone.alerta} Alerta</span>
          <h2>${esc(p.nome)} <span class="sutil">· ${esc(p.marca)}</span></h2>
          <p class="alerta-motivo">${esc(a.motivo)}</p>
          <p class="sutil pequeno">Disparado por ${esc(gatilhos)}. O sistema não bloqueia nada: só avisa a equipe.</p>
        </div>
        ${p.relatorio ? `<a class="botao botao-primario" href="#relatorio">${icone.ia} Ver relatório da IA</a>` : ""}
      </div>
      <div class="indicadores">
        ${indicador("Creators ativos na semana", String(ind.creators_semana), `média anterior ${fmt(ind.media_anterior)} · <b class="texto-coral">${pct(a.variacao)}</b>`)}
        ${indicador("Saídas com resposta", `${ind.respostas_saida} <small>de ${ind.saidas_semana}</small>`, "creators que pararam e responderam a pergunta")}
        ${indicador("Reports em 7 dias", String(ind.reports_7d), `a regra dispara com ${reportsMinimos}`, a.reports_acima)}
        ${indicador("Tickets em 7 dias", String(ind.tickets_7d), "compradores no atendimento")}
      </div>
    </section>`;
}

function indicador(rotulo: string, valor: string, nota: string, destaque = false): string {
  return `<div class="indicador ${destaque ? "destaque" : ""}">
    <span class="indicador-rotulo">${rotulo}</span>
    <span class="indicador-valor">${valor}</span>
    <span class="indicador-nota">${nota}</span>
  </div>`;
}

function tabela(painel: Painel): string {
  const ordenados = [...painel.produtos].sort((a, b) => Number(b.avaliacao.alerta) - Number(a.avaliacao.alerta) || a.avaliacao.variacao - b.avaliacao.variacao);
  return `<div class="tabela-rolagem"><table class="tabela">
    <thead><tr><th>Produto</th><th class="num">Creators</th><th class="num">Variação</th><th class="num">Resto da categoria</th><th>Status</th><th>Nota da marca</th></tr></thead>
    <tbody>${ordenados.map((p) => {
      const a = p.avaliacao;
      return `<tr class="${a.alerta ? "linha-alerta" : ""}">
        <td><span class="produto-nome">${esc(p.nome)}</span><span class="produto-cat">${esc(p.categoria)}</span></td>
        <td class="num">${a.atual}</td>
        <td class="num ${a.queda_anormal ? "texto-coral forte" : ""}">${pct(a.variacao)}</td>
        <td class="num sutil">${a.tem_comparacao ? pct(a.variacao_categoria) : "—"}</td>
        <td>${a.alerta ? `<span class="status status-alerta">${icone.alerta}Alerta</span>` : `<span class="status status-ok">Normal</span>`}</td>
        <td>${seloNota(notaDa(painel, p.marca), "title")}</td>
      </tr>`;
    }).join("")}</tbody>
  </table></div>`;
}

const fmt = (n: number) => (Number.isInteger(n) ? String(n) : n.toFixed(1).replace(".", ","));
