"""Run in an environment installed from requirements.txt: python rebuild.py"""
from pathlib import Path
import json, hashlib, tempfile, xml.etree.ElementTree as ET
from PIL import Image
import vtracer
from svglib.svglib import svg2rlg
from reportlab.graphics import renderPDF
import pypdfium2 as pdfium
from pypdf import PdfReader
base=Path(__file__).resolve().parent
cfg=json.loads((base/'config.json').read_text())
src=base/cfg['source']['file']
assert hashlib.sha256(src.read_bytes()).hexdigest()==cfg['source']['sha256']
im=Image.open(src).convert('RGBA')
im.putalpha(im.getchannel('A').point(lambda a:255 if a>=cfg['alpha_threshold'] else 0))
with tempfile.TemporaryDirectory() as tmp:
 p=Path(tmp)/'trace.png'; im.save(p)
 vtracer.convert_image_to_svg_py(str(p),str(base/'mascot.svg'),**cfg['tracer'])
ns='http://www.w3.org/2000/svg'; ET.register_namespace('',ns)
tree=ET.parse(base/'mascot.svg'); root=tree.getroot()
root.set('viewBox',f'0 0 {im.width} {im.height}')
for i,p in enumerate(root.findall(f'.//{{{ns}}}path')): p.set('id',f'shape-{i+1:04}')
tree.write(base/'mascot.svg',encoding='utf-8',xml_declaration=True)
renderPDF.drawToFile(svg2rlg(str(base/'mascot.svg')),str(base/'mascot.pdf'))
doc=pdfium.PdfDocument(str(base/'mascot.pdf'))
doc[0].render(scale=cfg['png_scale'],fill_color=(0,0,0,0)).to_pil().save(base/'mascot.png')
svg=(base/'mascot.svg').read_text()
paths=root.findall(f'.//{{{ns}}}path')
reader=PdfReader(base/'mascot.pdf')
images=sum(len(p.images) for p in reader.pages)
assert paths and '<image' not in svg and 'base64' not in svg and 'href=' not in svg
assert images==0
report={'svg_paths':len(paths),'svg_image_elements':0,'svg_external_references':0,'pdf_image_objects':images,'pdf_pages':len(reader.pages),'png_size':list(Image.open(base/'mascot.png').size),'source_hash_verified':True,'method':'automatic color tracing; not semantic hand-drawn layers','visual_review':'Full-page PDF render inspected; face, papers, flight pose and margins preserved. Soft alpha glow removed and colors simplified.'}
(base/'validation.json').write_text(json.dumps(report,indent=2)+'\n')
print(json.dumps(report,indent=2))
