#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) com PIL.

Cena: esteira de bagagem de aeroporto — malas coloridas com etiquetas
de destino (importar/já existe/duplicado/rejeitar), painel de chegadas.
O GIF faz as malas andarem na cinta. Dados reais da demo.
"""
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(__file__), "..")
L, A = 820, 460
MALAS = [
    ("Ana Ribeiro", "importar", (46, 125, 107)),
    ("Bruno Sales", "importar", (46, 125, 107)),
    ("Clara Nunes", "já existe", (58, 110, 165)),
    ("Ana (cópia)", "duplicado", (201, 147, 43)),
    ("Diego Prado", "rejeitar", (181, 83, 60)),
    ("Gabi Souza", "importar", (46, 125, 107)),
]


def fonte(tamanho, negrito=False):
    nomes = ["DejaVuSans-Bold.ttf" if negrito else "DejaVuSans.ttf",
             "DejaVuSerif-Bold.ttf" if negrito else "DejaVuSerif.ttf"]
    for nome in nomes:
        caminho = "/usr/share/fonts/truetype/dejavu/" + nome
        if os.path.exists(caminho):
            return ImageFont.truetype(caminho, tamanho)
    return ImageFont.load_default()


def mala(dr, x, y, nome, etiqueta, cor):
    dr.arc([x + 42, y - 26, x + 108, y + 22], 180, 360, fill=(55, 71, 79), width=8)
    dr.rounded_rectangle([x, y, x + 150, y + 104], 14, fill=cor,
                         outline=(0, 0, 0), width=2)
    for dx in (26, 75, 124):
        dr.line([(x + dx, y + 6), (x + dx, y + 98)], fill=(0, 0, 0), width=2)
    dr.rounded_rectangle([x, y, x + 150, y + 104], 14, outline=(38, 50, 56), width=3)
    dr.text((x + 12, y + 14), nome, font=fonte(15, True), fill=(255, 255, 255))
    # etiqueta pendurada
    dr.line([(x + 128, y + 10), (x + 110, y + 30)], fill=(255, 253, 244), width=2)
    dr.rounded_rectangle([x + 54, y + 30, x + 142, y + 56], 4,
                         fill=(255, 253, 244), outline=(138, 122, 99), width=2)
    dr.text((x + 62, y + 35), etiqueta, font=fonte(13, True), fill=(55, 71, 79))


def cena(deslocamento):
    img = Image.new("RGB", (L, A), (223, 233, 238))
    dr = ImageDraw.Draw(img)
    dr.rectangle([0, 368, L, A], fill=(185, 198, 205))
    # painel de chegadas
    dr.rounded_rectangle([150, 96, 670, 146], 10, fill=(20, 32, 42))
    dr.text((172, 108), "CHEGADAS · contatos-crm", font=fonte(21, True),
            fill=(255, 213, 79))
    dr.text((172, 132 - 4), "", font=fonte(12), fill=(255, 213, 79))
    # esteira oval
    dr.rounded_rectangle([30, 196, 790, 368], 70, fill=(69, 90, 100))
    dr.rounded_rectangle([52, 214, 768, 330], 56, fill=(38, 50, 56))
    for x in range(70, 760, 46):  # sulcos da cinta andando
        xx = 52 + ((x - 52 + deslocamento) % 716)
        dr.line([(xx, 222), (xx, 322)], fill=(46, 61, 69), width=14)
    # malas na cinta (recortadas pela esteira via desenho em ordem)
    for i, (nome, etiqueta, cor) in enumerate(MALAS):
        x = ((i * 176 + deslocamento) % 1056) - 120
        if -60 < x < 640:
            mala(dr, x, 232, nome, etiqueta, cor)
    # rodízios
    for x in range(90, 780, 96):
        dr.ellipse([x, 336, x + 26, 362], fill=(144, 164, 174),
                   outline=(69, 90, 100), width=3)
    # título e placar
    dr.text((26, 20), "ARA 652 — Importador Universal", font=fonte(30, True),
            fill=(23, 58, 77))
    dr.text((26, 58), "lote de 8: 3 importar · 2 ignorar · 3 rejeitar com motivo",
            font=fonte(17), fill=(61, 90, 107))
    dr.text((26, 424), "simulação local · 127.0.0.1:6520 · rodar de novo importa zero",
            font=fonte(15), fill=(55, 71, 79))
    return img


def main():
    os.makedirs(os.path.join(RAIZ, "assets"), exist_ok=True)
    cena(0).save(os.path.join(RAIZ, "assets", "print.png"))
    quadros = [cena(int(160 * (i / 11))) for i in range(12)]
    quadros[0].save(os.path.join(RAIZ, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=140, loop=0)
    print("print.png e demo.gif gerados (820x460, 12 quadros)")


if __name__ == "__main__":
    main()
