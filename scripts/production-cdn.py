#!/usr/bin/env python3
"""Identity-bound Production CDN authority checks and hostname purge.

The local coordinator accepts only a formal locale.  The same file is sent to
the aliyun root account for secret handling and API calls; credentials never
return to the caller.  Keep this file parseable by aliyun's Python 3.6.
"""

import argparse
import base64
import datetime
import hashlib
import hmac
import importlib.util
import json
import os
import pathlib
import re
import shutil
import socket
import stat
import subprocess
import sys
import tempfile
import time
import urllib.error
import urllib.parse
import urllib.request


ROOT = pathlib.Path(__file__).resolve().parent.parent
TENCENT_ENDPOINT = "https://teo.tencentcloudapi.com"
TENCENT_HOST = "teo.tencentcloudapi.com"
TENCENT_SERVICE = "teo"
TENCENT_VERSION = "2022-09-01"
READ_ATTEMPTS = 3
POLL_ATTEMPTS = 10
RECONCILE_ATTEMPTS = 3
RECONCILE_WINDOW_SECONDS = 180
REMOTE_FORWARD_ATTEMPTS = 3
REMOTE_FORWARD_COLLISION = "remote port forwarding failed for listen port"
SHARED_ASSETS_RECEIPT_V1 = "go-tour-i18n/shared-assets-production-receipt/v1"
SHARED_ASSETS_RECEIPT_V2 = "go-tour-i18n/shared-assets-production-receipt/v2"
SHARED_PURGE_BATCH_LIMIT = 100
SHARED_ASSETS_BOUNDARY_PATHS = [
    "tour/script.js",
    "tour/static/img/tree.png",
    "tour/static/partials/editor.html",
]
SAFE_SHARED_PATH = re.compile(r"^[A-Za-z0-9._/&-]+$")


class CDNError(RuntimeError):
    pass


class TransportError(CDNError):
    pass


class MutationUncertain(CDNError):
    pass


def _json_bytes(value):
    return json.dumps(value, ensure_ascii=False, sort_keys=True,
                      separators=(",", ":")).encode("utf-8")


def _sha256(value):
    return hashlib.sha256(value).hexdigest()


def tc3_headers(secret_id, secret_key, action, payload, timestamp):
    """Return deterministic Tencent Cloud API 3.0 headers."""
    body = _json_bytes(payload)
    date = datetime.datetime.fromtimestamp(timestamp, datetime.timezone.utc).strftime("%Y-%m-%d")
    content_type = "application/json; charset=utf-8"
    canonical_headers = (
        "content-type:" + content_type + "\n" +
        "host:" + TENCENT_HOST + "\n" +
        "x-tc-action:" + action.lower() + "\n"
    )
    signed_headers = "content-type;host;x-tc-action"
    canonical_request = "POST\n/\n\n%s\n%s\n%s" % (
        canonical_headers, signed_headers, _sha256(body))
    scope = "%s/%s/tc3_request" % (date, TENCENT_SERVICE)
    string_to_sign = "TC3-HMAC-SHA256\n%d\n%s\n%s" % (
        timestamp, scope, _sha256(canonical_request.encode("utf-8")))

    def sign(key, message):
        return hmac.new(key, message.encode("utf-8"), hashlib.sha256).digest()

    secret_date = sign(("TC3" + secret_key).encode("utf-8"), date)
    secret_service = sign(secret_date, TENCENT_SERVICE)
    secret_signing = sign(secret_service, "tc3_request")
    signature = hmac.new(secret_signing, string_to_sign.encode("utf-8"), hashlib.sha256).hexdigest()
    authorization = (
        "TC3-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s" %
        (secret_id, scope, signed_headers, signature)
    )
    return {
        "Authorization": authorization,
        "Content-Type": content_type,
        "Host": TENCENT_HOST,
        "X-TC-Action": action,
        "X-TC-Timestamp": str(timestamp),
        "X-TC-Version": TENCENT_VERSION,
    }, body


class UrllibTransport(object):
    def request(self, method, url, headers, body, timeout):
        request = urllib.request.Request(url, data=body, headers=headers, method=method)
        try:
            with urllib.request.urlopen(request, timeout=timeout) as response:
                raw = response.read()
        except urllib.error.HTTPError as exc:
            raw = exc.read()
            try:
                data = json.loads(raw.decode("utf-8"))
            except (UnicodeError, ValueError):
                raise CDNError("Tencent API returned HTTP %d" % exc.code)
            return data
        except (urllib.error.URLError, OSError) as exc:
            raise TransportError("transport failure: %s" % exc)
        try:
            return json.loads(raw.decode("utf-8"))
        except (UnicodeError, ValueError) as exc:
            raise TransportError("incomplete or invalid JSON response: %s" % exc)


class TencentClient(object):
    def __init__(self, secret_id, secret_key, transport=None, now=None, sleep=None):
        self.secret_id = secret_id
        self.secret_key = secret_key
        self.transport = transport or UrllibTransport()
        self.now = now or time.time
        self.sleep = sleep or time.sleep

    def call(self, action, payload, mutation=False):
        attempts = 1 if mutation else READ_ATTEMPTS
        last = None
        for attempt in range(attempts):
            timestamp = int(self.now())
            headers, body = tc3_headers(self.secret_id, self.secret_key, action, payload, timestamp)
            try:
                data = self.transport.request("POST", TENCENT_ENDPOINT, headers, body, 20)
            except TransportError as exc:
                last = exc
                if mutation:
                    raise MutationUncertain(str(exc))
                if attempt + 1 < attempts:
                    self.sleep(attempt + 1)
                    continue
                raise
            if type(data) is not dict or type(data.get("Response")) is not dict:
                exc = TransportError("missing Tencent Response object")
                if mutation:
                    raise MutationUncertain(str(exc))
                last = exc
                if attempt + 1 < attempts:
                    self.sleep(attempt + 1)
                    continue
                raise exc
            response = data["Response"]
            if "Error" in response:
                error = response.get("Error") or {}
                raise CDNError("Tencent API error %s: %s" %
                               (error.get("Code", "unknown"), error.get("Message", "unknown")))
            return response
        raise last or TransportError("read retry exhausted")


def _one_exact(items, label):
    if type(items) is not list or len(items) != 1 or type(items[0]) is not dict:
        raise CDNError("%s must resolve to exactly one result" % label)
    return items[0]


def _complete_page(response, field, label):
    items = response.get(field)
    total = response.get("TotalCount")
    if type(items) is not list or type(total) is not int or total != len(items):
        raise CDNError("%s response is incomplete or inconsistent" % label)
    return items


def _edgeone_zone_id(zone, zone_name):
    if zone.get("ZoneName") != zone_name:
        raise CDNError("EdgeOne ZoneName does not match the formal zone name")
    zone_id = zone.get("ZoneId")
    if type(zone_id) is not str or not zone_id:
        raise CDNError("EdgeOne ZoneId is missing or empty")
    if (zone.get("ActiveStatus") != "active" or zone.get("Paused") is not False or
            zone.get("LockStatus") != "enable"):
        raise CDNError("EdgeOne zone is inactive, paused, or locked")
    zone_type = zone.get("Type")
    if zone_type == "partial":
        if zone.get("Status") not in ("active", "pending") or zone.get("CnameStatus") != "finished":
            raise CDNError("EdgeOne partial zone has invalid NS or CNAME status")
    elif zone_type == "full":
        if zone.get("Status") != "active":
            raise CDNError("EdgeOne full zone NS status is not active")
    else:
        raise CDNError("unsupported EdgeOne zone Type: %r" % zone_type)
    return zone_id


def resolve_edgeone_identity(client, zone_name, hostname):
    zone_response = client.call("DescribeZones", {
        "Filters": [{"Name": "zone-name", "Values": [zone_name], "Fuzzy": False}],
        "Limit": 100,
        "Offset": 0,
    })
    zone = _one_exact(_complete_page(zone_response, "Zones", "EdgeOne zone"), "EdgeOne zone")
    zone_id = _edgeone_zone_id(zone, zone_name)
    domain_response = client.call("DescribeAccelerationDomains", {
        "ZoneId": zone_id,
        "Filters": [{"Name": "domain-name", "Values": [hostname], "Fuzzy": False}],
        "Limit": 100,
        "Offset": 0,
    })
    domains = _complete_page(domain_response, "AccelerationDomains", "EdgeOne acceleration domain")
    domain = _one_exact(domains, "EdgeOne acceleration domain")
    if (domain.get("ZoneId") != zone_id or domain.get("DomainName") != hostname or
            domain.get("DomainStatus") != "online"):
        raise CDNError("EdgeOne acceleration domain identity/status is not exact and online")
    return zone_id, zone_response.get("RequestId"), domain_response.get("RequestId")


def _parse_time(value):
    if type(value) is not str:
        return None
    try:
        normalized = value[:-1] + "+00:00" if value.endswith("Z") else value
        parsed = datetime.datetime.strptime(normalized[:19], "%Y-%m-%dT%H:%M:%S")
        return int((parsed - datetime.datetime(1970, 1, 1)).total_seconds())
    except (ValueError, TypeError):
        return None


def _task_state(task, job_id, hostname):
    if (type(job_id) is not str or not job_id or type(task) is not dict or task.get("JobId") != job_id or
            task.get("Type") != "purge_host" or task.get("Target") != hostname):
        raise CDNError("EdgeOne purge task identity mismatch")
    status = task.get("Status")
    if status not in ("processing", "success", "failed", "timeout", "canceled"):
        raise CDNError("unknown EdgeOne purge task status: %r" % status)
    return status


def poll_edgeone_task(client, zone_id, job_id, hostname):
    payload = {
        "ZoneId": zone_id,
        "Filters": [{"Name": "job-id", "Values": [job_id], "Fuzzy": False}],
        "Limit": 2,
        "Offset": 0,
    }
    for attempt in range(POLL_ATTEMPTS):
        response = client.call("DescribePurgeTasks", payload)
        tasks = _complete_page(response, "Tasks", "EdgeOne purge JobId")
        if not tasks:
            if attempt + 1 < POLL_ATTEMPTS:
                client.sleep(2)
                continue
            raise MutationUncertain("EdgeOne purge JobId did not become visible before polling exhausted")
        task = _one_exact(tasks, "EdgeOne purge JobId")
        status = _task_state(task, job_id, hostname)
        if status == "success":
            return response.get("RequestId")
        if status != "processing":
            raise CDNError("EdgeOne purge task ended with status %s" % status)
        if attempt + 1 < POLL_ATTEMPTS:
            client.sleep(2)
    raise MutationUncertain("EdgeOne purge task polling exhausted")


def reconcile_edgeone_task(client, zone_id, hostname, started_at):
    start = started_at - RECONCILE_WINDOW_SECONDS
    end = int(client.now()) + RECONCILE_WINDOW_SECONDS
    payload = {
        "ZoneId": zone_id,
        "StartTime": datetime.datetime.fromtimestamp(start, datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
        "EndTime": datetime.datetime.fromtimestamp(end, datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
        "Filters": [
            {"Name": "domains", "Values": [hostname], "Fuzzy": False},
            {"Name": "type", "Values": ["purge_host"], "Fuzzy": False},
        ],
        "Limit": 100,
        "Offset": 0,
    }
    for attempt in range(RECONCILE_ATTEMPTS):
        response = client.call("DescribePurgeTasks", payload)
        tasks = _complete_page(response, "Tasks", "EdgeOne reconciliation")
        matches = []
        for task in tasks:
            created = _parse_time(task.get("CreateTime") if type(task) is dict else None)
            if (type(task) is dict and task.get("Type") == "purge_host" and
                    task.get("Target") == hostname and created is not None and start <= created <= end):
                matches.append(task)
        if len(matches) == 1:
            task = matches[0]
            _task_state(task, task.get("JobId"), hostname)
            return task
        if len(matches) > 1:
            raise CDNError("EdgeOne reconciliation found ambiguous matching purge tasks")
        if attempt + 1 < RECONCILE_ATTEMPTS:
            client.sleep(2)
    return None


def purge_edgeone(client, zone_id, hostname):
    payload = {"ZoneId": zone_id, "Type": "purge_host", "Method": "delete", "Targets": [hostname]}
    for mutation_attempt in range(2):
        started_at = int(client.now())
        try:
            response = client.call("CreatePurgeTask", payload, mutation=True)
        except MutationUncertain:
            try: task = reconcile_edgeone_task(client, zone_id, hostname, started_at)
            except CDNError as exc: raise MutationUncertain("EdgeOne reconciliation is not exact; stop") from exc
            if task is not None:
                status = _task_state(task, task.get("JobId"), hostname)
                if status == "success":
                    return None
                if status != "processing":
                    raise CDNError("EdgeOne reconciled purge task ended with status %s" % status)
                return poll_edgeone_task(client, zone_id, task.get("JobId"), hostname)
            if mutation_attempt == 0:
                continue
            raise MutationUncertain("EdgeOne mutation result remains unresolved after reconciliation")
        failed = response.get("FailedList")
        job_id = response.get("JobId")
        if type(failed) is not list:raise MutationUncertain("EdgeOne purge response lacks terminal failure/task identity")
        if failed:
            raise CDNError("EdgeOne CreatePurgeTask FailedList is not empty")
        if type(job_id) is not str or not job_id:
            raise MutationUncertain("EdgeOne CreatePurgeTask returned no JobId")
        return poll_edgeone_task(client, zone_id, job_id, hostname)
    raise CDNError("EdgeOne purge did not reach a terminal result")


class CloudflareClient(object):
    def __init__(self, token, transport, sleep=None):
        self.token = token
        self.transport = transport
        self.sleep = sleep or time.sleep
        self.base = "https://api.cloudflare.com/client/v4"

    def _request(self, method, path, payload=None, mutation=False):
        attempts = 1 if mutation else READ_ATTEMPTS
        body = None if payload is None else _json_bytes(payload)
        headers = {"Authorization": "Bearer " + self.token, "Content-Type": "application/json"}
        for attempt in range(attempts):
            try:
                data = self.transport.request(method, self.base + path, headers, body, 20)
            except TransportError as exc:
                if mutation:
                    raise MutationUncertain(str(exc))
                if attempt + 1 < attempts:
                    self.sleep(attempt + 1)
                    continue
                raise
            if type(data) is not dict:
                if mutation:
                    raise MutationUncertain("Cloudflare mutation response is incomplete")
                raise CDNError("Cloudflare response is not an object")
            if mutation and type(data.get("success")) is not bool:
                raise MutationUncertain("Cloudflare mutation response has no definite success/failure")
            if data.get("success") is not True:
                raise CDNError("Cloudflare API reported a definite failure")
            return data
        raise CDNError("Cloudflare read retry exhausted")

    def resolve_zone(self, zone_name):
        query = urllib.parse.urlencode({"name": zone_name, "status": "active"})
        result = self._request("GET", "/zones?" + query).get("result")
        zone = _one_exact(result, "Cloudflare zone")
        if not zone.get("id") or zone.get("name") not in (None, zone_name):
            raise CDNError("Cloudflare zone identity mismatch")
        return zone["id"]

    def purge_hostname(self, zone_id, hostname):
        try:
            response = self._request("POST", "/zones/%s/purge_cache" % zone_id,
                                     {"hosts": [hostname]}, mutation=True)
        except MutationUncertain as exc:
            # Cloudflare exposes no formal purge-task query for this operation.
            raise MutationUncertain("Cloudflare purge result is uncertain; no duplicate mutation was attempted") from exc
        if type(response.get("result")) is not dict or not response["result"].get("id"):
            raise MutationUncertain("Cloudflare purge response has no exact result.id")

    def purge_files(self, zone_id, urls):
        try:
            response = self._request("POST", "/zones/%s/purge_cache" % zone_id,
                                     {"files": urls}, mutation=True)
        except MutationUncertain as exc:
            raise MutationUncertain(
                "Cloudflare exact-URL purge result is uncertain; no duplicate mutation was attempted") from exc
        result = response.get("result")
        if type(result) is not dict or type(result.get("id")) is not str or not result.get("id"):
            raise MutationUncertain(
                "Cloudflare exact-URL purge response has no result.id; no duplicate mutation was attempted")


class CurlTransport(object):
    def __init__(self, socks):
        self.socks = socks

    def request(self, method, url, headers, body, timeout):
        header_file = tempfile.NamedTemporaryFile(mode="w", delete=False)
        try:
            os.chmod(header_file.name, 0o600)
            for name, value in headers.items():
                header_file.write("%s: %s\n" % (name, value))
            header_file.close()
            command = ["curl", "--socks5-hostname", self.socks, "-sS", "--connect-timeout", "5",
                       "--max-time", str(timeout), "-X", method, "-H", "@" + header_file.name,
                       "-w", "\n%{http_code}", url]
            if body is not None:
                command[-1:-1] = ["--data-binary", "@-"]
            completed = subprocess.run(command, input=body, stdout=subprocess.PIPE,
                                       stderr=subprocess.PIPE, check=False)
            if completed.returncode != 0:
                raise TransportError("curl exit %d" % completed.returncode)
            raw, separator, status = completed.stdout.rpartition(b"\n")
            if not separator or status != b"200":
                raise CDNError("Cloudflare API returned HTTP %s" % status.decode("ascii", "replace"))
            try:
                return json.loads(raw.decode("utf-8"))
            except (UnicodeError, ValueError) as exc:
                raise TransportError("incomplete or invalid JSON response: %s" % exc)
        finally:
            try:
                os.unlink(header_file.name)
            except OSError:
                pass


def read_secret(path, required, exact=False):
    info = os.lstat(path)
    if not stat.S_ISREG(info.st_mode) or info.st_uid != 0 or info.st_gid != 0 or stat.S_IMODE(info.st_mode) != 0o600:
        raise CDNError("secret file must be a root:root 0600 regular file")
    values = {}
    with open(path, encoding="utf-8") as source:
        lines = source.read().splitlines()
    for line in lines:
        if not line or line.lstrip().startswith("#"):
            continue
        if "=" not in line:
            raise CDNError("secret file contains an invalid assignment")
        name, value = line.split("=", 1)
        if name in values or not name:
            raise CDNError("secret file contains a duplicate or invalid name")
        values[name] = value.strip().strip("'\"")
    if exact and set(values) != set(required):
        raise CDNError("secret file keys do not match the formal contract")
    for name in required:
        if not values.get(name):
            raise CDNError("secret file is missing required non-empty variables")
    return [values[name] for name in required]


def _safe_shared_path(value):
    return (type(value) is str and bool(value) and SAFE_SHARED_PATH.fullmatch(value) is not None and
            not value.startswith("/") and ".." not in value and "//" not in value and "\\" not in value)


def load_shared_assets_receipt(receipt_path, shared):
    path = pathlib.Path(receipt_path)
    if not path.is_file() or path.is_symlink():
        raise CDNError("shared-assets receipt must be a real regular file")
    try:
        receipt = json.loads(path.read_text(encoding="utf-8"))
    except (OSError, ValueError) as exc:
        raise CDNError("cannot read shared-assets receipt: %s" % exc)
    if type(receipt) is not dict:
        raise CDNError("shared-assets receipt must be an object")
    core = {"schema", "export_dir", "manifest_sha256", "deployment_result",
            "production_base_url", "changed_paths", "boundary_paths"}
    schema = receipt.get("schema")
    expected = core if schema == SHARED_ASSETS_RECEIPT_V1 else core | {"purge_result", "verification_result"}
    if schema==SHARED_ASSETS_RECEIPT_V2 and "purge_chunks" in receipt: expected.add("purge_chunks")
    if schema not in (SHARED_ASSETS_RECEIPT_V1, SHARED_ASSETS_RECEIPT_V2) or set(receipt) != expected:
        raise CDNError("shared-assets receipt schema or keys are invalid")
    export_dir = pathlib.Path(receipt.get("export_dir", ""))
    if (not export_dir.is_absolute() or not export_dir.is_dir() or export_dir.is_symlink() or
            export_dir.resolve() != export_dir or path.resolve() not in (
                pathlib.Path(str(export_dir) + ".verification-receipt.json"),
                pathlib.Path(str(export_dir) + ".shared-assets-execution.json"))):
        raise CDNError("shared-assets receipt is not bound to a canonical export directory")
    manifest = export_dir / "SHA256SUMS"
    try:
        actual_manifest = hashlib.sha256(manifest.read_bytes()).hexdigest()
    except OSError as exc:
        raise CDNError("cannot read shared-assets export manifest: %s" % exc)
    if type(receipt.get("manifest_sha256")) is not str or receipt["manifest_sha256"] != actual_manifest:
        raise CDNError("shared-assets receipt manifest identity mismatch")
    origin = shared["shared_assets_public_origin"].rstrip("/")
    parsed = urllib.parse.urlsplit(origin)
    if (receipt.get("production_base_url", "").rstrip("/") != origin or parsed.scheme != "https" or
            not parsed.hostname or parsed.path not in ("", "/") or parsed.query or parsed.fragment):
        raise CDNError("shared-assets receipt origin does not match formal production identity")
    if receipt.get("boundary_paths") != SHARED_ASSETS_BOUNDARY_PATHS:
        raise CDNError("shared-assets receipt boundary policy mismatch")
    changed = receipt.get("changed_paths")
    deployed = receipt.get("deployment_result")
    if (type(changed) is not list or len(changed) != len(set(changed)) or
            any(not _safe_shared_path(value) for value in changed)):
        raise CDNError("shared-assets receipt changed_paths are invalid")
    if deployed == "DEPLOYED" and not changed:
        raise CDNError("DEPLOYED shared-assets receipt has no changed_paths")
    if deployed == "NO_CHANGES" and changed:
        raise CDNError("NO_CHANGES shared-assets receipt contains changed_paths")
    if deployed not in ("DEPLOYED", "NO_CHANGES"):
        raise CDNError("shared-assets receipt deployment_result is invalid")
    if schema == SHARED_ASSETS_RECEIPT_V2:
        if receipt.get("purge_result") not in ("PENDING", "ATTEMPTED", "PASS", "SKIPPED"):
            raise CDNError("shared-assets receipt purge_result is invalid")
        if receipt.get("verification_result") not in ("PENDING", "PASS"):
            raise CDNError("shared-assets receipt verification_result is invalid")
        if ((deployed == "DEPLOYED") != (receipt["purge_result"] in ("PENDING", "ATTEMPTED", "PASS")) or
                (deployed == "NO_CHANGES") != (receipt["purge_result"] == "SKIPPED")):
            raise CDNError("shared-assets receipt purge state conflicts with deployment_result")
        if "purge_chunks" in receipt:
            urls=[origin+"/"+p for p in changed]
            expected_chunks=shared_purge_chunks(urls,receipt["manifest_sha256"])
            chunks=receipt["purge_chunks"]
            if type(chunks) is not list or len(chunks)!=len(expected_chunks): raise CDNError("shared purge chunk set mismatch")
            pending=False
            for actual,want in zip(chunks,expected_chunks):
                if type(actual) is not dict or set(actual)!=set(want) or any(actual.get(k)!=want[k] for k in ("identity","input_identity","urls")) or actual.get("result") not in ("PENDING","ATTEMPTED","PASS"):
                    raise CDNError("shared purge chunk input/result mismatch")
                if actual["result"]=="PASS" and pending:raise CDNError("shared purge chunks must be a completed prefix")
                if actual["result"]!="PASS":pending=True
            if receipt["purge_result"]=="PASS" and pending:raise CDNError("partial shared purge cannot pass")
    return receipt, [origin + "/" + value for value in changed]

def shared_purge_chunks(urls,input_identity):
    return [{"identity":_sha256(_json_bytes(part)),"input_identity":input_identity,"urls":part,"result":"PENDING"}
            for part in [urls[i:i+SHARED_PURGE_BATCH_LIMIT] for i in range(0,len(urls),SHARED_PURGE_BATCH_LIMIT)]]


def write_shared_assets_receipt(receipt_path, receipt):
    path = pathlib.Path(receipt_path)
    temporary = path.with_name(path.name + ".tmp-%d" % os.getpid())
    try:
        temporary.write_text(json.dumps(receipt, ensure_ascii=False, sort_keys=True,
                                        separators=(",", ":")) + "\n", encoding="utf-8")
        os.chmod(str(temporary), 0o644)
        os.replace(str(temporary), str(path))
    finally:
        try:
            temporary.unlink()
        except OSError:
            pass


def remote_main(encoded):
    config = json.loads(base64.b64decode(encoded).decode("utf-8"))
    provider = config["provider"]
    action = config["action"]
    if provider == "edgeone":
        hostname = config["hostname"]
        secret_id, secret_key = read_secret(config["secret_file"],
                                            ("TENCENTCLOUD_SECRET_ID", "TENCENTCLOUD_SECRET_KEY"), exact=True)
        client = TencentClient(secret_id, secret_key)
        zone_id, zone_request, domain_request = resolve_edgeone_identity(client, config["zone_name"], hostname)
        if action == "preflight":
            print("EDGEONE AUTHORITY PREFLIGHT: PASS")
            print("zone_name: %s" % config["zone_name"])
            print("zone_id: %s" % zone_id)
            print("hostname: %s" % hostname)
            if zone_request or domain_request:
                print("request_id: %s" % (domain_request or zone_request))
            return 0
        purge_edgeone(client, zone_id, hostname)
        print("EDGEONE HOSTNAME PURGE: PASS")
        return 0
    token, = read_secret(config["secret_file"], ("CF_Token",))
    client = CloudflareClient(token, CurlTransport(config["socks"]))
    zone_id = client.resolve_zone(config["zone_name"])
    if action == "shared-assets-preflight":
        print("CLOUDFLARE SHARED-ASSETS AUTHORITY PREFLIGHT: PASS")
        print("zone_name: %s" % config["zone_name"])
        print("origin: %s" % config["origin"])
        return 0
    if action == "purge-shared-assets":
        client.purge_files(zone_id, config["files"])
        print("CLOUDFLARE SHARED-ASSETS EXACT-URL PURGE: PASS")
        return 0
    hostname = config["hostname"]
    if action == "preflight":
        print("CLOUDFLARE AUTHORITY PREFLIGHT: PASS")
        print("zone_name: %s" % config["zone_name"])
        print("hostname: %s" % hostname)
        return 0
    client.purge_hostname(zone_id, hostname)
    print("CLOUDFLARE HOSTNAME PURGE: PASS")
    return 0


def _load_identity():
    spec = importlib.util.spec_from_file_location("production_identity_cdn", ROOT / "scripts" / "production-identity.py")
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module.load_identity(ROOT / "production" / "identity.json")


def _free_port():
    listener = socket.socket()
    try:
        listener.bind(("127.0.0.1", 0))
        return listener.getsockname()[1]
    finally:
        listener.close()


def _close_ssh_control(host, options):
    try:
        subprocess.run(["ssh"] + options + ["-O", "exit", host], stdout=subprocess.DEVNULL,
                       stderr=subprocess.DEVNULL, check=False, timeout=10)
    except (OSError, subprocess.SubprocessError):
        pass


def _new_remote_port(used):
    for _ in range(REMOTE_FORWARD_ATTEMPTS):
        candidate = _free_port()
        if candidate not in used:
            return candidate
    raise CDNError("could not select a new reverse-forward candidate port")


def _open_aliyun_reverse_forward(base, control_dir, aliyun, local_port):
    from production_ssh import open_master

    used = set()
    for attempt in range(REMOTE_FORWARD_ATTEMPTS):
        aliyun_port = _new_remote_port(used)
        used.add(aliyun_port)
        control = control_dir / ("aliyun-%d.control" % (attempt + 1))
        options = base + ["-o", "ControlMaster=yes", "-o", "ControlPersist=yes",
                          "-o", "ExitOnForwardFailure=yes", "-o", "GatewayPorts=no",
                          "-o", "ControlPath=" + str(control)]
        try:
            completed = open_master(aliyun, control, options, ["-R",
                                    "127.0.0.1:%d:127.0.0.1:%d" % (aliyun_port, local_port)])
        except (OSError, subprocess.SubprocessError):
            _close_ssh_control(aliyun, options)
            raise
        if completed.returncode == 0:
            return options, aliyun_port
        _close_ssh_control(aliyun, options)
        stderr = completed.stderr or ""
        collision = (completed.returncode == 255 and
                     (REMOTE_FORWARD_COLLISION + " %d" % aliyun_port) in stderr)
        if collision and attempt + 1 < REMOTE_FORWARD_ATTEMPTS:
            print("[production-cdn] remote reverse-forward port collision; retrying with a new candidate (%d/%d)" %
                  (attempt + 1, REMOTE_FORWARD_ATTEMPTS), file=sys.stderr)
            continue
        if collision:
            raise CDNError("remote reverse-forward port collision retry exhausted after %d attempts" %
                           REMOTE_FORWARD_ATTEMPTS)
        if stderr:
            sys.stderr.write(stderr)
            if not stderr.endswith("\n"):
                sys.stderr.write("\n")
        raise CDNError("remote reverse forwarding failed (exit %d)" % completed.returncode)
    raise CDNError("remote reverse-forward setup did not complete")


def _run_remote_config(shared, config, before_request=None):
    from production_ssh import open_master

    action = config["action"]
    provider = config["provider"]
    control_dir = None
    controls = []
    base = ["-o", "BatchMode=yes", "-o", "ConnectTimeout=10", "-o", "ServerAliveInterval=5",
            "-o", "ServerAliveCountMax=3", "-o", "ConnectionAttempts=3"]
    aliyun = shared["aliyun_ssh_alias"]
    try:
        control_dir = pathlib.Path(tempfile.mkdtemp(prefix="go-tour-production-cdn-ssh.", dir="/tmp"))
        if provider == "cloudflare":
            local_port = _free_port()
            zcontrol = control_dir / "zgocloud.control"
            zoptions = base + ["-o", "ControlMaster=yes", "-o", "ControlPersist=yes", "-o", "ExitOnForwardFailure=yes", "-o", "ControlPath=" + str(zcontrol)]
            controls.append((shared["zgocloud_ssh_alias"], zoptions))
            result = open_master(shared["zgocloud_ssh_alias"], zcontrol, zoptions,
                                 ["-D", "127.0.0.1:%d" % local_port])
            if result.returncode:
                if result.stderr: sys.stderr.write(result.stderr)
                result.check_returncode()
            aliyun_options, aliyun_port = _open_aliyun_reverse_forward(base, control_dir, aliyun, local_port)
            controls.append((aliyun, aliyun_options))
            config["socks"] = "127.0.0.1:%d" % aliyun_port
        else:
            control = control_dir / "aliyun.control"
            aliyun_options = base + ["-o", "ControlPersist=60", "-o", f"ControlPath={control}"]
            controls.append((aliyun, aliyun_options))
            result = open_master(aliyun, control, aliyun_options)
            if result.returncode:
                if result.stderr: sys.stderr.write(result.stderr)
                result.check_returncode()
        encoded = base64.b64encode(_json_bytes(config)).decode("ascii")
        source = pathlib.Path(__file__).read_text(encoding="utf-8")
        if before_request is not None: before_request()
        try:
            result = subprocess.run(["ssh", *aliyun_options, aliyun, "python3", "-", "--remote", encoded],
                                    input=source, text=True, check=False, timeout=300)
        except subprocess.TimeoutExpired as exc:
            if action in ("purge","purge-shared-assets"):
                raise MutationUncertain("remote exact-URL purge timed out") from exc
            raise
        if result.returncode != 0:
            if action in ("purge","purge-shared-assets") and result.returncode != 1:
                raise MutationUncertain("remote exact-URL purge result is uncertain (exit %d)" % result.returncode)
            raise CDNError("remote CDN %s failed (exit %d)" % (action, result.returncode))
    finally:
        for host, options in reversed(controls):
            _close_ssh_control(host, options)
        if control_dir is not None:
            shutil.rmtree(str(control_dir), ignore_errors=True)


def coordinator(action, locale, execution_state=None):
    identity = _load_identity()
    profiles = [profile for profile in identity["locales"] if profile["locale"] == locale]
    if len(profiles) != 1:
        raise CDNError("locale has no unique formal production identity")
    profile = profiles[0]
    if profile["production_state"] != "live":
        raise CDNError("CDN maintenance requires production_state=live")
    shared = identity["shared"]
    if action == "purge":
        if execution_state is None:
            raise CDNError("hostname purge requires current per-locale execution state")
        path = pathlib.Path(execution_state)
        if not path.is_file() or path.is_symlink() or not path.name.endswith(".maintenance-production-state.json"):
            raise CDNError("invalid purge execution state")
        state = json.loads(path.read_text())
        if state.get("locale") != locale or state.get("schema")!="go-learning/maintenance-execution-state/v2":
            raise CDNError("purge state locale/action mismatch")
        spec=importlib.util.spec_from_file_location("cdn_current_release_contract",ROOT/"scripts/release_contract.py")
        contract=importlib.util.module_from_spec(spec);spec.loader.exec_module(contract)
        release=path.with_name(path.name[:-len(".maintenance-production-state.json")])
        info=contract.load(release,current=True)
        if info["input_identity"]!=state.get("INPUT_IDENTITY") or info["locale"]!=locale:
            raise CDNError("stale purge input identity")
        deployed=state.get("stages",{}).get("deploy",{})
        if deployed.get("result")!="PASS" or deployed.get("input_identity")!=info["input_identity"]:
            raise CDNError("purge requires exact successful deployment evidence")
        if state.get("stages", {}).get("purge", {}).get("result") == "PASS":
            print("HOSTNAME PURGE: CARRIED (no repeated POST)"); return
        if state.get("ACTION")!="PURGE": raise CDNError("purge action mismatch")
        prior=contract.prior_state(profile,info)
        if prior.get("input_identity")!=info["input_identity"]: raise CDNError("purge runtime changed from deployed input")
        if state.get("MUTATION_STATUS") != "ATTEMPTED" or state.get("cdn_attempt_started"):
            raise MutationUncertain("hostname purge attempted/unknown; refusing replay")
        def persist_attempt(started=True):
            marker=path.with_name(path.name+".cdn-attempt")
            if started:
                try:
                    with marker.open("x") as proof:
                        proof.write(info["input_identity"]+"\n");proof.flush();os.fsync(proof.fileno())
                except FileExistsError: raise MutationUncertain("exclusive hostname purge attempt exists; never replay")
            elif marker.is_file() and not marker.is_symlink() and marker.read_text()==info["input_identity"]+"\n":
                marker.unlink()
            state["cdn_attempt_started"] = started
            temporary = path.with_name(path.name + ".cdn-tmp-%d" % os.getpid())
            temporary.write_text(json.dumps(state, sort_keys=True, separators=(",", ":")) + "\n")
            os.replace(temporary, path)
    config = {
        "action": action,
        "provider": profile["cdn"],
        "hostname": profile["production_hostname"],
    }
    if profile["cdn"] == "edgeone":
        config.update(zone_name=shared["edgeone_zone_name"], secret_file=shared["edgeone_secret_file"])
    elif profile["cdn"] == "cloudflare":
        config.update(zone_name=shared["cloudflare_zone_name"], secret_file=shared["cloudflare_secret_file"])
    else:
        raise CDNError("unsupported formal CDN")
    if action=="purge":
        try: _run_remote_config(shared,config,before_request=persist_attempt)
        except MutationUncertain:raise
        except (CDNError,OSError,subprocess.SubprocessError,ValueError,KeyError):
            if state.get("cdn_attempt_started"):
                persist_attempt(False)
            print("MUTATION_STATUS=NONE")
            raise
        state["stages"]["purge"]={"result":"PASS","input_identity":info["input_identity"],
                                  "completed_at":datetime.datetime.now(datetime.timezone.utc).isoformat()}
        state["MUTATION_STATUS"]="KNOWN"
        write_shared_assets_receipt(path,state)
    else: _run_remote_config(shared,config)


def shared_assets_coordinator(action, receipt_path=None):
    identity = _load_identity()
    shared = identity["shared"]
    config = {
        "action": action,
        "provider": "cloudflare",
        "zone_name": shared["cloudflare_zone_name"],
        "secret_file": shared["cloudflare_secret_file"],
        "origin": shared["shared_assets_public_origin"].rstrip("/"),
    }
    if action == "purge-shared-assets":
        receipt, urls = load_shared_assets_receipt(receipt_path, shared)
        result=subprocess.run(["go","run","-mod=readonly","./cmd/tour-i18n","assets","validate","--input",receipt["export_dir"]],cwd=ROOT,stdin=subprocess.DEVNULL,check=False)
        if result.returncode:raise CDNError("shared assets export no longer current")
        if not urls:
            raise CDNError("shared-assets exact-URL purge requires changed_paths")
        if receipt["schema"] != SHARED_ASSETS_RECEIPT_V2 or receipt["purge_result"] != "PENDING":
            raise CDNError("shared-assets exact-URL purge requires a v2 PENDING receipt")
        if not str(receipt_path).endswith(".shared-assets-execution.json"):
            raise CDNError("historical deployed receipt is immutable; use current shared-assets workflow")
        if "purge_chunks" not in receipt: receipt["purge_chunks"]=shared_purge_chunks(urls,receipt["manifest_sha256"])
        for chunk in receipt["purge_chunks"]:
            if chunk["result"]=="PASS":continue
            if chunk["result"]=="ATTEMPTED":raise MutationUncertain("shared purge chunk attempted; never replay")
            config["files"]=chunk["urls"]
            marker=pathlib.Path(str(receipt_path)+".purge-"+chunk["identity"])
            try:
                with marker.open("x") as proof: proof.write(receipt["manifest_sha256"]+"\n");proof.flush();os.fsync(proof.fileno())
            except FileExistsError:raise MutationUncertain("exclusive shared purge chunk attempt exists; never replay")
            chunk["result"]="ATTEMPTED";receipt["purge_result"]="ATTEMPTED"
            write_shared_assets_receipt(receipt_path, receipt)
            try:
                _run_remote_config(shared, config)
            except MutationUncertain:raise
            except (CDNError,OSError,subprocess.SubprocessError,ValueError,KeyError):
                chunk["result"]="PENDING";receipt["purge_result"]="PENDING"
                write_shared_assets_receipt(receipt_path,receipt);marker.unlink();raise
            chunk["result"]="PASS";receipt["purge_result"]="PENDING"
            write_shared_assets_receipt(receipt_path,receipt)
        receipt["purge_result"] = "PASS"
        write_shared_assets_receipt(receipt_path, receipt)
        return
    _run_remote_config(shared, config)


def main(argv=None):
    argv = list(sys.argv[1:] if argv is None else argv)
    if len(argv) == 2 and argv[0] == "--remote":
        try:
            return remote_main(argv[1])
        except MutationUncertain as exc:
            print("[production-cdn] UNCERTAIN: %s" % exc, file=sys.stderr)
            return 3
        except (CDNError, OSError, ValueError, KeyError) as exc:
            print("[production-cdn] FAILED: %s" % exc, file=sys.stderr)
            return 1
    parser = argparse.ArgumentParser()
    parser.add_argument("action", choices=("preflight", "purge", "shared-assets-preflight", "purge-shared-assets"))
    parser.add_argument("--locale")
    parser.add_argument("--receipt")
    parser.add_argument("--execution-state")
    args = parser.parse_args(argv)
    try:
        if args.action in ("preflight", "purge"):
            if not args.locale or args.receipt:
                raise CDNError("language CDN action requires only --locale")
            if args.action=="preflight" and args.execution_state:
                raise CDNError("preflight must not carry mutation state")
            coordinator(args.action, args.locale,args.execution_state)
        else:
            if args.locale or args.execution_state or (args.action == "purge-shared-assets") != bool(args.receipt):
                raise CDNError("shared-assets CDN action has invalid arguments")
            shared_assets_coordinator(args.action, args.receipt)
        return 0
    except MutationUncertain as exc:
        print("[production-cdn] UNCERTAIN: %s" % exc, file=sys.stderr)
        return 3
    except (CDNError, OSError, subprocess.SubprocessError, ValueError, KeyError) as exc:
        print("[production-cdn] FAILED: %s" % exc, file=sys.stderr)
        return 1


if __name__ == "__main__":
    raise SystemExit(main())
