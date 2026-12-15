# Rule: all own repositories bilingual ES/EN

**[Español](regla-repos-bilingues.md) · English**
Author: Lucas Mateo Tabares Franco. In force since 2026-12-15.

## The rule

1. Every own repository, already created or yet to be created, is bilingual Spanish/English in its documentation.
2. A new repository is born bilingual from the first commit: README in Spanish and English with a visible language selector, and every new document with its pair in the other language in the same change. No own repository is declared finished with documentation in a single language.
3. Pairing convention: `foo.md` (Spanish) + `foo.en.md` (English); `README.md` + `README.es.md` is accepted when the main README is already in English. A complete bilingual README in a single file with a selector also counts, as long as both versions are complete and neither is a summary.
4. Forks of other people's projects are out of scope: they are not translated or touched under this rule. In external repositories, the project's own language and style prevail.
5. Exceptions need a written criterion, not forgetfulness: license legal text stays in its original language, and editorial content may stay in a single language if the author decides so per piece.

## Why

Bilingual documentation lets the method and the tools be read, reused and audited beyond the Spanish-speaking circle, without losing the Spanish version used for daily work. It is the same criterion as this public brain: every document with its pair, a visible selector, and zero language-orphan documents.

## Verifiable trigger

Before closing any work that creates or touches an own repository: count the ES/EN pairs of the Markdown files touched. If a pair is missing and there is no written exception, the work is not finished.
