# 產生圖示：黑膠唱片。輸出 app/web/icon.png 與 tools/icon256.png。
import os
from PIL import Image, ImageDraw
S = 1024
im = Image.new('RGBA', (S, S)); d = ImageDraw.Draw(im)
def c(r, f): d.ellipse([S/2-r, S/2-r, S/2+r, S/2+r], fill=f)
c(500, '#1d1a20')
for r in range(470, 250, -36):
    c(r, '#332e37'); c(r-8, '#1d1a20')
c(230, '#ff7d95'); d.pieslice([S/2-230, S/2-230, S/2+230, S/2+230], 20, 200, fill='#c42a4b'); c(42, '#1d1a20')
root = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
im.resize((64, 64), Image.LANCZOS).save(os.path.join(root, 'app', 'web', 'icon.png'))
im.resize((256, 256), Image.LANCZOS).save(os.path.join(root, 'tools', 'icon256.png'))
