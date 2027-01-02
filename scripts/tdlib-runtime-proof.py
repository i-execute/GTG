import hashlib
import json
from pathlib import Path
import re
import sys


SOURCES = {
    'Version.h': 'td/telegram/Version.h',
    'telegram_api.tl': 'td/generate/scheme/telegram_api.tl',
    'mtproto_api.tl': 'td/generate/scheme/mtproto_api.tl',
}


def require(ok, message):
    if not ok:
        raise ValueError(message)


def unique(entries):
    out = {}
    for key, value in entries:
        require(key not in out, 'duplicate lock key: ' + key)
        out[key] = value
    return out


def load(lock_path):
    lock = json.loads(Path(lock_path).read_bytes(), object_pairs_hook=unique)
    require(isinstance(lock, dict) and set(lock) == {'source','commit','layer','files'}, 'invalid lock fields')
    require(lock['source'] == 'tdlib/td' and isinstance(lock['commit'], str) and re.fullmatch(r'[0-9a-f]{40}', lock['commit']), 'invalid source pin')
    require(type(lock['layer']) is int and 0 < lock['layer'] < 2**31, 'invalid layer')
    require(isinstance(lock['files'], dict) and set(lock['files']) == set(SOURCES), 'missing or unknown source files')
    for name, path in SOURCES.items():
        entry = lock['files'][name]
        expected = 'https://raw.githubusercontent.com/tdlib/td/' + lock['commit'] + '/' + path
        require(isinstance(entry, dict) and set(entry) == {'url','sha256','size'} and entry['url'] == expected, 'invalid pinned path: ' + name)
        require(isinstance(entry['sha256'], str) and re.fullmatch(r'[0-9a-f]{64}', entry['sha256']) and type(entry['size']) is int and 0 < entry['size'] <= 32*1024*1024, 'invalid digest/size: ' + name)
    return lock


CXX_TRIVIA = re.compile(rb"""//[^\n]*|/\*[\s\S]*?\*/|/\*|"(?:\\.|[^"\\\n])*"|'(?:\\.|[^'\\\n])*'|["']""", re.DOTALL)
TL_TRIVIA = re.compile(rb'//[^\n]*|/\*[\s\S]*?\*/|/\*')


def cleaned(source, keep_line_comments=False):
    if keep_line_comments and b'/*' not in source:
        return source
    def replacement(match):
        value = match[0]
        if value in (b'\x22', b'\x27'):
            raise ValueError('unterminated quoted literal')
        if value == b'/*':
            raise ValueError('unterminated block comment')
        if value.startswith(b'//') and keep_line_comments:
            return value
        return (b' ' if value.startswith(b'/') else b'~') + b'\n' * value.count(b'\n')
    return (TL_TRIVIA if keep_line_comments else CXX_TRIVIA).sub(replacement, source)


def source_layer(data):
    found = set()
    for line in cleaned(data, True).split(b'\n'):
        prefix = line.strip()
        if not prefix.startswith(b'//'):
            continue
        tokens = prefix[2:].split()
        if tokens[:1] == [b'LAYER']:
            require(len(tokens) == 2 and re.fullmatch(rb'[+]?[0-9]+', tokens[1]), 'malformed API layer marker')
            found.add(int(tokens[1]))
    require(len(found) == 1 and 0 < min(found) < 2**31, 'missing, ambiguous or invalid API layer')
    return found.pop()


def header_layer(data):
    tokens, line = [], 1
    for m in re.finditer(rb'\n|[A-Za-z_][A-Za-z_0-9]*|[0-9][A-Za-z_0-9]*|[^\s]', cleaned(data)):
        if m[0] == b'\n':
            line += 1
        else:
            tokens.append((m[0], line))
    tokens += [(b'', line + 1)] * 4
    found = set()
    for i, (name, line) in enumerate(tokens):
        if name != b'MTPROTO_LAYER':
            continue
        macro = i >= 2 and tokens[i-2][0] == b'#' and tokens[i-1] == (b'define', line)
        pos = i + 1
        if not macro:
            if (i and tokens[i-1][0] not in {b'int32', b'int32_t', b'int', b'long', b'auto'}) or tokens[pos][0] != b'=':
                continue
            pos += 1
        value, value_line = tokens[pos]
        tail, tail_line = tokens[pos+1]
        require(re.fullmatch(rb'[1-9][0-9]*', value) and
                (value_line == line and (value_line != tail_line or tail == b';') if macro else tail == b';'),
                'invalid or non-decimal Version.h layer')
        found.add(int(value))
    require(len(found) == 1 and 0 < min(found) < 2**31, 'missing, ambiguous or invalid Version.h layer')
    return found.pop()


def verify(lock, api_path, mt_path, version_path):
    api, mt, version = [Path(p).read_bytes() for p in (api_path, mt_path, version_path)]
    prefix = ('// LAYER ' + str(lock['layer']) + '\n').encode('ascii')
    require(api.startswith(prefix), 'missing normalized layer prefix')
    for name, data in [('telegram_api.tl',api[len(prefix):]),('mtproto_api.tl',mt),('Version.h',version)]:
        item = lock['files'][name]
        require(len(data) == item['size'] and hashlib.sha256(data).hexdigest() == item['sha256'], 'source size or SHA mismatch: ' + name)
    require(source_layer(api) == lock['layer'], 'API layer mismatch')
    require(header_layer(version) == lock['layer'], 'Version.h layer mismatch')



def main(argv):
    if len(argv) == 3 and argv[1] == 'version-url':
        print(load(argv[2])['files']['Version.h']['url'])
    elif len(argv) == 4 and argv[1] == 'no-downgrade':
        lock = load(argv[2])
        require(lock['layer'] >= source_layer(Path(argv[3]).read_bytes()), 'downgrade of current runtime layer')
    elif len(argv) == 6 and argv[1] == 'verify':
        lock = load(argv[2]); verify(lock,*argv[3:]); print('verified TDLib',lock['commit'],'layer',lock['layer'])
    else:
        raise ValueError('usage: version-url LOCK | verify LOCK NORMALIZED_API MT VERSION_HEADER')


if __name__ == '__main__':
    try:
        main(sys.argv)
    except (OSError,ValueError,TypeError) as err:
        sys.exit('tdlib snapshot: ' + str(err))
