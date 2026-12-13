# Licensing and attribution

Project-authored Go library packages, CLI, tools, and tests are licensed under **LGPL-3.0-or-later** ([LGPL version 3](../LICENSES/LGPL-3.0-or-later.txt), incorporating [GPL version 3](../LICENSE) with additional permissions). Third-party material and test-only upstream references retain their own terms; this project does not relicense them.

| Component | Terms and notices |
| --- | --- |
| Project-authored Go code, CLI, tools, and tests | [LGPL-3.0-or-later](../LICENSES/LGPL-3.0-or-later.txt) (incorporating [GPL version 3](../LICENSE)) |
| Original agent skill instructions and examples (`agentskill/builtin/` and `script/skill/builtin/`) | [CC0-1.0](../agentskill/LICENSE), to the extent of rights held by the project authors; third-party rights are unaffected |
| Project-authored factual catalogue descriptions (`cmd/gen/in.json`, `catalogue.go`, `macros.go`) | LGPL-3.0-or-later (independently authored technical documentation preserving request/macro/register contracts) |
| `groff.txt`, `groff_man.txt`, `groff_ms.txt` (test-only upstream reference files) | Original GNU manual notices and applicable grants; [GFDL 1.3](../LICENSES/GFDL-1.3.txt) where applicable |
| Bundled Go Fonts (`fontset/`) | [BSD-3-Clause](../fontset/LICENSE-Go-Fonts.txt) |
| Adapted Go Image rasterizer code (`renderimage/`) | [BSD-3-Clause and modification attribution](../renderimage/LICENSE-Go-Image.txt) |
| `testdata/environ_snippet.7` (test fixture only) | GPL-2.0-or-later; adapted from Linux environ(7), © 1993 Michael Haardt and Andries Brouwer |

Note: Third-party Go module dependencies (including `github.com/d5/tengo/v2` under MIT when embedded) retain their upstream permissive licenses and required notices. Original agent skill instructions and examples under `agentskill/` and `script/skill/` are dedicated under [CC0-1.0](../agentskill/LICENSE).

## Go static linking and LGPL-3.0-or-later compliance

Because Go compiles packages statically into an executable by default, distributing an application binary that embeds an LGPL-3.0-or-later Go library creates a **Combined Work** under LGPLv3 §4:

1. **Combined-work notices (§4(a)–(c))**: Distributed executables and documentation must include prominent notice that the library is covered by LGPL-3.0-or-later, together with verbatim copies of both [LICENSE](../LICENSE) (GPLv3) and [LICENSES/LGPL-3.0-or-later.txt](../LICENSES/LGPL-3.0-or-later.txt), plus any upstream copyright/license notices for embedded dependencies (such as Go Fonts, adapted `renderimage` code, and Tengo MIT notices when embedded).
2. **Relinking and source obligations (§4(d))**: Under LGPLv3 §4(d)(0)–(1), recipients of a statically linked Combined Work must be enabled to modify the LGPL library and relink it into a modified executable (by supplying the Corresponding Application Code in object/source form, or by using a shared-library mechanism if applicable). For ordinary open-source Go consumers and this project's own binary releases, providing the full Corresponding Source (enabled in GoReleaser `source` archives and the public Git repository) alongside both GPLv3 and LGPLv3 texts satisfies §4(d). Downstream proprietary static-binary distributors must satisfy §4(d)(0) (supplying linkable object files or relinkable application code) or comply with GPL-3.0-or-later terms for the Combined Work.
3. **Excluded test-only upstream files**: `groff.txt`, `groff_man.txt`, `groff_ms.txt` (GFDL/GNU manual notices) and `testdata/environ_snippet.7` (GPL-2.0-or-later) are used solely in tests and are not compiled into the Go library or distributed CLI binaries.

## GNU groff reference material

The generated parser catalogue (`cmd/gen/in.json`, `catalogue.go`, `macros.go`) uses concise, independently authored factual technical summaries describing GNU `groff`/`troff`, `man`, and `ms` syntax and semantics. The three formatted reference files (`groff.txt`, `groff_man.txt`, `groff_ms.txt`, used only in tests) identify GNU groff 1.23.0 (`groff_man.txt` has a 31 October 2025 footer and the other two have 2 July 2023 footers) and are retained under their original upstream notices and [GFDL 1.3](../LICENSES/GFDL-1.3.txt) where applicable.

The GNU troff manual credits Trent A. Fisher, Werner Lemberg, G. Branden Robinson and contributors, including adaptations from James Clark, Eric Allman and Larry Kollar. GNU groff 1.22.4's manual is © 1994–2018 Free Software Foundation, Inc., under GFDL 1.3 or later with no invariant sections and specified front/back cover texts. The 1.23.0 manual is © 1994–2023 Free Software Foundation, Inc., under GFDL 1.3 or later with no invariant sections or cover texts. The man-page sources carry their own copying notices; consult the original source-specific terms.

The [GNU groff 1.23.0 source distribution](https://ftp.gnu.org/gnu/groff/groff-1.23.0.tar.gz) offers its files under GPLv3 or later with alternative terms possible. See the [upstream licence clarification](https://www.mail-archive.com/groff-commit@gnu.org/msg13204.html), [manual dual-licensing clarification](https://www.mail-archive.com/groff-commit@gnu.org/msg14955.html), [man-page copying notice discussion](https://www.mail-archive.com/groff-commit@gnu.org/msg13201.html) and [manual copying notice](https://www.gnu.org/software/groff/manual/groff.html#Copying-This-Manual). Source-specific copyright and licence notices take precedence over this summary. See [licensing issue #81](https://github.com/arran4/golang-gtroff/issues/81) for the library licensing assessment.
