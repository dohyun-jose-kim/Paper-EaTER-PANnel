# Paper-EaTER-PANnel mascot — Peter Pan, v1.1

Status: the user keeps the flying Peter Pan as the project's own, independent mascot (Confirmed, 2026-12-13). It is not a variant of the separate personal mascot project. Published on 2026-12-15 in the public repository, on `dev`. Usage terms are **not yet decided**.

## Files

| File | Role |
|---|---|
| `original-approved.png` | The approved artwork, unchanged. 1536 × 1024 RGBA. SHA-256 `41bfb171b2567e030c5852f6e0ee6082fcebd3234307536f4efa5bb07e837253`. |
| `mascot.svg` | Vector master traced from the approved PNG. 125 paths, no groups, no embedded images, no external references. |
| `mascot.png` | Rendered from the SVG through PDF. 1536 × 1024. |
| `config.json` | Source hash, alpha threshold and VTracer settings. |
| `rebuild.py`, `requirements.txt` | Rebuild the SVG, PDF and PNG from the approved PNG. |
| `validation.json` | Checks recorded when v1.1 was built. |

The intermediate `mascot.pdf` is not kept; `rebuild.py` writes it again.

## Provenance

- Artwork: generated with a built-in image generation tool from the prompt below, then approved by the user. The pixels were not edited afterwards.
- Visual reference: the ColabFold logo (`https://steineggerlab.com/img/colabfold_logo.png`), used for the flat cartoon software-mascot treatment only, not for its character.
- Vector: automatic color tracing with [VTracer](https://github.com/visioncortex/vtracer), settings in `config.json`.

Prompt:

> Create a draft mascot for Paper-EaTER-PANnel: Peter Pan flying through the air and catching scientific papers, carrying them carefully intact. The project delivers scientific text, figures and tables faithfully to an LLM. Show a playful smiling Peter Pan in a green feathered cap and green tunic, full body, flying diagonally with trailing bent legs, one hand catching a paper and the other arm holding collected papers. Paper faces contain clear miniature graph, table and text-line motifs. Friendly academic open-source software mascot aesthetic: expressive cartoon face, bold dark outlines, flat colors, minimal shading, simple readable silhouette, green and warm brown palette, small curved flight swoosh. Single character, three papers, transparent background, generous margins, no lettering or watermark. Original storybook interpretation of Peter Pan. Use the reference solely for the simple flat cartoon software-mascot visual treatment, not its animal character.

## Rebuild

Python 3.12. Create a virtual environment, run `pip install -r requirements.txt`, then `python rebuild.py`. The script checks the source hash before tracing. PDF bytes can differ between runs because of generated metadata.

`rebuild.py` traces the approved PNG again and **overwrites** `mascot.svg`. Keep hand edits in a separate file.

## Limits of `mascot.svg`

It is real vector artwork, but it is an automatic trace, not a hand-built master.

1. **No semantic structure.** The file has only a root and 125 paths with sequential IDs (`shape-0001`, …). Face, hands, cap and papers are not separate layers. One part can span several paths, and one path can join adjacent regions of the same color.
2. **Outlines are filled shapes, not strokes.** One stroke width setting cannot thicken or thin the outline.
3. **Colors and curves approximate the original.** Color precision, layer difference, speckle filtering and curve fitting simplify fine shading and small features. Enlarging the vector does not restore detail.
4. **No translucency.** Alpha below 128 became fully transparent and the rest fully opaque, so the soft glow and translucent edges are gone.
5. **Stacked regions.** Moving a hand or a paper can expose the color beneath or leave gaps. Hidden parts are not complete shapes.
6. **Paper contents are shapes.** The tables and graphs on the papers are traced pixels, not editable tables, charts or text.
7. **Configuration controls tracing only.** `config.json` does not control pose, expression or clothing.
8. **Validation scope.** `validation.json` confirms real vector paths and no embedded images. It does not confirm editing convenience or an exact match with the original, and other vector editors were not tested.

Suitable now: placing and scaling as a logo, recoloring some paths. Pose or expression changes, uniform outline control and part animation need further restructuring.

## Usage terms

Not decided. The mascot was published on 2026-12-15 at the user's request, before the terms were set. There is no license file yet. Issue [#20](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/20) tracks the terms.
