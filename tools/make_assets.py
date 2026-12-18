#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic)."""
import os, math
from PIL import Image, ImageDraw, ImageFont
ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ACCENT = "#a78bfa"; TITLE = "ARA 1404 · Constellation Guide"; SUB = "Star-map dome · seasonal finder"; HERO = "dome"
CARDS = [('VISIBLE NOW', '7'), ('BEST PICK', 'Canis Major'), ('LST (DEMO)', '4.0 h')]
def font(size, bold=False):
    p = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    return ImageFont.truetype(p, size) if os.path.exists(p) else ImageFont.load_default()
def hx(c): return tuple(int(c[i:i+2], 16) for i in (1, 3, 5))
def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (7, 11, 20)); d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        d.line([(0, y), (W, y)], fill=(7+8*y//H, 11+12*y//H, 20+22*y//H))
    d.ellipse([-180, -220, 420, 320], fill=hx(ACCENT)+(55,))
    d.ellipse([820, 420, 1360, 900], fill=hx(ACCENT)+(40,))
    d.rounded_rectangle([48, 36, 620, 92], 28, fill=(255,255,255,18), outline=(255,255,255,45))
    d.text((72, 50), TITLE, font=font(26, True), fill=(238,244,255))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i*72
        d.rounded_rectangle([x, 36, x+60, 92], 28, fill=hx(ACCENT) if i == 0 else (255,255,255,20))
        d.text((x+16, 52), lab, font=font(20, True), fill=(11,16,32) if i == 0 else (220,235,250))
    d.text((52, 118), SUB, font=font(30, True), fill=(240,248,255))
    d.rounded_rectangle([48, 180, 700, 690], 32, fill=(255,255,255,16), outline=(255,255,255,50), width=2)
    if HERO == "dome":
        for r in (250, 185, 120):
            d.arc([374-r, 640-r, 374+r, 640+r], 180, 360, fill=hx(ACCENT)+(200,), width=3)
        pts = [(150,520),(250,400),(374,330),(500,410),(600,520)]
        d.line(pts, fill=(255,255,255), width=3)
        for i,(x,y) in enumerate(pts):
            r = 9 + int(3*math.sin(t*6+i))
            d.ellipse([x-r,y-r,x+r,y+r], fill=hx(ACCENT) if i==2 else (255,255,255))
        d.line([(80,640),(668,640)], fill=hx(ACCENT), width=5)
        d.text((300,655), "N", font=font(24,True), fill=hx(ACCENT))
    elif HERO == "parade":
        d.line([(80,520),(668,520)], fill=hx(ACCENT), width=3)
        planets = [(130,470,26,(214,211,209)),(250,430,48,(253,230,138)),(390,455,38,(251,146,60)),(540,400,66,(253,186,116))]
        for i,(x,y,r,c) in enumerate(planets):
            yy = y - int(14*math.sin(t*6.28+i*1.3))
            d.ellipse([x-r,yy-r,x+r,yy+r], fill=c)
            if i == 3: d.ellipse([x-105,yy-24,x+105,yy+24], outline=hx(ACCENT), width=6)
        for i in range(26):
            x = 90 + (i*97) % 580; y = 230 + (i*61) % 180
            d.ellipse([x,y,x+4,y+4], fill=(255,255,255,190))
    elif HERO == "logbook":
        for i in range(7):
            y = 250 + i*58
            d.line([(100,y),(640,y)], fill=hx(ACCENT)+(120,), width=2)
            d.line([(100,y-18),(100+((i*137)%420)+80,y-18)], fill=(255,240,214,210), width=5)
        d.line([(140,220),(140,660)], fill=hx(ACCENT), width=4)
        cx, cy = 560, 300
        d.ellipse([cx-70,cy-70,cx+70,cy+70], outline=hx(ACCENT), width=6)
        pts = [(cx-40,cy+35),(cx-10,cy-30),(cx+22,cy+8),(cx+45,cy-42)]
        d.line(pts, fill=(255,255,255), width=3)
        for x,y in pts: d.ellipse([x-6,y-6,x+6,y+6], fill=(255,255,255))
    else:  # sensor
        d.rounded_rectangle([140,250,608,590], 18, outline=hx(ACCENT), width=5)
        for i in range(1,8): d.line([(140+i*58,250),(140+i*58,590)], fill=hx(ACCENT)+(70,), width=2)
        for i in range(1,5): d.line([(140,250+i*68),(608,250+i*68)], fill=hx(ACCENT)+(70,), width=2)
        r = 52 + int(10*math.sin(t*6.28))
        d.ellipse([374-r,420-r,374+r,420+r], fill=hx(ACCENT)+(220,))
        d.ellipse([374-r-34,420-r-34,374+r+34,420+r+34], outline=(255,255,255,200), width=3)
        for i in range(20):
            x = 110 + (i*113) % 540; y = 215 + (i*47) % 430
            d.ellipse([x,y,x+4,y+4], fill=(255,255,255,180))
    for i,(lab,val) in enumerate(CARDS):
        y = 180 + i*132
        d.rounded_rectangle([732,y,1152,y+112], 28, fill=(255,255,255,18), outline=(255,255,255,45))
        d.text((762,y+18), lab, font=font(19,True), fill=hx(ACCENT))
        d.text((762,y+48), val, font=font(36,True), fill=(255,255,255))
    d.rounded_rectangle([732,576,1152,690], 28, fill=hx(ACCENT))
    d.text((762,606), "127.0.0.1 · local", font=font(28,True), fill=(11,16,32))
    return img
def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(0.35).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i/11) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=140, loop=0)
    print("assets ok")
if __name__ == "__main__":
    main()
