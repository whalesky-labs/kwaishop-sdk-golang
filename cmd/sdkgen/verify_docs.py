"""Compare public documentation with the offline catalog and replay success examples."""
import argparse
import json
import os
import re
import subprocess
import tempfile
import time
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
from urllib.parse import urlencode

ROOT = Path(__file__).resolve().parents[2]
BASE = 'https://open.kwaixiaodian.com/rest/open/platform/doc/'
PACKAGES = {
    44: 'item', 43: 'order', 41: 'user', 108: 'shop', 42: 'refund', 46: 'distribution',
    47: 'logistics', 99: 'promotion', 49: 'cs', 54: 'virtual', 55: 'comment',
    56: 'servicemarket', 62: 'security', 63: 'industry', 94: 'express', 100: 'funds',
    105: 'scm', 118: 'sms', 121: 'photo', 131: 'live', 141: 'member', 149: 'dropshipping',
    158: 'tool', 178: 'invoice', 191: 'insurance', 285: 'merchantmember',
}
COMMON = {'code', 'msg', 'sub_msg', 'result', 'sub_code', 'error_msg'}


def fetch(cache, path, suffix):
    target = cache / path
    if target.is_file():
        return json.loads(target.read_text())
    time.sleep(0.25)
    raw = subprocess.check_output(['curl', '-fsS', '--retry', '2', '--max-time', '20', BASE + suffix])
    doc = json.loads(raw)
    if doc['status'] != 200 or not doc.get('data'):
        raise ValueError(f'Invalid documentation for {suffix}')
    value = doc if path in ('catalog', 'events') else doc['data']
    target.parent.mkdir(parents=True, exist_ok=True)
    target.write_text(json.dumps(value, ensure_ascii=False))
    return value


def details(cache, kind, pool):
    index, folder = ('catalog', 'details') if kind == 'api' else ('events', 'messages')
    groups = fetch(cache, index, kind + '/category/list')['data']
    entries = [(group, item['name']) for group in groups for item in group['items']]
    names = [name for _, name in entries]
    if not names or len(names) != len(set(names)):
        raise ValueError(f'Empty or duplicate {kind} names')

    def load(entry):
        group, name = entry
        if not re.fullmatch(r'[a-zA-Z0-9_.]+', name) or name.startswith('.'):
            raise ValueError(name)
        query = urlencode({'name': name, 'version': 1})
        data = fetch(cache, folder + '/' + name, f'{kind}/name/detail?{query}')
        if data['name'] != name or data.get('version', 1) != 1:
            raise ValueError(name)
        return group, data

    return pool.map(load, entries)


def fields(rows, output=False):
    result = []
    for row in rows:
        if output and row['paramName'] in COMMON:
            continue
        field = dict(name=row['paramName'], type=row['paramType'])
        if row['structureId']:
            field['ref'] = row['structureId']
        if row['required'] and not output:
            field['required'] = True
        text = ' '.join(row['description'].split())
        doc = re.split(r'https?://|[\[【]|<[^>]*>|[{}]', text)[0].strip()[:72].rstrip()
        if doc:
            field['doc'] = doc
        result.append(field)
    return result


def download(cache, pool):
    apis, events, examples = [], [], {}
    for group, data in details(cache, 'api', pool):
        apis.append(dict(package=PACKAGES[group['categoryId']], category=group['cnName'],
                         method=data['name'], title=data['cnName'], verb={1: 'GET', 2: 'POST'}[data['method']],
                         version=data['version'], scope=data['permissionScope'], merchant=data['needPermission'],
                         input=fields(data['inputParams']), output=fields(data['outputParams'], True)))
        for sample in data['exampleDocs']:
            if sample['name'] == 'output' and sample['language'] == 'JSON':
                raw = sample['content']
                if json.loads(raw).get('result') == 1:
                    examples[data['name']] = raw
    for _, data in details(cache, 'event', pool):
        events.append(dict(name=data['name'], title=data['cnName'], fields=fields(data['outputParams'])))

    def structure(ref):
        data = fetch(cache, f'struct/{ref}', f'structure/detail?id={ref}')
        return dict(id=ref, name=data['name'], fields=fields(data['params']))

    models = {}
    pending = [op['input'] + op['output'] for op in apis] + [e['fields'] for e in events]
    while pending:
        refs = {f['ref'] for group in pending for f in group if 'ref' in f} - models.keys()
        pending = []
        for model in pool.map(structure, sorted(refs)):
            models[model['id']] = model
            pending.append(model['fields'])
    return {'api': apis, 'structures': [models[k] for k in sorted(models)], 'events': events}, examples


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--cache', type=Path, help='reuse or populate a raw document cache')
    parser.add_argument('--export', type=Path, help='export normalized files to a staging directory')
    args = parser.parse_args()
    with tempfile.TemporaryDirectory() as tmp:
        with ThreadPoolExecutor(4) as pool:
            catalog, examples = download(args.cache or Path(tmp), pool)
        changed = []
        for name, rows in catalog.items():
            print(f'{name}: {len(rows)}')
            file = name + '.json'
            if args.export:
                args.export.mkdir(exist_ok=True, parents=True)
                lines = ['  ' + json.dumps(row, ensure_ascii=False, separators=(',', ':')) for row in rows]
                (args.export / file).write_text('[\n' + ',\n'.join(lines) + '\n]\n')
            if rows != json.loads((ROOT / 'resources' / file).read_text()):
                changed.append(file)
        if changed:
            raise SystemExit('Catalog differs from public documentation: ' + ', '.join(changed))
        if not examples:
            raise SystemExit('No response examples')
        print(f'Success examples: {len(examples)}', flush=True)
        sample_file = Path(tmp) / 'responses.json'
        sample_file.write_text(json.dumps(examples))
        subprocess.run(['go', 'test', '-count=1', '-run', '^TestCatalog$', '.'], cwd=ROOT, check=True,
                       env={**os.environ, 'KWAISHOP_EXAMPLES': str(sample_file)})


if __name__ == '__main__':
    main()
