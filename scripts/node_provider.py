"""Validate optional first-run Ollama choices for one Linux worker.
Use local metadata only. Never reconfigure a foreign container or infer
permission to install drivers, download weights or publish a LAN port.
"""
import argparse
import http.client
import json
import re
import subprocess
import sys
import time

try:
    from scripts import setup_ollama as ollama
except ImportError:
    import setup_ollama as ollama


def validate(spec):
    if not isinstance(spec,dict) or type(spec.get('port')) is not int or not 1<=spec['port']<=65535:
        raise ValueError('Select a valid loopback port')
    if spec.get('mode')=='existing' and set(spec)=={'mode','port'}:
        return
    if (spec.get('mode')!='docker-nvidia' or set(spec)!={'mode','port','image','gpus'}
            or spec.get('gpus')!='all' or not isinstance(spec['image'],str)
            or not re.fullmatch(r'ollama/ollama@sha256:[0-9a-f]{64}',spec['image'])):
        raise ValueError('New provider requires a pinned Ollama image and explicit all-GPU CDI access')


def metadata(port,endpoint):
    connection = http.client.HTTPConnection('127.0.0.1',port,timeout=4)
    try:
        connection.request('GET','/api/'+endpoint)
        response = connection.getresponse()
        if response.status!=200:
            raise ValueError('Ollama metadata unavailable. Redirects are not followed.')
        raw = response.read(4194305)
        if len(raw)>4194304:
            raise ValueError('Oversize Ollama metadata')
        result = json.loads(raw)
        if not isinstance(result,dict):
            raise ValueError('Malformed Ollama metadata')
        return result
    except http.client.HTTPException:
        raise ValueError('Cannot read local Ollama metadata') from None
    finally:
        connection.close()


def inspect_api(port):
    version = metadata(port,'version').get('version')
    models = metadata(port,'tags').get('models')
    if not isinstance(version,str) or not version or not isinstance(models,list):
        raise ValueError('Expected Ollama version and model inventory')
    return dict(port=port,models=len(models),inference='not tested',external_access='not tested')


def local(*args):
    return ollama.docker('--host','unix:///var/run/docker.sock',*args)


def prepare(spec,installation,dry=False):
    validate(spec)
    port = spec['port']
    if dry:
        return dict(mode=spec['mode'],port=port,planned=True,models_downloaded=0)
    if spec['mode']=='existing':
        return inspect_api(port)
    name = 'apparat-ollama-'+installation[:16]
    volume = name+'-models'
    tag = 'app.apparat.installation'
    image = spec['image']
    filters = ('--format','{{.ID}}')
    existing = local('container','ls','-a','--filter','name=^/'+name+'$',*filters)
    if not existing:
        if local('volume','ls','--filter','name=^'+volume+'$','--format','{{.Name}}'):
            raise ValueError('Existing model data requires explicit recovery')
        devices = local('run','--rm','--device',ollama.CDI_DEVICE,'--entrypoint','nvidia-smi',image,'-L')
        if not any(line.startswith('GPU ') for line in devices.splitlines()):
            raise ValueError('Docker CDI could not enumerate an NVIDIA GPU')
        options = ['create','--name',name,'--restart','unless-stopped','--device',ollama.CDI_DEVICE,
                   '--label',tag+'='+installation,'--publish',f'127.0.0.1:{port}:11434',
                   '--volume',volume+':/root/.ollama']
        for key,value in ollama.SETTINGS.items():
            options.extend(['--env',key+'='+value])
        existing = local(*options,image)
    records = json.loads(local('container','inspect',existing))
    if not isinstance(records,list) or len(records)!=1 or not isinstance(records[0],dict):
        raise ValueError('Expected exactly one local Docker container')
    details = records[0]
    config = details['Config']
    host = details['HostConfig']
    expected = {'11434/tcp':[dict(HostIp='127.0.0.1',HostPort=str(port))]}
    mounts = details['Mounts']
    if (details['Name']!='/'+name or config['Image']!=image or
            (config.get('Labels') or {}).get(tag)!=installation or
            host['NetworkMode'] not in ('bridge','default') or host['PortBindings']!=expected or
            host.get('PublishAllPorts') or host.get('Privileged') or ollama.gpu_mode(host)!='cdi' or
            len(mounts)!=1 or mounts[0].get('Name')!=volume or mounts[0]['Type']!='volume' or
            mounts[0]['Destination']!='/root/.ollama' or
            any(ollama.environment(details).get(k)!=v for k,v in ollama.SETTINGS.items())):
        raise ValueError('Provider identity, GPU, storage or interface mismatch. Inspect before resuming.')
    if not details['State']['Running']:
        local('start',details['Id'])
    for _ in range(30):
        try:
            return dict(inspect_api(port),gpu='CDI enumerated',container=name)
        except (OSError,ValueError):
            time.sleep(1)
    raise ValueError('Provider readiness failed. Retain the container and volume for inspection.')


if __name__=='__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--port',type=int,required=True,help='Read metadata from an existing loopback service')
    args = parser.parse_args()
    try:
        print(json.dumps(prepare(dict(mode='existing',port=args.port),'')))
    except (ValueError,OSError,subprocess.SubprocessError):
        sys.exit('Check the local Ollama metadata service and port')
