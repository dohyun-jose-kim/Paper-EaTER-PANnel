# Input

You receive two views of the same PDF:
1. Page images, attached in page order (first image = page 1). They are rendered at 130 dpi. To give `bbox` in PDF points, convert pixels with points = pixels x 72 / 130.
2. The text layer of the PDF, extracted per page by `pdftotext`, given below between `BEGIN TEXT LAYER` and `END TEXT LAYER`. Each page starts with `<!-- page N -->`.

Use the text layer for exact wording. Use the page images for layout, reading order, heading hierarchy, figure and table boundaries, and panel labels. The text layer can have broken reading order, split words, and page furniture (running headers, footers, page numbers).

Do not run any commands and do not read any files. Everything you need is in this message.
