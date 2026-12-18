#!/usr/bin/env python3
"""Generate assets/print.png and assets/demo.gif (PIL, deterministic)."""
import math, os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ACC = (251, 146, 60)
BG, PANEL, LINE, TXT, MUT = (11,15,23), (22,32,47), (38,52,76), (232,237,245), (159,176,199)
TITLE = 'Food Safety Temperature Log'
SUB = 'Cooking and storage temperatures with the danger zone made impossible to miss.'
STATS = [('Compliance %', 62.5), ('Readings', 8), ('Compliant', 5), ('Danger zone', 2)]
N = 1956

def font(size, bold=False):
    name = "DejaVuSans-Bold.ttf" if bold else "DejaVuSans.ttf"
    for base in ("/usr/share/fonts/truetype/dejavu/", "/usr/share/fonts/"):
        p = base + name
        if os.path.exists(p):
            return ImageFont.truetype(p, size)
    return ImageFont.load_default()

def motif(d, cx, cy, s, phase=0.0):
    x = cx-260*s
    d.rounded_rectangle([x, cy-150*s, x+64*s, cy+110*s], radius=32*s, outline=ACC, width=max(3,int(6*s)))
    bands = [((56,189,248),0.82,1.0),((250,204,21),0.55,0.82),((239,68,68),0.25,0.55),((251,146,60),0.0,0.25)]
    for col, a, b in bands:
        d.rectangle([x+7*s, cy+(-143+253*a)*s, x+57*s, cy+(-143+253*b)*s], fill=col)
    d.ellipse([x-6*s, cy+96*s, x+70*s, cy+172*s], fill=ACC)
    for i, (lab, val) in enumerate((("COOK >=74",76),("HOT >=60",65),("DANGER 5-60",57),("COLD <=5",3),("FREEZE -18",-20))):
        y = cy + (-138 + i*58)*s
        d.line([x+84*s, y+14*s, x+130*s, y+14*s], fill=MUT, width=3)
        d.text((x+142*s, y), f"{lab}   {val}C", font=font(int(24*s), True), fill=TXT if i != 2 else (239,68,68))

def frame(wpx, hpx, phase=0.0, full=True):
    img = Image.new("RGB", (wpx, hpx), BG)
    d = ImageDraw.Draw(img)
    for i in range(160):
        d.line([(wpx-i*3, 0), (wpx, i*2)], fill=tuple(int(BG[c]+(ACC[c]-BG[c])*0.10*(1-i/160)) for c in range(3)))
    d.text((48, 40), f"ara{N}", font=font(30, True), fill=ACC)
    d.text((48, 82), TITLE, font=font(42 if full else 32, True), fill=TXT)
    d.text((48, 140 if full else 128), SUB[:76], font=font(20), fill=MUT)
    for i, lab in enumerate(("EN", "PT", "ES")):
        x = wpx-250+i*66
        d.rounded_rectangle([x, 44, x+56, 84], radius=20, fill=ACC if i == 0 else PANEL, outline=LINE)
        d.text((x+14, 54), lab, font=font(19, True), fill=BG if i == 0 else MUT)
    motif(d, wpx//2, int(hpx*0.52), 1.4 if full else 1.0, phase)
    dx = 48 + int((phase*110) % max(1,(wpx-120)))
    d.ellipse([dx, hpx-34, dx+18, hpx-16], fill=ACC)
    if full:
        cw = (wpx-96-3*16)//4
        for i, (lab, val) in enumerate(STATS[:4]):
            x = 48+i*(cw+16); y = hpx-168
            d.rounded_rectangle([x, y, x+cw, y+118], radius=18, fill=PANEL, outline=LINE, width=2)
            d.text((x+20, y+18), str(val), font=font(36, True), fill=ACC)
            d.text((x+20, y+72), lab.upper()[:26], font=font(15, True), fill=MUT)
    return img

def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(1280, 800).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(800, 500, phase=i*0.45, full=False) for i in range(14)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=110, loop=0)
    print("assets ok")

if __name__ == "__main__":
    main()
