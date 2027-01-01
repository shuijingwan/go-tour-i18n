"""Origin-only systemd and filesystem checks. Sent in memory, Python 3.6+."""
import ctypes
import datetime
import fcntl
import hashlib
from html.parser import HTMLParser
import json
import os
from pathlib import Path
import pwd
import re
import stat
import subprocess

SYSTEM = Path('/etc/systemd/system')
PROC = Path('/proc')
ROOT = (0, 0)
FS_ROOT = Path('/')
REFERENCE = 'site-v2-analytics.conf'
OWNER = 'user.go-tour.analytics'
ANALYTICS = b'TOUR_ANALYTICS'
AD = b'TOUR_AD_HTML'
OPEN = b'<!-- tour-standalone-cmp -->'
CLOSE = b'<!-- /tour-standalone-cmp -->'
V5 = 'analytics-site-v2.env'
CURRENT = 'analytics-site-v2-ga4.env'
OVERLAY = r'analytics-site-v2(?:-ga4(?:-[1-9][0-9]{0,7})?)?\.env'
CMP_ENTRY = re.compile(r'https://fundingchoicesmessages\.google\.com/i/pub-([0-9]+)(?:\?ers=1)?')
AD_ENTRY = re.compile(r'https://pagead2\.googlesyndication\.com/pagead/js/adsbygoogle\.js'
                      r'(?:\?client=ca-pub-([0-9]+))?')


def current_version(name):
    return name != V5 and re.fullmatch(OVERLAY, name) is not None


def template_for(req, path):
    name = Path(path).name
    require(re.fullmatch(OVERLAY, name), 'OVERLAY_NAME')
    if name == V5:
        return req['v5']
    template = req['template']
    if name != CURRENT:
        # A configuration rotation with unchanged IDs and CMP must still
        # distinguish the loaded value from its predecessor after reload.
        revision = name[len('analytics-site-v2-'):-4]
        template = template.replace('TOUR_ANALYTICS.', 'TOUR_ANALYTICS (' + revision + ').', 1)
    return template


class Stop(Exception):
    pass


def require(ok, reason):
    if not ok:
        raise Stop(reason)


def sha(data):
    return hashlib.sha256(data).hexdigest()


def fingerprint(*values):
    return sha(json.dumps(values, sort_keys=True, separators=(',', ':')).encode())


def exists(path):
    try:
        path.lstat()
        return True
    except FileNotFoundError:
        return False


def stamp(s):
    return (s.st_dev, s.st_ino, s.st_mode, s.st_uid, s.st_gid, s.st_nlink,
            s.st_size, s.st_mtime_ns, s.st_ctime_ns)


def directory(path):
    require(os.path.realpath(str(path)) == str(path), 'DIRECTORY_PATH')
    for parent in [path] + list(path.parents):
        s = parent.lstat()
        require(stat.S_ISDIR(s.st_mode) and (s.st_uid, s.st_gid) == ROOT
                and not s.st_mode & 0o022, 'DIRECTORY_MODE')
        if parent == FS_ROOT:
            break
    return stamp(path.lstat())


def read(path, mode):
    directory(path.parent)
    with os.fdopen(os.open(str(path), os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK), 'rb') as f:
        s = os.fstat(f.fileno())
        require(s.st_mode == stat.S_IFREG | mode and s.st_nlink == 1
                and (s.st_uid, s.st_gid) == ROOT and s.st_size <= 33554432, 'FILE_MODE')
        data = f.read()
        require(len(data) == s.st_size and stamp(s) == stamp(path.lstat()), 'FILE_CHANGED')
        return data, (stamp(s), sha(data))


def assignments(raw):
    # Only the installed subset of EnvironmentFile. Never source or evaluate HTML.
    values = {}
    line = re.compile(rb'''[ \t]*(?:(?:[#;][^\n]*)?|(TOUR_ANALYTICS|TOUR_AD_HTML)[ \t]*=[ \t]*("(?:(?:[^"\\]|\\.)*)"|'[^']*'|))[ \t]*\n''', re.S)
    require(b'\x00' not in raw and b'\r' not in raw, 'ENV_BYTES')
    raw.decode('utf8')
    if raw and not raw.endswith(b'\n'):
        raw += b'\n'
    pos = 0
    while pos < len(raw):
        match = line.match(raw, pos)
        require(match, 'ENV_FORMAT')
        key, value = match.groups()
        pos = match.end()
        if key:
            require(key not in values, 'DUPLICATE_KEY')
            if value.startswith(b'"'):
                value = re.sub(rb'\\(["\\$`\n])', lambda m: b'' if m[1] == b'\n' else m[1], value[1:-1])
            else:
                value = value[1:-1]
            values[key] = value
        else:
            require(not match[0].rstrip().endswith(b'\\'), 'ENV_CONTINUATION')
    require(values.get(ANALYTICS, b'').strip(), 'MISSING_ANALYTICS')
    return values


def split_cmp(value):
    require(value.count(OPEN) == value.count(CLOSE) == 1 and b'REPLACE_' not in value, 'CMP_MARKERS')
    ctrl, rest = value.split(OPEN)
    cmp, end, tail = rest.partition(CLOSE)
    require(end and not tail.strip() and cmp.count(b'https://fundingchoicesmessages.google.com/') == 1
            and b'adsbygoogle' not in cmp, 'CMP_CONTENT')
    return ctrl, rest


class GoogleTag(HTMLParser):
    """Only flat official script tags, including inline helpers. Never run their contents."""
    def __init__(self, fragment, reason):
        super().__init__()
        self.reason = reason
        self.script = None
        self.loader = None
        self.feed(fragment.decode('utf8'))
        self.close()
        require(self.script is None and self.loader is not None, reason)

    def handle_starttag(self, tag, attrs):
        raw = self.get_starttag_text()
        values = dict(attrs)
        kind = values.get('type') or ''
        require(tag == 'script' and self.script is None and len(values) == len(attrs)
                and re.fullmatch(r'[\t\n\f -~]+', raw)
                and not {'nomodule', 'integrity', 'for', 'event', 'data-src'} & set(values)
                and (not kind or kind.strip().lower() in ('text/javascript', 'application/javascript'))
                and (values.get('language') or '').lower() in ('', 'javascript'),
                self.reason)
        self.script = values
        if 'src' in values:
            src = values['src']
            require(self.loader is None and src and re.search(
                r'''\ssrc\s*=\s*(["'])''' + re.escape(src) + r'\1', raw, re.I), self.reason)
            self.loader = values

    def handle_startendtag(self, tag, attrs):
        raise Stop(self.reason)

    def handle_endtag(self, tag):
        require(tag == 'script' and self.script is not None, self.reason)
        self.script = None

    def handle_data(self, data):
        require(not data.strip() or (self.script is not None and 'src' not in self.script), self.reason)

    def handle_comment(self, data):
        require('<script' not in data.lower(), self.reason)


def google_inputs(base, ads_required):
    ctrl, cmp = split_cmp(base[ANALYTICS])
    ids = re.findall(rb"const gaID = '(G-[A-Z0-9]+)';", ctrl)
    require(len(ids) == 1 and set(re.findall(rb'\bG-[A-Z0-9]+\b', ctrl)) == set(ids), 'BASE_IDS')
    ad = base.get(AD, b'')
    require(not ads_required or ad.strip(), 'MISSING_AD')
    # These two fragments survive migration. Neither is a second tag loader.
    require(not re.search(rb'baidu\.com|_hmt|googletagmanager\.com/gtag/|\bgtag\s*\(', cmp + ad, re.I),
            'EXTRA_ANALYTICS')
    entry = CMP_ENTRY.fullmatch(GoogleTag(cmp, 'CMP_PUBLISHER').loader['src'])
    require(entry, 'CMP_PUBLISHER')
    publisher = entry.group(1)
    require(set(re.findall(rb'\bpub-([0-9]+)\b', cmp)) == {publisher.encode()}, 'CMP_PUBLISHER')
    if ad.strip():
        loader = GoogleTag(ad, 'AD_PUBLISHER').loader
        url = AD_ENTRY.fullmatch(loader['src'])
        require(url and (url.group(1) or 'data-ad-client' in loader), 'AD_PUBLISHER')
        if url.group(1):
            require(url.group(1) == publisher, 'AD_PUBLISHER')
        if 'data-ad-client' in loader:
            require(loader['data-ad-client'] == 'ca-pub-' + publisher, 'AD_PUBLISHER')
        require(set(re.findall(rb'\bpub-([0-9]+)\b', ad)) == {publisher.encode()}, 'AD_PUBLISHER')
    return ids[0], cmp


def controller(template, ga):
    require(template.count(OPEN) == template.count(CLOSE) == 1
            and template.count(b'REPLACE_GA4_ID') == 1, 'TEMPLATE')
    return template.split(OPEN)[0].replace(b'REPLACE_GA4_ID', ga)


def current_base(base, template, ads_required):
    ga, cmp = google_inputs(base, ads_required)
    require(base[ANALYTICS] == controller(template, ga) + OPEN + cmp, 'BASE_TEMPLATE')


def legacy_id(base):
    # Only for checking the frozen V5 predecessor or an old running process.
    ctrl = base.split(OPEN)[0]
    ids = re.findall(rb"const baiduID = '([a-fA-F0-9]{32})';", ctrl)
    require(len(ids) == 1 and set(re.findall(rb'\b[a-fA-F0-9]{32}\b', ctrl)) == set(ids), 'BASE_IDS')
    return ids[0]


def verified_overlay(req, path, raw, base, ga, cmp):
    overlay = assignments(raw)
    require(set(overlay) == {ANALYTICS}, 'OVERLAY_KEYS')
    template = template_for(req, path)
    expected = controller(template.encode(), ga)
    if Path(path).name == V5:
        expected = expected.replace(b'REPLACE_BAIDU_ID', legacy_id(base))
    value = overlay[ANALYTICS]
    require(value == expected + OPEN + cmp and split_cmp(value)[1] == cmp, 'OVERLAY_TEMPLATE_OR_CMP')
    return template, value


def check_base_process(live, base, template, ga, cmp):
    # Only a pre-CMP process may differ from the base without a loaded
    # reference. This is migration evidence, never an installation input.
    if live == base and base == controller(template, ga) + OPEN + cmp:
        return
    if live != base:
        require(OPEN not in live and CLOSE not in live and b'fundingchoicesmessages.google.com' not in live,
                'UNDECLARED_RUNTIME')
    require(b'googletagmanager.com/gtag/js' in live and b'hm.baidu.com/hm.js' in live, 'LEGACY_RUNTIME')
    require(set(re.findall(rb'\bG-[A-Z0-9]+\b', live)) == {ga}
            and set(re.findall(rb'\b[a-fA-F0-9]{32}\b', live)) == {legacy_id(base)}, 'ANALYTICS_IDS')


def command(args, data=None):
    return subprocess.check_output(args, input=data, stderr=subprocess.PIPE, timeout=300,
                                   env={'LC_ALL': 'C', 'PATH': '/usr/sbin:/usr/bin:/sbin:/bin'})


def show(keys, names=()):
    cmd = ['systemctl', 'show', '--no-pager', '--all'] + ['--property=' + k for k in keys]
    rows = {}
    for block in command(cmd + sorted(names)).decode().strip().split('\n\n'):
        row = {}
        for line in block.splitlines():
            k, sep, v = line.partition('=')
            require(sep and k in keys and (k not in row or k == 'EnvironmentFiles'), 'SYSTEMD_FIELDS')
            row[k] = row[k] + ' ' + v if k in row else v
        name = row.get('Id')
        require(name not in rows, 'SYSTEMD_DUPLICATE')
        rows[name] = row
    require(set(rows) == (set(names) or {None}), 'SERVICE_SET')
    return rows


def epoch():
    keys = ['GeneratorsStartTimestampMonotonic', 'GeneratorsFinishTimestampMonotonic']
    row = show(keys)[None]
    require(all(row.get(k, '').isdigit() and int(row[k]) > 0 for k in keys), 'MANAGER_EPOCH')
    return [(PROC / 'sys/kernel/random/boot_id').read_text().strip(), row]


def unit_roots():
    # Keep the same search roots as first-production, including split /usr.
    return (SYSTEM, FS_ROOT / 'run/systemd/system', FS_ROOT / 'usr/local/lib/systemd/system',
            FS_ROOT / 'usr/lib/systemd/system', FS_ROOT / 'lib/systemd/system')


def dropins(name):
    # Check disk independently. A newly added .conf need not set NeedDaemonReload.
    folder = SYSTEM / (name + '.d')
    for root in unit_roots()[1:]:
        require(not exists(root / folder.name), 'FOREIGN_DROPIN')
    if not exists(folder):
        return []
    directory(folder)
    return sorted(str(f) for f in folder.iterdir() if f.name.endswith('.conf'))


def check_shared_dropins(req):
    # PID 1 can still report the old paths. Include the first-production
    # target even before it joins the live inventory.
    units = set(req['services']) | {req['profile']['systemd_service']}
    prefixes = {unit[:i+1] + '.service.d' for unit in units for i, char in enumerate(unit) if char == '-'}
    for root in unit_roots():
        for prefix in prefixes:
            require(not exists(root / prefix), 'PREFIX_DROPIN')
        folder = root / 'service.d'
        if exists(folder):
            # No type-wide configuration is approved. Do not try to resolve
            # competing filenames, symlinks or overrides like systemd.
            with os.scandir(str(folder)) as entries:
                require(not any(entry.name.endswith('.conf') and not entry.name.startswith('.')
                                and not entry.is_dir(follow_symlinks=False) for entry in entries), 'TYPE_DROPIN')


def inventory(req):
    name = req['profile']['systemd_service']
    rows = show(['Id', 'FragmentPath', 'DropInPaths', 'NeedDaemonReload', 'EnvironmentFiles', 'LoadState'],
                req['services'])
    check_shared_dropins(req)
    consumers = []
    for unit, row in rows.items():
        require(row['LoadState'] == 'loaded', 'SERVICE_NOT_LOADED')
        # Only the target may have an authenticated PENDING reference.
        # Peers share the declaration checks, not the new template gate.
        if unit != name:
            row['layout'] = layout(row, req['services'][unit], peer=True)
        if req['overlay'] in row['EnvironmentFiles'].split():
            consumers.append(unit)
    return rows, sorted(consumers)


def service(req):
    p = req['profile']
    name = p['systemd_service']
    keys = ['Id', 'User', 'MainPID', 'ExecMainStartTimestampMonotonic', 'ActiveState', 'SubState',
            'LoadState', 'FragmentPath', 'ExecStart', 'EnvironmentFiles', 'DropInPaths',
            'NeedDaemonReload', 'UnsetEnvironment', 'PAMName']
    row = show(keys, [name])[name]
    require(set(row) == set(keys) and row['User'] == p['service_user'] and row['LoadState'] == 'loaded'
            and row['ActiveState'] == 'active' and row['SubState'] == 'running'
            and not row['UnsetEnvironment'] and not row['PAMName']
            and ('path=' + p['current'] + '/bin/tour ') in row['ExecStart']
            and re.fullmatch('[1-9][0-9]*', row['MainPID'])
            and int(row['ExecMainStartTimestampMonotonic']) > 0, 'SERVICE_IDENTITY')
    return row


def process(p, row):
    current = Path(p['current'])
    require(current.is_symlink() and current.lstat().st_uid == ROOT[0], 'CURRENT')
    release = Path(os.readlink(str(current)))
    require(release.parent == Path(p['releases_root']) and re.fullmatch('[A-Za-z0-9][A-Za-z0-9._-]*', release.name)
            and current.resolve() == release, 'PRIOR_PATH')
    exe = release / 'bin/tour'
    directory(exe.parent)
    require(exe.lstat().st_mode == stat.S_IFREG | 0o755 and exe.lstat().st_uid == ROOT[0], 'EXE')
    proc = PROC / row['MainPID']
    require(proc.stat().st_uid == pwd.getpwnam(p['service_user']).pw_uid and
            os.readlink(str(proc / 'exe')) == str(exe) and os.path.samefile(str(proc / 'exe'), str(exe)), 'PID_EXE')
    def start():
        return int((proc / 'stat').read_bytes().rsplit(b') ', 1)[1].split()[19])
    ticks = start()
    values = {}
    for item in (proc / 'environ').read_bytes().split(b'\0'):
        k, _, v = item.partition(b'=')
        if k in (AD, ANALYTICS):
            require(k not in values, 'DUPLICATE_PROCESS_KEY')
            values[k] = v
    require(ticks > 0 and start() == ticks and values.get(ANALYTICS), 'PID_CHANGED')
    _, manifest = read(release / 'SHA256SUMS', 0o644)
    return values, dict(pointer=str(release), prior=manifest[1], manifest=manifest[0], ticks=ticks,
                        exe=stamp(exe.lstat()), link=stamp(current.lstat()), active=sha(values[ANALYTICS]))


def reference(overlay):
    return ('[Service]\nEnvironmentFile=' + overlay + '\n').encode()


def layout(row, base, overlay=None, source=None, peer=False):
    unit = SYSTEM / row['Id']
    require(row['FragmentPath'] == str(unit), 'SERVICE_IDENTITY')
    folder = SYSTEM / (unit.name + '.d')
    ref = folder / REFERENCE
    paths = dropins(unit.name)
    installed = str(ref) in paths
    loaded_paths = row['DropInPaths'].split()
    loaded = str(ref) in loaded_paths
    if peer:
        require(row['NeedDaemonReload'] == 'no' and paths == loaded_paths, 'OTHER_PENDING')
    require(not loaded or installed, 'LOADED_WITHOUT_DISK')
    previous = None
    if loaded:
        fields = row['EnvironmentFiles'].split()
        require(len(fields) == 4, 'LOADED_ORDER')
        name = Path(fields[2]).name
        require(re.fullmatch(OVERLAY, name) and str(Path(base).with_name(name)) == fields[2], 'LOADED_ORDER')
        if peer:
            overlay = fields[2]
        elif fields[2] != overlay:
            previous = fields[2]
    require(overlay or not installed, 'BASE_ORDER')
    fragment, unit_id = read(unit, 0o644)
    section = None
    env = []
    for line in fragment.decode().splitlines():
        line = line.strip()
        if not line or line.startswith(('#', ';')):
            continue
        require(not line.endswith('\\'), 'CONTINUATION')
        if line.startswith('['):
            section = line
        key, _, value = line.partition('=')
        if key.strip() == 'EnvironmentFile':
            require(section == '[Service]', 'UNIT_SECTION')
            env.append(value.strip())
        require(key.strip() not in ('UnsetEnvironment', 'PAMName') and not
                (key.strip() in ('Environment', 'PassEnvironment') and 'TOUR_' in value), 'ENV_OVERRIDE')
    others = [path for path in paths if path != str(ref)]
    drop_id = None
    if others:
        # A standalone base has no overlay to precede. Installation still
        # requires the base to sort before the proposed reference.
        require(not env and len(others) == 1 and (not overlay or others[0] < str(ref)), 'DROPIN_ORDER')
        data, drop_id = read(Path(others[0]), 0o644)
        lines = [s.strip() for s in data.decode().splitlines() if s.strip() and not s.strip().startswith(('#', ';'))]
        require(lines == ['[Service]', 'EnvironmentFile=' + base], 'BASE_DROPIN')
    else:
        require(env == [base], 'UNIT_ORDER')
    ref_id = None
    require(not source or (previous and Path(previous).name == source), 'PREVIOUS_VERSION')
    if installed:
        data, ref_id = read(ref, 0o644)
        if data == reference(overlay):
            require(not source, 'PREVIOUS_VERSION')
            loaded = loaded and not previous
        else:
            require(not peer, 'OTHER_PENDING')
            require(source and data == reference(previous), 'REFERENCE_CONFLICT')
    files = [base] + ([previous or overlay] if loaded or previous else [])
    require(loaded_paths == (paths if loaded or previous else others)
            and row['EnvironmentFiles'] == ' '.join(f + ' (ignore_errors=no)' for f in files), 'LOADED_ORDER')
    pending = installed and not loaded
    require(row['NeedDaemonReload'] == 'no' or (pending and row['NeedDaemonReload'] == 'yes'), 'UNRELATED_RELOAD')
    return ref_id, loaded, unit_id, drop_id, previous


def sync(path):
    fd = os.open(str(path), os.O_DIRECTORY | os.O_NOFOLLOW)
    try:
        os.fsync(fd)
    finally:
        os.close(fd)


def move_new(src, dst):
    rename_sync(src, dst, 1)  # RENAME_NOREPLACE


def rename_sync(src, dst, flags):
    rename = ctypes.CDLL(None, use_errno=True).renameat2
    rename.argtypes = [ctypes.c_int, ctypes.c_char_p, ctypes.c_int, ctypes.c_char_p, ctypes.c_uint]
    require(not rename(-100, os.fsencode(str(src)), -100, os.fsencode(str(dst)), flags),
            'NO_REPLACE' if flags == 1 else 'EXCHANGE_FAILED')
    sync(dst.parent)
    if src.parent != dst.parent:
        sync(src.parent)


class Site:
    def __init__(self, req):
        self.req = req
        self.p = req['profile']
        self.unit = self.p['systemd_service']
        self.folder = SYSTEM / (self.unit + '.d')
        self.ref = self.folder / REFERENCE
        self.stage = SYSTEM / ('.' + self.unit + '.analytics-stage')
        self.lock = Path(self.p['deployment_lock'])
        self.lease = Path(req['assets_lock'])
        self.lock_id = None
        self.mutation = 'none'

    def guard(self):
        require(not exists(self.lease), 'ASSETS_BUSY')
        if 'assets' in self.req:
            path = Path(self.req['assets_root']) / 'SHA256SUMS'
            require(path.resolve() == path and stat.S_ISREG(path.lstat().st_mode)
                    and sha(path.read_bytes()) == self.req['assets'], 'ASSETS_MANIFEST')
        if self.lock_id is None:
            require(not exists(self.lock), 'DEPLOY_BUSY')
        else:
            require(directory(self.lock) == self.lock_id and not list(self.lock.iterdir()), 'LOCK_CHANGED')

    def archive(self, ref):
        # The new reference inode identifies the old file across the
        # pending interval. Never place an archive in a drop-in directory.
        return SYSTEM / ('.' + self.unit + '.analytics-prior-' + str(ref[0][1]))

    def snapshot(self, deploying=False):
        req = self.req
        generation = epoch()
        row = service(req)
        ref, loaded, unit, drop, previous = layout(row, self.p['environment_file'], req['overlay'],
                                                  req.get('from_overlay'))
        base, base_id = read(Path(self.p['environment_file']), 0o600)
        overlay, overlay_id = read(Path(req['overlay']), 0o600)
        values, proc = process(self.p, row)
        inputs = assignments(base)
        ga, cmp = google_inputs(inputs, req['ads'])
        require(values.get(AD) == inputs.get(AD), 'AD_DRIFT')
        old, active = inputs[ANALYTICS], values[ANALYTICS]
        template, target = verified_overlay(req, req['overlay'], overlay, old, ga, cmp)
        live = 'overlay' if active == target else 'base' if active == old else 'other'
        if previous:
            require(current_version(Path(req['overlay']).name), 'LEGACY_TARGET')
            prior_data, prior_id = read(Path(previous), 0o600)
            prior_template, prior_value = verified_overlay(req, previous, prior_data, old, ga, cmp)
            require(active == prior_value and active != target, 'PREVIOUS_PROCESS_DRIFT')
        elif loaded:
            require(active == target, 'LOADED_PROCESS_DRIFT')
        else:
            require(active != target, 'UNDECLARED_OVERLAY')
            check_base_process(active, old, req['template'].encode(), ga, cmp)
        require(row == service(req) and generation == epoch(), 'MANAGER_CHANGED')
        if loaded:
            # With an explicit source the active file is the predecessor.
            state = 'READY' if previous else 'ACTIVE'
        else:
            state = 'PENDING' if ref else 'READY'
        config = fingerprint(self.p, unit, drop, base_id, overlay_id, req['overlay'], template, req['ads'])
        core = fingerprint(config, generation, proc, row['MainPID'], row['ExecMainStartTimestampMonotonic'],
                           row['ExecStart'], row['EnvironmentFiles'], row['DropInPaths'])
        folder = directory(self.folder) if exists(self.folder) else None
        info = dict(state=state, runtime=live, prior=proc['prior'], pid=int(row['MainPID']), start=proc['ticks'],
                    base=base_id[1], overlay=overlay_id[1],
                    unit=unit[1], reference=ref[1] if ref else None, reload=row['NeedDaemonReload'])
        archive = None
        if previous:
            info.update(previous=Path(previous).name, previous_overlay=prior_id[1],
                        previous_template=sha(prior_template.encode()))
            old_ref = ref
            if not loaded:
                data, archive = read(self.archive(ref), 0o644)
                require(data == reference(previous), 'PRIOR_REFERENCE')
                old_ref = archive
            # Exclude only ctime on the exchanged inode. It changes on rename.
            core = fingerprint(core, previous, prior_id, prior_template, old_ref[0][:-1], old_ref[1])
        if state == 'PENDING':
            require(OWNER in os.listxattr(str(self.ref), follow_symlinks=False), 'UNOWNED_PENDING')
            tag = os.getxattr(str(self.ref), OWNER, follow_symlinks=False).decode()
            require(re.fullmatch(('S' if previous else '[DF]') + '[0-9a-f]{128}', tag) and
                    tag[65:] == fingerprint(core, tag[:65], ref[0][:2], folder[:2]), 'PENDING_DRIFT')
            info.update(created=tag[0], build=tag[1:65])
        if not deploying:
            self.guard()
        snap = dict(info=info, core=core, config=config, folder=folder, ref=ref, pointer=proc['pointer'])
        if archive:
            snap['archive'] = archive
        return snap

    def prior(self, snap):
        p = self.p
        args = ['bash', '-s', '--', p['current'], p['releases_root'], p['deployment_lock'],
                self.unit, 'live', p['locale'], p['production_public_url'].rstrip('/')]
        result = json.loads(command(args, self.req['prior_script'].encode()).decode())
        require((result['pointer'], result['input_identity']) == (snap['pointer'], snap['info']['prior']), 'PRIOR')

    def prepare(self, snap):
        new_folder = not snap['folder']
        if new_folder:
            self.stage.mkdir(mode=0o700)
            os.chmod(str(self.stage), 0o755)
        path = self.stage / REFERENCE if new_folder else self.stage
        with path.open('xb') as f:
            f.write(reference(self.req['overlay']))
            f.flush()
            os.fchmod(f.fileno(), 0o644)
            # No separate receipt. The tag on this inode binds the approved
            # predecessor, process, manager epoch and Build until first reload.
            prefix = ('S' if 'previous' in snap['info'] else 'D' if new_folder else 'F') + self.req['build']
            tag = prefix + fingerprint(snap['core'], prefix, stamp(os.fstat(f.fileno()))[:2],
                                       directory(self.stage if new_folder else self.folder)[:2])
            os.setxattr(f.fileno(), OWNER, tag.encode(), os.XATTR_CREATE)
            os.fsync(f.fileno())
        sync(path.parent)
        data, meta = read(path, 0o644)
        require(data == reference(self.req['overlay']), 'STAGE')
        return self.stage, self.folder if new_folder else self.ref, meta

    def change(self, snap, rows):
        withdraw = self.req['action'] == 'withdraw'
        info = snap['info']
        if withdraw:
            require(info['state'] == 'PENDING' and self.req['token'] == fingerprint('withdraw', snap), 'WITHDRAWAL')
        elif info['state'] != 'READY':
            return snap, 'NO_CHANGE'
        switching = 'previous' in info
        require(hasattr(ctypes.CDLL(None), 'renameat2'), 'NO_REPLACE_UNAVAILABLE')
        os.umask(0o077)
        self.lock.mkdir(mode=0o700)
        self.mutation = 'unknown'
        self.lock_id = directory(self.lock)
        self.guard()
        self.prior(snap)
        check_shared_dropins(self.req)
        require(self.snapshot() == snap, 'LOCKED_CAS')
        if withdraw and switching:
            src, dst, meta = self.archive(snap['ref']), self.ref, snap['archive']
        elif withdraw:
            whole = info['created'] == 'D'
            if whole:
                require(list(self.folder.iterdir()) == [self.ref], 'EXTRA_FILES')
            src = self.folder if whole else self.ref
            dst = SYSTEM / ('.' + self.unit + '.withdrawn-' + self.req['token'])
            meta = snap['ref']
        else:
            src, dst, meta = self.prepare(snap)
            if src.is_dir():
                require(list(src.iterdir()) == [src / REFERENCE], 'STAGE_FILES')
            require(read(src / REFERENCE if src.is_dir() else src, 0o644)[1] == meta, 'STAGE_DRIFT')
        if switching and not withdraw:
            require(not exists(self.archive(meta)), 'ARCHIVE_EXISTS')
        require(inventory(self.req)[0] == rows and self.snapshot() == snap
                and (switching or not exists(dst)), 'WRITE_CAS')
        self.guard()
        if switching:
            rename_sync(src, dst, 2)  # RENAME_EXCHANGE, no missing-reference window
            if not withdraw:
                # Read the PENDING result by target alone, just like later checks.
                self.req.pop('from_overlay', None)
                move_new(src, self.archive(meta))
            else:
                self.req['from_overlay'] = info['previous']
                move_new(src, SYSTEM / ('.' + self.unit + '.withdrawn-' + self.req['token']))
        else:
            move_new(src, dst)
        after = self.snapshot()
        moved = dst / REFERENCE if dst.is_dir() else dst
        _, actual = read(moved, 0o644)
        require(actual[0][:2] == meta[0][:2] and actual[1] == meta[1]
                and after['core'] == snap['core'] and not exists(src)
                and after['info']['state'] == ('READY' if withdraw else 'PENDING'), 'READBACK')
        final_rows, _ = inventory(self.req)
        require(all(final_rows[k] == rows[k] for k in rows if k != self.unit), 'OTHER_CHANGED')
        self.guard()
        self.lock.rmdir()
        self.lock_id = None
        sync(self.lock.parent)
        require(self.snapshot() == after, 'UNLOCKED_DRIFT')
        self.mutation = 'known'
        return after, 'WITHDRAWN' if withdraw else 'INSTALLED_PENDING'

    def execute(self):
        req = self.req
        require((os.geteuid(), os.getegid()) == ROOT, 'NOT_ROOT')
        directory(SYSTEM)
        write = req['action'] in ('install', 'withdraw')
        if write:
            # Shared with both repository daemon-reload sites. No lock file.
            fd = os.open(str(SYSTEM), os.O_DIRECTORY | os.O_NOFOLLOW)
            fcntl.flock(fd, fcntl.LOCK_EX | fcntl.LOCK_NB)
        self.guard()
        require(not exists(self.stage), 'STAGE_PRESENT')
        rows, consumers = inventory(req)
        snap = self.snapshot()
        self.prior(snap)
        require(self.snapshot() == snap and inventory(req)[0] == rows, 'INSPECTION_DRIFT')
        binding = fingerprint(snap, req['build'], req['authority'], rows)
        stop = snap['info']['state']
        if req['action'] == 'verify':
            require(stop == 'ACTIVE', 'NOT_ACTIVE')
        if req['build']:
            require(current_version(Path(req['overlay']).name), 'LEGACY_TARGET')
            if stop == 'PENDING':
                require(req['build'] == snap['info']['build'], 'PENDING_BUILD')
        if write:
            if req['action'] == 'install':
                require(binding == req['expect'], 'APPROVAL_CAS')
            snap, stop = self.change(snap, rows)
        result = dict(snap['info'], stop=stop, mutation=self.mutation, consumers=consumers)
        if req['action'] == 'check' and req['build']:
            result['binding'] = binding
        if stop == 'INSTALLED_PENDING':
            result['token'] = fingerprint('withdraw', snap)
        return result


def run(req):
    site = Site(req)
    try:
        result = site.execute()
    except BaseException as exc:
        reason = str(exc) if isinstance(exc, Stop) else type(exc).__name__
        result = dict(stop='FAILED', reason=reason, mutation=site.mutation)
    print(json.dumps(result, sort_keys=True))


def deployment(req, phase, unit, staging):
    """Read-only gate inside the existing global reload critical section."""
    try:
        site = Site(req)
        require(site.unit == unit and not exists(site.stage), 'DEPLOY_TARGET')
        rows, _ = inventory(req)
        if not exists(site.ref):
            live = site.p['production_state'] == 'live'
            require(not live or unit in rows, 'SERVICE_SET')
            if live or phase == 'after':
                row = service(req)
                layout(row, site.p['environment_file'])
            raw, meta = read(Path(site.p['environment_file']), 0o600)
            base = assignments(raw)
            current_base(base, req['template'].encode(), req['ads'])
            if live or phase == 'after':
                require(process(site.p, row)[0] == base and row == service(req), 'LOADED_PROCESS_DRIFT')
            print('BASE_ONLY-' + fingerprint(meta))
            return
        require(site.p['production_state'] == 'live', 'FIRST_DROPIN')
        raw, _ = read(site.ref, 0o644)
        name = Path(raw.decode().strip()).name
        require(current_version(name), 'LEGACY_TARGET')
        req['overlay'] = str(Path(site.p['environment_file']).parent / name)
        snap = site.snapshot(deploying=True)
        if snap['info']['state'] == 'PENDING':
            require(phase == 'before', 'STILL_PENDING')
            manifest = json.loads(read(Path(staging) / 'release.json', 0o644)[0].decode())
            published = datetime.datetime.strptime(manifest['published_at'], '%Y-%m-%dT%H:%M:%SZ')
            require(manifest['input_build_sha256'] == snap['info']['build']
                    and published.replace(tzinfo=datetime.timezone.utc).timestamp() > site.ref.lstat().st_ctime,
                    'NEW_PUBLISH_REQUIRED')
        else:
            require(snap['info']['state'] == 'ACTIVE', 'NOT_ACTIVE')
        prefix = 'PENDING-' if snap['info']['state'] == 'PENDING' else ''
        print(prefix + fingerprint(snap['config'], snap['ref']))
    except BaseException as exc:
        raise SystemExit('analytics guard: ' + (str(exc) if isinstance(exc, Stop) else type(exc).__name__))
