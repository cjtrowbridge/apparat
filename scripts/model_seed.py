"""Copy selected pinned public model components into the private Apparat cache.
Run on the source host. Only small verified metadata can come from the registry.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile
import urllib.request

INDEX = Path(__file__).resolve().parents[1] / 'internal/adapters/modelstore/packages.json'


def metadata(tag, layer):
    name = tag.split(':')[0]
    if name.startswith('hf.co/'):
        base = 'https://huggingface.co/v2/' + name[6:]
    else:
        base = 'https://registry.ollama.ai/v2/library/' + name
    if layer['size'] > 65536 or layer['mediaType'].endswith(('.model', '.projector')):
        raise ValueError('No registry weight downloads allowed')
    with urllib.request.urlopen(base + '/blobs/' + layer['digest'], timeout=30) as r:
        return r.read(65537)


def seed(args, tag, layer):
    digest = layer['digest'].removeprefix('sha256:')
    if not re.fullmatch('[0-9a-f]{64}', digest):
        raise ValueError('Invalid pinned digest')
    filename = 'sha256-' + digest
    dest = args.cache / filename
    size = layer['size']
    if dest.is_file() and not dest.is_symlink() and dest.stat().st_size == size:
        with dest.open('rb') as f:
            if hashlib.file_digest(f, 'sha256').hexdigest() == digest:
                print('Already verified', digest[:12], flush=True)
                return
    if shutil.disk_usage(args.cache).free < size + 2**30:
        raise ValueError('Insufficient cache space')
    print('Checking', digest[:12], size, 'bytes', flush=True)
    with tempfile.TemporaryDirectory(dir=args.cache) as tmp:
        path = Path(tmp) / filename
        with path.open('xb') as f:
            if args.container:
                command = ['docker', 'exec', args.container, 'cat', '/root/.ollama/models/blobs/' + filename]
                found = subprocess.run(command, stdout=f, stderr=subprocess.DEVNULL, timeout=3600).returncode == 0
            else:
                local = args.blobs / filename
                found = local.is_file() and not local.is_symlink()
                if found:
                    with local.open('rb') as data:
                        shutil.copyfileobj(data, f, 1024*1024)
            if not found:
                if not args.allow_metadata:
                    raise ValueError('Missing local component')
                f.seek(0)
                f.truncate()
                f.write(metadata(tag, layer))
        with path.open('rb') as f:
            if path.stat().st_size != size or hashlib.file_digest(f, 'sha256').hexdigest() != digest:
                raise ValueError('Mismatched component')
        path.replace(dest)


def main():
    catalog = json.loads(INDEX.read_text())
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('tag', choices=sorted(catalog), nargs='+')
    parser.add_argument('--cache', type=Path, default=Path.home()/'.local/share/apparat/node/cache/model-blobs')
    source = parser.add_mutually_exclusive_group(required=True)
    source.add_argument('--container', help='Local, explicitly authorized Ollama Docker container name')
    source.add_argument('--blobs', type=Path, help='Local Ollama blob directory')
    parser.add_argument('--allow-metadata', action='store_true', help='Fetch missing pinned metadata under 64 KiB via HTTPS')
    args = parser.parse_args()
    if args.container and not re.fullmatch('[a-zA-Z0-9][a-zA-Z0-9_.-]*',args.container):
        parser.error('Invalid container name')
    os.umask(0o077)
    args.cache.mkdir(parents=True, mode=0o700, exist_ok=True)
    if args.cache.is_symlink() or args.cache.stat().st_mode & 0o077 or args.cache.stat().st_uid != os.geteuid():
        raise ValueError('Use a private, owned cache directory')
    for tag in args.tag:
        print('Preparing', tag, flush=True)
        manifest = catalog[tag]['manifest']
        for layer in [*manifest['layers'], manifest['config']]:
            seed(args, tag, layer)
        print('Verified', tag, flush=True)


if __name__ == '__main__':
    try:
        main()
    except (ValueError, OSError, subprocess.SubprocessError) as e:
        sys.exit('Seed failed: ' + str(e).split('https:')[0][:100])
    except KeyboardInterrupt:
        print('Seeding interrupted', file=sys.stderr)
        sys.exit(130)
