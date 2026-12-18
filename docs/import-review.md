# Import review: 18 posts, live (Astro) against local (blogllermo)

Task 14 of `docs/superpowers/plans/2026-12-17-phase3-03-import.md` (in blogllermo).
Sample: `go run ./cmd/import-astro -sample 6`, six posts per body style (`br`,
`p`, plain), spread over the years; every style had six. Full-page screenshots
at 1280px, compared by a Sonnet subagent on 2026-12-17.

## First pass (importer at c993d6c)

SAME 13, MINOR 1, DIFFERENT 4. No text, title, date, category or image was
missing in any post; every difference was vertical spacing.

| slug | style | year | verdict | note | what was done |
|---|---|---|---|---|---|
| autoestima-no-confundirla-con-egolatria-o-narcisismo | br | 2005 | DIFFERENT | blank gaps lost after "Self (Esteem) – Auto (Estima)" and before "Hay una película…" | fixed (8a6ff15, f8b003c) |
| 889 | br | 2007 | DIFFERENT | double blank lines collapsed to one in four places | fixed (8a6ff15) |
| 719 | br | 2009 | SAME | | |
| ira | br | 2012 | SAME | | |
| reality-check | br | 2013 | MINOR | bottom whitespace ~74px shorter | partly fixed, see second pass |
| 128 | br | 2015 | SAME | | |
| para-siempre-para-siempre-empre-empre-empre | p | 2005 | DIFFERENT | gaps lost around the quotes and before "Cuando el hombre…" | fixed (8a6ff15) |
| linux-ftw | p | 2007 | SAME | | |
| 808 | p | 2007 | DIFFERENT | blank gap above the video smaller | fixed (8a6ff15) |
| 776 | p | 2008 | SAME | | |
| historias-cortas | p | 2020 | SAME | | |
| pausa | p | 2022 | SAME | | |
| 871 | plain | 2007 | SAME | | |
| 678 | plain | 2009 | SAME | | |
| homus-universalis | plain | 2011 | SAME | | |
| 109 | plain | 2012 | SAME | | |
| a-g | plain | 2013 | SAME | | |
| el-mejor-comediante-vivo | plain | 2015 | SAME | | |

**Cause.** `Split` threw away the whole `<br>` run where it cut a paragraph, and
dropped pieces with no text (`<p><br></p>`, `<div><br></div>`, a loose `<br>`
between two blocks). The check missed it because `Shape` did not count blank
lines. Fixed in `importer/split.go`: extra `<br>`s in a run of three or more
start the next paragraph, `<br>`-only stretches are kept, and `Shape` gained
`Blank`, so `Compare` now fails a post whose blank lines differ. That stricter
check found the same bug in 33 more posts, all fixed; the full import is still
`imported 872, failed 0`.

## Second pass (importer at 8a6ff15), the five posts that differed

| slug | verdict | note |
|---|---|---|
| 889 | MINOR | all four double blank lines back; paragraph gaps ~6px taller, page 54px taller |
| 808 | SAME | gap above the video matches (the local YouTube embed showing "unavailable" is YouTube's state) |
| autoestima-no-confundirla-con-egolatria-o-narcisismo | MINOR | gaps around the quotes back; paragraph gaps ~6px taller, ~20px more above "Hay una película…" |
| para-siempre-para-siempre-empre-empre-empre | MINOR (reviewer: DIFFERENT) | gaps around the quotes back. The reviewer flagged the gap before "Compra el original…" as 76px against 90px. The source is `…no se casen.<br><br><p style="font-family: georgia;">`: Astro shows a blank line plus the `<p>`'s margin, the import a paragraph break (collapsed margins). Every line and word is in place, so this is a 14px margin difference, not a lost line. |
| reality-check | MINOR | content identical; bottom whitespace 40px shorter: a trailing empty `<p></p>` is not imported (it only ever added margin) |

## Left as MINOR, for the owner

- **Paragraph gaps are ~6px taller** where Astro showed a `<br><br>` blank line
  (40px of `<p>` margin against a 34px line). Matching it means changing
  `.prose p` margins, which would also move the 84 posts that always used real
  `<p>`s. Not changed.
- **A `<p>` made from loose text adds its margin at block edges** (~20px above
  the first paragraph after a quote block).
- **Empty `<p></p>` is not imported**: only trailing margin is lost.
