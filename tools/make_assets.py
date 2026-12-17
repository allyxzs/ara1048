#!/usr/bin/env python3
"""Generate print.png and demo.gif (Pillow). Deterministic fictional demo data."""
from PIL import Image, ImageDraw
import pathlib
ROOT=pathlib.Path(__file__).resolve().parent.parent
ACCENT=(255, 138, 61); TITLE='ARA 1048 — Drinking Water Guardian'; KIND='bars'; LABELS=['Reservoir', 'Well', 'River']; VALUES=[27, 31.8, 54.8]; UNIT='/100'
BG=(7,12,18); CARD=(16,26,36); TEXT=(235,245,248); MUT=(150,170,180)
def frame(p=1.0):
    im=Image.new("RGB",(1200,675),BG); d=ImageDraw.Draw(im,"RGBA")
    for i in range(675): d.line([(0,i),(1200,i)],fill=(7+i//90,12+i//70,18+i//55))
    d.rounded_rectangle([48,40,1152,635],28,fill=CARD+(235,),outline=ACCENT+(160,),width=2)
    d.ellipse([84,72,132,120],fill=ACCENT); d.text((150,78),TITLE,fill=TEXT)
    d.text((150,104),"ARA  •  local & private  •  EN / PT / ES",fill=MUT)
    d.rounded_rectangle([900,72,1108,116],22,outline=ACCENT,width=2); d.text((940,86),"127.0.0.1",fill=ACCENT)
    mx=max(VALUES) or 1
    if KIND=="curve":
        pts=[]
        for i,v in enumerate(VALUES):
            x=120+i*(960/max(1,len(VALUES)-1)); y=520-(v/mx)*330*p; pts.append((x,y))
        d.line([(110,520),(1090,520)],fill=MUT,width=2)
        if len(pts)>1: d.line(pts,fill=ACCENT,width=6,joint="curve")
        for (x,y),lab,v in zip(pts,LABELS,VALUES):
            d.ellipse([x-9,y-9,x+9,y+9],fill=ACCENT); d.text((x-24,545),lab,fill=MUT); d.text((x-20,y-34),f"{v:g}",fill=TEXT)
    elif KIND=="flow":
        for i,(lab,v) in enumerate(zip(LABELS,VALUES)):
            y=185+i*72; d.text((100,y),lab,fill=TEXT)
            d.rounded_rectangle([300,y,1080,y+34],17,fill=(30,45,58))
            d.rounded_rectangle([300,y,300+780*(v/mx)*p,y+34],17,fill=ACCENT)
            d.text((1010,y-24),f"{v:g} {UNIT}",fill=MUT)
    else:
        for i,(lab,v) in enumerate(zip(LABELS,VALUES)):
            x=130+i*330; h=320*(v/mx)*p
            d.rounded_rectangle([x,520-h,x+190,520],18,fill=ACCENT)
            d.ellipse([x+65,150,x+125,210],fill=(255,90,80) if v>=60 else (255,190,60) if v>=30 else (70,220,140))
            d.text((x,545),lab,fill=TEXT); d.text((x+55,485-h),f"{v:g} {UNIT}",fill=TEXT)
    return im
if __name__=="__main__":
    a=ROOT/"assets"; a.mkdir(exist_ok=True)
    frame(1.0).save(a/"print.png")
    frames=[frame(0.15+0.85*i/7) for i in range(8)]
    frames[0].save(a/"demo.gif",save_all=True,append_images=frames[1:],duration=180,loop=0)
    print("assets ok")
