"""Create and check the signed paired Linux release catalog for Apparat.
Only canonical delivery signs. Standalone invocation checks a local bundle.
"""
import argparse
import base64
import hashlib
import json
import os
from pathlib import Path
import re
import stat
import subprocess
import sys
import tempfile
import time

ROOT = Path(__file__).resolve().parents[1]
PRIVATE = Path.home() / '.config/apparat/release-signing/linux-ed25519.pem'
PUBLIC = ROOT / 'internal/adapters/selfupdate/linux-public.pem'
CATALOG = 'releases/linux/manifest.json'
NAMES = {f'linux/{arch}/{program}' for arch in ('amd64', 'arm64') for program in ('apparat', 'apparatd')}
FORMAT = 'apparat-linux-set-v1'
DURATION = 90 * 86400


def version(value):
    if not isinstance(value, str) or not re.fullmatch(r'(?:0|[1-9][0-9]{0,8})(?:\.(?:0|[1-9][0-9]{0,8})){2}', value):
        raise ValueError('Invalid release version')
    return tuple(map(int, value.split('.')))


def validate(body, minimum, now):
    if not isinstance(body, dict) or set(body) != {'format','version','issued','expires','schema','api','files'}:
        raise ValueError('Invalid release fields')
    if body['format'] != FORMAT or version(body['version']) < max(version(minimum), (0,2,1)):
        raise ValueError('Incompatible or older release')
    if body['schema'] != 43 or body['api'] != 1:
        raise ValueError('Unsupported database or client contract')
    issued = body['issued']
    expires = body['expires']
    if type(issued) is not int or type(expires) is not int or not issued <= now < expires <= issued + DURATION:
        raise ValueError('Release expired or clock invalid')
    files = body['files']
    if not isinstance(files, dict) or set(files) != NAMES:
        raise ValueError('Incomplete Linux component set')
    for record in files.values():
        if not isinstance(record, dict) or set(record) != {'sha256','size'}:
            raise ValueError('Invalid component metadata')
        if type(record['size']) is not int or not 0 < record['size'] <= 256 << 20:
            raise ValueError('Invalid component size')
        if not isinstance(record['sha256'], str) or not re.fullmatch('[0-9a-f]{64}', record['sha256']):
            raise ValueError('Invalid component digest')
    return body


def signature(data, private=None, proof=None):
    with tempfile.TemporaryDirectory() as tmp:
        payload = Path(tmp)/'body'
        payload.write_bytes(data)
        args = ['openssl','pkeyutl','-rawin','-in',str(payload)]
        if private is not None:
            info = private.lstat()
            if not stat.S_ISREG(info.st_mode) or info.st_uid != os.geteuid() or info.st_mode & 0o077:
                raise ValueError('Release key must be an owner-only file')
            args.extend(['-sign','-inkey',str(private)])
        else:
            path = Path(tmp)/'proof'
            path.write_bytes(proof)
            args.extend(['-verify','-pubin','-inkey',str(PUBLIC),'-sigfile',str(path)])
        result = subprocess.run(args, stdin=subprocess.DEVNULL, capture_output=True, timeout=10)
        if result.returncode:
            raise ValueError('Release signing or authentication failed')
        return result.stdout


def decode(blob, minimum='0.2.1', *, accepted_digest=None):
    if len(blob)>32768:
        raise ValueError('Oversized catalog')
    envelope = json.loads(blob)
    if not isinstance(envelope,dict) or set(envelope) != {'body','signature'}:
        raise ValueError('Malformed release envelope')
    if not all(isinstance(v,str) for v in envelope.values()):
        raise ValueError('Malformed release envelope encoding')
    data = base64.b64decode(envelope['body'],validate=True)
    proof = base64.b64decode(envelope['signature'],validate=True)
    if len(proof)!=64:
        raise ValueError('Invalid signature size')
    signature(data,proof=proof)
    body = json.loads(data)
    now = int(time.time())
    if accepted_digest is not None:
        if hashlib.sha256(blob).hexdigest()!=accepted_digest or not isinstance(body,dict):
            raise ValueError('Installed catalog differs from accepted release')
        # Only the exact previously accepted catalog may outlive discovery expiry.
        # Signature, schema, component digests and version floor still apply.
        now = body.get('issued')
    return validate(body,minimum,now)


def file_record(path):
    if path.is_symlink() or not path.is_file():
        raise ValueError('Expected regular release file')
    with path.open('rb') as stream:
        digest = hashlib.file_digest(stream,'sha256').hexdigest()
    return dict(size=path.stat().st_size,sha256=digest)


def make_catalog(root, rows):
    candidates = [r for r in rows if r['name'] in NAMES]
    if len(candidates)!=4 or len({r['version'] for r in candidates})!=1:
        raise ValueError('Expected two matched Linux pairs')
    now = int(time.time())
    files = {}
    for row in candidates:
        name = row['name']
        if row['state']!='passed' or row['output']!=f'releases/{name}/latest':
            raise ValueError('Unexpected qualification target')
        record = file_record(root/row['output'])
        if record['sha256']!=row['sha256']:
            raise ValueError('Qualified bytes changed')
        files[name] = record
    release = dict(format=FORMAT,version=candidates[0]['version'],issued=now,expires=now+DURATION,
                   schema=43,api=1,files=files)
    validate(release,'0.2.1',now)
    data = json.dumps(release,sort_keys=True,separators=(',',':')).encode()
    proof = signature(data,private=PRIVATE)
    blob = json.dumps(dict(body=base64.b64encode(data).decode(),signature=base64.b64encode(proof).decode())).encode()
    decode(blob)
    return blob


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('bundle',type=Path,help='Root containing releases/linux and the signed manifest')
    parser.add_argument('--minimum',default='0.2.1',help='Reject versions below this installed release')
    args = parser.parse_args()
    print('Authenticating Linux release metadata',flush=True)
    with (args.bundle/CATALOG).open('rb') as handle:
        body = decode(handle.read(32769),args.minimum)
    for name,record in body['files'].items():
        print('Verifying',name,flush=True)
        if file_record(args.bundle/'releases'/name/'latest')!=record:
            raise ValueError('Component mismatch')
    print('Verified Linux release',body['version'])


if __name__=='__main__':
    try:
        main()
    except (OSError,ValueError,subprocess.TimeoutExpired) as exc:
        print('Verification failed:',exc,file=sys.stderr)
        sys.exit(1)
    except KeyboardInterrupt:
        print('Verification interrupted',file=sys.stderr)
        sys.exit(130)
