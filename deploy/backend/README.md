# deploy/backend

The backend Pi: the whole of EdS on one Raspberry Pi, with nothing of Deevnet
IoTaaS behind it
([ADR-0033](../../docs/content/docs/architecture/decisions/0033-the-whole-back-end-on-one-pi.md)).

```
home LAN
stand, screen, beacon ──TLS 8883──▶ ┌ Pi ────────────────────────────────┐
iTunes PC ◀── remote protocol ────▶ │ Mosquitto · log store · Grafana    │
a browser ──────── 443 ───────────▶ │ palette · lightd · nowplayd        │
turntable ── tape out, sound card ─▶│ console · npagent                  │
                                    └────────────────────────────────────┘
```

The image is EdS's own, [`images/backend`](../../images): the take-home image
Deevnet IoTaaS publishes, `pi-backend`, with EdS's services and its agent
added. This directory is the rest: getting it built, writing a flashed card's
settings, and looking after the Pi.

**It is beside the tenant, not in place of it.** Building this image and
running this Pi change nothing on the tenant, its workload or the relay Pi.
The stand, the screen and the beacon stay with the tenant until they are
provisioned again, which is the last step and the owner's choice.

**Not yet proven.** ADR-0033 is `Proposed`, and lists what would settle it.

## Before the first build

The build takes the image Deevnet IoTaaS publishes, and refuses one whose
tool is too old to take a hostname from the card or keep a password
from a file. The one published on 2026-09-24 is. Rebuilding and publishing it
is Deevnet IoTaaS's, on the Builder:

```bash
make -C /srv/dvnt/deevnet-provisioning-api stage-pi
make -C /srv/dvnt/deevnet-image-factory pi-backend pi-backend-publish
```

## A new card

A Pi 4 or 5, with 4 GB or more, and a card of 8 GB or more.

```bash
make image     # cross-compile everything and build the image on the Builder
make fetch     # copy it here and check its checksum
```

Flash `eds-pi-backend.img.xz` with Raspberry Pi Imager, as a custom image.
**Apply no customization.** Leave the card in.

```bash
make card      # asks for a password for your login
```

**The Pi is on a cable.** The image starts with its Wi-Fi radio off, and the
card asks for no network, so the Pi has one address
([CHG-0046](../../docs/content/docs/changes/2026/0046-the-backend-pi-is-on-its-cable-alone.md)).
A Pi that has to use Wi-Fi is switched on by hand, on it:

```bash
sudo nmcli radio wifi on
sudo nmcli --ask device wifi connect <network>
```

It writes the card's name for `tenant2backend`, your login, and a
folder `eds/` with your public key and your Discogs settings
(`deploy/discogs.env`, if it is there). `PI_HOSTNAME=` and `PI_USER=` name the
card and the login; the defaults are `dv01rpi001p01` (CHG-0050) and `eds`.

Eject the card, put it in the Pi, and power it on. The first boot makes your
login and restarts once; the second makes the card's CA, its tokens and its
broker accounts. Allow a few minutes.

```bash
make status    # every check should say ok; a driver not yet set up is noted
make pair      # prints a four-digit code; type it into iTunes. Skip it if a pairing is kept
make spotify   # a browser opens here for Agree; the authorization goes to the Pi
make turntable DEVICE=plughw:CODEC
make drivers DRIVERS=itunes,spotify,turntable
```

## The iTunes pairing is kept

`make pair` pairs this Pi as **"EdS home"** and then keeps the pairing in
the repository, encrypted, as `secrets/itunes-<hostname>.sops.json`
([ADR-0052](../../docs/content/docs/architecture/decisions/0052-each-pis-itunes-pairing-is-kept-encrypted-in-the-repository.md)).
Commit that file. From then on:

- **`make card`** writes the kept pairing onto a new card, and the card
  starts paired: nobody goes to the iTunes PC.
- **`make pairing`** puts it back on the running Pi, if the Pi lost it.

It needs `sops` and `age` here and the owner's age key in the Keychain
([`secrets/README.md`](../../secrets/README.md)). Without them, `make pair`
still pairs the Pi and says it could not keep it; a card is written without
the pairing and says so. iTunes forgets remotes only all at once ("Forget
All Remotes"), after which each Pi pairs again.

`make spotify` reads the app's Client ID and the devices that count from
`deploy/relay/spotify.conf`. It makes this Pi an authorization of its own and
never copies the relay's.

Give the Pi a reserved address on the router before going further. The
devices are given that address, and the card's certificate names it.

On the Pi, `sudo tenant2backend status` and `sudo tenant2backend selftest` are the
thorough look at the broker, the log store and Grafana. **A card from an image built before
Deevnet IoTaaS renamed the tool** (Deevnet ADR-0045, v0.28.0) calls it `deevnet-kit`, with its
files under `/etc/deevnet-kit/`; the commands are the same. EdS's own build, scripts and units
take either.

## The dashboards

The tenant's, from `infra/deevnet-tenant-eds/dashboards/`: LP Stand, Outside
Services and Covers, in an EdS folder in this Pi's Grafana, at
`https://<hostname>.local:3000/` (on a Deevnet Pi,
`https://grafana.eds.deevnet.net:3000/`), with the login `tenant2backend status`
names. tenant2backend gives this Grafana Deevnet's data sources, by the same
UIDs, so they are the same files Terraform applies there.

`eds-backend-dashboards` writes them on every boot, after tenant2backend has set
Grafana up, and `make push` writes them again. A dashboard is written only
when its file has changed, and then over any edit made here: change the file
and push. The console's "Events in Grafana" opens LP Stand.

## A Deevnet Pi

**A card can carry a certificate from Deevnet's Tenant Service CA in place
of its own CA's** (Deevnet ADR-0041 §2, CHG-0056). It then answers to the
tenant's Deevnet names, `mqtt`, `logs`, `grafana` and `console` under
`eds.deevnet.net` and at each site the certificate names, and everything on
it trusts the Deevnet Root. A browser that trusts the Root needs no card CA,
and a card flashed again keeps its names.

After the first boot, on the Pi:

```bash
sudo tenant2backend cert request    # a new key here, and a request for the CA
```

The request is signed by the tenant's Terraform (`deevnet_certificate`,
with name `mqtt`, names `logs`, `grafana` and `console`, and the sites the
Pi will answer at). Copy the full chain and the Deevnet Root to the Pi, then:

```bash
sudo tenant2backend cert install fullchain.pem deevnet-root-ca.pem
sudo systemctl restart eds-backend-setup
```

The second line rewrites every service's settings to dial the broker and
the log store by those names, which the kit maps to loopback here, and
restarts what changed. `make devices` then gives the devices the broker's
name and the Root, so the network's DNS has to answer the name with this
Pi's address before a device is moved over.

## The console

`https://<hostname>.local/`. It presents the card's own certificate, so a
browser warns until the card's CA is trusted on that computer:

```bash
make devices   # also fetches deevnet-kit-ca.pem
```

On macOS, open `deevnet-kit-ca.pem` in Keychain Access and trust it for SSL.
It is one card's CA: a card flashed again has another.

## Moving the devices over

Last, and only when the Pi has been running as it should for as long as you
want to watch it. A device provisioned for the Pi has left the tenant.

```bash
make devices   # asks which Wi-Fi the devices join; writes devices.json
```

`devices.json` and `deevnet-kit-ca.pem` are what the firmware's provisioning
tools read in place of the tenant's Terraform outputs. Both are gitignored;
the first holds passwords and the Wi-Fi key. With ESP-IDF activated and a
device on its cable, in its firmware directory:

```bash
python3 tools/provision_tenant.py -p <port> \
    --outputs-json ../../deploy/backend/devices.json \
    --ca ../../deploy/backend/deevnet-kit-ca.pem
```

**Or with both sites**, so the device can later be moved between this Pi and
the tenant by a message rather than a cable
([ADR-0049](../../docs/content/docs/architecture/decisions/0049-a-device-holds-two-sites-and-is-told-which.md)).
The device starts on the first; the second is read from the tenant's
Terraform, so the tenant's state has to be reachable from this computer:

```bash
python3 tools/provision_tenant.py -p <port> \
    --outputs-json ../../deploy/backend/devices.json \
    --ca ../../deploy/backend/deevnet-kit-ca.pem \
    --site home --also mobile=terraform
```

Today's firmware uses the first site alone; a build that knows both reads
them where this writes them.

The beacon first: nothing is attached to it. The firmware is not rebuilt; the
topics and the account names are the tenant's.

**Not known yet:** whether the firmware accepts a certificate matched by an
address. If a device will not connect, `make devices BROKER_HOST=<name>`
gives it a name to dial instead: the name your router has for the Pi, which
the certificate also carries.

To move a device back, provision it from the tenant as before
(`make provision` in its directory).

## Afterward

```bash
make push      # update the services, the agent, their units and tools in place
make logs      # follow the services and the agent
```

`make push` does not change the firewall, the kernel settings or the broker's
configuration; those change with an image.

If the Pi's address changes: `sudo tenant2backend regen-certs`, then
`sudo systemctl restart eds-console`, and provision the devices again with
the new address.

## What is where on the Pi

| | |
|---|---|
| `/etc/eds/accounts.conf` | the eight broker accounts, as the tenant has them |
| `/etc/eds/accounts/` | each account's password, made on the card; root only |
| `/etc/eds/*.env` | each service's broker login; written by `eds-backend-setup` |
| `/etc/eds/settings/` | the settings that are not secret: `deploy/*.env`, as built |
| `/etc/backend/` | the card's CA, certificate and tokens; `tenant2backend`'s |
| `/usr/local/share/eds-dashboards/` | the dashboards, as built; `eds-backend-dashboards` writes them to Grafana |
| `/etc/eds-backend-release` | what this image is, and each push since |

## Not done yet

- **One script for both Pis.** `spotify.sh` here is a copy of the relay's with
  the hop through the Builder removed, and the backend's playbook has its own
  copy of the agent's tasks. They are folded together once this is proven.
