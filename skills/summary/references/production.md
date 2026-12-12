# Production Notes

The summary skill ships HTML source and PDF output. Diagrams can also be built as standalone PDFs for inspection.

## Commands

```bash
python3 scripts/build.py "/path/to/decision.html"
python3 scripts/build.py --verify
python3 scripts/build.py --verify one-pager
python3 scripts/build.py --verify one-pager-en
python3 scripts/build.py --verify diagram-flowchart
python3 scripts/build.py --check
python3 scripts/build.py --check-placeholders path/to/filled.html
```

## Dependencies

Install the native libraries for your platform before following the [Python setup](../SKILL.md#安装与检查). Use the same Python environment when running `scripts/build.py`.

- On macOS, install missing packages with `brew install python pango`. If Python cannot load Pango or `libgobject`, run `export DYLD_FALLBACK_LIBRARY_PATH="$(brew --prefix)/lib${DYLD_FALLBACK_LIBRARY_PATH:+:$DYLD_FALLBACK_LIBRARY_PATH}"` in the shell running the build.
- On Debian or Ubuntu with Python 3.10+, run `sudo apt install python3-venv libpango-1.0-0 libpangoft2-1.0-0 libharfbuzz0b libharfbuzz-subset0`.
- For other platforms, follow the [WeasyPrint installation guide](https://doc.courtbouillon.org/weasyprint/stable/first_steps.html#installation) for the Python library.

The full Skill includes `assets/fonts/TsangerJinKai02-W04.ttf` and `TsangerJinKai02-W05.ttf`. If either is missing, restore it from the original directory or run the following from `summary/` with Bash 4+ and curl. On macOS with Bash 3, install Bash with `brew install bash` and use `"$(brew --prefix)/bin/bash"` in place of `bash`.

```bash
mkdir -p assets/fonts
bash scripts/ensure-fonts.sh
```

## Verification

For source templates:

- `python3 scripts/build.py --check`
- `python3 scripts/build.py --verify`

For a filled paper:

- Run `python3 scripts/build.py "/path/to/decision.html"` on the filled document. It checks for placeholders, renders that HTML, and saves a one-page PDF next to it under the same base name.
- Open that PDF to inspect line breaks, chart labels, and caption placement.

## Common Failures

Placeholder text:
- Source templates intentionally contain `{{...}}`.
- Filled documents must not contain placeholders.

Page overflow:
- Cut weaker evidence first.
- Shorten metric labels.
- Remove one diagram before reducing font size.

Font fallback:
- If TsangerJinKai02 is missing, Chinese may still render through CJK fallbacks.
- If glyph boxes appear, run `ensure-fonts.sh` and rebuild.

Tag double rectangle:
- Do not use `rgba()` for tag backgrounds.
- Use a solid hex token such as `#E4ECF5`.

Diagram crowding:
- Shorten labels.
- Reduce node count.
- Move details into the caption or evidence bullets.
