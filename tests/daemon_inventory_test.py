"""Compare the migration surface to a reviewed, human-readable fixture.
Read only tracked interface declarations and catalog labels, never user state.
"""
import json
from pathlib import Path
import re
import unittest

ROOT = Path(__file__).resolve().parents[1]
FIXTURE = ROOT / 'docs/verification/desktop-inventory.md'


def cluster_routes():
    """Collect gofmt page literals on both sides of the Linux display boundary."""
    pages = set()
    for package in ('app', 'adapters/gui', 'adapters/localclient'):
        for source in (ROOT / 'internal' / package).glob('*.go'):
            if source.name.endswith('_test.go'):
                continue
            body = source.read_text()
            pages.update(re.findall(r'(?:\bPage:\s*|\.Page\s*[!=]?=\s*)"([^"]+)"', body))
            for switch in re.finditer(r'^(\t*)switch [\w.]+\.Page {\n(.*?)^\1}', body, re.M | re.S):
                for cases in re.findall('^'+switch[1]+r'case (.*):$', switch[2], re.M):
                    pages.update(re.findall(r'"([^"]+)"', cases))
            if 'ClusterRoute{' in body:
                pages.update(re.findall(r'\blink\([^,\n]+, "([^"]+)"', body))
                pages.update(re.findall(r'\blabel, operation :?= "[^"]+", "([^"]+)"', body))
                pages.update(re.findall(r'\bpage :?= "([^"]+)"', body))
            pages.update(re.findall(r'\.workerPage\([^,\n]+, "([^"]+)"', body))
            for helper in re.findall(r'^func poolTaskPage\(.*?\n}', body, re.M | re.S):
                pages.update(re.findall(r'return "([^"]+)"', helper))
    return sorted(pages)


def inventory():
    gui = ROOT / 'internal/adapters/gui'
    hud = ROOT / 'internal/hud'
    result = ['# Desktop migration inventory', '',
              'Starting point for [M0](daemon-migration.md). These are declared entry points. '
              'Conditional reachability and actual rendered controls require separate evidence. '
              'Review differences with the page catalog when changing a declaration.']
    def section(name, items):
        result.extend(['', '## ' + name, ''])
        if not items:
            raise ValueError('Missing ' + name)
        result.extend('- `' + item + '`' for item in items)

    tabs = (hud / 'tabs.go').read_text()
    section('Top-level navigation', re.findall(r'{ID: ([^,]+, Label: "[^"]+")', tabs))
    settings = re.findall(r'ActionID: "([^"]+)", Title:', (hud / 'content.go').read_text())
    attached = re.search(r'^func [^\n]* desktopSettings\(.*?^}', (gui / 'live_services.go').read_text(), re.M | re.S)
    section('Settings', settings + re.findall(r'ActionID: "([^"]+)"', attached[0]))
    catalog = (ROOT / 'third_party/stmpck/internal/menu/state.go').read_text()
    names = re.search(r'var Names = .*?string({[^}]+})', catalog)[1]
    games = json.loads('[' + names[1:-1] + ']')
    section('Game setup destinations', [f'{i} {name}' for i, name in enumerate(games)])
    sources = [p for p in sorted(gui.glob('*.go')) if not p.name.endswith('_test.go')]
    actions = []
    direct = []
    interfaces = []
    for source in sources:
        body = source.read_text()
        for name, methods in re.findall(r'type (\w+) interface {\n(.*?)\n}', body, re.S):
            for signature in methods.splitlines():
                if re.match(r'\s*[A-Z]\w*\(', signature):
                    interfaces.append(f'{name}.{signature.strip()}')
        # Include local aliases. Widgets and the native picker are separate
        # from the daemon client.
        for methods in re.findall(r'\.\(interface\s*{([^}]+)}', body):
            for method in methods.strip().splitlines():
                signature = method.strip()
                if signature not in {'Text() *widget.Text', 'GetFocusers() []widget.Focuser', 'GitHubLogin(string)'}:
                    interfaces.append('inline.' + signature)
        if 'Queries.(speech.Selection)' in body:
            interfaces.append('speech.Selection')
        # Inspect gofmt top-level functions, not a fixed list of filenames.
        # Non-catalog helpers (for example the preferences row builder) also use add.
        for fn in re.findall(r'^func .*?(?=^(?:func|type|var|const) |\Z)', body, re.M | re.S):
            signature = fn.splitlines()[0]
            name = re.match(r'func (?:\([^)]*\) )?(\w+)', signature)[1]
            site = f'{source.name} / {name}'
            if name == 'actionCatalog' or 'add registerAction' in signature:
                for line in re.findall(r'^\s*add\((.+)$', fn, re.M):
                    args, closure, _ = line.partition(', func(')
                    if not closure:
                        args = args.removesuffix(')')
                    actions.append(f'{site} / {args}')
            count = fn.count('catalogAction{')
            if count:
                direct.append(f'{site} / {count}')
    section('Action provider registrations', actions)
    section('Direct catalog construction sites and counts', direct)
    section('Literal page references', cluster_routes())
    section('Client interfaces', sorted(interfaces))
    fields = re.search(r'type RuntimeInfo struct {\n(.*?)\n}', (gui / 'shell.go').read_text(), re.S)
    section('Composition dependencies', [' '.join(line.split()) for line in fields[1].splitlines()])
    return '\n'.join(result) + '\n'


class InventoryTest(unittest.TestCase):
    maxDiff = None

    def test_desktop_surface(self):
        snapshot = FIXTURE.read_text()
        register = (ROOT/'docs/ui/surface-register.md').read_text()
        rows = re.findall(r'^\| ([A-Z]{2}-\d\d) \| ([^|]+) \| .+ \|$', register, re.M)
        children = {family+'.'+name for family,names in rows for name in names.split()}
        declarations = []
        section = ''
        mapped = {'Settings', 'Action provider registrations',
                  'Direct catalog construction sites and counts', 'Literal page references'}
        for line in snapshot.splitlines(keepends=True):
            if line.startswith('## '):
                section = line[3:].strip()
            if line.startswith('- ') and section in mapped:
                declaration, _, refs = line.partition(' → ')
                keys = refs.split()
                self.assertTrue(keys, 'Missing surface for '+declaration)
                self.assertEqual(len(keys), len(set(keys)), declaration)
                self.assertFalse(set(keys)-children, line)
                line = declaration+'\n'
            declarations.append(line)
        self.assertEqual(''.join(declarations), inventory())
        actions = snapshot.split('## Action provider registrations')[1].split('## Literal page references')[0]
        commands = [line.split(' → ')[1].split() for line in actions.splitlines()
                    if 'registerSectionActions / "performance-command"' in line]
        self.assertEqual(len(commands), 1)
        self.assertCountEqual(commands[0], ['CL-14.recent','CL-14.paired','CL-14.recording','CL-14.export'])

    def test_action_registration_sources(self):
        actions = inventory().split('## Action provider registrations')[1].split('## Literal page references')[0]
        for required in ('actionCatalog / "tab"', 'taskOutputActions / "task-output-review"',
                         'taskOutputActions / "task-run-review"', 'taskOutputActions / "project-run-attachment"',
                         'terminalActions / "chat-terminal"', 'terminalClipboardActions / '):
            self.assertIn(required, actions)
        self.assertNotIn('preferences.go / ', actions)

    def test_named_requirements(self):
        text = (ROOT / 'docs/ui/page-hierarchy.md').read_text()
        self.assertEqual(re.findall(r'UI-CL-DG-(\d+)', text), [f'{i:03}' for i in range(1, 21)])
        self.assertEqual(len(re.findall(r'^## [1-7] · ', text, re.M)), 7)

    def test_surface_records(self):
        pages = (ROOT / 'docs/ui/page-hierarchy.md').read_text()
        register = (ROOT / 'docs/ui/surface-register.md').read_text()
        families = set(re.findall(r'^(?:\| |(?:- )?\*\*)([A-Z]{2}-\d\d)(?: \||\*\*)', pages, re.M))
        rows = re.findall(r'^\| ([A-Z]{2}-\d\d) \| ([^|]+) \| (.+) \|$', register, re.M)
        self.assertEqual(families, {row[0] for row in rows})
        self.assertEqual(len(families), len(rows))
        keys = set()
        for family, children, authority in rows:
            self.assertTrue(authority.strip())
            for child in children.split():
                self.assertRegex(child, r'^[a-z]+$')
                key = family+'.'+child
                self.assertNotIn(key, keys)
                keys.add(key)
        self.assertGreater(len(keys), 200)
        headings = re.findall(r'^\| (\d+)–(\d+) \|', register, re.M)
        self.assertEqual([n for a,b in headings for n in range(int(a),int(b)+1)], list(range(1,29)))
        self.assertEqual({key for key in keys if key.startswith('CL-12.')},
                         {'CL-12.'+k for k in ('text','decision','image','tts','stt','video')})

    def test_attached_hud_coverage(self):
        body = (ROOT / 'internal/adapters/gui/attached_linux_test.go').read_text()
        contract = re.search(r'type personalHUD interface {\n(.*?)\n}', body, re.S)[1]
        declared = inventory().split('## Client interfaces\n')[1].split('## Composition dependencies')[0]
        for signature in re.findall(r'^- `(.+)`$', declared, re.M):
            name, _, method = signature.partition('.')
            if name == 'inline':
                name = method
            elif name == 'speech':
                name = signature
            self.assertIn(name, [item.strip() for item in contract.splitlines()])

    def test_local_protocol_authority_register(self):
        source = ROOT/'internal/adapters/localclient'
        code = '\n'.join(p.read_text() for p in source.glob('*.go') if not p.name.endswith('_test.go'))
        methods = set(re.findall(r'\bMethod: "([a-z-]+)"',code))
        self.assertIn('personal',methods)
        actions = set(re.findall(r'\bAction: "([a-z-]+)"',code))
        dispatch = (source/'personal_linux.go').read_text().split('switch q.Action {',1)[1]
        handlers = {name for line in re.findall(r'^\s*case (.*):$',dispatch,re.M)
                    for name in re.findall(r'"([a-z-]+)"',line)}
        self.assertEqual(handlers-actions,{'install-model','cancel-model'})
        self.assertEqual(actions-handlers,{'receive-identity','watch-directory','watch-preview'})
        api = (ROOT/'docs/api.md').read_text().split('## Experimental Linux local API v1')[1]
        rows = re.findall(r'^\| ([^|]+) \| ([^|]+) \| (.*) \|$',api,re.M)
        registered = {}
        for grant,entries,rule in rows:
            for name in re.findall(r'`([a-z-]+)`',entries):
                self.assertNotIn(name,registered)
                self.assertTrue(rule.strip())
                registered[name] = grant
        self.assertEqual(set(registered),(methods-{'personal'})|actions|handlers)
        self.assertEqual(registered['prepare-upgrade'],'Local maintenance')
        self.assertEqual(registered['receive-identity'],'Enrollment only')
        self.assertEqual(registered['authorize'],'Local consent')
        self.assertEqual({k for k,v in registered.items() if v=='Display'},
                         {'status','services','read','watch','change','display','display-save','display-check'})

    def test_detailed_surface_records(self):
        register = (ROOT/'docs/ui/surface-register.md').read_text()
        rows = re.findall(r'^\| ([A-Z]{2}-\d\d) \| ([^|]+) \| .+ \|$', register, re.M)
        children = {family+'.'+name for family,names in rows for name in names.split()}
        sections = re.split(r'^## ', register, flags=re.M)
        tests = {name for directory in ('internal','cmd') for source in (ROOT/directory).rglob('*_test.go')
                 for name in re.findall(r'^func (Test[A-Z]\w*)\(',source.read_text(),re.M)}
        records = set()
        for section in sections:
            heading, _, body = section.partition('\n')
            if ' · ' not in heading:
                continue
            key, title = heading.split(' · ', 1)
            with self.subTest(record=key):
                self.assertTrue(title.strip())
                self.assertIn(key, children)
                self.assertNotIn(key, records)
                records.add(key)
                fields = re.findall(r'^\| (\d+) \| (.*?) \|$', body, re.M)
                self.assertEqual([int(n) for n,_ in fields], list(range(1,29)))
                self.assertRegex(fields[0][1], '^'+re.escape(key)+r' r1\b')
                self.assertTrue(all(value.strip() for _,value in fields))
                named = set(re.findall(r'\bTest[A-Z]\w*',fields[26][1]))
                self.assertTrue(named)
                self.assertFalse(named-tests, 'Missing test declarations: '+str(sorted(named-tests)))
        self.assertTrue(children, 'No declared surface records')
        self.assertEqual(len(children), sum(len(names.split()) for _,names in rows),
                         'Duplicate child declaration')
        self.assertSetEqual(children, records)
