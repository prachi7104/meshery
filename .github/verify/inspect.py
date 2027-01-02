from pathlib import Path
from urllib.parse import urlsplit
from bs4 import BeautifulSoup
import subprocess

root = Path('public')
guide = root / 'guides/infrastructure-management/configuring-operator-meshsync-broker/index.html'
architecture = root / 'concepts/architecture/meshsync/index.html'
anchor = 'discovery-diagnostics-in-development-builds'
a, b = [BeautifulSoup(path.read_text(), 'html.parser') for path in (architecture, guide)]
heading = b.find(id=anchor)
assert heading and heading.name == 'h3'
link = a.find('a', string='MeshSync discovery diagnostics')
assert link
target = urlsplit(link['href'])
assert target.fragment == anchor and target.path.rstrip('/') == '/' + str(guide.parent.relative_to(root))
print('Architecture link:', link['href'])
print('Heading:', heading.get_text(strip=True))
for item in heading.next_siblings:
    if item.name in ('h1', 'h2', 'h3'):
        break
    if not item.name:
        continue
    print(item.get_text(' ', strip=True) if item.name != 'div' else item.get_text())
    for tag in item.find_all('a', href=True):
        if tag['href'].startswith('#'):
            assert b.find(id=tag['href'][1:]), tag['href']
            print('Local link:', tag['href'])
code = heading.find_next('pre').get_text()
assert all('/' + endpoint in code for endpoint in ['statusz', 'inventoryz', 'metrics'])
subprocess.run(['bash', '-n'], input=code, text=True, check=True)
assert b.find(id='health-endpoints-and-probes')
assert b.find(id='broker-connectivity-at-startup')
print('Rendered commands parse, heading and links verified')
