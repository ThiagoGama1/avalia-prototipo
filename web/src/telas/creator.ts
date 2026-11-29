// Tela 1: painel do creator. Os envios são só visuais (não há backend).
import type { Contexto } from "../app.js";
import type { ProdutoPainel } from "../tipos.js";
import { OPCOES_SAIDA, esc, icone, notaDa, seloNota } from "../util.js";

interface MeuProduto {
  id: string;
  comissao: number;
  vendasMes: number;
  cliquesSemana: number;
  parou?: boolean;
}

// Dados fictícios do creator logado.
const MEUS: MeuProduto[] = [
  { id: "serum-aurora", comissao: 15, vendasMes: 3, cliquesSemana: 0, parou: true },
  { id: "whey-vertice", comissao: 10, vendasMes: 41, cliquesSemana: 512 },
  { id: "kit-brisa", comissao: 12, vendasMes: 18, cliquesSemana: 236 },
  { id: "hidratante-orvalho", comissao: 14, vendasMes: 22, cliquesSemana: 301 },
];

// Produtos que a Júlia ainda não divulga, com a comissão oferecida.
const PARA_DIVULGAR: { id: string; comissao: number }[] = [
  { id: "batom-aurora", comissao: 18 },
  { id: "tonico-lumen", comissao: 12 },
  { id: "protetor-mare", comissao: 11 },
  { id: "sabonete-ipe", comissao: 20 },
];

const iniciais = (p: ProdutoPainel) => esc(p.nome.split(" ").map((w) => w[0]).slice(0, 2).join(""));

export function renderCreator(raiz: HTMLElement, { painel }: Contexto): void {
  const produtos = MEUS.map((m) => ({ ...m, p: painel.produtos.find((x) => x.id === m.id)! })).filter((x) => x.p);
  const parado = produtos.find((x) => x.parou);
  const vendas = produtos.reduce((s, x) => s + x.vendasMes, 0);
  const novos = PARA_DIVULGAR.map((m) => ({ ...m, p: painel.produtos.find((x) => x.id === m.id)! })).filter((x) => x.p);
  const nota = (p: ProdutoPainel) => seloNota(notaDa(painel, p.marca));

  raiz.innerHTML = `
    <div class="titulo-tela">
      <div>
        <h1>Olá, Júlia</h1>
        <p class="sutil">Creator de beleza e bem-estar · ${produtos.length} produtos no seu catálogo</p>
      </div>
      <div class="resumo-creator">
        <div><span>Vendas no mês</span><strong>${vendas}</strong></div>
        <div><span>Comissão no mês</span><strong>R$ 1.284</strong></div>
      </div>
    </div>

    ${parado ? `
    <section class="card pergunta" id="pergunta">
      <div class="pergunta-cabeca">
        <span class="etiqueta etiqueta-coral">Leva um clique</span>
        <h2>Você parou de divulgar o ${esc(parado.p.nome)}. Rolou algum problema?</h2>
        <p class="sutil">${icone.cadeado} Sua identidade não é compartilhada com a marca. A resposta vai só para a equipe de Operações.</p>
      </div>
      <div class="opcoes" role="group" aria-label="Motivo">
        ${Object.entries(OPCOES_SAIDA).map(([k, v]) => `<button class="opcao" data-opcao="${k}">${esc(v)}</button>`).join("")}
      </div>
      <div class="pergunta-extra">
        <label for="comentario">Quer contar mais? <span class="sutil">(opcional)</span></label>
        <textarea id="comentario" rows="1" placeholder="Ex.: minhas seguidoras estão reclamando que o pedido não chegou"></textarea>
      </div>
      <p class="obrigado" role="status" hidden></p>
    </section>` : ""}

    <h2 class="secao">Produtos que você divulga</h2>
    <div class="grade-produtos">
      ${produtos.map(({ p, comissao, vendasMes, cliquesSemana, parou }) => `
        <article class="card produto ${parou ? "produto-parado" : ""}">
          <div class="produto-topo">
            <div class="produto-thumb" data-cat="${esc(p.categoria)}" aria-hidden="true">${iniciais(p)}</div>
            ${parou ? `<span class="status status-pausa">Pausado por você</span>` : `<span class="status status-ok">Divulgando</span>`}
          </div>
          <h3>${esc(p.nome)}</h3>
          <p class="sutil pequeno produto-marca">${esc(p.marca)} ${nota(p)}</p>
          <dl class="produto-numeros">
            <div><dt>Comissão</dt><dd>${comissao}%</dd></div>
            <div><dt>Vendas/mês</dt><dd>${vendasMes}</dd></div>
            <div><dt>Cliques 7d</dt><dd>${cliquesSemana}</dd></div>
          </dl>
          <button class="botao botao-fantasma botao-report" data-marca="${esc(p.marca)}">${icone.bandeira} Reportar marca</button>
        </article>`).join("")}
    </div>

    ${novos.length ? `
    <div class="secao-cabeca" id="marcas-divulgar">
      <h2 class="secao">Marcas para divulgar</h2>
      <p class="sutil pequeno">${icone.cadeado} A nota vem de relatos de creators, só depois que Operações confere. Ninguém é identificado.</p>
    </div>
    <div class="grade-produtos">
      ${novos.map(({ p, comissao }) => {
        const n = notaDa(painel, p.marca);
        return `
        <article class="card produto produto-novo">
          <div class="produto-topo">
            <div class="produto-thumb" data-cat="${esc(p.categoria)}" aria-hidden="true">${iniciais(p)}</div>
            <span class="status status-ok">${esc(p.categoria)}</span>
          </div>
          <h3>${esc(p.nome)}</h3>
          <p class="sutil pequeno produto-marca">${esc(p.marca)} ${nota(p)}</p>
          ${n?.nivel === "atencao" ? `<p class="nota-aviso">${icone.alerta}<span>${esc(n.motivo)}</span></p>` : ""}
          <dl class="produto-numeros">
            <div><dt>Comissão</dt><dd>${comissao}%</dd></div>
            <div><dt>Creators ativos</dt><dd>${p.serie[p.serie.length - 1]}</dd></div>
          </dl>
          <button class="botao botao-secundario botao-divulgar">Quero divulgar</button>
        </article>`;
      }).join("")}
    </div>` : ""}`;

  ligarPergunta(raiz);
  raiz.querySelectorAll<HTMLButtonElement>(".botao-divulgar").forEach((b) =>
    b.addEventListener("click", () => {
      b.disabled = true;
      b.innerHTML = `${icone.check} Pedido enviado à marca`;
    }),
  );
  raiz.querySelectorAll<HTMLButtonElement>(".botao-report").forEach((b) =>
    b.addEventListener("click", () => abrirModal(b.dataset.marca ?? "", b)),
  );
}

function ligarPergunta(raiz: HTMLElement): void {
  const card = raiz.querySelector<HTMLElement>("#pergunta");
  if (!card) return;
  const obrigado = card.querySelector<HTMLElement>(".obrigado")!;
  card.querySelectorAll<HTMLButtonElement>(".opcao").forEach((b) =>
    b.addEventListener("click", () => {
      card.querySelectorAll(".opcao").forEach((o) => o.classList.toggle("escolhida", o === b));
      obrigado.hidden = false;
      obrigado.innerHTML = `${icone.check}<span><strong>Obrigado.</strong> Depois que Operações confere, isso ajuda a nota da marca que outros creators veem.</span>`;
    }),
  );
}

function abrirModal(marca: string, origem: HTMLElement): void {
  const modal = document.getElementById("modal")!;
  modal.innerHTML = `
    <div class="modal-fundo" data-fechar></div>
    <div class="modal-caixa" role="dialog" aria-modal="true" aria-labelledby="modal-titulo">
      <h2 id="modal-titulo">Reportar ${esc(marca)}</h2>
      <p class="sutil">Conte o que aconteceu: falta de resposta, pedidos sem rastreio, informação falsa, qualquer coisa que você ou sua audiência perceberam.</p>
      <label for="report-texto" class="sr-only">O que aconteceu?</label>
      <textarea id="report-texto" rows="4" placeholder="O que aconteceu?" aria-describedby="report-erro"></textarea>
      <p class="campo-erro" id="report-erro" role="alert" hidden>Descreva o problema antes de enviar.</p>
      <p class="nota-privacidade">${icone.cadeado} Sua identidade não é compartilhada com a marca.</p>
      <div class="modal-botoes">
        <button class="botao botao-secundario" data-fechar>Cancelar</button>
        <button class="botao botao-primario" data-enviar>Enviar report</button>
      </div>
    </div>`;
  modal.hidden = false;
  const area = modal.querySelector<HTMLTextAreaElement>("textarea")!;
  area.focus();

  const fechar = () => {
    modal.hidden = true;
    modal.innerHTML = "";
    document.removeEventListener("keydown", esc_);
    origem.focus();
  };
  const esc_ = (e: KeyboardEvent) => e.key === "Escape" && fechar();
  document.addEventListener("keydown", esc_);
  modal.querySelectorAll("[data-fechar]").forEach((el) => el.addEventListener("click", fechar));
  const erro = modal.querySelector<HTMLElement>("#report-erro")!;
  area.addEventListener("input", () => {
    if (area.value.trim()) {
      erro.hidden = true;
      area.removeAttribute("aria-invalid");
    }
  });
  modal.querySelector("[data-enviar]")!.addEventListener("click", () => {
    if (!area.value.trim()) {
      erro.hidden = false;
      area.setAttribute("aria-invalid", "true");
      area.focus();
      return;
    }
    const caixa = modal.querySelector(".modal-caixa")!;
    caixa.innerHTML = `<div class="modal-ok">${icone.check}</div>
      <h2 id="modal-titulo">Report enviado</h2>
      <p class="sutil">Obrigado. A equipe de Operações vai olhar junto com outros sinais sobre ${esc(marca)}. Sua identidade não é compartilhada com a marca.</p>
      <div class="modal-botoes"><button class="botao botao-primario" data-fechar>Fechar</button></div>`;
    caixa.querySelector("[data-fechar]")!.addEventListener("click", fechar);
  });
}
