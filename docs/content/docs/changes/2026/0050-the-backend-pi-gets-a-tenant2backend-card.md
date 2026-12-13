---
title: "CHG-0050: The Backend Pi Gets a tenant2backend Card"
weight: 50
---

# CHG-0050: The Backend Pi Gets a tenant2backend Card

| | |
|---|---|
| **Date** | 2026-12-08 |
| **Change type** | Upgrade |
| **Status** | {{< status-badge "in-progress" "In progress" >}} |
| **Systems** | The home backend Pi, `dv01rpi001p01` (a Pi 4B, 8 GB, on its cable at `192.168.2.40`), with a new card under the same name; `turntable-power-01`, `cover-screen-01`, `lp-stand-01` (not `respeaker-01`, which stays on the tenant); the tenant's Terraform (one `deevnet_certificate`) |
| **How** | `make -C deploy/backend fetch card pair spotify turntable drivers devices status`, Terraform, and each firmware's `provision_tenant.py` |
| **Risk** | Medium. The devices move to the new card's broker accounts, one by one. Most likely to go wrong: a device left on the old card's accounts, dark until it is provisioned again |
| **Decisions** | [ADR-0033](/docs/architecture/decisions/0033-the-whole-back-end-on-one-pi/); Deevnet ADR-0045 (the tool renamed `tenant2backend`) |
| **Related** | [CHG-0042](/docs/changes/2026/0042-the-home-pi-becomes-a-deevnet-pi/), the last new card in this Pi, whose steps this follows; Deevnet CHG-0078, which this proves |

---

## Summary

The backend Pi runs a card built on the take-home image of 2026-10-25, whose
tool is `deevnet-kit`. Deevnet IoTaaS renamed it `tenant2backend` and added a
metrics store, alerting and ntfy to the image. Its Pi image is published only
once it has run here, so this card is also the proof Deevnet CHG-0078 is
waiting on.

The new card is built from `main` after
[#123](https://github.com/cdeever/eds/pull/123): EdS takes the tool by either
name, and turns off the base's metrics, alerting and ntfy, which it does not
use. ntfy would take 443 from the console. The Pi, its name, its address and
its cable stay the same; only the card changes, and the old one is kept.

## Goal

- `sudo tenant2backend selftest` on the Pi passes every check, with the
  ntfy, Alertmanager and metrics checks shown `off`.
- `deevnet-kit status` still works, and says the tool is now `tenant2backend`.
- `https://console.eds.deevnet.net/` is the console, on 443, with no warning
  where the Deevnet Root is trusted.
- `sudo tenant2backend status` names `mqtt.eds.deevnet.net`, and the
  certificate's issuer is the Tenant Service CA.
- `make status` says ok for every check.
- Each device's presence is green on the console, from this card's broker.
- A record on the turntable lights the stand.

## Scope

**In scope:** the new card, its certificate, its iTunes pairing and Spotify
authorization, and the `creds` partitions of the three devices this Pi
serves: the beacon, the cover screen and the stand.

**Out of scope, by decision:** `respeaker-01`. As in
[CHG-0042](/docs/changes/2026/0042-the-home-pi-becomes-a-deevnet-pi/), it
stays on the tenant: what it sends is heard by `voiced` and written down by
`scribe`, and neither runs on this Pi. Moving it would stop voice requests.

**Out of scope:** the home network's DNS (the names already answer
`192.168.2.40`); the relay Pi and the tenant's workload; publishing the
take-home Pi image, which is Deevnet's step once this card passes.

## Risk and impact

| Risk | Where | Guard |
|---|---|---|
| A device left on the old card's broker accounts | Each device | The beacon first; each device's presence checked before the next; the old card's `devices.json` and CA kept to put one back |
| ntfy and the console both on 443 | The Pi | The image turns ntfy off, and the build fails if it is left on; `tenant2backend` v0.32.0 does not start a service turned off |
| The base's self-test fails on the services turned off | The Pi | v0.32.0 shows their checks as `off` |
| No kept iTunes pairing for this name | iTunes | `make pair`, then the pairing is kept as `secrets/itunes-dv01rpi001p01.sops.json` |
| The image's copy to the Mac stalls the home site's core router | Network | Fetched with `rsync --partial --bwlimit=10m` |

## Procedure

### Step 1: Fetch the image

Rebuilt 2026-12-12 on the Builder from `main` at `61e11f8` (#123 and #130
to #136 in it, the turntable's trace for #129 among them), on the take-home
base of 2026-12-08 with `tenant2backend` v0.32.0:
`/srv/eds-backend-build/out/eds-pi-backend.img.xz`, sha256
`44697d588ecbb33c149fc7ee5ec8aea444b0d6eed560239310a1715781d263d8`.
The build of 2026-12-08 from `46030e1` is kept beside it, in `old-46030e1/`.

**Run:**

```bash
rsync --partial --bwlimit=10m cdeever@builder:/srv/eds-backend-build/out/eds-pi-backend.img.xz* deploy/backend/
cd deploy/backend && shasum -a 256 -c eds-pi-backend.img.xz.sha256
```

### Step 2: The card

Flash `eds-pi-backend.img.xz` onto a new card with Raspberry Pi Imager, as a
custom image, with no customization.

**Run:** `make -C deploy/backend card PI_HOSTNAME=dv01rpi001p01`

**Verify:** it writes `backend.txt`, not `deevnet-kit.txt`, and says no iTunes
pairing is kept for this name.

### Step 3: Swap and first boot

Power off the Pi, keep the old card, put in the new one, and power on. Allow a
few minutes for both boots.

**Verify:** `ssh eds@dv01rpi001p01.local sudo tenant2backend status`
answers, with ntfy, Alertmanager and the metrics store `off (disabled)`, and
`sudo ss -ltnp 'sport = :443'` shows the console.

### Step 4: The certificate

The card's key is new, so its certificate is too.

**Run**, on the Pi: `sudo tenant2backend cert request`. Copy the request over
`infra/deevnet-tenant-eds/backend-pi.csr` (public), then `make plan apply`
there: `deevnet_certificate.backend` is replaced. Take the chain from
`terraform output -json backend_certificate`, and copy it and the Deevnet
Root to the Pi:

```bash
sudo tenant2backend cert install fullchain.pem deevnet-root-ca.pem
sudo systemctl restart eds-backend-setup
```

**Verify:** `sudo tenant2backend status` names the Deevnet names; ntfy is
still `off`; `/etc/eds/lightd.env` has `MQTT_HOST=mqtt.eds.deevnet.net`.

### Step 5: Drivers and checks

**Run:** `make pair` (keep the pairing it writes to `secrets/`), `make spotify`,
`make turntable DEVICE=plughw:CODEC`, `make drivers DRIVERS=itunes,spotify,turntable`,
`make status`, and on the Pi `sudo tenant2backend selftest`.

**Verify:** every check ok; the self-test's ntfy, Alertmanager and metrics
checks say `off`.

### Step 6: The devices

The beacon, the cover screen and the stand; not the reSpeaker (see Scope).

Copy `deploy/backend/devices.json` and `deevnet-kit-ca.pem` aside: they are
the old card's. Then `make devices`, and on each device, the beacon first, in
its firmware directory, as in CHG-0042:

```bash
python3 tools/provision_tenant.py -p <port> \
    --outputs-json ../../deploy/backend/devices.json \
    --ca ../../deploy/backend/deevnet-kit-ca.pem \
    --site home --also mobile=terraform
```

**Verify:** after each write, the device's presence is green on the console.
Only after the beacon is, the others.

## Verification

Every point under Goal.

## Undo

Before step 6: power off, put the old card back. Nothing else has changed but
a certificate issued, which is left to expire.

After a device is moved: the old card back in, and that device provisioned
from the copies kept in step 6.

## Outcome

| When (UTC) | Step | What happened |
|---|---|---|
| 2026-12-08 14:25 | 1 | Image built on the Builder (`ok=64 failed=0`); the 7 unused services turned off, and the check that none is still on passed |
| 2026-12-12 23:51 | 1 | Rebuilt from `main` at `61e11f8`, on the same take-home base (its sha256 checked first): `ok=64 failed=0`, sha256 `44697d58…`. No ping to the core router missed during the build |
| 2026-12-13 14:30 | 1 | Fetched at 10 MB/s; `shasum -c` OK, `44697d58…63d8`. Not rebuilt from `698edb7` (#138): the build directory and the image are root's on the Builder, and nothing under `images/` or `deploy/backend` changed since `61e11f8`, so the services are pushed instead (below) |
| 2026-12-13 ~14:40 | 2 | Flashed with Imager, no customization. `card` staged at `BOOT=~/eds-card` and copied onto `bootfs` by the Mac's shell this time; each file compared after. No pairing written: the kept one was filed as `itunes-eds-backend` |
| 2026-12-13 14:51 | 3 | Booted at home. A new host key (ED25519 `SHA256:OVbrdCs…R8k`). `tenant2backend status`: vmstorage, vminsert, vmselect, Alertmanager, ntfy and the alerting `off (disabled)`; 10 broker accounts; only the console on `:443`. 510 MB used of 7.8 GB with the services up. The stage deleted after login |
| 2026-12-13 14:51 | 5 | No new pairing: the kept "EdS home" renamed `secrets/itunes-dv01rpi001p01.sops.json` (iTunes keeps the GUID, not the card) and `make pairing`; the iTunes driver online at 14:51:13 |
| 2026-12-13 14:52 | 4 | `tenant2backend cert request` (v0.32.0) asks for `mqtt`, `logs`, `grafana`, `metrics`, `ntfy` and `s3`; Terraform names `logs`, `grafana`, `console` itself. Committed as `backend-pi.csr`. `make plan apply` waits: `tfstate.mobile.deevnet.net` does not resolve from home |
| 2026-12-13 14:55 | 5 | `turntable DEVICE=plughw:CODEC` (listening, online) and `drivers DRIVERS=itunes,spotify,turntable`. `make`'s default name was still `eds-backend`, so the first try hung on an unanswered name; now `dv01rpi001p01` |
| 2026-12-13 14:58 | 5 | `make push` from main plus this branch: "installed a53109c", all five services active. The stand blinks, on the old card's CA and password, as Step 6 expects |
| 2026-12-13 15:00 | 6 | **Departure: no device cabled.** The devices trust the Deevnet Root and dial `mqtt.eds.deevnet.net`, so a certificate from Step 4 is already theirs. Their passwords, kept on the Mac from the old card (`deploy/backend/devices.json`), put back with `tenant2backend account rm` and `account add --password-file -`, with each one's grants from `/etc/eds/accounts.conf`: `lp-stand-01`, `cover-screen-01`, `turntable-power-01`. `eds-backend-setup` again: success, 10 accounts |
| 2026-12-13 15:05 | 4 | On the mobile network: OpenBao was sealed (503); the owner unsealed it. `make plan`: the certificate in place for the new request, and the console's and np-relay's `…/input` grants (ADR-0048, CHG-0053's follow-up). Applied by the owner |
| 2026-12-13 15:11 | 4 | `cert install` refused: tenant2backend v0.32.0 wants `metrics`, `ntfy` and `s3` named too. Added to `deevnet_certificate.backend`'s names; planned (those three only), applied by the owner, and the chain saved in the same command |
| 2026-12-13 15:15 | 4 | Installed: serial `06:7a:ee:2b…`, valid to 2027-12-13, its key the card's. `tenant2backend status` trusts the Deevnet Root and names `mqtt.eds.deevnet.net`; ntfy and Alertmanager still off; `lightd.env` has `MQTT_HOST=mqtt.eds.deevnet.net` |
| 2026-12-13 15:15:56 | 6 | `lp-stand-01` connected, seven seconds after, with no cable: `mqtt.connected`, then its scene. The owner saw it stop blinking. Nothing yet from `cover-screen-01` or `turntable-power-01` |
| 2026-12-13 15:20:14 | 6 | `turntable-power-01` connected when the owner switched the turntable on: boot after power, firmware `522e5fc`, DVNT-CORE `192.168.2.43`, broker at once. No cable |
| 2026-12-13 15:21:27 | 6 | `cover-screen-01` connected after the owner powered it: firmware `e7672d1`, DVNT-CORE `192.168.2.42`, broker at once. No cable. The console shows all three `online`, heard live |
| 2026-12-13 15:27 | 5 | `make spotify` by the owner, from `~/eds` (`spotify.conf` is gitignored and not in the worktree): authorized until 2027-06-11; devices that count "MEDIA-SERVER,Chris's S22"; `api.spotify.com` reachable. The console's switch is `off`, so the driver asks nothing until it is switched on (ADR-0051). Step 5 complete; `turntable.heard` (#129) seen at 15:27:21 |

## Follow-ups

- [ ] **ntfy on another port, if EdS ever wants phone alerts.** `tenant2backend`
      serves ntfy on 443 alone, so turning it on here brings back the clash
      with the console. The fix is Deevnet's: let a card give ntfy another
      port. Until then the console owns 443.
- [ ] Deevnet CHG-0078: publish the take-home Pi image once this card passes.
