"""Compare the local API snapshot to an official SDK JAR using only javap."""
import argparse
import json
import re
import subprocess
import zipfile
from collections import Counter, defaultdict
from pathlib import Path

RESOURCES = Path(__file__).resolve().parents[2] / 'resources'


def inspect_jar(path):
    classes = {}
    routes = defaultdict(list)
    with zipfile.ZipFile(path) as jar:
        names = [p[:-6].replace('/', '.') for p in jar.namelist()
                 if p.startswith('com/kuaishou/') and p.endswith('.class')]
    # Only request classes need bytecode for the method, verb and path constants.
    for requests in (True, False):
        group = [n for n in names if n.endswith('Request') == requests]
        command = ['javap', '-classpath', str(path), '-p']
        if requests:
            command.append('-c')
        for index in range(0, len(group), 400):
            text = subprocess.check_output(command + group[index:index + 400], text=True)
            for block in text.split('Compiled from ')[1:]:
                cls = re.search(r'\bclass ([\w.$]+)', block)
                if not cls:
                    continue
                fields = re.findall(r'^  private (?!static )([\w.$<>\[\], ]+) (\w+);', block, re.M)
                classes[cls[1]] = {field: kind for kind, field in fields}
                method = re.search(r'getApiMethodName\(\);\s+Code:\s+0: .*?// String (\S+)', block)
                if not method:
                    continue
                verb = re.search(r'HttpRequestMethod\.(GET|POST):', block)
                route = re.search(r'getRequestSpecialPath\(\);\s+Code:\s+0: .*?// String (\S+)', block)
                response = re.search(r'java.lang.Class<([\w.$]+)> getResponseClass', block)
                if verb and route and response:
                    routes[method[1]].append((verb[1], route[1], cls[1], response[1]))
    return classes, routes


def short(kind):
    return re.sub(r'(\w+\.)+', '', kind).replace('FileItem', 'Bytes')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('jar', type=Path)
    args = parser.parse_args()
    classes, routes = inspect_jar(args.jar)
    apis = json.loads((RESOURCES / 'api.json').read_text())
    structures = json.loads((RESOURCES / 'structures.json').read_text())
    if not routes:
        raise SystemExit('No supported request classes found')
    counts = Counter()
    failed = []
    for op in apis:
        method = op['method']
        if method not in routes:
            continue
        path = '/' + method.replace('.', '/')
        candidates = [row for row in routes[method] if row[:2] == (op['verb'], path)]
        if not candidates:
            failed.append((method, 'verb/path'))
            continue
        counts['routes'] += 1
        for index, side in enumerate(('input', 'output'), 2):
            for field in op[side]:
                name = field['name']
                kinds = {short(classes[row[index]][name]) for row in candidates if name in classes[row[index]]}
                if field['type'] in kinds:
                    counts[side] += 1
                else:
                    failed.append((method, side, name, field['type'], sorted(kinds)))
    print(f'JAR methods: {len(routes)}, catalog: {len(apis)}, matching routes: {counts["routes"]}')
    print(f'Matching inputs: {counts["input"]}, business outputs: {counts["output"]}')
    # Portal structures have no Java package. Same-name matches are advisory only.
    models = defaultdict(list)
    for cls, fields in classes.items():
        models[short(cls)].append(fields)
    for schema in structures:
        matches = models[schema['name']]
        if not matches:
            continue
        counts['schemas'] += 1
        for field in schema['fields']:
            key = field['name']
            kinds = {short(fields[key]) for fields in matches if key in fields}
            if field['type'] not in kinds:
                counts['differences'] += 1
                print(f"{schema['id']} {schema['name']}.{key}: {field['type']} vs {sorted(kinds)}")
    print(f"Same-name structures: {counts['schemas']}/{len(structures)}, differences: {counts['differences']}")
    if failed or not counts['routes']:
        raise SystemExit(f'Route or top-level field discrepancies: {failed}')


if __name__ == '__main__':
    main()
