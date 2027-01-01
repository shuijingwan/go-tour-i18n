"""Offline CLI + transmitted origin program. Never call SSH, PID 1 or the network."""
import ast
import base64
import contextlib
import fcntl
import io
import json
import os
from pathlib import Path
import shlex
import stat
import subprocess
import sys
import tempfile
import types
import unittest
from unittest import mock
import zlib

import analytics_origin as origin
import production_analytics as cli

HERE = Path(__file__).resolve().parent
TEMPLATE = (HERE / 'analytics-consent.html').read_bytes()
GA = b'G-SYNTHETIC'
BD = b'a1' * 16
CMP = b'\n<script src="https://fundingchoicesmessages.google.com/i/pub-12345"></script>\n'
AD = b'<script src="https://pagead2.googlesyndication.com/pagead/js/adsbygoogle.js?client=ca-pub-12345"></script>'
LEGACY = b'googletagmanager.com/gtag/js?id=' + GA + b' ' + GA + b' hm.baidu.com/hm.js?' + BD
NEW = TEMPLATE.split(origin.OPEN)[0].replace(b'REPLACE_GA4_ID', GA) + origin.OPEN + CMP + origin.CLOSE + b'\n'
LEGACY_NAME = 'analytics-site-v2.env'
CURRENT = 'analytics-site-v2-ga4.env'
NEXT = 'analytics-site-v2-ga4-2.env'
UPDATED = NEW.replace(b'TOUR_ANALYTICS.', b'TOUR_ANALYTICS (ga4-2).')
V5 = ((HERE / 'analytics-consent-v5.html').read_bytes().split(origin.OPEN)[0]
      .replace(b'REPLACE_GA4_ID', GA).replace(b'REPLACE_BAIDU_ID', BD)
      + origin.OPEN + CMP + origin.CLOSE + b'\n')
# The shared legacy base remains inert beneath the new reference.
OLD = V5
BUILD = 'a' * 64
PROFILES = {p['locale']: p for p in json.loads((HERE.parent / 'production/identity.json').read_bytes())['locales']}
SERVICE = PROFILES['en-GB']['systemd_service']


def write(path, data, mode=0o644):
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_bytes(data)
    path.chmod(mode)


def assignment(key, data):
    return key + b'="' + data.replace(b'\\', b'\\\\').replace(b'"', b'\\"') + b'"\n'


def isolated(root, program, req, args=()):
    """Map the actual profile into an SSD tree. Mock only OS identities and commands."""
    ns = {}
    exec(program, ns)
    system = root / 'etc/systemd/system'
    proc = root / 'proc'
    state = json.loads((root / 'manager.json').read_bytes())
    p = req['profile']
    for obj, keys in ((p, ['current', 'deployment_lock', 'environment_file', 'releases_root', 'data_root']),
                      (req, ['overlay', 'assets_root', 'assets_lock'])):
        for k in keys:
            obj[k] = str(root / obj[k].lstrip('/'))
    req['services'] = {unit: str(root / base.lstrip('/')) for unit, base in req['services'].items()}
    ns.update(ROOT=(os.getuid(), os.getgid()), FS_ROOT=root, SYSTEM=system, PROC=proc,
              pwd=types.SimpleNamespace(getpwnam=lambda _: types.SimpleNamespace(pw_uid=os.getuid())))
    real_command = ns['command']

    def command(cmd, data=None):
        if cmd[0] == 'bash':
            # Exercise the shared real predecessor shell, including sha256sum -c.
            stub = ('systemctl(){ if [[ $1 == show ]]; then echo MainPID=' + state[p['systemd_service']]['MainPID']
                    + '; else echo active; fi; }\n')
            return real_command(cmd, stub.encode() + data.replace(b'/proc/', str(proc).encode() + b'/'))
        assert cmd[:2] == ['systemctl', 'show']
        fields = [x.split('=')[1] for x in cmd if x.startswith('--property=')]
        names = [x for x in cmd if x.endswith('.service')]
        rows = []
        for name in names or ['manager']:
            values = state[name]
            rows.append('\n'.join(k + '=' + values[k].replace(') /', ')\nEnvironmentFiles=/')
                                   for k in fields))
        return ('\n\n'.join(rows) + '\n').encode()

    ns['command'] = command
    # Inject a new shared declaration at each of the two locked checkpoints.
    if (root / 'type-at-lock').exists():
        prior = ns['Site'].prior

        def change_after_lock(self, snap):
            prior(self, snap)
            if self.lock_id is not None:
                write(system / 'service.d/zz-env.conf', origin.reference('/other.env'))
        ns['Site'].prior = change_after_lock
    if (root / 'bad-owner').exists():
        # Keep the operator authorized and change only the base file's owner.
        real_fstat = os.fstat
        inode = Path(p['environment_file']).stat().st_ino

        def wrong_owner(fd):
            result = real_fstat(fd)
            if result.st_ino == inode:
                return types.SimpleNamespace(st_mode=result.st_mode, st_nlink=1, st_size=result.st_size,
                                             st_uid=os.getuid() + 1, st_gid=os.getgid())
            return result
        ns['os'] = types.SimpleNamespace(**dict(vars(os), fstat=wrong_owner))
    if (root / 'race').exists() or (root / 'type-at-commit').exists():
        original = ns['Site'].prepare

        def race(self, snap):
            result = original(self, snap)
            if (root / 'type-at-commit').exists():
                write(system / 'service.d/zz-env.conf', origin.reference('/other.env'))
            else:
                path = Path(self.p['environment_file'])
                path.write_bytes(path.read_bytes() + b'\n')
            return result
        ns['Site'].prepare = race
    if (root / 'interrupt').exists():
        def interrupt(src, dst):
            raise KeyboardInterrupt()
        ns['move_new'] = interrupt
    if (root / 'occupied').exists():
        rename = ns['move_new']

        def occupy(src, dst):
            dst.mkdir()
            write(dst / 'other', b'keep')
            rename(src, dst)
        ns['move_new'] = occupy
    if args:
        ns['deployment'](req, *args)
    else:
        ns['run'](req)


def fake_ssh(root):
    assert sys.argv[-2] == 'aliyun'
    driver = shlex.split(sys.argv[-1])
    data = sys.stdin.buffer.read()
    assert driver[:4] == ['/usr/bin/python3', '-I', '-B', '-c'] and origin.sha(data) in driver[4]
    program, invocation = data.decode().rsplit('\nrun(', 1)
    req = ast.literal_eval(invocation.rstrip()[:-1])
    # Map the path-dependent digest back to the path in the submitted profile.
    remote = Path(req['overlay'])
    output = io.StringIO()
    with contextlib.redirect_stdout(output):
        isolated(root, program, req)
    text = output.getvalue()
    for name in (remote.name, LEGACY_NAME, CURRENT, NEXT):
        text = text.replace(origin.sha(origin.reference(str(Path(req['overlay']).with_name(name)))),
                            origin.sha(origin.reference(str(remote.with_name(name)))))
    print(text, end='')
    if (root / 'disconnect').exists():
        print('untrusted SSH output ' + GA.decode())
        raise SystemExit(255)


class AnalyticsCLI(unittest.TestCase):
    def setUp(self):
        self.addCleanup(os.umask, os.umask(0o022))
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = r = Path(tmp.name)
        self.bin = r / 'bin'
        self.system = r / 'etc/systemd/system'
        self.unit = self.system / SERVICE
        self.drop = self.system / (SERVICE + '.d')
        self.ref = self.drop / origin.REFERENCE
        self.base = r / 'etc/go-tour/go-tour.env'
        self.overlay = self.base.with_name(CURRENT)
        self.lock = r / PROFILES['en-GB']['deployment_lock'].lstrip('/')
        self.assets = r / 'data/wwwroot/assets-go-dev.shuijingwanwq.com'
        write(self.assets / 'SHA256SUMS', b'')
        write(self.base, assignment(origin.ANALYTICS, OLD) + assignment(origin.AD, AD), 0o600)
        write(self.overlay, assignment(origin.ANALYTICS, NEW), 0o600)
        self.state = {'manager': {'GeneratorsStartTimestampMonotonic': '30', 'GeneratorsFinishTimestampMonotonic': '32'}}
        write(r / 'proc/sys/kernel/random/boot_id', b'fixture')
        for index, profile in enumerate(PROFILES.values(), 100):
            name = profile['systemd_service']
            self.state[name] = dict(Id=name, User=profile['service_user'], MainPID=str(index),
                                    ExecMainStartTimestampMonotonic='41', ActiveState='active', SubState='running',
                                    LoadState='loaded', FragmentPath=str(self.system / name), DropInPaths='',
                                    EnvironmentFiles=str(self.base) + ' (ignore_errors=no)', NeedDaemonReload='no',
                                    UnsetEnvironment='', PAMName='')
        self.site('en-GB')
        self.site('zh-CN', direct=False, active=True)
        self.site('de-DE', direct=False)
        self.site('sw-TZ')
        for name in self.state.keys() - {'manager'}:
            if not (self.system / name).exists():
                write(self.system / name, origin.reference(str(self.base)))
        self.build = r / 'build'
        page = b'<section id="privacy"><button data-project-privacy-revoke></button></section>'
        write(self.build / '_content/site/disclosure.html', page)
        # The Go bridge is replaced for the synthetic profiles only.
        go = """#!/usr/bin/env python3
import json, sys, pathlib
p=pathlib.Path(__file__).parent.parent
locale=(p/'locale').read_text()
if 'policy' in sys.argv:
    local=locale in ('zh-CN','de-DE')
    advertising='go-local' if local else 'ads-unsupported' if locale=='sw-TZ' else 'standard'
    print(json.dumps(dict(locale=locale, advertising=advertising, tour_ads_enabled=advertising=='standard',
                          publication='go-local' if local else 'standard')))
else:
    assert 'release-contract' in sys.argv and '--current' in sys.argv
    print((p/'proof').read_text())
"""
        write(self.bin / 'go', go.encode(), 0o755)
        write(self.bin / 'ssh', ('#!/bin/sh\nexec ' + shlex.join([sys.executable, '-B', __file__, 'ssh']) +
                                 ' "$@"\n').encode(), 0o755)
        self.page_sha = origin.sha(page)
        self.row = self.state[SERVICE]

    def site(self, locale, direct=True, active=False, release='old'):
        p = PROFILES[locale]
        unit = p['systemd_service']
        row = self.state[unit]
        current = self.root / p['current'].lstrip('/')
        prior = current.parent / 'releases' / release
        historical = release == 'old' and not active
        binary = b'#!/bin/sh\necho \'{"content":{"locale":"' + locale.encode() + b'","origin":"' + p['production_public_url'].rstrip('/').encode() + b'"}}\'\n'
        write(prior / 'bin/tour', binary, 0o755)
        write(prior / 'release.json', json.dumps(dict(locale=locale, schema_version=2 if historical else 3,
                                                      release=release)).encode())
        write(prior / 'SHA256SUMS', ''.join(origin.sha((prior / f).read_bytes()) + '  ' + f + '\n'
                                              for f in ['bin/tour', 'release.json']).encode())
        current.unlink(missing_ok=True)
        current.symlink_to(prior)
        proc = self.root / 'proc' / row['MainPID']
        write(proc / 'stat', b'12 (tour) S ' + b'0 ' * 18 + b'42\n')
        write(proc / 'environ', b'TOUR_ANALYTICS=' + (NEW if active else LEGACY) + b'\0TOUR_AD_HTML=' + AD + b'\0')
        (proc / 'exe').unlink(missing_ok=True)
        (proc / 'exe').symlink_to(prior / 'bin/tour')
        row['ExecStart'] = '{ path=' + str(current / 'bin/tour') + ' ; argv[]=tour ; }'
        fragment = self.system / unit
        drop = self.system / (unit + '.d')
        if not fragment.exists():
            write(fragment, b'[Unit]\nDefaultDependencies=no\n[Service]\nExecStart=/bin/true\n' +
                  (origin.reference(str(self.base)) if direct else b''))
            if not direct:
                write(drop / 'analytics.conf', origin.reference(str(self.base)))
                row['DropInPaths'] = str(drop / 'analytics.conf')
        if active and str(self.overlay) not in row['EnvironmentFiles']:
            ref = drop / origin.REFERENCE
            if not ref.exists():
                write(ref, origin.reference(str(self.overlay)))
            row['DropInPaths'] = (row['DropInPaths'] + ' ' + str(ref)).strip()
            row['EnvironmentFiles'] += ' ' + str(self.overlay) + ' (ignore_errors=no)'
            row['NeedDaemonReload'] = 'no'

    def save(self):
        write(self.root / 'manager.json', json.dumps(self.state).encode())

    def invoke(self, *args, locale='en-GB', build=False, fail=False, parse=False):
        self.save()
        write(self.root / 'locale', locale.encode())
        if build:
            args += ('--build', str(self.build), '--build-identity', BUILD)
            page = 'site/disclosure.html'
            proof = dict(result='PASS', kind='build', input_identity=BUILD, locale=locale,
                         origin=PROFILES[locale]['production_public_url'].rstrip('/'),
                         content=dict(canonical_routes=['/', '/translation/'], pages={'/translation/': page},
                                      files={page: self.page_sha}, shared_assets={}))
            write(self.root / 'proof', json.dumps(proof).encode())
        result = subprocess.run([sys.executable, '-B', HERE / 'production_analytics.py', *args, '--locale', locale],
                                env={**os.environ, 'PATH': str(self.bin) + os.pathsep + os.environ['PATH']},
                                capture_output=True, text=True, timeout=20)
        for value in (GA, BD, CMP, AD):
            self.assertNotIn(value.decode(), result.stdout + result.stderr)
        self.assertEqual(result.returncode, 2 if parse else 1 if fail else 0, result.stdout + result.stderr)
        if parse:
            self.assertEqual(result.stdout, '')
        else:
            response = json.loads(result.stdout)
            self.assertEqual(response['stop'] == 'FAILED', fail)
            return response

    def install(self, locale='en-GB', **kwargs):
        check = self.invoke('check', locale=locale, build=True)
        return self.invoke('install', '--apply', '--expect', check['binding'], locale=locale, build=True, **kwargs)

    def withdraw(self, token, **kwargs):
        return self.invoke('withdraw', '--apply', '--token', token, **kwargs)

    def guard(self, locale, phase='before'):
        self.save()
        first = __import__('first-production')
        with mock.patch.object(first, 'publication_policy', return_value={'tour_ads_enabled': locale == 'en-GB'}):
            code = zlib.decompress(base64.b64decode(cli.reload_payload(locale))).decode()
        program, call = code.rsplit('\ndeployment(', 1)
        req = ast.literal_eval(call.split(', *sys.argv')[0])
        output = io.StringIO()
        with contextlib.redirect_stdout(output):
            isolated(self.root, program, req, (phase, PROFILES[locale]['systemd_service'], str(self.root / 'staging')))
        return output.getvalue().strip()

    def use_google_base(self):
        write(self.base, assignment(origin.ANALYTICS, NEW) + assignment(origin.AD, AD), 0o600)
        for locale in ('en-GB', 'de-DE'):
            pid = self.state[PROFILES[locale]['systemd_service']]['MainPID']
            write(self.root / 'proc' / pid / 'environ', b'TOUR_ANALYTICS=' + NEW + b'\0TOUR_AD_HTML=' + AD + b'\0')

    def test_live_base_only_reload_guard(self):
        with self.assertRaisesRegex(SystemExit, 'BASE_TEMPLATE'):
            self.guard('en-GB')
        self.use_google_base()
        for locale in ('en-GB', 'de-DE'):
            for phase in ('before', 'after'):
                self.assertRegex(self.guard(locale, phase), '^BASE_ONLY-[0-9a-f]{64}$')
        before = self.base.read_bytes()
        for altered in (before.replace(GA, b'G-OTHER'), before.replace(b'12345', b'12346')):
            self.base.write_bytes(altered)
            with self.assertRaisesRegex(SystemExit, 'LOADED_PROCESS_DRIFT'):
                self.guard('en-GB')
        self.base.write_bytes(before)
        self.row['NeedDaemonReload'] = 'yes'
        with self.assertRaisesRegex(SystemExit, 'UNRELATED_RELOAD'):
            self.guard('en-GB')
        self.row['NeedDaemonReload'] = 'no'
        self.row['FragmentPath'] = '/usr/lib/systemd/system/' + SERVICE
        with self.assertRaisesRegex(SystemExit, 'SERVICE_IDENTITY'):
            self.guard('en-GB')
        self.row['FragmentPath'] = str(self.unit)
        extra = self.drop / 'extra.conf'
        write(extra, origin.reference('/extra.env'))
        with self.assertRaisesRegex(SystemExit, 'DROPIN_ORDER'):
            self.guard('en-GB')
        extra.unlink()
        self.row['DropInPaths'] = str(extra)
        with self.assertRaisesRegex(SystemExit, 'LOADED_ORDER'):
            self.guard('en-GB')
        self.row['DropInPaths'] = ''
        self.row['EnvironmentFiles'] += ' /extra.env (ignore_errors=no)'
        with self.assertRaisesRegex(SystemExit, 'LOADED_ORDER'):
            self.guard('en-GB', 'after')

    def test_base_only_disk_changes_at_loaded_paths(self):
        # The manager still reports the original base file and no reload.
        original = self.unit.read_bytes()
        self.unit.write_bytes(original + b'EnvironmentFile=/extra.env\n')
        with self.assertRaisesRegex(SystemExit, 'UNIT_ORDER'):
            self.guard('en-GB')
        self.unit.write_bytes(original)
        row = self.state[PROFILES['de-DE']['systemd_service']]
        base = Path(row['DropInPaths'])
        late = base.with_name('zz-base.conf')
        base.rename(late)
        row['DropInPaths'] = str(late)
        self.use_google_base()
        self.assertTrue(self.guard('de-DE').startswith('BASE_ONLY-'))
        late.write_bytes(late.read_bytes() + b'EnvironmentFile=/extra.env\n')
        with self.assertRaisesRegex(SystemExit, 'BASE_DROPIN'):
            self.guard('de-DE')

    def test_peer_declarations_at_unchanged_paths_and_mtimes(self):
        other = self.base.with_name('other.env')
        for locale, version in (('sw-TZ', None), ('de-DE', None), ('zh-CN', CURRENT), ('zh-CN', LEGACY_NAME)):
            with self.subTest(locale=locale, version=version):
                if version == LEGACY_NAME:
                    self.legacy_active(locale)
                unit = PROFILES[locale]['systemd_service']
                row = self.state[unit]
                direct = not row['DropInPaths']
                path = self.system / unit if direct else Path(row['DropInPaths'].split()[0])
                reason = 'UNIT_ORDER' if direct else 'BASE_DROPIN'
                before = path.read_bytes()
                binding = self.invoke('check', build=True)['binding']
                original = path.stat()
                path.write_bytes(before.replace(str(self.base).encode(), str(other).encode()))
                os.utime(path, ns=(original.st_atime_ns, original.st_mtime_ns))
                self.assertEqual(path.stat().st_mtime_ns, original.st_mtime_ns)
                self.assertEqual(self.invoke('check', fail=True)['reason'], reason)
                failed = self.invoke('install', '--apply', '--expect', binding, build=True, fail=True)
                self.assertEqual((failed['reason'], failed['mutation']), (reason, 'none'))
                self.assertFalse(self.ref.exists() or self.lock.exists())
                with self.assertRaisesRegex(SystemExit, reason):
                    self.guard('en-GB')
                # Even matching PID 1 and disk cannot replace the registered base.
                files = row['EnvironmentFiles']
                row['EnvironmentFiles'] = files.replace(str(self.base), str(other))
                with self.assertRaisesRegex(SystemExit, reason):
                    self.guard('en-GB')
                row['EnvironmentFiles'] = files
                path.write_bytes(before)

    def test_peer_order_reference_and_withdrawal(self):
        token = self.install()['token']
        peer = self.state['go-tour.service']
        for field, changed in (
                ('DropInPaths', ' '.join(reversed(peer['DropInPaths'].split()))),
                ('EnvironmentFiles', str(self.overlay)+' (ignore_errors=no) '+str(self.base)+' (ignore_errors=no)'),
                ('EnvironmentFiles', peer['EnvironmentFiles'].replace('=no', '=yes')),
                ('FragmentPath', str(self.unit)), ('NeedDaemonReload', 'yes')):
            with self.subTest(field=field):
                with mock.patch.dict(peer, {field: changed}):
                    self.assertEqual(self.withdraw(token, fail=True)['mutation'], 'none')
                    self.assertTrue(self.ref.exists())
        path = Path(peer['DropInPaths'].split()[0])
        original = path.read_bytes()
        path.write_bytes(origin.reference('/other.env'))
        self.assertEqual(self.withdraw(token, fail=True)['reason'], 'BASE_DROPIN')
        path.write_bytes(original)
        self.assertEqual(self.withdraw(token)['stop'], 'WITHDRAWN')

    def test_first_production_and_other_live_reload_guard(self):
        first = __import__('first-production')
        identity = first.IDENTITY.load_identity(HERE.parent / 'production/identity.json')
        profile = next(p for p in identity['locales'] if p['locale'] == 'en-GB')
        profile['production_state'] = 'first-production'
        self.unit.unlink()
        previous = self.state.pop(SERVICE)
        with mock.patch.object(first.IDENTITY, 'load_identity', return_value=identity):
            with self.assertRaisesRegex(SystemExit, 'BASE_TEMPLATE'):
                self.guard('en-GB', 'first')
            self.state[SERVICE] = previous
            self.use_google_base()
            expected = self.guard('en-GB', 'first')
            # Apply the same isolated path mapping used by the manager and process.
            local = dict(profile, environment_file=str(self.base), current=str(self.lock.parent / 'current'))
            write(self.unit, first.systemd_unit_text(local).encode())
            for phase in ('first', 'before', 'after'):
                self.assertEqual(self.guard('en-GB', phase), expected)
            other = self.state['go-tour.service']
            other['NeedDaemonReload'] = 'yes'
            with self.assertRaisesRegex(SystemExit, 'OTHER_PENDING'):
                self.guard('en-GB', 'first')
            other['NeedDaemonReload'] = 'no'
            path = Path(other['DropInPaths'].split()[0])
            previous = path.read_bytes()
            path.write_bytes(origin.reference('/other.env'))
            with self.assertRaisesRegex(SystemExit, 'BASE_DROPIN'):
                self.guard('en-GB', 'first')
            path.write_bytes(previous)
            write(self.system / 'go-tour.service.d/extra.conf', origin.reference('/extra.env'))
            with self.assertRaisesRegex(SystemExit, 'OTHER_PENDING'):
                self.guard('en-GB', 'before')

    def test_base_process_migration_and_drift(self):
        env = self.root / 'proc' / self.row['MainPID'] / 'environ'
        for bad in (LEGACY.replace(BD, b'0' * 32), LEGACY.replace(GA, b'G-WRONG'),
                    OLD.replace(CMP, CMP+b' '), OLD.replace(b'loadScript', b'other')):
            write(env, b'TOUR_ANALYTICS=' + bad + b'\0TOUR_AD_HTML=' + AD + b'\0')
            self.invoke('check', fail=True)
        write(env, b'TOUR_ANALYTICS=' + OLD + b'\0TOUR_AD_HTML=' + AD + b'\0')
        self.assertEqual(self.invoke('check')['runtime'], 'base')
        self.assertEqual(self.install()['state'], 'PENDING')

    def test_normal_sequence(self):
        preserved = [self.base, self.overlay, self.unit, self.system / 'go-tour.service.d' / origin.REFERENCE]
        def identities():
            return [(origin.stamp(p.stat()), p.read_bytes()) for p in preserved]
        before = identities()
        self.assertEqual(self.invoke('verify', locale='zh-CN')['state'], 'ACTIVE')
        self.assertEqual(self.install('zh-CN')['stop'], 'NO_CHANGE')
        result = self.invoke('check')
        self.assertEqual((result['state'], result['runtime']), ('READY', 'other'))
        self.assertNotIn('binding', result)
        self.assertFalse(self.drop.exists() or self.lock.exists())
        result = self.install()
        self.assertEqual(result['stop'], 'INSTALLED_PENDING')
        self.assertEqual(self.ref.read_bytes(), origin.reference(str(self.overlay)))
        self.assertEqual(stat.S_IMODE(self.ref.stat().st_mode), 0o644)
        self.assertEqual(self.invoke('check')['state'], 'PENDING')
        self.assertEqual(self.install()['stop'], 'NO_CHANGE')
        self.invoke('verify', fail=True)
        for target in ('de-DE', 'zh-CN'):
            with self.assertRaisesRegex(SystemExit, 'OTHER_PENDING'):
                self.guard(target, 'first')
        staging = self.root / 'staging/release.json'
        for build, date in ((BUILD, '2001'), ('b' * 64, '2099')):
            write(staging, json.dumps(dict(input_build_sha256=build, published_at=date+'-01-01T00:00:00Z')).encode())
            with self.assertRaisesRegex(SystemExit, 'NEW_PUBLISH_REQUIRED'):
                self.guard('en-GB')
        write(staging, json.dumps(dict(input_build_sha256=BUILD, published_at='2099-01-01T00:00:00Z')).encode())
        pending = self.guard('en-GB')
        self.assertTrue(pending.startswith('PENDING-'))
        self.row['NeedDaemonReload'] = 'yes'
        self.assertEqual(self.guard('en-GB'), pending)
        guard = pending.removeprefix('PENDING-')
        self.row['MainPID'] = '500'
        self.site('en-GB', active=True, release='new')
        self.assertEqual(guard, self.guard('en-GB', 'after'))
        self.row['NeedDaemonReload'] = 'yes'
        with self.assertRaisesRegex(SystemExit, 'UNRELATED_RELOAD'):
            self.guard('en-GB')
        self.row['NeedDaemonReload'] = 'no'
        self.assertEqual(self.invoke('verify')['state'], 'ACTIVE')
        self.withdraw(result['token'], fail=True)
        self.assertEqual(self.install()['stop'], 'NO_CHANGE')
        for i in range(2):
            self.row['MainPID'] = str(501+i)
            self.site('en-GB', active=True, release='update-' + str(i))
            self.assertEqual(self.invoke('verify')['state'], 'ACTIVE')
            self.assertEqual(guard, self.guard('en-GB'))
        self.assertEqual(self.install('de-DE')['stop'], 'INSTALLED_PENDING')
        self.assertEqual(identities(), before)

    def test_systemd_analyze_offline(self):
        for name in (SERVICE, PROFILES['de-DE']['systemd_service']):
            write(self.system / (name + '.d') / origin.REFERENCE, origin.reference(str(self.overlay)))
            path = self.system / name if name == SERVICE else self.system / (name + '.d') / 'analytics.conf'
            initial = path.stat()
            for filename in ('go-tour.env', 'other.env'):
                base = str(self.base.with_name(filename))
                path.write_bytes(path.read_bytes().replace(b'go-tour.env', filename.encode()))
                os.utime(path, ns=(initial.st_atime_ns, initial.st_mtime_ns))
                self.assertEqual(self.systemd_files(name), [base, str(self.overlay)])

    def systemd_files(self, name, roots=None):
        # On unprivileged cloud checkouts use a private runtime directory.
        # Verify the same Service fragments and exact EnvironmentFile order.
        scope = ['--user'] if os.geteuid() != 0 and not Path('/run/systemd').is_dir() else []
        result = subprocess.run(['systemd-analyze', 'verify', *scope, '--generators=no', '--man=no', self.system / name],
                                env={'PATH': '/usr/bin:/bin',
                                     'SYSTEMD_UNIT_PATH': os.pathsep.join(map(str, roots or [self.system])),
                                     'TMPDIR': str(self.root), 'XDG_RUNTIME_DIR': str(self.root), 'SYSTEMD_LOG_LEVEL': 'debug'},
                                text=True, capture_output=True)
        self.assertEqual(result.returncode, 0, result.stderr[-1400:])
        files = [s.strip().split(': ', 1)[1] for s in (result.stderr+result.stdout).splitlines()
                 if s.strip().startswith('EnvironmentFile: ')]
        return files

    def type_dropin(self, root=None):
        other = self.base.with_name('other.env')
        write(other, assignment(origin.ANALYTICS, V5) + assignment(origin.AD, b''), 0o600)
        path = (root or self.system) / 'service.d/zz-env.conf'
        write(path, origin.reference(str(other)))
        return path

    def test_type_dropin_systemd_order_and_stale_manager(self):
        self.legacy_active('sw-TZ')
        self.type_dropin()
        for locale, overlay in (('en-GB', None), ('zh-CN', CURRENT), ('sw-TZ', LEGACY_NAME)):
            with self.subTest(locale=locale):
                name = PROFILES[locale]['systemd_service']
                row = self.state[name]
                self.assertEqual(row['NeedDaemonReload'], 'no')
                self.assertNotIn('service.d/zz-env.conf', row['DropInPaths'])
                expected = [str(self.base)]
                if overlay:
                    expected.append(str(self.base.with_name(overlay)))
                self.assertEqual(self.systemd_files(name), expected + [str(self.base.with_name('other.env'))])
                if overlay:
                    self.assertEqual(self.invoke('verify', '--overlay', overlay, locale=locale,
                                                 fail=True)['reason'], 'TYPE_DROPIN')
        for phase in ('before', 'after'):
            with self.assertRaisesRegex(SystemExit, 'TYPE_DROPIN'):
                self.guard('zh-CN', phase)

    def test_type_dropin_roots_and_unrelated_entries(self):
        self.use_google_base()
        roots = [self.root / path for path in ('etc/systemd/system', 'run/systemd/system',
                 'usr/local/lib/systemd/system', 'usr/lib/systemd/system', 'lib/systemd/system')]
        clean = self.guard('en-GB')
        for root in roots:
            folder = root / 'service.d'
            folder.mkdir(parents=True)
            self.assertEqual(self.guard('en-GB'), clean)
            (folder / 'directory.conf').mkdir()
            for name in ('README', 'notes.conf~', 'backup.conf.disabled', '.hidden.conf'):
                write(folder / name, origin.reference('/ignored.env'))
        self.assertEqual(self.systemd_files(SERVICE, roots), [str(self.base)])
        self.assertEqual(self.guard('en-GB'), clean)
        for root in roots:
            with self.subTest(root=root):
                path = self.type_dropin(root)
                self.assertEqual(self.systemd_files(SERVICE, roots),
                                 [str(self.base), str(self.base.with_name('other.env'))])
                with self.assertRaisesRegex(SystemExit, 'TYPE_DROPIN'):
                    self.guard('en-GB')
                path.unlink()
        (self.system / 'service.d/link.conf').symlink_to('README')
        with self.assertRaisesRegex(SystemExit, 'TYPE_DROPIN'):
            self.guard('en-GB')

    def test_type_dropin_blocks_binding_install_switch_and_withdrawal(self):
        for source in (None, LEGACY_NAME):
            if source:
                self.legacy_active('en-GB')
            flags = ('--from-overlay', source) if source else ()
            original = self.ref.stat().st_ino if source else None
            binding = self.invoke('check', *flags, build=True)['binding']
            path = self.type_dropin()
            denied = self.invoke('check', *flags, build=True, fail=True)
            self.assertEqual(denied['reason'], 'TYPE_DROPIN')
            self.assertNotIn('binding', denied)
            result = self.invoke('install', *flags, '--apply', '--expect', binding, build=True, fail=True)
            self.assertEqual((result['reason'], result['mutation']), ('TYPE_DROPIN', 'none'))
            self.assertFalse(self.lock.exists())
            self.assertEqual(self.ref.stat().st_ino if self.ref.exists() else None, original)
            path.unlink()
            pending = self.switch() if source else self.install()
            self.assertEqual(pending['stop'], 'INSTALLED_PENDING')
            installed = origin.stamp(self.ref.stat())
            path = self.type_dropin()
            self.assertEqual(self.invoke('check', fail=True)['reason'], 'TYPE_DROPIN')
            with self.assertRaisesRegex(SystemExit, 'TYPE_DROPIN'):
                self.guard('en-GB')
            result = self.withdraw(pending['token'], fail=True)
            self.assertEqual((result['reason'], result['mutation']), ('TYPE_DROPIN', 'none'))
            self.assertEqual(origin.stamp(self.ref.stat()), installed)
            path.unlink()
            self.assertEqual(self.withdraw(pending['token'])['stop'], 'WITHDRAWN')

    def test_type_dropin_after_lock(self):
        (self.root / 'type-at-lock').touch()
        result = self.install(fail=True)
        self.assertEqual((result['reason'], result['mutation']), ('TYPE_DROPIN', 'unknown'))
        self.assertTrue(self.lock.exists())
        self.assertFalse(self.ref.exists() or (self.system / ('.' + SERVICE + '.analytics-stage')).exists())

    def test_type_dropin_before_exchange(self):
        previous = self.legacy_active('en-GB')
        before = origin.stamp(previous.stat())
        (self.root / 'type-at-commit').touch()
        result = self.switch(fail=True)
        self.assertEqual((result['reason'], result['mutation']), ('TYPE_DROPIN', 'unknown'))
        self.assertTrue(self.lock.exists() and (self.system / ('.' + SERVICE + '.analytics-stage')).exists())
        self.assertEqual(origin.stamp(previous.stat()), before)

    def test_first_production_rejects_type_and_target_only_prefix(self):
        first = __import__('first-production')
        identity = first.IDENTITY.load_identity(HERE.parent / 'production/identity.json')
        profile = next(p for p in identity['locales'] if p['locale'] == 'sw-TZ')
        profile['production_state'] = 'first-production'
        unit = self.system / profile['systemd_service']
        unit.unlink()
        self.state.pop(unit.name)
        self.use_google_base()
        with mock.patch.object(first.IDENTITY, 'load_identity', return_value=identity):
            self.assertTrue(self.guard('sw-TZ', 'first').startswith('BASE_ONLY-'))
            path = self.type_dropin()
            with self.assertRaisesRegex(SystemExit, 'TYPE_DROPIN'):
                self.guard('sw-TZ', 'first')
            self.assertFalse(unit.exists())
            write(unit, first.systemd_unit_text(dict(profile, environment_file=str(self.base))).encode())
            for phase in ('first', 'before'):
                with self.assertRaisesRegex(SystemExit, 'TYPE_DROPIN'):
                    self.guard('sw-TZ', phase)
            path.unlink()
            write(self.system / 'go-tour-sw-.service.d/zz-env.conf', origin.reference('/other.env'))
            with self.assertRaisesRegex(SystemExit, 'PREFIX_DROPIN'):
                self.guard('sw-TZ', 'first')

    def test_withdraw_exact_origin_and_reinstall(self):
        for locale in ('en-GB', 'de-DE'):
            result = self.install(locale)
            folder = self.system / (PROFILES[locale]['systemd_service'] + '.d')
            token = result['token']
            self.withdraw('f' * 64, locale=locale, fail=True)
            status = self.invoke('check', locale=locale)
            self.assertNotIn('token', status)
            self.assertEqual(status['state'], 'PENDING')
            self.assertEqual(self.withdraw(token, locale=locale)['stop'], 'WITHDRAWN')
            self.assertEqual(folder.exists(), locale != 'en-GB')
            if folder.exists():
                self.assertEqual([f.name for f in folder.iterdir()], ['analytics.conf'])
            self.withdraw(token, locale=locale, fail=True)
        self.assertEqual(self.install()['stop'], 'INSTALLED_PENDING')
        self.assertTrue(self.overlay.exists())

    def test_ownership_is_not_content_equality(self):
        write(self.ref, origin.reference(str(self.overlay)))
        self.row['NeedDaemonReload'] = 'yes'
        with self.assertRaisesRegex(SystemExit, 'UNOWNED_PENDING'):
            self.guard('en-GB')
        self.row['NeedDaemonReload'] = 'no'
        self.assertEqual(self.withdraw('0' * 64, fail=True)['reason'], 'UNOWNED_PENDING')
        self.assertTrue(self.ref.is_file())
        self.ref.unlink()
        token = self.install()['token']
        self.ref.rename(self.drop / 'preserved')
        write(self.ref, origin.reference(str(self.overlay)))
        self.withdraw(token, fail=True)
        self.assertTrue(self.ref.exists())

    def test_manager_process_and_predecessor_cas(self):
        args = ('install', '--expect', self.invoke('check', build=True)['binding'], '--apply')
        for obj, key in ((self.row, 'ExecMainStartTimestampMonotonic'),
                         (self.state['manager'], 'GeneratorsStartTimestampMonotonic')):
            saved = obj[key]
            obj[key] = '999'
            self.assertEqual(self.invoke(*args, build=True, fail=True)['reason'], 'APPROVAL_CAS')
            obj[key] = saved
        self.site('en-GB', release='different')
        self.invoke(*args, build=True, fail=True)
        self.assertFalse(self.drop.exists())
        token = self.install()['token']
        self.row['NeedDaemonReload'] = 'yes'
        self.assertEqual(self.invoke('check')['state'], 'PENDING')
        self.row['NeedDaemonReload'] = 'no'
        self.row['DropInPaths'] = str(self.ref)
        self.row['EnvironmentFiles'] += ' ' + str(self.overlay) + ' (ignore_errors=no)'
        self.assertEqual(self.withdraw(token, fail=True)['reason'], 'LOADED_PROCESS_DRIFT')
        self.row['DropInPaths'] = ''
        self.row['EnvironmentFiles'] = str(self.base) + ' (ignore_errors=no)'
        self.state['manager']['GeneratorsStartTimestampMonotonic'] = '99'
        self.withdraw(token, fail=True)
        self.state['manager']['GeneratorsStartTimestampMonotonic'] = '30'
        self.row['MainPID'] = '703'
        self.site('en-GB', release='different')
        self.withdraw(token, fail=True)
        self.assertTrue(self.ref.exists())

    def legacy_active(self, locale):
        self.site(locale, active=True)
        name = PROFILES[locale]['systemd_service']
        row = self.state[name]
        old = self.base.with_name(LEGACY_NAME)
        if not old.exists():
            write(old, assignment(origin.ANALYTICS, V5), 0o600)
        ref = self.system / (name + '.d') / origin.REFERENCE
        write(ref, origin.reference(str(old)))
        row['EnvironmentFiles'] = row['EnvironmentFiles'].replace(str(self.overlay), str(old))
        write(self.root / 'proc' / row['MainPID'] / 'environ',
              b'TOUR_ANALYTICS=' + V5 + b'\0TOUR_AD_HTML=' + AD + b'\0')
        return ref

    def switch(self, locale='en-GB', target=CURRENT, source=LEGACY_NAME, **kwargs):
        flags = ('--overlay', target, '--from-overlay', source)
        check = self.invoke('check', *flags, locale=locale, build=True)
        self.assertEqual((check['state'], check['previous']), ('READY', source))
        return self.invoke('install', *flags, '--apply', '--expect', check['binding'],
                           locale=locale, build=True, **kwargs)

    def test_active_switch_preserves_shared_consumers_and_new_publish(self):
        self.legacy_active('en-GB')
        peer = self.legacy_active('zh-CN')
        preserved = [self.base, self.base.with_name(LEGACY_NAME), self.overlay, peer]
        before = [(origin.stamp(f.stat()), f.read_bytes()) for f in preserved]
        for locale in ('zh-CN', 'en-GB'):
            old = self.invoke('verify', '--overlay', LEGACY_NAME, locale=locale)
            self.assertEqual(len(old['consumers']), 2)
            self.assertEqual(old['template'], origin.sha((HERE / 'analytics-consent-v5.html').read_bytes()))
            with self.assertRaisesRegex(SystemExit, 'LEGACY_TARGET'):
                self.guard(locale)
        self.invoke('check', fail=True)  # no implicit replacement
        switched = self.switch()
        self.assertEqual((switched['stop'], switched['created']), ('INSTALLED_PENDING', 'S'))
        self.assertEqual(switched['previous_overlay'], old['overlay'])
        self.assertEqual(self.invoke('check')['state'], 'PENDING')
        self.invoke('verify', fail=True)
        self.invoke('verify', '--overlay', LEGACY_NAME, fail=True)
        with self.assertRaisesRegex(SystemExit, 'OTHER_PENDING'):
            self.guard('zh-CN')
        stage = self.root / 'staging/release.json'
        for build, year in ((BUILD,'2001'), ('f'*64,'2099')):
            write(stage, json.dumps(dict(input_build_sha256=build,published_at=year+'-01-01T00:00:00Z')).encode())
            with self.assertRaisesRegex(SystemExit, 'NEW_PUBLISH_REQUIRED'):
                self.guard('en-GB')
        write(stage, json.dumps(dict(input_build_sha256=BUILD,published_at='2099-01-01T00:00:00Z')).encode())
        guard = self.guard('en-GB')
        self.row['EnvironmentFiles'] = self.row['EnvironmentFiles'].replace(LEGACY_NAME, CURRENT)
        self.invoke('check', fail=True)  # manager changed, old process
        self.withdraw(switched['token'], fail=True)
        self.row['MainPID'] = '803'
        self.site('en-GB', active=True, release='new')
        self.assertEqual(guard, 'PENDING-' + self.guard('en-GB', 'after'))
        self.assertEqual(self.invoke('verify')['consumers'], [SERVICE])
        self.assertEqual(len(self.invoke('verify','--overlay',LEGACY_NAME,locale='zh-CN')['consumers']),1)
        self.assertEqual([(origin.stamp(f.stat()), f.read_bytes()) for f in preserved], before)
        self.assertEqual(self.switch('zh-CN')['created'], 'S')

    def test_pending_switch_exact_withdrawal_and_drift(self):
        ref = self.legacy_active('en-GB')
        inode = ref.stat().st_ino
        old = self.base.with_name(LEGACY_NAME)
        args = ('--from-overlay', LEGACY_NAME)
        binding = self.invoke('check', *args, build=True)['binding']
        old.write_bytes(old.read_bytes() + b'\n')
        self.invoke('install', *args, '--apply', '--expect', binding, build=True, fail=True)
        self.assertEqual(ref.stat().st_ino, inode)
        token = self.switch()['token']
        self.withdraw('e' * 64, fail=True)
        self.assertEqual(self.withdraw(token)['stop'], 'WITHDRAWN')
        self.assertEqual(ref.stat().st_ino, inode)
        self.invoke('verify', '--overlay', LEGACY_NAME)
        self.withdraw(token, fail=True)
        token = self.switch()['token']
        archive, = self.system.glob('.*.analytics-prior-*')
        archive.write_bytes(origin.reference(str(self.overlay)))
        self.withdraw(token, fail=True)
        self.invoke('check', fail=True)
        with self.assertRaisesRegex(SystemExit, 'PRIOR_REFERENCE'):
            self.guard('en-GB')

    def test_predecessor_only_authorizes_ready_switch(self):
        self.legacy_active('en-GB')
        args = ('--from-overlay', LEGACY_NAME)
        approved = self.invoke('check', *args, build=True)['binding']
        installed = self.invoke('install', *args, '--expect', approved, '--apply', build=True)
        self.assertEqual(installed['stop'], 'INSTALLED_PENDING')
        for state in ('PENDING', 'ACTIVE'):
            if state == 'ACTIVE':
                self.row['EnvironmentFiles'] = self.row['EnvironmentFiles'].replace(LEGACY_NAME, CURRENT)
                self.row['MainPID'] = '810'
                self.site('en-GB', active=True, release='new')
            before = origin.stamp(self.ref.stat())
            for build in (False, True):
                refusal = self.invoke('check', *args, build=build, fail=True)
                self.assertEqual(refusal['reason'], 'PREVIOUS_VERSION')
                self.assertNotIn('binding', refusal)
            check = self.invoke('check', build=True)
            self.assertEqual(check['state'], state)
            for binding in (approved, check['binding']):
                refusal = self.invoke('install', *args, '--expect', binding, '--apply', build=True, fail=True)
                self.assertEqual((refusal['reason'], refusal['mutation']), ('PREVIOUS_VERSION', 'none'))
            unchanged = self.invoke('install', '--expect', check['binding'], '--apply', build=True)
            self.assertEqual((unchanged['stop'], unchanged['mutation']), ('NO_CHANGE', 'none'))
            self.assertNotIn('token', unchanged)
            self.assertEqual(origin.stamp(self.ref.stat()), before)

    def test_no_legacy_install_or_template_substitution(self):
        legacy = self.base.with_name(LEGACY_NAME)
        write(legacy, assignment(origin.ANALYTICS, V5), 0o600)
        # New installations cannot opt back into V5.
        flags = ('--overlay', LEGACY_NAME)
        self.assertEqual(self.invoke('check', *flags)['state'], 'READY')
        self.invoke('check', *flags, build=True, parse=True)
        self.invoke('install', *flags, '--expect', 'a' * 64, '--apply', build=True, parse=True)
        self.assertFalse(self.ref.exists())
        self.legacy_active('en-GB')
        for args in [('check','--from-overlay',CURRENT), ('verify','--from-overlay',LEGACY_NAME),
                     ('check','--from-overlay','../x'), ('check','--from-overlay',LEGACY_NAME,'--from-overlay',LEGACY_NAME),
                     ('check','--overlay',LEGACY_NAME,'--from-overlay',CURRENT)]:
            self.invoke(*args, parse=True)
        self.invoke('check', '--from-overlay', NEXT, fail=True)
        for altered in (V5, NEW.replace(GA, b'G-OTHER'), NEW.replace(CMP, CMP+b' '),
                        NEW.replace(b'denied', b'granted'), UPDATED):
            write(self.overlay, assignment(origin.ANALYTICS, altered), 0o600)
            self.invoke('check', '--from-overlay', LEGACY_NAME, fail=True)
        write(legacy, assignment(origin.ANALYTICS, V5.replace(BD, b'2'*32)), 0o600)
        self.invoke('verify', '--overlay', LEGACY_NAME, fail=True)

    def test_ga4_successors_and_incremental_maintenance(self):
        self.successive_updates(shared_legacy=False)

    def test_successors_leave_shared_legacy_base_and_v5_peer_untouched(self):
        self.successive_updates(shared_legacy=True)

    def successive_updates(self, shared_legacy):
        self.legacy_active('en-GB')
        if shared_legacy:
            preserved = (self.base, self.base.with_name(LEGACY_NAME), self.legacy_active('zh-CN'))
            before_files = [(origin.stamp(f.stat()), f.read_bytes()) for f in preserved]
        write(self.overlay.with_name(NEXT), assignment(origin.ANALYTICS, UPDATED), 0o600)
        for i, (source, name, value) in enumerate(((LEGACY_NAME, CURRENT, NEW), (CURRENT, NEXT, UPDATED))):
            old = self.invoke('verify', '--overlay', source)
            switched = self.switch(source=source, target=name)
            self.assertEqual(switched['previous_overlay'], old['overlay'])
            self.assertEqual(switched['previous_template'], old['template'])
            self.assertNotEqual(switched['template'], old['template'])
            self.assertEqual(self.invoke('check', '--overlay', name)['state'], 'PENDING')
            write(self.root / 'staging/release.json', json.dumps(dict(
                input_build_sha256=BUILD, published_at='2099-01-01T00:00:00Z')).encode())
            guard = self.guard('en-GB')
            self.row['EnvironmentFiles'] = self.row['EnvironmentFiles'].replace(source, name)
            self.invoke('verify', '--overlay', name, fail=True)  # manager alone has reloaded
            self.row['MainPID'] = str(820 + i)
            self.site('en-GB', release='ga4-' + str(i))
            write(self.root / 'proc' / self.row['MainPID'] / 'environ',
                  b'TOUR_ANALYTICS=' + value + b'\0TOUR_AD_HTML=' + AD + b'\0')
            self.assertEqual(guard, 'PENDING-' + self.guard('en-GB', 'after'))
            self.assertEqual(self.invoke('verify', '--overlay', name)['state'], 'ACTIVE')
            self.invoke('withdraw', '--overlay', name, '--apply', '--token', switched['token'], fail=True)
            if i == 0 and not shared_legacy:
                # Independently provisioned GA-only base, no legacy IDs or overlay.
                write(self.base, assignment(origin.ANALYTICS, NEW) + assignment(origin.AD, AD), 0o600)
                self.base.with_name(LEGACY_NAME).unlink()
        before = self.guard('en-GB')
        self.row['MainPID'] = '830'
        self.site('en-GB', release='increment')
        write(self.root / 'proc/830/environ', b'TOUR_ANALYTICS=' + UPDATED + b'\0TOUR_AD_HTML=' + AD + b'\0')
        self.assertEqual(before, self.guard('en-GB', 'after'))
        self.assertEqual(self.invoke('verify', '--overlay', NEXT)['state'], 'ACTIVE')
        if shared_legacy:
            self.assertEqual([(origin.stamp(f.stat()), f.read_bytes()) for f in preserved], before_files)
            self.assertEqual(self.invoke('verify', '--overlay', LEGACY_NAME, locale='zh-CN')['state'], 'ACTIVE')
        self.invoke('install', '--overlay', LEGACY_NAME, '--apply', '--expect', BUILD, build=True, parse=True)
        self.overlay.with_name(NEXT).write_bytes(assignment(origin.ANALYTICS, V5))
        with self.assertRaisesRegex(SystemExit, 'OVERLAY_TEMPLATE_OR_CMP'):
            self.guard('en-GB')

    def test_no_hidden_analytics_or_wrong_publisher_in_reused_fragments(self):
        for fragment in (CMP.replace(b'/i/pub-', b'/invalid/pub-'), CMP.replace(b' src=', b' data-src='),
                         CMP.replace(b'</script>', b''), CMP + LEGACY, CMP + CMP,
                         CMP.replace(b'pub-12345', b'pub-54321')):
            for path, value in ((self.base, OLD), (self.overlay, NEW)):
                write(path, assignment(origin.ANALYTICS, value.replace(CMP, fragment)) +
                      (assignment(origin.AD, AD) if path == self.base else b''), 0o600)
            self.invoke('check', fail=True)
        self.use_google_base()
        write(self.base, assignment(origin.ANALYTICS, NEW) + assignment(origin.AD, AD + LEGACY), 0o600)
        with self.assertRaisesRegex(SystemExit, 'EXTRA_ANALYTICS'):
            self.guard('en-GB')

    def test_official_script_variants_and_inert_markup(self):
        def validate(cmp=CMP, ad=AD, required=True):
            base = {origin.ANALYTICS: NEW.replace(CMP, cmp), origin.AD: ad}
            origin.current_base(base, TEMPLATE, required)

        helper = b"""<script>(function(){if(!window.frames['googlefcPresent']){
            const f=document.createElement('iframe');f.name='googlefcPresent';
            document.body.appendChild(f);}})();</script>"""
        tagged = CMP.replace(b'12345', b'12345?ers=1').replace(b' src=', b' async\n src = ') + helper
        async_ad = AD.replace(b' src=', b' async crossorigin="anonymous"\n src=')
        client_ad = AD.replace(b'?client=ca-pub-12345', b'').replace(b' src=', b' data-ad-client="ca-pub-12345" src=')
        for cmp in (CMP, tagged, tagged.replace(b'"', b"'"), CMP.replace(b'script', b'SCRIPT')):
            for ad in (async_ad, client_ad, AD.replace(b' src=', b' type="text/javascript" src=')):
                validate(cmp, ad)
            validate(cmp, b'', False)
        for query in (b'?', b'?ers=0', b'?ers=1&x=2', b'#ers=1', b'?arbitrary', b'/'):
            with self.assertRaisesRegex(origin.Stop, 'CMP_PUBLISHER'):
                validate(CMP.replace(b'12345', b'12345' + query))
        for tag in (CMP, AD):
            for invalid in (b'<!--' + tag + b'-->', tag * 2, b'<template>'+tag+b'</template>',
                            b'<noscript>'+tag+b'</noscript>', b'<script>'+tag+b'</script>',
                            tag.replace(b' src=', b' data-src='), tag.replace(b' src=', b' nomodule src='),
                            tag.replace(b' src=', b' src="" src='), tag.replace(b' src=', b' type="text/plain" src='),
                            tag.replace(b' src=', b' type="application/json" src='),
                            tag.replace(b'.com/', b'.com.invalid/'), tag.replace(b'</script>', b''),
                            tag.replace(b'https:', b'http:'), tag.replace(b' src=', b' integrity="sha256-invalid" src=')):
                with self.subTest(invalid=invalid), self.assertRaises(origin.Stop):
                    if tag == CMP:
                        validate(invalid)
                    else:
                        validate(CMP, invalid, False)
        for ad in (AD.replace(b'?client=', b'?fake='), AD.replace(b'?client=ca-pub-12345', b''),
                   AD.replace(b' src=', b' data-ad-client="ca-pub-123" src='),
                   AD.replace(b'pub-12345', b'pub-777'), client_ad.replace(b'data-ad-client', b'data-x')):
            with self.assertRaisesRegex(origin.Stop, 'AD_PUBLISHER'):
                validate(CMP, ad)

    def test_invalid_tags_block_install_and_deploy(self):
        for cmp, ad in ((b'<!--'+CMP+b'-->', AD), (CMP, b'<!--'+AD+b'-->'),
                        (CMP, AD.replace(b' src=', b' data-src=')), (CMP, AD+AD)):
            with self.subTest(cmp=cmp, ad=ad):
                reason = 'AD_PUBLISHER' if cmp == CMP else 'CMP_PUBLISHER'
                write(self.base, assignment(origin.ANALYTICS, OLD.replace(CMP, cmp)) + assignment(origin.AD, ad), 0o600)
                write(self.overlay, assignment(origin.ANALYTICS, NEW.replace(CMP, cmp)), 0o600)
                write(self.root / 'proc' / self.row['MainPID'] / 'environ',
                      b'TOUR_ANALYTICS=' + LEGACY + b'\0TOUR_AD_HTML=' + ad + b'\0')
                self.assertEqual(self.invoke('check', build=True, fail=True)['reason'], reason)
                result = self.invoke('install', '--apply', '--expect', BUILD, build=True, fail=True)
                self.assertEqual((result['reason'], result['mutation']), (reason, 'none'))
                self.assertFalse(self.ref.exists())
                write(self.base, assignment(origin.ANALYTICS, NEW.replace(CMP, cmp)) + assignment(origin.AD, ad), 0o600)
                with self.assertRaisesRegex(SystemExit, reason):
                    self.guard('en-GB')

    def test_parser_and_local_inputs(self):
        for args in [('check', '--locale', 'en-GB'), ('check', '--build', '/x'), ('check', '--apply'),
                     ('install', '--expect', BUILD), ('withdraw', '--apply'), ('verify', '--token', BUILD),
                     ('install', '--apply', '--expect', BUILD, '--build', '/x', '--build-identity', BUILD,
                      '--apply'), ('check', '--host', 'elsewhere'), ('check', '--service', SERVICE),
                     ('check', '--identity', 'other.json'), ('check', '--over', 'a.env')]:
            self.invoke(*args, parse=True)
        self.invoke('check', '--build', '.', '--build-identity', BUILD, fail=True)
        self.invoke('check', locale='zz-ZZ', fail=True)
        self.build.rename(self.root / 'elsewhere')
        self.build.symlink_to(self.root / 'elsewhere')
        self.invoke('check', build=True, fail=True)

    def test_overlay_argument_errors_precede_local_or_remote_work(self):
        invalid = ['../other.env', '/etc/go-tour/go-tour.env', '', 'analytics-site-v2-wrong.env',
                   'analytics-site-v2-v6.env', 'analytics-site-v2-v6-publisher.env']
        invalid += ['analytics-site-v2-ga4-' + n + '.env' for n in ('0', '01', '123456789', '-1', '１')]
        with mock.patch.object(cli, 'request') as request, mock.patch.object(cli, 'transmit') as transmit:
            for op in (['check'], ['verify'], ['withdraw', '--token', BUILD, '--apply'],
                       ['install', '--build', '/tmp/build', '--build-identity', BUILD, '--expect', BUILD, '--apply']):
                for flag in ('--overlay', '--from-overlay'):
                    for name in invalid:
                        with self.subTest(op=op[0], flag=flag, name=name), contextlib.redirect_stderr(io.StringIO()):
                            with self.assertRaises(SystemExit) as error:
                                cli.main(op + ['--locale', 'en-GB', flag, name])
                            self.assertEqual(error.exception.code, 2)
            request.assert_not_called()
            transmit.assert_not_called()
        for name in invalid:
            self.invoke('check', '--overlay', name, parse=True)
        for name in (CURRENT, NEXT, 'analytics-site-v2-ga4-99999999.env'):
            self.assertEqual(cli.parse(['check', '--locale', 'en-GB', '--overlay', name]).overlay, name)

    def test_sensitive_values_load_order_and_systemd_drift(self):
        self.row['ExecStart'] = 'path=/data/other/current/bin/tour '
        self.invoke('check', fail=True)
        self.site('en-GB')
        self.row['EnvironmentFiles'] = str(self.overlay) + ' (ignore_errors=no) ' + str(self.base) + ' (ignore_errors=no)'
        self.invoke('check', fail=True)
        self.row['EnvironmentFiles'] = str(self.base) + ' (ignore_errors=no)'
        write(self.drop / 'zz-unexpected.conf', b'[Service]\nEnvironmentFile=\n')
        self.invoke('check', fail=True)
        (self.drop / 'zz-unexpected.conf').unlink()
        write(self.ref, b'[Service]\nEnvironmentFile=/wrong\n')
        self.invoke('check', fail=True)
        self.ref.unlink()
        self.state['go-tour.service']['NeedDaemonReload'] = 'yes'
        self.invoke('check', fail=True)
        self.state['go-tour.service']['NeedDaemonReload'] = 'no'
        for path, data in ((self.base, assignment(origin.ANALYTICS, OLD)),
                           (self.base, self.base.read_bytes().replace(GA, b'G-ANOTHER')),
                           (self.base, self.base.read_bytes().replace(b'pub-12345', b'pub-12346')),
                           (self.overlay, self.overlay.read_bytes().replace(GA, b'G-OTHER')),
                           (self.overlay, self.overlay.read_bytes() + assignment(origin.AD, AD)),
                           (self.overlay, self.overlay.read_bytes().replace(CMP[:8], b'changed')),
                           (self.overlay, assignment(origin.ANALYTICS, OLD))):
            before = path.read_bytes()
            path.write_bytes(data)
            self.invoke('check', fail=True)
            path.write_bytes(before)
        self.assertFalse(self.ref.exists())

    def test_optional_ads_and_versioned_overlay(self):
        self.base.write_bytes(assignment(origin.ANALYTICS, OLD))
        for locale in ('en-GB', 'sw-TZ', 'de-DE'):
            pid = self.state[PROFILES[locale]['systemd_service']]['MainPID']
            (self.root / 'proc' / pid / 'environ').write_bytes(b'TOUR_ANALYTICS=' + LEGACY + b'\0')
            self.invoke('check', locale=locale, fail=locale == 'en-GB')
        self.overlay.unlink()
        write(self.overlay.with_name(NEXT), assignment(origin.ANALYTICS, UPDATED), 0o600)
        self.invoke('check', '--overlay', NEXT, locale='sw-TZ')
        self.invoke('check', locale='sw-TZ', fail=True)

    def test_permissions_paths_and_locks(self):
        for path in (self.lock, self.assets.parent / '.assets-go-dev.deploy.lock'):
            path.mkdir()
            self.invoke('check', fail=True)
            path.rmdir()
        (self.root / 'bad-owner').touch()
        self.assertEqual(self.invoke('check', fail=True)['reason'], 'FILE_MODE')
        (self.root / 'bad-owner').unlink()
        self.base.chmod(0o644)
        self.invoke('check', fail=True)
        self.base.chmod(0o600)
        os.link(self.overlay, self.root / 'hardlink')
        self.invoke('check', fail=True)
        (self.root / 'hardlink').unlink()
        self.drop.symlink_to(self.system)
        self.invoke('check', fail=True)
        self.drop.unlink()
        fd = os.open(self.system, os.O_DIRECTORY)
        try:
            fcntl.flock(fd, fcntl.LOCK_EX)
            self.assertEqual(self.install(fail=True)['mutation'], 'none')
        finally:
            os.close(fd)
        self.assertFalse(self.drop.exists())
        self.overlay.rename(self.root / 'other')
        self.overlay.symlink_to(self.root / 'other')
        self.invoke('check', fail=True)

    def test_invalid_build_and_prior_bytes(self):
        original = self.invoke('check', build=True)
        self.assertEqual(original['pid'], int(self.row['MainPID']))
        args = ('install', '--apply', '--expect', original['binding'])
        self.page_sha = '0' * 64
        self.assertEqual(self.invoke(*args, build=True, fail=True)['reason'], 'LOCAL_INPUT')
        self.assets.joinpath('SHA256SUMS').write_bytes(b'changed')
        self.invoke('check', build=True, fail=True)
        self.assets.joinpath('SHA256SUMS').write_bytes(b'')
        old = self.lock.parent / 'current/release.json'
        old.write_bytes(old.read_bytes() + b' ')
        self.invoke('check', fail=True)
        self.assertFalse(self.drop.exists())

    def test_prefix_and_pending_from_other_service(self):
        foreign = self.root / 'lib/systemd/system' / (SERVICE + '.d')
        write(foreign / 'override.conf', origin.reference('/other.env'))
        self.assertEqual(self.invoke('check', fail=True)['reason'], 'FOREIGN_DROPIN')
        (foreign / 'override.conf').unlink()
        foreign.rmdir()
        path = self.system / 'go-tour-.service.d'
        path.mkdir()
        self.assertEqual(self.invoke('check', fail=True)['reason'], 'PREFIX_DROPIN')
        path.rmdir()
        write(self.system / 'go-tour.service.d/another.conf', b'[Service]\n')
        self.assertEqual(self.invoke('check', fail=True)['reason'], 'OTHER_PENDING')

    def test_locked_race(self):
        (self.root / 'race').touch()
        self.assertEqual(self.install(fail=True)['mutation'], 'unknown')
        self.assertTrue(self.lock.exists())
        self.assertFalse(self.ref.exists())

    def test_atomic_no_replace(self):
        (self.root / 'occupied').touch()
        self.assertEqual(self.install(fail=True)['mutation'], 'unknown')
        self.assertEqual((self.drop / 'other').read_bytes(), b'keep')
        self.assertFalse(self.ref.exists())

    def test_interrupted_install(self):
        (self.root / 'interrupt').touch()
        self.assertEqual(self.install(fail=True)['mutation'], 'unknown')
        self.assertFalse(self.ref.exists())
        self.assertTrue(self.lock.exists())
        self.assertEqual(self.invoke('check', fail=True)['reason'], 'DEPLOY_BUSY')

    def test_transport_loss(self):
        binding = self.invoke('check', build=True)['binding']
        (self.root / 'disconnect').touch()
        result = self.invoke('install', '--apply', '--expect', binding, build=True, fail=True)
        self.assertEqual(result['mutation'], 'unknown')
        (self.root / 'disconnect').unlink()
        self.assertEqual(self.invoke('check')['state'], 'PENDING')
        self.assertTrue(self.ref.exists())


if __name__ == '__main__':
    if sys.argv[1:2] == ['ssh']:
        fake_ssh(Path(os.environ['PATH'].split(os.pathsep)[0]).parent)
    else:
        unittest.main()
