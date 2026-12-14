"""Build the reading copy and integrity manifest from the source documents."""
from pathlib import Path
import argparse
import hashlib
import json
import re

ROOT = Path(__file__).resolve().parents[1]
VERSION = '0.14'
DATE = '2026-12-01'


def package_files():
    return sorted(
        (p for p in ROOT.rglob('*') if p.is_file()
         # The new-vision review draft is separate from the 0.14 package.
         and not p.is_relative_to(ROOT / 'new-vision')
         and p != ROOT / 'Witchup_Core_Baseline_v2.zip'
         and '__pycache__' not in p.parts and p.suffix != '.pyc'
         and p.name != 'package-manifest.json'),
        key=lambda p: p.relative_to(ROOT).as_posix(),
    )


def reading_copy():
    paths = [ROOT / 'README.md', ROOT / 'GLOSSARY.md']
    paths += sorted((ROOT / 'docs').glob('*.md'))
    paths += sorted((ROOT / 'docs/adr').glob('*.md'))
    paths += sorted((ROOT / 'examples').glob('*.md'))
    paths += sorted((ROOT / 'templates').glob('*.md'))
    paths += sorted((ROOT / 'docs/tickets').glob('*.md'))
    paths += [ROOT / 'contracts/README.md', ROOT / 'QUALITY-REPORT.md', ROOT / 'VERSION-HISTORY.md']
    expected = {p for p in package_files() if p.suffix == '.md' and p.name != 'FULL-SPEC.md'}
    if set(paths) != expected or len(paths) != len(set(paths)):
        raise ValueError('Reading-copy index does not cover every Markdown source exactly once')
    parts = [f'# AI协作任务平台完整阅读副本\n\n版本{VERSION}，{DATE}。分文件原件为权威。当前基线：本地安装包、内嵌 Codex 对话、用户显式交回原 session、Projects 首页与递归三栏看板、权威 Instructions、Spec、References、项目工具清单和来源范围复盘。接口与开发票为待实施契约，不是软件验收证据。由 tools/build_docs.py 生成，请勿双向编辑。\n']
    for path in paths:
        source = path.read_text(encoding='utf-8')
        rel = path.relative_to(ROOT).as_posix()
        lines = source.splitlines()
        title = lines[0].removeprefix('# ')
        rendered = [f'## {title}', '', f'原件：[{rel}]({rel})', '']
        fenced = False
        for line in lines[1:]:
            if line.lstrip().startswith('```'):
                fenced = not fenced
            elif not fenced:
                if line.startswith('#'):
                    line = '#' + line

                def root_link(match):
                    link = match.group(1)
                    if re.match(r'[a-zA-Z][a-zA-Z0-9+.-]*:|#', link):
                        return match.group(0)
                    target, sep, anchor = link.partition('#')
                    resolved = (path.parent / target).resolve().relative_to(ROOT).as_posix()
                    return '](' + resolved + (sep + anchor if sep else '') + ')'

                line = re.sub(r'\]\(([^)]+)\)', root_link, line)
            rendered.append(line)
        parts.append('\n'.join(rendered).rstrip() + '\n')
    return ('\n'.join(parts).rstrip() + '\n').encode('utf-8')


def build_outputs():
    full = reading_copy()
    files = {p.relative_to(ROOT).as_posix(): p.read_bytes() for p in package_files()}
    files['FULL-SPEC.md'] = full
    prd = (ROOT / 'docs/01-prd.md').read_text(encoding='utf-8')
    acceptance = (ROOT / 'docs/08-acceptance.md').read_text(encoding='utf-8')
    contract = json.loads(files['contracts/openapi.json'])
    tickets = json.loads(files['contracts/implementation-tickets.json'])['tickets']
    manifest = {
        'package': 'AI-Collaboration-Board-Docs', 'version': VERSION, 'date': DATE,
        'counts': {
            'requirements': len(re.findall(r'^- FR-\d{3}：', prd, re.M)),
            'acceptance_cases': len(re.findall(r'^\| AT-\d{3} ', acceptance, re.M)),
            'implementation_tickets': len(tickets),
            'api_operations': sum(len(methods) for methods in contract['paths'].values()),
        },
        'files': [
            {'file': name, 'bytes': len(data), 'sha256': hashlib.sha256(data).hexdigest()}
            for name, data in sorted(files.items())
        ],
    }
    return {
        'FULL-SPEC.md': full,
        'package-manifest.json': (json.dumps(manifest, ensure_ascii=False, indent=2) + '\n').encode('utf-8'),
    }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--check', action='store_true', help='Check generated files without writing')
    args = parser.parse_args()
    outputs = build_outputs()
    stale = [name for name, data in outputs.items()
             if not (ROOT / name).exists() or (ROOT / name).read_bytes() != data]
    if args.check:
        print(json.dumps({'status': 'failed' if stale else 'passed', 'stale': stale}, ensure_ascii=False))
        return 1 if stale else 0
    for name, data in outputs.items():
        (ROOT / name).write_bytes(data)
    print(json.dumps({'status': 'built', 'files': list(outputs)}, ensure_ascii=False))
    return 0


if __name__ == '__main__':
    raise SystemExit(main())
