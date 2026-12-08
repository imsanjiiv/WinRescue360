from pathlib import Path
import io
import cairosvg
from PIL import Image, ImageDraw
root=Path(__file__).resolve().parent
# Original 48px artwork, rendered at 4x then downsampled for smooth edges.
icons=[('2563eb','173caa','<path d="M10 32a14 14 0 1 1 28 0Z" fill="#fff" opacity=".22"/><path d="M11 31a13 13 0 0 1 26 0"/><path d="M15 23l2 2m7-8v3m9 3-2 2M24 31l7-10"/><circle cx="24" cy="31" r="3" fill="white" stroke="none"/>'),('0891b2','075985','<path d="M8 18a25 25 0 0 1 32 0M13 24a17 17 0 0 1 22 0M19 30a8 8 0 0 1 10 0"/><circle cx="24" cy="36" r="2.8" fill="white" stroke="none"/>'),('8b5cf6','5b21b6','<rect x="10" y="17" width="28" height="18" rx="4" fill="white" opacity=".95" stroke="none"/><path d="M16 17V9h16v8"/><path d="M16 29h16v11H16z" fill="#ddd6fe" stroke="#fff"/><path d="M20 34h8" stroke="#6d28d9"/><circle cx="33" cy="23" r="1.6" fill="#6d28d9" stroke="none"/>'),('14b8a6','0f766e','<path d="M10 20V12h28v23H24"/><path d="M10 28a13 13 0 0 1 13 13M10 34a7 7 0 0 1 7 7"/><circle cx="10" cy="41" r="1.8" fill="white" stroke="none"/><path d="M26 29l5-5-5-5"/>'),('f59e0b','b45309','<path d="M21 10a3.4 3.4 0 0 1 6 0l13 23a3 3 0 0 1-3 5H11a3 3 0 0 1-3-5Z" fill="#fff" opacity=".24"/><path d="M24 10 39 37H9Z"/><path d="M24 19v8"/><circle cx="24" cy="32" r="1.5" fill="white" stroke="none"/>'),('22c55e','15803d','<rect x="13" y="10" width="22" height="29" rx="4" fill="#fff" opacity=".2"/><path d="M18 11h-2a3 3 0 0 0-3 3v22a3 3 0 0 0 3 3h16a3 3 0 0 0 3-3V14a3 3 0 0 0-3-3h-2"/><rect x="18" y="8" width="12" height="7" rx="2" fill="white" stroke="none"/><path d="m18 26 4 4 9-10"/>'),('6366f1','3730a3','<path d="M36 20a13 13 0 0 0-23-5l-3 5m0-8v8h8M12 28a13 13 0 0 0 23 5l3-5m0 8v-8h-8"/><path d="M20 24a6 6 0 0 1 8 0" stroke-width="2"/><circle cx="24" cy="28" r="1.5" fill="white" stroke="none"/>'),('ec4899','9d174d','<path d="M24 8c5 4 9 5 15 6v10c0 9-6 14-15 18-9-4-15-9-15-18V14c6-1 10-2 15-6Z" fill="#fff" opacity=".22"/><path d="M24 8c5 4 9 5 15 6v10c0 9-6 14-15 18-9-4-15-9-15-18V14c6-1 10-2 15-6Z"/><path d="m17 25 5 5 10-12"/>'),('10b981','065f46','<path d="M10 21a15 15 0 1 1 4 13M10 11v10h10"/><circle cx="25" cy="24" r="9" fill="#fff" opacity=".2" stroke="none"/><path d="M25 16v9l6 3"/>')]
preview=Image.new('RGB',(540,3*100),'#f2f6fc')
for i,(a,b,g) in enumerate(icons):
 # Transparent canvas; use colored strokes and pale interior accents only.
 g=g.replace('stroke="#fff"',f'stroke="#{a}"').replace('fill="white"',f'fill="#{a}"').replace('fill="#fff"',f'fill="#{a}"').replace('fill="#ddd6fe"','fill="#ede9fe"').replace('stroke="#6d28d9"','stroke="#6d28d9"')
 # Printer body must be light so its colored details remain visible.
 if i==2: g=g.replace(f'fill="#{a}" opacity=".95"', 'fill="#ddd6fe" stroke="#7c3aed"').replace('stroke="#7c3aed" stroke="none"','stroke="#7c3aed"')
 s=f'<svg xmlns="http://www.w3.org/2000/svg" width="48" height="48" viewBox="0 0 48 48"><g fill="none" stroke="#{a}" stroke-width="2.9" stroke-linecap="round" stroke-linejoin="round">{g}</g></svg>' 
 (root/f'{i}.svg').write_text(s)
 im=Image.open(io.BytesIO(cairosvg.svg2png(bytestring=s.encode(),output_width=192,output_height=192))).convert('RGBA').resize((48,48),Image.Resampling.LANCZOS)
 im.save(root/f'{i}.png')
 x=(i%3)*180+66;y=(i//3)*100+26;preview.paste(im,(x,y),im)
preview.save(root/'preview.png')
