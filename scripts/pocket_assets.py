"""Prepare pinned offline Pocket TTS assets for the Android wrapper.
The model-specific offsets below apply only to the verified 18M export.
"""
import hashlib
import json
import shutil
import struct
import urllib.request
import zipfile
from pathlib import Path

CACHE = Path(__file__).resolve().parents[1] / ".tools/pocket"
MODEL = "https://huggingface.co/maxime/pocket-tts-18m-onnx/resolve/9b874ef8e0be4a95a352a0fe0455e064e75404e0/english_18m_refl_2026-10/"
ORT = "https://raw.githubusercontent.com/microsoft/onnxruntime/v1.24.2/"
AAR = "https://repo.maven.apache.org/maven2/com/microsoft/onnxruntime/onnxruntime-android/1.24.2/onnxruntime-android-1.24.2.aar"


def verified(name, url, digest):
    CACHE.mkdir(parents=True, exist_ok=True)
    path = CACHE / name
    if not path.exists():
        with urllib.request.urlopen(url, timeout=120) as response:
            data = response.read()
        if hashlib.sha256(data).hexdigest() != digest:
            raise ValueError("Invalid download: " + name)
        path.write_bytes(data)
    if hashlib.sha256(path.read_bytes()).hexdigest() != digest:
        raise ValueError("Remove corrupt cache entry: " + str(path))
    return path


def vocabulary(data):
    # This specific SentencePiece Unigram model uses short length-delimited pieces.
    i = 0
    rows = []
    while data[i] == 10:
        size = data[i + 1]
        if size >= 128 or data[i + 2] != 10:
            raise ValueError("Unexpected SentencePiece record")
        end = i + 4 + data[i + 3]
        token = data[i + 4:end].decode()
        score = struct.unpack_from('<f', data, end + 1)[0]
        rows.append([token, score])
        i += 2 + size
    if len(rows) != 4000 or rows[260][0] != '▁':
        raise ValueError("Wrong Pocket vocabulary")
    return rows


def compact(data):
    # Keep the upper 16 bits of each little-endian float (bfloat16).
    result = bytearray(len(data) // 2)
    result[::2] = data[2::4]
    result[1::2] = data[3::4]
    return result


def prepare(work, native):
    print('Verifying Android Pocket TTS assets', flush=True)
    assets = work / 'apk/assets/pocket'
    assets.mkdir(parents=True, exist_ok=True)
    runtime = verified('runtime.aar', AAR, 'bc461499a735653dff285a6a3477d28b9cfd119a09c7753eaf003426b577f223')
    jar = work / 'onnx.jar'
    with zipfile.ZipFile(runtime) as archive:
        jar.write_bytes(archive.read('classes.jar'))
        for name in ('libonnxruntime.so', 'libonnxruntime4j_jni.so'):
            (native / name).write_bytes(archive.read('jni/arm64-v8a/' + name))
    for name, digest in [('LICENSE', '2f07c72751aed99790b8a4869cf2311df85a860b22ded05fa22803587a48922c'),
                         ('ThirdPartyNotices.txt', '0e07b95f3a8d6230037707c5c4a2b554d12c4cb67369669ac255635528ffcee2')]:
        shutil.copyfile(verified(name, ORT + name, digest), assets / name)
    manifest = verified('bundle.json', MODEL + 'bundle.json', 'b763bc09d607c6c002aff29d951e3de7b9db403d277811acd0b990c832bc9ed8')
    bundle = json.loads(manifest.read_bytes())

    def model(name):
        return verified(name, MODEL + name, bundle['files'][name]['sha256'])

    for name in ('flow_lm_flow.onnx', 'flow_lm_main_int8.onnx', 'mimi_decoder.onnx'):
        shutil.copyfile(model(name), assets / name)
    rows = vocabulary(model('tokenizer.model').read_bytes())
    (assets / 'tokens.json').write_text(json.dumps(rows), encoding='utf-8')
    states = bundle['graphs']['mimi_decoder']['states']
    (assets / 'decoder.json').write_text(json.dumps(states), encoding='utf-8')
    # The conditioner is a single Gather over 4001 rows of 512 floats.
    table = model('text_conditioner.onnx').read_bytes()
    (assets / 'text.bin').write_bytes(compact(table[166:166 + 4001 * 512 * 4]))
    voice = model('voices.bin').read_bytes()
    # PTVB1 Alba has 127 frames and eight [2,1,127,8,64] caches.
    size = 2 * 127 * 512 * 4
    start = 90
    with (assets / 'alba.bin').open('wb') as out:
        for index in range(8):
            if struct.unpack_from('<I', voice, start - 4)[0] != size:
                raise ValueError("Wrong voice tensor")
            out.write(compact(voice[start:start + size]))
            start += size + 41
    if start - 41 != bundle['voices']['alba']['end']:
        raise ValueError("Wrong voice boundary")
    (assets / 'NOTICE').write_text(
        'Kyutai Pocket TTS english_18m_refl_2026-10 via https://huggingface.co/maxime/pocket-tts-18m-onnx\n'
        'Alba MacKenna, Casual via https://huggingface.co/kyutai/tts-voices\n'
        'CC BY 4.0 https://creativecommons.org/licenses/by/4.0/\n'
        'INT8 language model, extracted vocabulary and bfloat16 embeddings and preset cache.\n',
        encoding='utf-8')
    return jar


if __name__ == '__main__':
    import argparse
    argparse.ArgumentParser(description=__doc__ + ' Invoked only by scripts/build.py.').parse_args()
