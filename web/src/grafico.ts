// Gráfico de linhas em SVG desenhado à mão, com crosshair e tooltip.
import { esc } from "./util.js";

export interface Serie {
  nome: string;
  valores: number[];
  cor: string;
  destaque?: boolean;
  tracejado?: boolean;
}

export function graficoLinhas(container: HTMLElement, rotulosX: string[], series: Serie[]): void {
  // largura do viewBox = largura real do container, para o texto não encolher junto com o SVG
  const L = Math.max(360, Math.round(container.clientWidth || 640)), A = 236;
  const m = { topo: 16, dir: 132, base: 30, esq: 36 };
  const w = L - m.esq - m.dir, h = A - m.topo - m.base;

  const todos = series.flatMap((s) => s.valores);
  const maxY = Math.ceil((Math.max(...todos) + 3) / 20) * 20; // múltiplo de 20: marcas inteiras
  const minY = 0;
  const x = (i: number) => m.esq + (w * i) / (rotulosX.length - 1);
  const y = (v: number) => m.topo + h - ((v - minY) / (maxY - minY)) * h;

  const passos = 4;
  let grade = "";
  for (let k = 0; k <= passos; k++) {
    const v = minY + ((maxY - minY) * k) / passos;
    grade += `<line class="g-grade" x1="${m.esq}" x2="${m.esq + w}" y1="${y(v)}" y2="${y(v)}"/>
      <text class="g-eixo" x="${m.esq - 8}" y="${y(v) + 4}" text-anchor="end">${v}</text>`;
  }
  const eixoX = rotulosX
    .map((r, i) => `<text class="g-eixo" x="${x(i)}" y="${A - 8}" text-anchor="middle">${esc(r)}</text>`)
    .join("");

  // Desenha o destaque por último, para ficar por cima.
  const ordem = [...series].sort((a, b) => Number(!!a.destaque) - Number(!!b.destaque));
  const linhas = ordem
    .map((s) => {
      const d = s.valores.map((v, i) => `${i ? "L" : "M"}${x(i).toFixed(1)},${y(v).toFixed(1)}`).join(" ");
      const ultimo = s.valores.length - 1;
      return `<path d="${d}" fill="none" stroke="${s.cor}" stroke-width="${s.destaque ? 3 : 2}"
          stroke-linejoin="round" stroke-linecap="round" ${s.tracejado ? 'stroke-dasharray="5 4"' : ""}/>
        <circle cx="${x(ultimo)}" cy="${y(s.valores[ultimo])}" r="${s.destaque ? 5 : 4}" fill="${s.cor}" stroke="#fff" stroke-width="2"/>`;
    })
    .join("");

  // Rótulos diretos no fim de cada linha, afastados para não colidir.
  const ult = rotulosX.length - 1;
  const rot = series.map((s) => ({ s, yy: y(s.valores[ult]) })).sort((a, b) => a.yy - b.yy);
  for (let i = 1; i < rot.length; i++) if (rot[i].yy - rot[i - 1].yy < 30) rot[i].yy = rot[i - 1].yy + 30;
  const rotulos = rot
    .map(({ s, yy }) => `<text class="g-rotulo ${s.destaque ? "forte" : ""}" x="${x(ult) + 12}" y="${yy - 2}">${esc(s.nome)}</text>
      <text class="g-rotulo-valor" x="${x(ult) + 12}" y="${yy + 13}">${s.valores[ult]} creators</text>`)
    .join("");

  container.innerHTML = `<div class="grafico">
    <svg viewBox="0 0 ${L} ${A}" role="img" aria-label="Creators ativos por semana: ${esc(series.map((s) => `${s.nome} de ${s.valores[0]} para ${s.valores[s.valores.length - 1]}`).join("; "))}">
      ${grade}${eixoX}${linhas}${rotulos}
      <line class="g-cruz" x1="0" x2="0" y1="${m.topo}" y2="${m.topo + h}" visibility="hidden"/>
      <rect class="g-alvo" x="${m.esq - 10}" y="${m.topo}" width="${w + 20}" height="${h}" fill="transparent"/>
    </svg>
    <div class="g-dica" hidden></div>
  </div>`;

  const svg = container.querySelector("svg")!;
  const cruz = svg.querySelector<SVGLineElement>(".g-cruz")!;
  const dica = container.querySelector<HTMLDivElement>(".g-dica")!;
  const alvo = svg.querySelector<SVGRectElement>(".g-alvo")!;

  const mover = (ev: PointerEvent) => {
    const r = svg.getBoundingClientRect();
    const px = ((ev.clientX - r.left) / r.width) * L;
    const i = Math.max(0, Math.min(ult, Math.round(((px - m.esq) / w) * ult)));
    cruz.setAttribute("x1", String(x(i)));
    cruz.setAttribute("x2", String(x(i)));
    cruz.setAttribute("visibility", "visible");
    dica.hidden = false;
    dica.innerHTML = `<strong>Semana de ${esc(rotulosX[i])}</strong>` +
      series.map((s) => `<div><i style="background:${s.cor}"></i>${esc(s.nome)}<b>${s.valores[i]}</b></div>`).join("");
    const esquerda = (x(i) / L) * r.width;
    dica.style.left = `${Math.min(esquerda + 12, r.width - 200)}px`;
    dica.style.top = `${(m.topo / A) * r.height}px`;
  };
  alvo.addEventListener("pointermove", mover);
  alvo.addEventListener("pointerleave", () => {
    cruz.setAttribute("visibility", "hidden");
    dica.hidden = true;
  });
}
