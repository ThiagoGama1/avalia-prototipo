// Tela 3: relatório da IA, com cada citação conferida pelo código em Go.
import type { Contexto } from "../app.js";
import type { Evidencia, NotaMarca, Painel, Relatorio, TextoFonte } from "../tipos.js";
import { CATEGORIAS, CONFIANCA, OPCOES_SAIDA, ORIGENS, carregarJSON, categoria, dataCurta, dataHora, diaMes, esc, icone, notaDa } from "../util.js";

export async function renderRelatorio(raiz: HTMLElement, { painel }: Contexto, params: URLSearchParams): Promise<void> {
  const produto = painel.produtos.find((p) => p.relatorio);
  if (!produto?.relatorio) {
    raiz.innerHTML = `<div class="card"><h2>Nenhum relatório</h2><p>Nenhum produto está com alerta nesta semana.</p></div>`;
    return;
  }
  const demo = params.get("demo") === "bloqueado" && !!produto.relatorio_demo;
  const rel = await carregarJSON<Relatorio>(`data/${demo ? produto.relatorio_demo : produto.relatorio}`);
  const nota = efeitoNota(painel, rel.marca);

  raiz.innerHTML = `
    <div class="titulo-tela">
      <div>
        <h1>Relatório da IA · ${esc(rel.produto)}</h1>
        <p class="sutil">${esc(rel.marca)} · ${origem(rel)}</p>
      </div>
      ${produto.relatorio_demo ? `<a class="botao botao-secundario" href="${demo ? "#relatorio" : "#relatorio?demo=bloqueado"}">
        ${demo ? "Voltar ao relatório real" : "Simular citação inventada"}
      </a>` : ""}
    </div>
    ${demo ? `<p class="aviso-demo">Demonstração: adicionamos à análise uma citação que não existe nos dados e rodamos a mesma verificação em Go.</p>` : ""}
    ${rel.status === "erro_ia" || !rel.analise ? erroIA(rel) : corpo(rel, nota.linha)}`;

  if (rel.analise) ligarInteracoes(raiz, nota.aposConfirmar);
}

function origem(rel: Relatorio): string {
  if (rel.exemplo) return `<span class="etiqueta etiqueta-cinza">Resposta de exemplo</span> sem chave de API, o pipeline usa uma resposta salva`;
  return `${icone.ia} Gerado por <strong>${esc(rel.origem)}</strong> em ${esc(dataHora(rel.gerado_em))}`;
}

function erroIA(rel: Relatorio): string {
  return `<section class="faixa faixa-bloqueado" role="alert">
    <div class="faixa-icone">${icone.x}</div>
    <div>
      <strong>A IA não devolveu uma análise válida.</strong>
      <p>${esc(rel.erro ?? "erro desconhecido")}</p>
      <p class="sutil">O pipeline registrou a falha e seguiu. Nada foi decidido automaticamente: rode o pipeline de novo ou analise os textos manualmente.</p>
    </div>
  </section>`;
}

/**
 * O que a confirmação faz com a nota da marca, de acordo com o estado atual:
 * a linha perto do botão de tratativa e a mensagem depois do clique.
 */
function efeitoNota(painel: Painel, marca: string): { linha: string; aposConfirmar: string } {
  const n: NotaMarca | undefined = notaDa(painel, marca);
  const prm = painel.parametros.nota;
  if (!n || !prm) return { linha: "", aposConfirmar: "" };
  const m = esc(marca);
  let linha: string, aposConfirmar: string;
  if (n.nivel === "poucos_dados") {
    linha = `A ${m} tem menos de ${prm.minimo_creators} creators ativos, então a nota continua em “Poucos dados”.`;
    aposConfirmar = `A nota da ${m} continua em “Poucos dados”, porque a marca tem menos de ${prm.minimo_creators} creators ativos.`;
  } else if (n.nivel === "atencao" && n.confirmado_em) {
    linha = `A nota da ${m} já está em <strong>“Atenção”</strong> para os creators desde a confirmação de ${diaMes(n.confirmado_em)} (${n.relatores} creators relataram, sem identificar quem). Confirmar de novo mantém a nota por mais ${prm.janela_dias} dias.`;
    aposConfirmar = `A nota da ${m} continua em “Atenção” para os creators por mais ${prm.janela_dias} dias.`;
  } else if (n.relatores >= prm.minimo_relatores) {
    linha = `Ao confirmar, a nota da ${m} passa a <strong>“Atenção”</strong> para os creators, com a causa confirmada e quantos relataram (${n.relatores}). Nunca quem relatou.`;
    aposConfirmar = `A nota da ${m} passa a aparecer como “Atenção” para os creators.`;
  } else {
    linha = `A nota da ${m} só passa a “Atenção” com relatos de ${prm.minimo_relatores} ou mais creators diferentes. Hoje são ${n.relatores}.`;
    aposConfirmar = `A nota da ${m} continua “${esc(n.rotulo)}”: são ${n.relatores} creators relatando, e a nota só muda a partir de ${prm.minimo_relatores}.`;
  }
  return { linha: `<p class="decisao-nota">${icone.alerta}<span>${linha}</span></p>`, aposConfirmar };
}

function corpo(rel: Relatorio, notaLinha: string): string {
  const a = rel.analise!;
  const c = rel.citacoes;
  const falhas = a.evidencias.filter((e) => e.verificacao !== "conferido");
  const bloqueado = rel.status === "bloqueado";

  const faixa = bloqueado
    ? `<section class="faixa faixa-bloqueado" role="alert">
        <div class="faixa-icone">${icone.x}</div>
        <div>
          <strong>Relatório bloqueado: ${c.total - c.conferidas} de ${c.total} citações ${c.total - c.conferidas === 1 ? "não foi encontrada" : "não foram encontradas"} nos dados originais.</strong>
          ${falhas.map((e) => `<p>Não encontrado: “${esc(e.trecho_exato)}” <span class="sutil">(citado como ${esc(e.id_origem)})</span></p>`).join("")}
          <p class="sutil">Um relatório bloqueado não pode embasar decisão até alguém revisar.</p>
        </div>
        <div class="contador contador-bloqueado"><b>${c.conferidas}</b>/${c.total}</div>
      </section>`
    : `<section class="faixa faixa-ok">
        <div class="faixa-icone">${icone.check}</div>
        <div>
          <strong>${c.conferidas} de ${c.total} citações conferidas pelo código.</strong>
          <p class="sutil">Cada trecho citado pela IA foi procurado no texto original indicado.</p>
        </div>
      </section>`;

  const porCategoria = new Map<string, { e: Evidencia; i: number }[]>();
  a.evidencias.forEach((e, i) => {
    const lista = porCategoria.get(e.categoria) ?? [];
    lista.push({ e, i });
    porCategoria.set(e.categoria, lista);
  });
  // causas principais primeiro, depois as demais na ordem da lista fechada
  const ordem = [...a.causa_principal, ...Object.keys(CATEGORIAS).filter((k) => !a.causa_principal.includes(k))].filter((k) => porCategoria.has(k));

  return `
    ${faixa}
    <div class="grade-relatorio">
      <div class="coluna-analise">
        <section class="card causa">
          <span class="rotulo">Causa provável</span>
          <h2 class="causa-titulo">${a.causa_principal.map((k) => esc(categoria(k))).join(' <span class="mais">+</span> ')}</h2>
          <div class="causa-meta">
            <span class="confianca confianca-${a.confianca}">Confiança ${CONFIANCA[a.confianca]}</span>
          </div>
          <p class="causa-resumo">${esc(a.resumo)}</p>
        </section>

        <section class="card">
          <div class="card-cabeca"><h2>Evidências citadas</h2><span class="sutil pequeno">passe o mouse para ver o trecho nos dados</span></div>
          ${ordem.map((k) => `
            <div class="grupo-evidencia">
              <h3>${esc(categoria(k))} <span class="contagem">${porCategoria.get(k)!.length}</span></h3>
              <ul>${porCategoria.get(k)!.map(({ e, i }) => evidencia(e, i)).join("")}</ul>
            </div>`).join("")}
        </section>

        <div class="grade-dupla">
          <section class="card">
            <h2>O que não parece ser</h2>
            <ul class="lista-descartado">${a.descartado.map((d) => `<li><strong>${esc(categoria(d.categoria))}</strong><span>${esc(d.motivo)}</span></li>`).join("")}</ul>
          </section>
          <section class="card">
            <h2>Ações sugeridas</h2>
            <ul class="lista-acoes">${a.acoes_sugeridas.map((x) => `<li><span class="area">${esc(x.area)}</span><span>${esc(x.acao)}</span></li>`).join("")}</ul>
          </section>
        </div>

        <section class="card decisao">
          <div>
            <h2>Decisão da equipe</h2>
            <p class="sutil">A IA sugere, o código confere, e quem decide é uma pessoa de Operações. O sistema nunca bloqueia nada sozinho.</p>
          </div>
          <div class="decisao-botoes">
            <button class="botao botao-primario" data-decisao="tratativa" ${bloqueado ? "disabled title=\"Revise as citações antes de abrir tratativa\"" : ""}>Confirmar e abrir tratativa</button>
            <button class="botao botao-secundario" data-decisao="falso">Marcar como falso alarme</button>
          </div>
          ${notaLinha}
          <p class="decisao-msg" role="status" hidden></p>
        </section>
      </div>

      <aside class="card coluna-fontes">
        <div class="card-cabeca"><h2>Dados originais que a IA leu</h2><span class="sutil pequeno">${rel.textos.length} textos</span></div>
        ${fontes(rel.textos, a.evidencias)}
      </aside>
    </div>`;
}

function evidencia(e: Evidencia, i: number): string {
  const ok = e.verificacao === "conferido";
  return `<li class="evidencia ${ok ? "" : "evidencia-falha"}" data-ev="${i}" tabindex="0">
    <q>${esc(e.trecho_exato)}</q>
    <span class="ev-meta">
      <span class="id-origem">${esc(e.id_origem)}</span>
      ${ok
        ? `<span class="selo selo-ok">${icone.check}conferido</span>`
        : `<span class="selo selo-falha" title="${esc(e.motivo_falha ?? "")}">${icone.x}não encontrado</span>`}
    </span>
  </li>`;
}

const PLURAL: Record<string, string> = {
  resposta_saida: "Respostas de saída",
  report_marca: "Reports de marca",
  ticket_comprador: "Tickets de compradores",
};

function fontes(textos: TextoFonte[], evs: Evidencia[]): string {
  const grupos = ["resposta_saida", "report_marca", "ticket_comprador"];
  return grupos.map((g) => {
    const doGrupo = textos.filter((t) => t.origem === g);
    if (!doGrupo.length) return "";
    return `<div class="grupo-fonte">
      <h3>${esc(PLURAL[g] ?? ORIGENS[g])} <span class="contagem">${doGrupo.length}</span></h3>
      ${doGrupo.map((t) => `<div class="fonte" data-id="${esc(t.id)}">
        <div class="fonte-meta"><span class="id-origem">${esc(t.id)}</span><span>${esc(t.autor === "comprador" ? "comprador" : "creator " + t.autor)} · ${esc(dataCurta(t.data))}</span></div>
        <p>${destacar(t, evs)}</p>
        ${t.opcao ? `<span class="fonte-opcao">Marcou: ${esc(OPCOES_SAIDA[t.opcao] ?? t.opcao)}</span>` : ""}
      </div>`).join("")}
    </div>`;
  }).join("");
}

/** Envolve com <mark> os trechos conferidos, usando as posições calculadas em Go. */
function destacar(t: TextoFonte, evs: Evidencia[]): string {
  const faixas = evs
    .map((e, i) => ({ e, i }))
    .filter(({ e }) => e.id_origem === t.id && e.verificacao === "conferido" && e.inicio != null && e.fim != null)
    .map(({ e, i }) => ({ ini: e.inicio!, fim: e.fim!, ids: [i] }))
    .sort((a, b) => a.ini - b.ini);
  const unidas: typeof faixas = [];
  for (const f of faixas) {
    const u = unidas[unidas.length - 1];
    if (u && f.ini <= u.fim) {
      u.fim = Math.max(u.fim, f.fim);
      u.ids.push(...f.ids);
    } else unidas.push({ ...f, ids: [...f.ids] });
  }
  let html = "", pos = 0;
  for (const u of unidas) {
    html += esc(t.texto.slice(pos, u.ini)) + `<mark data-ev="${u.ids.join(" ")}">${esc(t.texto.slice(u.ini, u.fim))}</mark>`;
    pos = u.fim;
  }
  return html + esc(t.texto.slice(pos));
}

function ligarInteracoes(raiz: HTMLElement, aposConfirmar: string): void {
  const marcar = (i: string | undefined, ligado: boolean) => {
    if (i == null) return;
    raiz.querySelectorAll<HTMLElement>("mark[data-ev]").forEach((m) => {
      if (m.dataset.ev!.split(" ").includes(i)) m.classList.toggle("ativo", ligado);
    });
  };
  raiz.querySelectorAll<HTMLElement>(".evidencia").forEach((li) => {
    for (const [ev, on] of [["mouseenter", true], ["focus", true], ["mouseleave", false], ["blur", false]] as const) {
      li.addEventListener(ev, () => {
        marcar(li.dataset.ev, on);
        if (on) raiz.querySelector(`mark.ativo`)?.scrollIntoView({ block: "nearest", behavior: "smooth" });
      });
    }
  });

  const msg = raiz.querySelector<HTMLElement>(".decisao-msg")!;
  raiz.querySelectorAll<HTMLButtonElement>("[data-decisao]").forEach((b) =>
    b.addEventListener("click", () => {
      msg.hidden = false;
      msg.innerHTML = b.dataset.decisao === "tratativa"
        ? `${icone.check}<span><strong>Tratativa aberta.</strong> A decisão foi sua: o AvalIA apenas reuniu os sinais. Comercial e Operações recebem o caso com as evidências. ${aposConfirmar}</span>`
        : `${icone.check}<span><strong>Marcado como falso alarme.</strong> A decisão foi sua. O alerta é arquivado e a regra continua monitorando o produto.</span>`;
    }),
  );
}
