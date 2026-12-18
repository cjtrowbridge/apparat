"""Run explicit first setup using authenticated local package components.
Only a new destination or its matching interrupted setup may be used.
"""
import argparse
import base64
import hashlib
import json
import os
from pathlib import Path
import subprocess
import sys
import time

try:
    from scripts import node_activation as activation, node_lifecycle as lifecycle, node_provider
except ImportError:
    import node_provider
    import node_activation as activation
    import node_lifecycle as lifecycle


def configuration(path):
    if path.lstat().st_mode & 0o022:
        raise ValueError('Setup input must not be writable by another account')
    value = lifecycle.metadata(path)
    if type(value.get('format')) is not int or value['format']!=1:
        raise ValueError('Expected setup format 1')
    if value.get('role')=='relay' and set(value)=={'format','role'}:
        return value
    if 'provider' in value:
        node_provider.validate(value['provider'])
    if set(value)-{'provider'}!={'format','role','hostname','owner','protection','interfaces'}:
        raise ValueError('Unexpected setup fields')
    if value['role']!='worker' or value['protection']!='unattended':
        raise ValueError('Only a new worker can select unattended device key storage')
    if not isinstance(value['hostname'],str) or not 1<=len(value['hostname'])<=63:
        raise ValueError('Expected a device hostname')
    owner = value['owner']
    if not isinstance(owner,str) or len(owner)!=43:
        raise ValueError('Expected the public owner fingerprint')
    decoded = base64.b64decode(owner+'=',altchars=b'-_',validate=True)
    if len(decoded)!=32 or base64.urlsafe_b64encode(decoded).decode().rstrip('=')!=owner:
        raise ValueError('Invalid owner fingerprint')
    profiles = value['interfaces']
    if (not isinstance(profiles,list) or len(profiles)>64 or
            any(not isinstance(p,str) or len(p)>512 or len(p.split('/'))!=4 for p in profiles)
            or len(set(profiles))!=len(profiles)):
        raise ValueError('Expected unique complete network profile IDs')
    if len(json.dumps(value).encode())>16384:
        raise ValueError('Setup input too large')
    return value


def desktop(package,root):
    with subprocess.Popen([package/'apparatd','--desktop-service','--runtime-dir',root],
                          stdout=subprocess.DEVNULL,stdin=subprocess.DEVNULL) as owner:
        try:
            for _ in range(120):
                if owner.poll() is not None:
                    raise ValueError('Setup owner could not start')
                if (root/'client-v1.json').is_file():
                    check = subprocess.run([package/'apparatd','desktop-status','--runtime-dir',root],
                                           capture_output=True,timeout=5)
                    if check.returncode==0 and json.loads(check.stdout)['PID']==owner.pid:
                        break
                time.sleep(.1)
            else:
                raise ValueError('Setup owner did not become ready')
            print('Complete identity setup and network selection, then close the setup window.',
                  file=sys.stderr,flush=True)
            subprocess.run([package/'apparat','attach','--personal','--runtime-dir',root],
                           stdout=subprocess.DEVNULL,check=True)
            if owner.poll() is not None:
                raise ValueError('Setup owner exited during enrollment')
        finally:
            if owner.poll() is None:
                owner.terminate()
                try:
                    owner.wait(timeout=60)
                except subprocess.TimeoutExpired:
                    owner.kill()
                    owner.wait()
                    raise ValueError('Setup owner failed to stop cleanly. Inspect the node before retrying.') from None


def check_choices(root,request,pin):
    import sqlite3
    import contextlib
    try:
        uri = (root/'data/apparat.db').as_uri()+'?mode=ro&immutable=1'
        with contextlib.closing(sqlite3.connect(uri,uri=True)) as db:
            db.execute('PRAGMA trusted_schema=OFF')
            rows = dict(db.execute("SELECT key,value FROM local_runtime WHERE key IN "
                                   "('bootstrap_enabled','bootstrap_grants_v1','mesh_transit','confirmed_worker_owner','ollama_loopback_port')"))
        if rows.get('bootstrap_enabled') not in ('0','1'):
            raise ValueError('Network setup incomplete. Select interfaces or save an empty selection.')
        if request['role']=='worker':
            if 'provider' in request and rows.get('ollama_loopback_port')!=str(request['provider']['port']):
                raise ValueError('Provider selection changed')
            if rows.get('confirmed_worker_owner')!=pin+'/'+request['owner']:
                raise ValueError('Worker reservation changed')
            expected = sorted(request['interfaces'])
            if (any(sorted(json.loads(rows[k]))!=expected for k in ('bootstrap_grants_v1','mesh_transit'))
                    or (rows['bootstrap_enabled']=='1')!=bool(expected)):
                raise ValueError('Worker network selection differs from approved input')
    except sqlite3.Error:
        raise ValueError('Cannot verify first run choices') from None


def initialize(home,root,generation,minimum,request,dry=False):
    lifecycle.directory(root)
    lifecycle.directory(root.parent)
    if not root.parent.is_dir() or root==home or home in root.parents or root in home.parents:
        raise ValueError('Choose a fresh destination under an existing private parent outside the release home')
    if not generation or Path(generation).name!=generation or generation in ('.','..'):
        raise ValueError('Expected a staged generation')
    payload = json.dumps(request,sort_keys=True).encode()
    record = dict(format=1,installation=activation.installation(root),generation=generation,
                  role=request['role'],request=hashlib.sha256(payload).hexdigest())
    receipt = 'first-run.json'
    prior = activation.state(home,receipt)
    if prior is None and root.exists():
        raise ValueError('Fresh setup refuses existing roots. Use adoption for an existing node.')
    if prior is not None and any(prior.get(k)!=v for k,v in record.items()):
        raise ValueError('Interrupted setup belongs to a different destination or request')
    if request['role']=='relay' and not generation.endswith('-desktop'):
        raise ValueError('Interactive relay setup requires the desktop package')
    choices = dict(request)
    provider = choices.pop('provider',None)
    details = {}
    if provider:
        details['provider']=node_provider.prepare(provider,record['installation'],True)
        choices['ollamaPort']=provider['port']
    if dry:
        return dict(state='planned',role=request['role'],**details)
    with lifecycle.exclusive(home):
        if prior!=activation.state(home,receipt):
            raise ValueError('Concurrent setup changed the installation')
        package = home/generation
        release = lifecycle.verify_generation(package,minimum)
        record['catalog']=release['catalog_sha256']
        if prior and prior.get('catalog')!=record['catalog']:
            raise ValueError('Setup catalog changed')
        if prior and prior.get('fingerprint'):
            if lifecycle.inspect_root(root)['fingerprint']!=prior['fingerprint']:
                raise ValueError('Setup identity changed')
            return dict(state='already initialized',role=request['role'])
        if not prior:
            if any(activation.inspect(home,root)):
                raise ValueError('Release home already in use')
            activation.write_state(home,receipt,record)
        if request['role']=='worker':
            if not root.exists():
                subprocess.run([package/'apparatd','initialize-worker','--runtime-dir',root],
                               input=json.dumps(choices).encode(),check=True,timeout=90,stdout=subprocess.DEVNULL)
        else:
            desktop(package,root)
        with activation.recovery.stopped(root):
            lifecycle.check_database(root)
            node = lifecycle.inspect_root(root)
            check_choices(root,request,node['fingerprint'])
        if provider:
            details['provider']=node_provider.prepare(provider,record['installation'])
        record['fingerprint']=node['fingerprint']
        activation.write_state(home,receipt,record)
        return dict(state='initialized',role=request['role'],network='not probed',**details)


if __name__=='__main__':
    parser = argparse.ArgumentParser(description='Validate a Linux first-run request without creating an installation')
    parser.add_argument('config',type=Path)
    args = parser.parse_args()
    try:
        print('Valid setup profile:',configuration(args.config)['role'])
    except (ValueError,TypeError,OSError,KeyError):
        sys.exit('Invalid setup configuration or permissions')
