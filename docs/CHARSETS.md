# Built-in character sets

English · [简体中文](CHARSETS.zh-CN.md)

FontLens deduplicates each character set by Unicode code point and checks whether the font's Unicode `cmap` maps each member to a nonzero glyph ID. The character sets ship with the application.

| Character set | Version and coverage scope | Code points |
| --- | --- | ---: |
| GB2312 Han characters | Han characters in Python 3.12's `gb2312` mapping | 6,763 |
| GBK Han characters | Han characters in Python 3.12's `gbk` mapping | 20,923 |
| GB18030 level 1 | GB 18030-2022, Han characters and radicals | 27,584 |
| GB18030 level 2 | Level 1 plus 196 additional characters from the Table of General Standard Chinese Characters | 27,780 |
| GB18030 level 3 | GB 18030-2022 with Amendment No. 1 of 2024, comprising 97,680 Han characters and 228 radicals | 97,908 |
| Table of General Standard Chinese Characters | 2013, all levels | 8,105 |
| Table of General Standard Chinese Characters, level 1 | 2013, entries 1–3500 | 3,500 |
| Table of General Standard Chinese Characters, level 2 | 2013, entries 3501–6500 | 3,000 |
| Table of General Standard Chinese Characters, level 3 | 2013, entries 6501–8105 | 1,605 |
| Big5 | Python 3.12's two-byte `big5` mapping, including non-Han characters | 13,706 |
| HKSCS | HKSCS-2016 supplementary characters, including non-Han characters and the 2018 mapping revision | 5,033 |
| Japanese JIS X 0208 | 1990, Unicode mapping table v2.0 | 6,879 |
| Japanese JIS X 0213 | 2004, Project X0213 standard mapping dated May 3, 2009 | 11,209 |
| Korean KS X 1001 | 1992, formerly KS C 5601, Unicode mapping table v1.1 | 8,224 |
| Hangul syllables | Unicode 17.0, U+AC00–U+D7A3 | 11,172 |

Each GB18030 level includes the preceding levels and counts only Han characters and radicals. Level 1 uses U+3400–U+4DB5 and U+4E00–U+9FEF from the original standard, 12 compatibility ideographs, and 14 radicals from the two-byte mappings. Level 3 adds all 9,793 Han characters from the 2024 amendment to the original level 3 total of 88,115, giving 97,908 code points. See the [Unicode discussion of the 2022 edition](https://www.unicode.org/L2/L2022/22274-disruptive-changes.pdf), [amendment encoding ranges](https://www.unicode.org/L2/L2023/23271-gb18030-2022-amd-draft3.pdf), and [CESI certification implementation notice](https://www.cc.cesi.cn/news/show-4889.aspx).

The three levels of the Table of General Standard Chinese Characters are disjoint. The full set is their union. FontLens uses the characters and entry numbers in the `kTGH` property of [Unicode 17.0 Unihan](https://www.unicode.org/Public/17.0.0/ucd/Unihan.zip), which correspond to the [2013 Table of General Standard Chinese Characters](https://www.gov.cn/gzdt/att/att/site1/20130819/tygfhzb.pdf).

FontLens counts the base Big5 set and the Hong Kong supplementary set separately. Their coverage can overlap. The 13,710 positions in the [CPython 3.12 Big5 mapping](https://github.com/python/cpython/blob/v3.12.5/Modules/cjkcodecs/mappings_tw.h) yield 13,706 unique code points and exclude CP950 and WHATWG extensions. HKSCS uses all 5,033 `codepoint` entries in the [JSON mapping](https://www.digitalpolicy.gov.hk/open_data/ccli/HKSCS2016.json) from the [Hong Kong Digital Policy Office open data portal](https://data.gov.hk/en-data/dataset/hk-dpo-dpo_hp-hong-kong-supplementary-character-set-related-information). The mapping moves H-8FA8 from U+2F9B2 to U+270F0 and excludes additions made after 2019.

The Japanese and Korean sets retain kana, Hangul syllables, Han characters, and symbols where present. JIS X 0208 uses [Unicode JIS0208.TXT](https://www.unicode.org/Public/MAPPINGS/OBSOLETE/EASTASIA/JIS/JIS0208.TXT). JIS X 0213 uses the [Project X0213 standard mapping](https://x0213.org/codetable/jisx0213-2004-std.txt). Of its 11,233 positions, 25 map to pairs of code points. Splitting those pairs and deduplicating yields 11,209 code points. The coverage check examines each code point's `cmap` entry. Use the font preview to see how a sequence renders.

KS X 1001 comes from [Unicode KSC5601.TXT](https://www.unicode.org/Public/MAPPINGS/OBSOLETE/EASTASIA/KSC/KSC5601.TXT). It retains entries whose two bytes both fall in A1–FE, including U+3164 HANGUL FILLER, and excludes the UHC extension. The result includes 2,350 Hangul syllables. The 11,172 modern Hangul syllables are counted separately.

## Data files

The built-in UTF-8 sets live in `internal/coverage/data/`. The files list members in code point order, with no BOM, separators, or trailing newline. Space characters such as U+0020 and U+3000 are stored as-is when they belong to a set. Run `FontLens.exe --self-check` to verify the built-in totals and coverage results.

The 14 GB18030 radical mappings come from the [GB18030-2022 mapping in ICU release-76-1](https://github.com/unicode-org/icu/blob/release-76-1/icu4c/source/data/mappings/gb18030-2022.ucm). The standard defines the remaining ranges. The GB2312 and GBK files retain the original generated data. For attribution and data licenses, see [Third-party licenses (Chinese)](../third_party/licenses/README.md).
