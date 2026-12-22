# p001-dev: verified critical issues and gate failures

- [codex/natcomm12] gate · empty:09
- [agy/natcomm12] alteration · 03. Figures & Tables · x1: The Table 2 footnote changes the software version from "BiG-SCAPE 2.0.0" to "BiG-SCAPE 2.0". This alters a printed version identifier. | FIX: Copy table footnotes character-for-character, including full version numbers such as '2.0.0'; never shorten or normalize identifiers.
- [agy/natgen-review14] omission · 07. Declarations · x1: The equal-contribution footnote (affiliation 8 on page 1) is a declaration-type statement. It is missing from the output: it is neither in the metadata nor in 07. Declarations. | FIX: Keep author footnotes such as 'These authors contributed equally' verbatim in 07. Declarations, even when they are printed in the first-page affiliation footer.
