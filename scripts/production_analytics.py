"""Local entry point and transport for the site analytics EnvironmentFile reference."""
import argparse
import base64
import importlib
import json
from pathlib import Path
import re
import shlex
import subprocess
import sys
import zlib

import analytics_origin as origin
import production_ssh
import release_contract as contract

HERE = Path(__file__).resolve().parent
ROOT = HERE.parent
HEX = r'[0-9a-f]{64}'


def require(ok, reason):
    if not ok:
        raise ValueError(reason)


def request(locale, overlay=origin.CURRENT):
    first = importlib.import_module('first-production')
    identity = first.IDENTITY.load_identity(ROOT / 'production/identity.json')
    profile = next(p for p in identity['locales'] if p['locale'] == locale)
    services = {p['systemd_service']: p['environment_file'] for p in identity['locales']
                if p['production_state'] == 'live'}
    require(all(re.fullmatch(r'[a-zA-Z0-9][a-zA-Z0-9_-]*\.service', s)
                for s in [*services, profile['systemd_service']]), 'service')
    require(re.fullmatch(r'[a-zA-Z0-9][a-zA-Z0-9.-]*', profile['origin_ssh_alias'])
            and all(re.fullmatch(r'/etc/go-tour/[a-zA-Z0-9._-]+\.env', path)
                    for path in [*services.values(), profile['environment_file']])
            and re.fullmatch(r'/data/[a-zA-Z0-9_-]+', profile['data_root'])
            and re.fullmatch(origin.OVERLAY, overlay), 'paths')
    assets = Path(identity['shared']['shared_assets_origin_root'])
    template = (HERE / 'analytics-consent.html').read_bytes().decode()
    v5 = (HERE / 'analytics-consent-v5.html').read_bytes()
    require(origin.sha(v5) == 'fab2839939d8e8c4f96b909fcf577b226755bb8a29f4687887de7184563f3829', 'V5')
    return dict(profile=profile, services=services, template=template, v5=v5.decode(),
                overlay=str(Path(profile['environment_file']).parent / overlay),
                assets_lock=str(assets.parent / '.assets-go-dev.deploy.lock'),
                assets_root=str(assets), ads=first.publication_policy(locale)['tour_ads_enabled'],
                authority=origin.fingerprint(identity, template, origin.sha(v5), (HERE / 'analytics_origin.py').read_text(),
                                             Path(__file__).read_text(), contract.LIVE_PRIOR_CHECK))


def reload_payload(locale):
    # Send the same code and the current profile via the existing SSH invocation.
    # No origin secrets or CLI-supplied shell fragments are present.
    code = (HERE / 'analytics_origin.py').read_text()
    code += '\nimport sys\ndeployment(' + repr(request(locale)) + ', *sys.argv[1:])\n'
    return base64.b64encode(zlib.compress(code.encode())).decode()


def build_input(args, req):
    path = Path(args.build)
    require(path.is_absolute() and path.resolve(strict=True) == path and path.is_dir()
            and ROOT not in path.parents and path != ROOT, 'build directory')
    proof = contract.inspect_input(path, kind='build')
    content = proof['content']
    require(proof['locale'] == args.locale and proof['input_identity'] == args.build_identity
            and proof['origin'] == req['profile']['production_public_url'].rstrip('/')
            and {'/', '/translation/'} <= set(content['canonical_routes']), 'build identity or routes')
    page = content['pages']['/translation/']
    data = (path / '_content' / page).read_bytes()
    require(origin.sha(data) == content['files'][page] and data.count(b'<section id="privacy"') == 1
            and data.count(b'data-project-privacy-revoke') == 1, 'privacy disclosure')
    req['assets'] = origin.sha(contract.manifest_bytes(content))


def parse(argv):
    parser = argparse.ArgumentParser(allow_abbrev=False)
    parser.add_argument('action', choices=('check', 'verify', 'install', 'withdraw'))
    parser.add_argument('--locale', required=True)
    parser.add_argument('--overlay', default=origin.CURRENT)
    parser.add_argument('--from-overlay')
    parser.add_argument('--build')
    parser.add_argument('--build-identity')
    parser.add_argument('--expect')
    parser.add_argument('--token')
    parser.add_argument('--apply', action='store_true')
    args = parser.parse_args(argv)
    flags = [v.partition('=')[0] for v in argv if v.startswith('--')]
    if (len(set(flags)) != len(flags) or args.apply != (args.action in ('install', 'withdraw'))
            or (args.action == 'install') != (args.expect is not None)
            or (args.action == 'withdraw') != (args.token is not None)
            or (args.build is None) != (args.build_identity is None)
            or (args.action != 'check' and (args.action == 'install') != (args.build is not None))
            or any(v is not None and not re.fullmatch(HEX, v) for v in (args.expect, args.token, args.build_identity))):
        parser.error('invalid or repeated arguments for operation')
    if not re.fullmatch(origin.OVERLAY, args.overlay) or (args.overlay == origin.V5 and args.build is not None):
        parser.error('invalid target for operation')
    if args.from_overlay is not None and (
            args.action not in ('check', 'install') or not re.fullmatch(origin.OVERLAY, args.from_overlay)
            or args.from_overlay == args.overlay or not origin.current_version(args.overlay)):
        parser.error('invalid version switch')
    return args


def transmit(req):
    code = (HERE / 'analytics_origin.py').read_bytes() + b'\nrun(' + repr(req).encode() + b')\n'
    driver = ("import hashlib,sys\ns=sys.stdin.buffer.read()\n"
              "if hashlib.sha256(s).hexdigest() != %r: sys.exit(78)\n"
              "exec(compile(s,'analytics-origin','exec'))" % origin.sha(code))
    host = req['profile']['origin_ssh_alias']
    cmd = ['ssh', *production_ssh.CONNECTION_OPTIONS, '-T', '-o', 'StrictHostKeyChecking=yes',
           '-o', 'UpdateHostKeys=no', '-o', 'ControlPath=none', '-o', 'ForwardAgent=no',
           '-o', 'ClearAllForwardings=yes', host, '/usr/bin/python3 -I -B -c ' + shlex.quote(driver)]
    # Never retry a mutation, and never echo arbitrary SSH stdout/stderr.
    result = subprocess.run(cmd, input=code, capture_output=True, timeout=660, check=True)
    return json.loads(result.stdout)


def validate(result, req):
    stop = result['stop']
    if stop == 'FAILED':
        require(set(result) == {'stop', 'reason', 'mutation'} and result['mutation'] in ('unknown', 'none')
                and re.fullmatch('[a-zA-Z_]{1,48}', result['reason']), 'invalid failure')
        return
    action = req['action']
    state = result['state']
    valid = {'check': {'READY', 'PENDING', 'ACTIVE'}, 'verify': {'ACTIVE'},
             'install': {'INSTALLED_PENDING', 'NO_CHANGE'}, 'withdraw': {'WITHDRAWN'}}
    require(stop in valid[action] and state in {'READY', 'PENDING', 'ACTIVE'}
            and (state == stop or (stop == 'INSTALLED_PENDING' and state == 'PENDING')
                 or (stop == 'NO_CHANGE' and state != 'READY') or (stop == 'WITHDRAWN' and state == 'READY'))
            and result['mutation'] == ('known' if stop in ('INSTALLED_PENDING', 'WITHDRAWN') else 'none'),
            'outcome')
    fields = {'stop', 'state', 'mutation', 'runtime', 'reload', 'consumers', 'reference', 'pid', 'start'}
    hashes = {'base', 'unit', 'prior', 'overlay'}
    previous = result.get('previous')
    reference = None if state == 'READY' else origin.sha(origin.reference(req['overlay']))
    if previous is not None:
        require(state != 'ACTIVE' and re.fullmatch(origin.OVERLAY, previous)
                and previous != Path(req['overlay']).name and origin.current_version(Path(req['overlay']).name)
                and result['previous_template'] == origin.sha(origin.template_for(req, previous).encode()), 'previous')
        fields.add('previous')
        hashes.update(('previous_overlay', 'previous_template'))
        if state == 'READY':
            require(req.get('from_overlay') == previous or stop == 'WITHDRAWN', 'unrequested switch')
            reference = origin.sha(origin.reference(str(Path(req['overlay']).with_name(previous))))
    require(not req.get('from_overlay') or (previous == req['from_overlay'] and
            stop in ('READY', 'INSTALLED_PENDING')), 'switch source')
    if state == 'PENDING':
        fields.add('created')
        hashes.add('build')
        require(result['created'] in (('S',) if previous else ('D', 'F')), 'ownership')
    if action == 'check' and req['build']:
        hashes.add('binding')
    if stop == 'INSTALLED_PENDING':
        hashes.add('token')
    require(set(result) == fields | hashes and all(re.fullmatch(HEX, result[k]) for k in hashes)
            and all(type(result[k]) is int and result[k] > 0 for k in ('pid', 'start'))
            and result['runtime'] in ('overlay', 'other', 'base')
            and (result['runtime'] == 'overlay') == (state == 'ACTIVE')
            and result['reload'] in ('yes', 'no') and isinstance(result['consumers'], list)
            and set(result['consumers']) <= set(req['services'])
            and (req['profile']['systemd_service'] in result['consumers']) == (state == 'ACTIVE')
            and result['reference'] == reference,
            'unexpected fields')


def main(argv):
    args = parse(argv)
    failure = dict(stop='FAILED', mutation='none', reason='LOCAL_INPUT')
    try:
        req = request(args.locale, args.overlay)
        require(req['profile']['production_state'] == 'live', 'live only')
        req.update(action=args.action, from_overlay=args.from_overlay, token=args.token, expect=args.expect,
                   build=args.build_identity, prior_script=contract.LIVE_PRIOR_CHECK)
        if args.build is not None:
            build_input(args, req)
        failure.update(reason='UNCONFIRMED_SSH', mutation='unknown' if args.apply else 'none')
        result = transmit(req)
        validate(result, req)
        result.update(locale=args.locale, service=req['profile']['systemd_service'],
                      hostname=req['profile']['production_hostname'],
                      template=origin.sha(origin.template_for(req, req['overlay']).encode()))
    except (Exception, KeyboardInterrupt):
        result = failure
    print(json.dumps(result, sort_keys=True))
    return int(result['stop'] == 'FAILED')


if __name__ == '__main__':
    sys.exit(main(sys.argv[1:]))
