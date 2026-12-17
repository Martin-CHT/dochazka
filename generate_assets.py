from PIL import Image,ImageDraw,ImageFont
from pathlib import Path
import struct
p=Path('.')
# blue rounded square, calendar, orange check mark (large enough at 16 px)
im=Image.new('RGBA',(512,512));d=ImageDraw.Draw(im);d.rounded_rectangle((24,24,488,488),radius=100,fill='#003da5');d.rounded_rectangle((111,150,401,391),radius=40,fill='#f3f5f8');d.rectangle((111,219,401,243),fill='#003da5');d.rounded_rectangle((164,111,194,182),radius=15,fill='#f3f5f8');d.rounded_rectangle((318,111,348,182),radius=15,fill='#f3f5f8');d.line((181,307,235,352,335,265),fill='#ff5f00',width=37,joint='curve');
for name,size in [('logo.png',512),('icon-512.png',512),('icon-192.png',192)]:im.resize((size,size),Image.Resampling.LANCZOS).save(p/name)
im.save('logo.ico',sizes=[(16,16),(24,24),(32,32),(48,48),(64,64),(128,128),(256,256)])
for name,bg in [('ikona-prace.ico','#003da5'),('ikona-volno.ico','#626d7a')]:
 a=Image.new('RGBA',(128,128));dr=ImageDraw.Draw(a);dr.rounded_rectangle((5,5,123,123),radius=26,fill=bg);dr.ellipse((26,26,102,102),outline='white',width=8);dr.line((64,42,64,65,84,76),fill='white',width=9,joint='curve');a.save(name,sizes=[(16,16),(24,24),(32,32),(48,48)])
fontpath='/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf'
labels=[f'{i}m' for i in range(60)]+[f'{i}h' for i in range(1,25)]
# Raw 32px DIB, BGRA bottom up, AND mask 4 bytes per row.
res=[]
for i,t in enumerate(labels):
 a=Image.new('RGBA',(128,128));dr=ImageDraw.Draw(a);dr.rounded_rectangle((3,3,125,125),radius=25,fill='#003da5' if i>=60 else '#a7420b');font=ImageFont.truetype(fontpath,57 if len(t)==2 else 46);box=dr.textbbox((0,0),t,font=font);dr.text(((128-(box[2]-box[0]))/2-box[0],(128-(box[3]-box[1]))/2-box[1]),t,font=font,fill='white');a=a.resize((32,32),Image.Resampling.LANCZOS);dib=struct.pack('<IiiHHIIiiII',40,32,64,1,32,0,4096,0,0,0,0)+a.transpose(Image.Transpose.FLIP_TOP_BOTTOM).tobytes('raw','BGRA')+bytes(128);assert len(dib)==4264;res.append(dib)
(p/'tray-atlas.bin').write_bytes(b''.join(res))
(p/'android/app/src/main/res/drawable-nodpi').mkdir(parents=True,exist_ok=True)
(p/'android/app/src/main/assets').mkdir(parents=True,exist_ok=True)
(p/'android/app/src/main/res/drawable-nodpi/ic_app.png').write_bytes((p/'logo.png').read_bytes())
