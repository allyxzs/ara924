#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) do ARA 924 com PIL.

A cena é a bancada de laboratório clínico: gradiente de tubos de ensaio
(um por estudo fictício, nível = risco no grupo intervenção) e prontuário
em prancheta com o forest plot. Os valores são calculados aqui a partir de
exemplo/estudos.csv (mesma matemática do núcleo Go), nada é inventado na arte.
O GIF anima as bolhas subindo nos tubos e o losango combinado se formando.
"""
import csv
import math
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
W, H = 820, 460

SERIF = "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf"
MONO = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"
MONO_B = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono-Bold.ttf"


def fonte(caminho, tamanho):
    return ImageFont.truetype(caminho, tamanho)


def ler_estudos():
    estudos = []
    with open(os.path.join(RAIZ, "exemplo", "estudos.csv"), encoding="utf-8") as f:
        linhas = [l for l in f if not l.startswith("#")]
    for reg in csv.DictReader(linhas):
        estudos.append({
            "nome": reg["nome"], "estrato": reg["estrato"],
            "a": int(reg["eventos_trat"]), "n1": int(reg["total_trat"]),
            "c": int(reg["eventos_ctrl"]), "n0": int(reg["total_ctrl"]),
        })
    for e in estudos:
        e["risco"] = e["a"] / e["n1"]
        e["logrr"] = math.log((e["a"] / e["n1"]) / (e["c"] / e["n0"]))
        e["se"] = math.sqrt(1 / e["a"] - 1 / e["n1"] + 1 / e["c"] - 1 / e["n0"])
        e["rr"] = math.exp(e["logrr"])
        e["inf"] = math.exp(e["logrr"] - 1.96 * e["se"])
        e["sup"] = math.exp(e["logrr"] + 1.96 * e["se"])
    # DerSimonian-Laird
    ws = [1 / e["se"] ** 2 for e in estudos]
    sw, media = sum(ws), sum(w * e["logrr"] for w, e in zip(ws, estudos)) / sum(ws)
    q = sum(w * (e["logrr"] - media) ** 2 for w, e in zip(ws, estudos))
    gl = len(estudos) - 1
    tau2 = max(0.0, (q - gl) / (sw - sum(w * w for w in ws) / sw))
    i2 = max(0.0, (q - gl) / q * 100) if q else 0.0
    wa = [1 / (e["se"] ** 2 + tau2) for e in estudos]
    comb = sum(w * e["logrr"] for w, e in zip(wa, estudos)) / sum(wa)
    se_c = math.sqrt(1 / sum(wa))
    resumo = {
        "rr": math.exp(comb), "inf": math.exp(comb - 1.96 * se_c),
        "sup": math.exp(comb + 1.96 * se_c), "q": q, "i2": i2, "tau2": tau2,
    }
    return estudos, resumo


def cena(estudos, resumo, quadro=0, total_quadros=12):
    img = Image.new("RGB", (W, H), (185, 205, 196))
    d = ImageDraw.Draw(img, "RGBA")
    # parede e bancada
    for y in range(0, 330, 4):
        tom = int(185 - y * 0.12)
        d.rectangle([0, y, W, y + 4], fill=(tom - 20, tom + 8, tom))
    d.rectangle([0, 330, W, H], fill=(73, 101, 90))
    d.rectangle([0, 330, W, 342], fill=(52, 76, 67))
    d.text((26, 18), "ARA 924 — Saúde de Precisão", font=fonte(SERIF, 27), fill=(23, 63, 58))
    d.text((27, 52), "bancada de laboratório clínico · metanálise 100% local",
           font=fonte(MONO, 13), fill=(44, 74, 67))
    # carimbo de honestidade
    d.rounded_rectangle([26, 76, 452, 104], 4, outline=(140, 47, 34), width=3,
                        fill=(255, 250, 235, 200))
    d.text((36, 83), "ESTUDOS FICTÍCIOS — SEM DIAGNÓSTICO NEM RECOMENDAÇÃO",
           font=fonte(MONO_B, 12), fill=(140, 47, 34))

    # gradiente de tubos (esquerda)
    d.rounded_rectangle([26, 122, 452, 356], 8, fill=(232, 226, 205), outline=(138, 125, 85), width=2)
    for i, e in enumerate(estudos):
        cx = 68 + i * 68
        topo, fundo, meia = 152, 316, 19
        cor = (201, 143, 46) if e["estrato"] == "marcador-" else (29, 154, 138)
        nivel = fundo - max(18, min(140, e["risco"] * 560))
        # líquido com ondulação animada
        onda = 3 * math.sin(quadro / total_quadros * 2 * math.pi + i)
        d.rounded_rectangle([cx - meia + 3, nivel + onda, cx + meia - 3, fundo - 3],
                            14, fill=cor + (215,))
        # bolhas subindo (animação do GIF)
        for b in range(3):
            prog = ((quadro * 14 + i * 37 + b * 53) % 110) / 110
            by = fundo - 8 - prog * (fundo - nivel - 14)
            bx = cx - 8 + ((i * 13 + b * 17) % 16)
            if by > nivel + 6:
                d.ellipse([bx - 3, by - 3, bx + 3, by + 3], outline=(255, 255, 255, 190), width=1)
        # vidro e marcas
        d.rounded_rectangle([cx - meia, topo, cx + meia, fundo], 16,
                            outline=(109, 138, 128), width=3)
        d.rectangle([cx - meia, topo - 4, cx + meia, topo + 8], fill=(232, 226, 205))
        for m in range(1, 6):
            y = topo + m * 26
            d.line([cx + 6, y, cx + meia - 3, y], fill=(23, 63, 58, 120), width=1)
        d.text((cx, fundo + 8), e["nome"], font=fonte(MONO, 11), fill=(23, 63, 58), anchor="ma")
        d.text((cx, 132), e["estrato"], font=fonte(MONO, 10), fill=(91, 106, 99), anchor="ma")
    # madeira do gradiente
    for x in range(26, 452, 46):
        d.rectangle([x, 344, x + 44, 356], fill=(123, 90, 56) if (x // 46) % 2 else (109, 79, 48))

    # prontuário em prancheta (direita) com forest plot
    d.rounded_rectangle([478, 92, 794, 420], 10, fill=(138, 106, 68))
    d.rounded_rectangle([566, 84, 706, 108], 6, fill=(160, 168, 164), outline=(108, 116, 113), width=1)
    d.rectangle([490, 112, 782, 408], fill=(253, 251, 242))
    for y in range(140, 408, 27):
        d.line([490, y, 782, y], fill=(227, 236, 217), width=1)
    d.text((504, 120), "Prontuário — forest plot", font=fonte(SERIF, 16), fill=(23, 63, 58))

    ex0, ex1 = 592, 716  # eixo log 0,25..4

    def x(rr):
        v = (math.log(rr) - math.log(0.25)) / (math.log(4) - math.log(0.25))
        return ex0 + max(0, min(1, v)) * (ex1 - ex0)

    for rr in (0.25, 0.5, 1, 2, 4):
        cor = (140, 47, 34) if rr == 1 else (216, 210, 189)
        d.line([x(rr), 150, x(rr), 340], fill=cor, width=2 if rr == 1 else 1)
        d.text((x(rr), 344), f"{rr:g}", font=fonte(MONO, 10), fill=(67, 81, 77), anchor="ma")
    # estudos aparecem progressivamente no GIF
    visiveis = min(len(estudos), 1 + quadro * len(estudos) // max(1, total_quadros - 3)) \
        if quadro < total_quadros - 1 else len(estudos)
    for i, e in enumerate(estudos[:visiveis]):
        cy = 164 + i * 28
        cor = (176, 125, 43) if e["estrato"] == "marcador-" else (29, 122, 111)
        d.text((504, cy - 6), e["nome"], font=fonte(MONO, 11), fill=(23, 63, 58))
        d.line([x(e["inf"]), cy, x(e["sup"]), cy], fill=cor, width=3)
        d.rectangle([x(e["rr"]) - 5, cy - 5, x(e["rr"]) + 5, cy + 5], fill=cor)
        d.text((724, cy - 6), f"{e['rr']:.2f}", font=fonte(MONO, 11), fill=(23, 63, 58))
    cy = 164 + len(estudos) * 28 + 4
    if quadro >= total_quadros - 3:
        d.text((504, cy - 7), "Combinado", font=fonte(MONO_B, 11), fill=(23, 63, 58))
        d.polygon([(x(resumo["inf"]), cy), (x(resumo["rr"]), cy - 9),
                   (x(resumo["sup"]), cy), (x(resumo["rr"]), cy + 9)], fill=(23, 63, 58))
        d.text((724, cy - 7), f"{resumo['rr']:.2f}", font=fonte(MONO_B, 11), fill=(23, 63, 58))
    d.text((504, 378),
           f"RR combinado {resumo['rr']:.2f} ({resumo['inf']:.2f}–{resumo['sup']:.2f}) · I²={resumo['i2']:.1f}%",
           font=fonte(MONO_B, 11), fill=(15, 74, 67))
    d.text((26, 428), "127.0.0.1:9240 · nada sai da máquina · dados sintéticos rotulados",
           font=fonte(MONO, 12), fill=(230, 240, 235))
    return img


def main():
    estudos, resumo = ler_estudos()
    os.makedirs(os.path.join(RAIZ, "assets"), exist_ok=True)
    cena(estudos, resumo, quadro=11).save(os.path.join(RAIZ, "assets", "print.png"))
    quadros = [cena(estudos, resumo, quadro=q) for q in range(12)]
    quadros[0].save(os.path.join(RAIZ, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=260, loop=0)
    print(f"print.png e demo.gif (12 quadros) gerados · RR combinado {resumo['rr']:.2f} "
          f"({resumo['inf']:.2f}–{resumo['sup']:.2f}) · I²={resumo['i2']:.1f}%")


if __name__ == "__main__":
    main()
