package main

import (
	"fmt"
	"strings"
)

// markdown returns a fixed document in the LLM-feed protocol format. All of its
// text is invented. The figure is on the first page and the table on the last.
func markdown(pages int, withReferences bool) string {
	doc := strings.NewReplacer("{LAST}", fmt.Sprint(max(pages, 1)), "~~~", "```").Replace(document)
	if !withReferences {
		before, rest, _ := strings.Cut(doc, "## 08. References\n")
		_, after, _ := strings.Cut(rest, "## 09. ")
		doc = before + "## 09. " + after
	}
	return doc
}

// Code fences are written as ~~~ because a raw string cannot hold backticks.
const document = `# Fixture paper: a simulated growth model for test colonies

## 01. Bibliographic Metadata

~~~json
{
  "title": "Fixture paper: a simulated growth model for test colonies",
  "authors": ["A. Author", "B. Author"],
  "affiliations": ["Example Institute"],
  "corresponding_authors": ["B. Author (b.author@example.org)"],
  "journal": "Example Journal",
  "publisher": null,
  "publication_date": "2026-01-01",
  "volume": "1",
  "issue": null,
  "pages_or_article_number": "e100",
  "doi": "10.0000/example.0001",
  "keywords": ["simulation", "growth"],
  "article_type": "Article",
  "language": null
}
~~~

## 02. Abstract

### Abstract

This fixture describes a simulated colony that grows at a constant rate. The simulated counts follow the model within 2% at every time point.

### Keywords

simulation; growth

## 03. Figures & Tables

### Fig. 1

~~~json
{"id": "fig-1", "page": 1, "bbox": [50, 80, 545, 400], "panels": ["a", "b"]}
~~~

![Fig. 1](figures/fig-1.png)

#### Original Caption

**Fig. 1 | Growth of the simulated colony.** **a**, Cell count over time. **b**, Residuals of the fitted model.

### Table 1

~~~json
{"id": "tab-1", "page": {LAST}, "bbox": [50, 100, 545, 300]}
~~~

![Table 1](figures/tab-1.png)

#### Original Caption

**Table 1 | Parameters of the simulation.**

#### Footnotes

ᵃ Values are fixed before each run.

## 04. Main Text

### Introduction

Simulated colonies give a known ground truth for image analysis<sup>1</sup>. Earlier fixtures did not report the growth rate (ref. 2).

### Results

#### Growth follows the model

The cell count increased at every time point (Fig. 1a), and the residuals stayed small (Fig. 1b). The count at time *t* is

$$ N(t) = N_0 e^{rt} \qquad (1) $$

~~~json
{"id": "eq-1", "page": 1, "bbox": [120, 420, 480, 450]}
~~~

![Equation 1](figures/eq-1.png)

where *r* is the growth rate in Table 1.

### Methods

#### Simulation

Each run started with 100 cells and used version 2.0.0 of the simulator.

## 05. Conclusion

_No separate conclusion section in the source._

## 06. Resources

### Data availability

The simulated counts are available under accession EXAMPLE000000.

## 07. Declarations

### Acknowledgements

We thank the maintainers of the example simulator.

### Competing interests

The authors declare no competing interests.

## 08. References

1. Author, C. Ground truth for simulated images. Example J. 1, 1–2 (2020).

2. Author, D. A fixture without a growth rate. Example J. 2, 3–4 (2021).

## 09. Supplementary Materials

Separate supplementary file (not converted in this version): not named in the source

## 10. VERBATIM-NOISE

Received: 1 January 2026; Accepted: 1 February 2026
`
