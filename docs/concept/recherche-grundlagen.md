# PQC-ready Privileged-Access-Stack mit OpenBao und Apache Guacamole

Dec 13, 2026 · @Someone

## Management-Zusammenfassung

Ein PQC-ready Privileged-Access-Stack aus OpenBao 2.7, Apache Guacamole 1.6.0, Keycloak und einem OpenSSL-3.5-Reverse-Proxy ist Stand Dezember 2026 machbar – mit einer bekannten Lücke auf der SSH-Strecke zwischen guacd und Linux-Zielsystemen.

- **Schlüsselaustausch (Harvest-now-decrypt-later):** Hybrider ML-KEM-Schlüsselaustausch ist dokumentiert für Browser → nginx (OpenSSL 3.5), für OpenBao-Listener und für OpenSSH. Für RDP zu Windows Server 2025 zeigt Microsoft die Aushandlung mit einem OpenSSL-Client. Für die Strecken Webapp → guacd und guacd (FreeRDP) → Windows gibt es keine Herstellerdokumentation; sie gelten hier als „nicht verifiziert – im Pilot messen“.
- **Signaturen/Zertifikate:** OpenBao 2.7 kann ML-DSA-CAs und -Zertifikate ausstellen. Browser akzeptieren aber keine ML-DSA-Client-Zertifikate; Chrome setzt stattdessen auf Merkle Tree Certificates. Benutzer-Client-Zertifikate bleiben deshalb vorerst ECDSA P-384, intern (Server-zu-Server) kann ML-DSA genutzt werden.
- **Lücke:** guacd nutzt für SSH libssh2 1.11.1, das kein ML-KEM anbietet. Diese Strecke muss bis auf Weiteres durch einen PQ-gesicherten Tunnel oder strikte Netzsegmentierung geschützt werden.
- **Zero Trust:** Identität aus AD über Keycloak, Kurzzeit-Zertifikate und SSH-Zertifikate aus OpenBao, Passwort-Check-out für Windows-Konten, Zugriff ausschließlich über Guacamole mit Session Recording.

**Empfehlung:** Stack in vier Phasen aufbauen (siehe Roadmap), PKI von Beginn an zweigleisig (klassisch + ML-DSA) anlegen und alle PQC-Konfigurationen per `openssl s_client` messbar machen. Die libssh2-Lücke und die ML-DSA-Fähigkeit der Browser sind die zwei Punkte, die regelmäßig neu bewertet werden müssen.

## Zielarchitektur

Administratoren erreichen Zielsysteme nur über nginx → Guacamole → guacd; OpenBao liefert Zertifikate und Kurzzeit-Zugangsdaten, Active Directory die Rollen.

> Diagramm „Zielarchitektur mit PQC-Status je Strecke“ ist nur im Original-Dokument enthalten (https://claude.ai/artifact/LGHUcPhMxbx3EzC2p5tJVe). Claude Code erstellt es in M0 als Mermaid-Diagramm neu.

Grün markierte Strecken haben einen dokumentierten hybriden ML-KEM-Schlüsselaustausch, gelbe sind im Pilot zu messen, die rote SSH-Strecke wird durch einen strongSwan-Tunnel mit ML-KEM abgesichert. Graue Strecken laufen lokal oder klassisch und transportieren keine Zielsystem-Sitzungen.

## PQC-Reifegrad je Komponente und Strecke

PQC-ready ist der Stack nur, wenn jede Strecke hybriden ML-KEM-Schlüsselaustausch aushandelt; Signaturen (ML-DSA) sind zweitrangig, weil sie nicht rückwirkend gebrochen werden können.

| Strecke / Komponente | Technik | PQC-Schlüsselaustausch | PQC-Signaturen | Status |
| --- | --- | --- | --- | --- |
| Browser → nginx | TLS 1.3, OpenSSL ≥ 3.5 | Ja, X25519MLKEM768 ist OpenSSL-Default ([NGINX-Blog](https://blog.nginx.org/blog/pqc-nginx)) | Nein, Browser vertrauen keinen ML-DSA-X.509-Zertifikaten; Chrome plant stattdessen Merkle Tree Certificates ([Google](https://security.googleblog.com/2026/02/cultivating-robust-and-efficient.html)) | Belegt |
| nginx → Guacamole-Webapp (Tomcat) | HTTP auf localhost bzw. TLS | Bei Betrieb auf demselben Host entfällt die Strecke; Java-TLS hybrid erst mit JEP 527 in JDK 27 ([Oracle](https://blogs.oracle.com/java/post-quantum-cryptography-in-long-term-support-jdk-releases)) | – | Belegt (Architekturentscheidung) |
| Guacamole-Webapp → guacd (Port 4822) | guacd-SSL, OpenSSL | Nicht dokumentiert. guacd nutzt OpenSSL für SSL ([Build-Doku](https://guacamole.apache.org/doc/gug/guacamole-native.html)); ob OpenSSL-3.5-Defaults greifen, ist nicht beschrieben | – | Nicht verifiziert – messen |
| guacd → Windows (RDP) | FreeRDP 3 ([1.6.0](https://guacamole.apache.org/releases/1.6.0/)) → Schannel | Schannel: ML-KEM-Gruppen vorhanden, standardmäßig aus ([Learn](https://learn.microsoft.com/en-us/windows/win32/secauthn/tls-supported-groups-in-windows-11-24h2-and-later)). Microsoft zeigt RDP mit OpenSSL-Client ([Blog](https://techcommunity.microsoft.com/blog/post-quantum-crypto-tech-blog/remote-desktop-protocol-and-pqc-tls-1-3-hybrid/4562178)); FreeRDP-Verhalten nicht dokumentiert | Nicht belegt | Nicht verifiziert – messen |
| guacd → Linux (SSH) | libssh2 1.11.1 ([libssh2](https://libssh2.org/)) | Nein, kein ML-KEM in den Release Notes | Nein | Lücke |
| OpenBao-Listener / API | OpenBao 2.7 | Ja, `tls_key_exchange_preferences` ([Listener-Doku](https://openbao.org/docs/configuration/listener/tcp/)) | Ja, ML-DSA-Zertifikate am Listener ([Release Notes](https://newreleases.io/project/github/openbao/openbao/release/v2.7.0-beta20260909)) | Belegt |
| OpenBao PKI | `key_type=mldsa`, `key_bits` 44/65/87 ([PKI-API](https://openbao.org/docs/api/secret/pki/)) | – | Ja; OCSP nicht nutzbar mit ML-DSA-Issuern | Belegt |
| Notfallzugang Admin → Linux | OpenSSH ≥ 10.0 | Ja, mlkem768x25519-sha256 ist Default ([OpenSSH](https://www.openssh.com/pq.html)) | `ssh-mldsa44-ed25519` steht in der Default-Liste von `CASignatureAlgorithms` ([sshd\_config](https://man.openbsd.org/sshd_config)) | Belegt (Version prüfen) |
| Linux-Basis | RHEL 9.7+ / 10.1+, Debian 13 (OpenSSL 3.5) | Ja | ML-DSA in OpenSSL | Belegt; Debian 12 / Ubuntu 24.04 haben OpenSSL 3.0 ohne ML-KEM |
| Windows-Basis | Windows Server 2025 | Ja, Schannel ab Juli-2026-Update KB5099536 ([FAQ](https://techcommunity.microsoft.com/blog/post-quantum-crypto-tech-blog/windows-tls-1-3-and-post-quantum-crypto-faq/4556389)) | ML-DSA in CNG und AD CS | Belegt, Aktivierung nötig |

Zwei Fallstricke treten in der Praxis häufig auf: Eine alte Härtungszeile wie `ssl_ecdh_curve X25519:prime256v1:secp384r1;` schaltet den hybriden Austausch in nginx stillschweigend ab, und unter OpenSSL 3.0 startet nginx mit PQC-Gruppen gar nicht. Außerdem gibt es keinen PQC-Schlüsselaustausch unterhalb von TLS 1.3 – RDP muss also TLS 1.3 sprechen ([Microsoft FAQ](https://techcommunity.microsoft.com/blog/post-quantum-crypto-tech-blog/windows-tls-1-3-and-post-quantum-crypto-faq/4556389)).

## PKI, Client-Zertifikate und SSH-CA mit OpenBao 2.7

OpenBao betreibt zwei getrennte X.509-Hierarchien und zwei SSH-CAs: eine ECDSA-P-384-Hierarchie für Benutzer-Client-Zertifikate (Browser können kein ML-DSA prüfen) und eine ML-DSA-65-Hierarchie für interne Dienste. Alle Befehle unten stammen aus der OpenBao-2.7-Dokumentation; Hostnamen und Mount-Namen sind Platzhalter.

### Mounts und Hierarchie

| Mount | Zweck | Schlüssel | Laufzeit (Vorschlag) |
| --- | --- | --- | --- |
| `pki-root` | Root für Benutzer-Zertifikate | `key_type=ec`, `key_bits=384` | 10 Jahre |
| `pki-user` | Intermediate, stellt Client-Zertifikate aus | `ec` / `384` | 3 Jahre; Leaf 8 h |
| `pki-pq-root` | Root für interne Dienste | `key_type=mldsa`, `key_bits=65` | 10 Jahre |
| `pki-pq-svc` | Intermediate für OpenBao-Listener, guacd, interne mTLS | `mldsa` / `65` | 3 Jahre; Leaf 30 Tage |
| `ssh-client-signer` | SSH-Benutzerzertifikate für Linux | laut Doku-Beispiel RSA | Leaf 30 min |
| `ssh-host-signer` | SSH-Hostzertifikate | laut Doku-Beispiel RSA | 87600 h |

Zulässige Werte: `key_type` = `rsa`, `ec`, `ed25519`, `mldsa`; für `mldsa` ist `key_bits` 44 (Default), 65 oder 87; `signature_bits` wirkt bei ML-DSA nicht ([PKI-API 2.7](https://openbao.org/docs/api/secret/pki/)). Root-Schlüssel können mit dem Typ `kms` in einem HSM liegen; die Zuordnung erfolgt über `/sys/external-keys` und das Plugin `kms-pkcs11` ([Release Notes](https://newreleases.io/project/github/openbao/openbao/release/v2.7.0-beta20260909)). Die Syntax von `/sys/external-keys` ist in den abgerufenen Quellen nicht beschrieben – vor Umsetzung in der OpenBao-Doku nachlesen.

### Root und Intermediate anlegen

```bash
# Root (Endpunkt: POST /pki/root/generate/:type, type = exported|internal|existing|kms)
bao secrets enable -path=pki-root pki
bao write pki-root/root/generate/internal \
    common_name="Example Admin Access Root CA" key_type=ec key_bits=384 ttl=87600h

# Intermediate (POST /pki/intermediate/generate/:type, dann root/sign-intermediate, dann intermediate/set-signed)
bao secrets enable -path=pki-user pki
bao write -field=csr pki-user/intermediate/generate/internal \
    common_name="Example Admin User CA" key_type=ec key_bits=384 > pki-user.csr
bao write -field=certificate pki-root/root/sign-intermediate \
    csr=@pki-user.csr ttl=26280h > pki-user.pem
bao write pki-user/intermediate/set-signed certificate=@pki-user.pem

# Gleiches Vorgehen für pki-pq-root / pki-pq-svc mit key_type=mldsa key_bits=65
```

Endpunkte und `key_type`-Werte: [PKI-API 2.7](https://openbao.org/docs/api/secret/pki/). Die Parameter `common_name`, `ttl` und `csr` sind Standardparameter dieser Endpunkte, wurden aber in den abgerufenen Auszügen nicht einzeln gelistet – vor dem Rollout mit `bao path-help pki-root/root/generate/internal` gegenprüfen.

### Sperrlisten statt OCSP

Go’s OCSP-Implementierung unterstützt kein ML-DSA; OCSP ist mit ML-DSA-Issuern unbrauchbar ([Release Notes](https://newreleases.io/project/github/openbao/openbao/release/v2.7.0-beta20260909)). Deshalb für alle Mounts CRL mit Delta-CRL und kurze Zertifikatslaufzeiten:

```bash
bao write pki-user/config/urls \
    issuing_certificates="https://bao.example.net/v1/pki-user/ca" \
    crl_distribution_points="https://bao.example.net/v1/pki-user/crl"
bao write pki-user/config/crl expiry=24h auto_rebuild=true \
    auto_rebuild_grace_period=12h enable_delta=true delta_rebuild_interval=15m
bao write pki-user/tidy tidy_cert_store=true tidy_revoked_certs=true safety_buffer=72h
```

Parameter und Defaults: `expiry` 72h, `auto_rebuild_grace_period` 12h (muss kürzer als `expiry` sein), `enable_delta` erfordert `auto_rebuild`, `delta_rebuild_interval` 15m ([PKI-API 2.7](https://openbao.org/docs/api/secret/pki/)). Die URL-Pfade `/v1/<mount>/ca` und `/v1/<mount>/crl` sind nicht in den abgerufenen Auszügen belegt – nach Einrichtung mit `curl` prüfen.

### Rolle für Benutzer-Client-Zertifikate

```bash
bao write pki-user/roles/admin-client \
    key_type=ec key_bits=384 \
    client_flag=true server_flag=false \
    key_usage=DigitalSignature ext_key_usage=ClientAuth \
    allow_any_name=true enforce_hostnames=false allow_ip_sans=false \
    require_cn=true use_csr_common_name=true \
    ttl=8h max_ttl=24h no_store=false
```

Alle Parameter sind im Rollen-Endpunkt `POST /pki/roles/:name` dokumentiert ([PKI-API 2.7](https://openbao.org/docs/api/secret/pki/)). `ext_key_usage=ClientAuth` ist Pflicht, weil die OpenBao-Cert-Auth nur Zertifikate mit `ClientAuth` oder `Any` annimmt ([Cert-Auth 2.7](https://openbao.org/docs/auth/cert/)). Der genaue Wertname `ClientAuth` für `ext_key_usage` steht nicht im abgerufenen Auszug – per `path-help` bestätigen.

`allow_any_name=true` erlaubt beliebige CNs. Deshalb darf nur ein Registrierungsprozess (RA) diese Rolle aufrufen, der den CN gegen den AD-Kontonamen (`sAMAccountName`) prüft. Der CN ist später der Guacamole-Benutzername. Der private Schlüssel wird beim Benutzer erzeugt (Smartcard/Token oder Betriebssystem-Schlüsselspeicher), die RA nutzt `pki-user/sign/admin-client` mit CSR statt `issue`.

### SSH-CA für Linux

```bash
bao secrets enable -path=ssh-client-signer ssh
bao write ssh-client-signer/config/ca generate_signing_key=true
bao read -field=public_key ssh-client-signer/config/ca > /etc/ssh/trusted-user-ca-keys.pem

bao write ssh-client-signer/roles/linux-admin - <<'EOH'
{
  "key_type": "ca",
  "algorithm_signer": "rsa-sha2-256",
  "allow_user_certificates": true,
  "allowed_users": "adm-linux",
  "default_user": "adm-linux",
  "allowed_extensions": "permit-pty",
  "default_extensions": { "permit-pty": "" },
  "ttl": "30m0s"
}
EOH

# Signieren (durch den Access-Broker, siehe Zero-Trust-Abschnitt)
bao write -field=signed_key ssh-client-signer/sign/linux-admin \
    public_key=@id_adm.pub valid_principals=adm-linux > id_adm-cert.pub

# Hostzertifikate
bao secrets enable -path=ssh-host-signer ssh
bao write ssh-host-signer/config/ca generate_signing_key=true
bao secrets tune -max-lease-ttl=87600h ssh-host-signer
bao write ssh-host-signer/roles/hostrole key_type=ca algorithm_signer=rsa-sha2-256 \
    ttl=87600h allow_host_certificates=true allowed_domains="srv.example.net" allow_subdomains=true
```

Quelle: [Signed SSH Certificates 2.7](https://openbao.org/docs/secrets/ssh/signed-ssh-certificates/). Die Doku zeigt nur RSA als CA-Schlüssel; andere CA-Schlüsseltypen und `max_ttl` sind dort nicht beschrieben (`bao path-help` nutzen). OpenSSH akzeptiert inzwischen `ssh-mldsa44-ed25519` als CA-Signatur ([sshd\_config](https://man.openbsd.org/sshd_config)); ob OpenBao das signieren kann, ist nicht dokumentiert. Da SSH-Authentisierung nicht nachträglich entschlüsselt werden kann, ist RSA/Ed25519 hier vertretbar.

## Zugriffsschicht: nginx mit mTLS vor Guacamole 1.6.0

Der Benutzer meldet sich ausschließlich mit seinem Client-Zertifikat an: nginx prüft das Zertifikat, die Guacamole-Extension `guacamole-auth-sso-ssl` übernimmt die Identität aus dem Subject-DN, LDAP liefert die AD-Gruppen, PostgreSQL hält Verbindungen und Berechtigungen.

### Voraussetzungen

- nginx gegen OpenSSL ≥ 3.5 gebaut (Debian 13, RHEL 9.7+); unter OpenSSL 3.0 gibt es kein ML-KEM ([NGINX-Blog](https://blog.nginx.org/blog/pqc-nginx)).
- Zwei DNS-Namen: `guac.example.net` (ohne Client-Zertifikat) und die Wildcard `*.auth.guac.example.net` (mit Client-Zertifikat) samt Wildcard-Serverzertifikat. Guacamole erzeugt für jede Anmeldung eine temporäre Subdomain, damit der Browser die Zertifikatsauswahl nicht cached ([SSL-Auth-Doku](https://guacamole.apache.org/doc/gug/ssl-auth.html)).
- Serverzertifikate für nginx aus `pki-user`-ähnlicher ECDSA-Hierarchie (Browser prüfen kein ML-DSA).

### nginx

```nginx
# 1) Wildcard-Host: fordert das Client-Zertifikat an
server {
    listen 443 ssl;
    server_name *.auth.guac.example.net;

    ssl_protocols TLSv1.3;
    ssl_ecdh_curve X25519MLKEM768:X25519;           # hybrid zuerst, klassischer Fallback
    ssl_certificate     /etc/nginx/tls/wildcard-auth.crt;
    ssl_certificate_key /etc/nginx/tls/wildcard-auth.key;

    ssl_verify_client optional;
    ssl_client_certificate /etc/nginx/tls/pki-user-chain.pem;  # Root + Intermediate von pki-user
    ssl_crl /etc/nginx/tls/pki-user.crl;                       # per Cron aus OpenBao aktualisieren

    location /guacamole/ {
        proxy_pass http://127.0.0.1:8080;
        proxy_buffering off;
        proxy_http_version 1.1;
        proxy_set_header Host $http_host;
        proxy_set_header X-Client-Verified    $ssl_client_verify;
        proxy_set_header X-Client-Certificate $ssl_client_escaped_cert;
    }
}

# 2) Primärer Host: normale Nutzung, ohne Client-Zertifikat
server {
    listen 443 ssl;
    server_name guac.example.net;

    ssl_protocols TLSv1.3;
    ssl_ecdh_curve X25519MLKEM768:X25519;
    ssl_certificate     /etc/nginx/tls/guac.crt;
    ssl_certificate_key /etc/nginx/tls/guac.key;

    location /guacamole/ {
        proxy_pass http://127.0.0.1:8080;
        proxy_buffering off;
        proxy_http_version 1.1;
        proxy_set_header Host $http_host;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection $http_connection;
        access_log off;
    }
}
```

Belege: Client-Zertifikats-Direktiven und Header ([SSL-Auth-Doku](https://guacamole.apache.org/doc/gug/ssl-auth.html)); `proxy_buffering off`, `Upgrade`/`Connection`-Header ([Reverse-Proxy-Doku](https://guacamole.apache.org/doc/gug/reverse-proxy.html)); `ssl_protocols TLSv1.3` und `ssl_ecdh_curve X25519MLKEM768:X25519` ([NGINX-Doku PQC](https://docs.nginx.com/nginxaas/aws/quickstart/pqc/)). `ssl_crl` ist eine nginx-Direktive ([ngx\_http\_ssl\_module](https://nginx.org/r/ssl_protocols)). Die Header-Werte `SUCCESS`, `FAILED:reason` und `NONE` erwartet Guacamole in `X-Client-Verified`; alles andere gilt als Fehlschlag.

Eine ältere Zeile wie `ssl_ecdh_curve X25519:prime256v1:secp384r1;` würde den Hybridmodus abschalten; ohne `ssl_ecdh_curve` nimmt nginx die OpenSSL-Defaults, die mit X25519MLKEM768 beginnen ([NGINX-Blog](https://blog.nginx.org/blog/pqc-nginx)).

### Tomcat hinter dem Proxy

```xml
<!-- conf/server.xml, innerhalb von <Host> -->
<Valve className="org.apache.catalina.valves.RemoteIpValve"
       internalProxies="127\.0\.0\.1|0:0:0:0:0:0:0:1"
       remoteIpHeader="x-forwarded-for"
       remoteIpProxiesHeader="x-forwarded-by"
       protocolHeader="x-forwarded-proto" />
```

Quelle: [Reverse-Proxy-Doku](https://guacamole.apache.org/doc/gug/reverse-proxy.html). Tomcat lauscht nur auf 127.0.0.1, damit die Strecke nginx → Tomcat den Host nicht verlässt. Die SSL-Auth-Doku zeigt \`ssl-auth-uri\` und \`ssl-auth-primary-uri\` ohne Pfad; hier wird Guacamole wie in der Reverse-Proxy-Doku unter \`/guacamole/\` ausgeliefert, daher enthalten beide URIs diesen Pfad. Diese Kombination ist im Pilot zu prüfen.

### Extensions installieren

In `GUACAMOLE_HOME/extensions/` (Default `/etc/guacamole`) kommen: `guacamole-auth-sso-ssl-1.6.0.jar` (aus `guacamole-auth-sso-1.6.0.tar.gz`), die LDAP-Extension, die PostgreSQL-Extension aus `guacamole-auth-jdbc-1.6.0.tar.gz` und `guacamole-history-recording-storage-1.6.0.jar`. Danach Tomcat neu starten; guacd muss nicht neu starten ([SSL-Auth](https://guacamole.apache.org/doc/gug/ssl-auth.html), [Recording-Playback](https://guacamole.apache.org/doc/gug/recording-playback.html), [PostgreSQL](https://guacamole.apache.org/doc/gug/postgresql-auth.html)). Schema anlegen: `cat schema/*.sql | psql -d guacamole_db -f -`; danach das Default-Konto `guacadmin`/`guacadmin` sofort ändern oder sperren.

### guacamole.properties

```properties
# --- Client-Zertifikat (guacamole-auth-sso-ssl) ---
ssl-auth-uri: https://*.auth.guac.example.net/guacamole/
ssl-auth-primary-uri: https://guac.example.net/guacamole/
ssl-auth-subject-username-attribute: CN
ssl-auth-subject-base-dn: OU=Admins,O=Example,C=DE
ssl-auth-max-token-validity: 5
ssl-auth-max-domain-validity: 5

# --- AD-Gruppen (LDAP-Extension) ---
ldap-hostname: dc01.corp.example.net
ldap-port: 636
ldap-encryption-method: ssl
ldap-ssl-protocol: TLSv1.3
ldap-user-base-dn: OU=Admins,DC=corp,DC=example,DC=net
ldap-username-attribute: sAMAccountName
ldap-search-bind-dn: CN=svc-guac-ldap,OU=Service,DC=corp,DC=example,DC=net
ldap-search-bind-password: <aus OpenBao, siehe unten>
ldap-group-base-dn: OU=PAM-Groups,DC=corp,DC=example,DC=net
ldap-member-attribute: member
ldap-member-attribute-type: dn

# --- Verbindungen und Rechte (PostgreSQL) ---
postgresql-hostname: 127.0.0.1
postgresql-database: guacamole_db
postgresql-username: guacamole_user
postgresql-password: <aus OpenBao>
postgresql-ssl-mode: verify-full
postgresql-ssl-root-cert-file: /etc/guacamole/tls/pq-svc-chain.pem
postgresql-auto-create-accounts: true
postgresql-default-max-connections-per-user: 1

# --- guacd ---
guacd-hostname: guacd.pam.example.net
guacd-port: 4822
guacd-ssl: true

# --- Aufzeichnungen ---
recording-search-path: /var/lib/guacamole/recordings

# --- Fehlerverhalten ---
skip-if-unavailable: ldap
```

Belege: `ssl-auth-*` ([SSL-Auth](https://guacamole.apache.org/doc/gug/ssl-auth.html)), `ldap-*` inklusive `ldap-ssl-protocol` mit Default `TLSv1.3` ([LDAP-Doku](https://guacamole.apache.org/doc/gug/ldap-auth.html)), `postgresql-*` ([PostgreSQL-Doku](https://guacamole.apache.org/doc/gug/postgresql-auth.html)), `guacd-*` und `skip-if-unavailable` ([Configuring Guacamole](https://guacamole.apache.org/doc/gug/configuring-guacamole.html)), `recording-search-path` ([Recording-Playback](https://guacamole.apache.org/doc/gug/recording-playback.html)).

Zusammenspiel der Extensions: Benutzer und Gruppen anderer Extensions gelten als identisch mit Datenbank-Benutzern gleichen Namens ([JDBC-Doku](https://guacamole.apache.org/doc/gug/jdbc-auth.html)); Gruppen unter `ldap-group-base-dn` können die Gruppenzugehörigkeit für andere Extensions liefern ([LDAP-Doku](https://guacamole.apache.org/doc/gug/ldap-auth.html)). **Nicht verifiziert:** ob die LDAP-Extension die Gruppen eines Benutzers liefert, der sich nur per Zertifikat (ohne LDAP-Passwort) angemeldet hat. Das ist im Pilot als Erstes zu testen; fällt der Test negativ aus, werden die Gruppen per Datenbank gepflegt oder per Keycloak/OIDC (`openid-groups-claim-type`) geliefert.

### guacd mit TLS

```ini
# /etc/guacamole/guacd.conf
[server]
bind_host = 0.0.0.0
bind_port = 4822

[ssl]
server_certificate = /etc/guacamole/tls/guacd.crt
server_key = /etc/guacamole/tls/guacd.key
```

Quelle: [Configuring Guacamole – guacd.conf](https://guacamole.apache.org/doc/gug/configuring-guacamole.html). Der `[ssl]`-Abschnitt wirkt nur, wenn guacd mit OpenSSL gebaut wurde ([Build-Doku](https://guacamole.apache.org/doc/gug/guacamole-native.html)). Ob die Webapp (Java) diese Strecke mit ML-KEM aushandelt, ist nicht dokumentiert; ohne JDK 27 ist davon nicht auszugehen. Empfehlung: Webapp und guacd auf demselben Host oder im selben isolierten Segment betreiben und die Strecke als „klassisch geschützt, lokal“ führen.

### Optional: Keycloak statt Guacamole-SSL-Extension

Wer einen zentralen IdP für Guacamole und weitere Anwendungen will, terminiert das Client-Zertifikat stattdessen vor Keycloak und bindet Guacamole per OIDC an. Belegt sind: Keycloak-Authenticator `X509/Validate Username Form` mit Identity Source z. B. „Match SubjectDN using regular expression“ bzw. UPN aus dem Subject Alternative Name ([Red Hat Build of Keycloak](https://docs.redhat.com/ja/documentation/red_hat_build_of_keycloak/22.0/html/server_administration_guide/x509)); Header-Übergabe vom Proxy mit `--spi-x509cert-lookup--provider=nginx` und `--spi-x509cert-lookup--nginx--ssl-client-cert=SSL_CLIENT_CERT` ([Keycloak Reverse Proxy](https://www.keycloak.org/server/reverseproxy)); Guacamole-Seite `openid-authorization-endpoint`, `openid-jwks-endpoint`, `openid-issuer`, `openid-client-id`, `openid-redirect-uri`, `openid-username-claim-type`, `openid-groups-claim-type` ([OIDC-Doku](https://guacamole.apache.org/doc/gug/openid-auth.html)). Guacamole nutzt dabei den OIDC Implicit Flow. Die AD-Anbindung von Keycloak (User Federation) ist in den abgerufenen Quellen nur teilweise beschrieben und daher hier nicht als Konfiguration ausgeführt.

## Session Recording

Jede Verbindung wird von guacd grafisch aufgezeichnet (RDP und SSH), SSH zusätzlich als Textprotokoll (Typescript). Die Aufnahmen sind in der Verbindungshistorie im Browser abspielbar; Guacamole 1.6.0 zeigt dort Aktivitätshistogramme und durchsuchbare Tastatureingaben ([Release 1.6.0](https://guacamole.apache.org/releases/1.6.0/)).

### Ablageverzeichnis

```bash
mkdir -p /var/lib/guacamole/recordings
chown guacd:tomcat /var/lib/guacamole/recordings
chmod 2750 /var/lib/guacamole/recordings
```

guacd braucht Schreibrecht, Tomcat Leserecht; das setgid-Bit sorgt dafür, dass neue Dateien die Gruppe `tomcat` erben. In den Docker-Images ist `tomcat` 1000/1000 und `guacd` 1001/1001 ([Recording-Playback](https://guacamole.apache.org/doc/gug/recording-playback.html)). Laufen Webapp und guacd auf getrennten Hosts, muss das Verzeichnis für beide erreichbar sein (z. B. per NFS); das ist nicht Teil der Guacamole-Doku.

### Verbindungsparameter (pro Verbindung, RDP und SSH)

| Parameter | Wert | Wirkung |
| --- | --- | --- |
| `recording-path` | `${HISTORY_PATH}/${HISTORY_UUID}` | Empfohlene Variante der Doku; ordnet die Aufnahme dem Historieneintrag zu |
| `create-recording-path` | `true` | Legt nur das letzte Verzeichnis an |
| `recording-include-keys` | `true` | Tastatureingaben mitschneiden (für `guaclog` und die Suche im Player) |
| `recording-exclude-output` | nicht setzen | Default: Bildausgabe wird aufgezeichnet |
| `recording-exclude-mouse` | nicht setzen | Default: Mausereignisse werden aufgezeichnet |
| `typescript-path` (nur SSH) | `${HISTORY_PATH}/${HISTORY_UUID}` | Textprotokoll, erzeugt `NAME` und `NAME.timing` |
| `create-typescript-path` (nur SSH) | `true` | Verzeichnis anlegen |

Quellen: Parameter ([Configuring Guacamole](https://guacamole.apache.org/doc/gug/configuring-guacamole.html)), Pfadschema ([Recording-Playback](https://guacamole.apache.org/doc/gug/recording-playback.html)). Die Token `${HISTORY_PATH}` und `${HISTORY_UUID}` sind nur in der Recording-Playback-Doku beschrieben. Mit `recording-include-keys=true` landen auch eingegebene Passwörter in der Aufnahme – die Aufnahmen sind deshalb selbst als Geheimnis einzustufen.

### Wer Aufnahmen sehen darf

Eine gefundene Aufnahme steht jedem zur Verfügung, der den zugehörigen Historieneintrag sehen darf ([Recording-Playback](https://guacamole.apache.org/doc/gug/recording-playback.html)). Guacamole 1.6.0 führt eine eigene AUDIT-Berechtigung ein ([Release 1.6.0](https://guacamole.apache.org/releases/1.6.0/)); deren genauer Umfang ist in den abgerufenen Quellen nicht beschrieben. Vorschlag: AUDIT nur an die AD-Gruppe `PAM-Auditors` vergeben und im Pilot prüfen, ob normale Admins ihre eigene Historie samt Aufnahme sehen.

### Integrität und Aufbewahrung

Die abgerufene Guacamole-Doku beschreibt keine Signatur oder Verschlüsselung von Aufnahmen. Der Integritätsschutz wird deshalb ergänzt:

1. Nach Sitzungsende (Datei wird nicht mehr geschrieben) berechnet ein Job den SHA-256-Hash jeder Aufnahme.
2. Der Hash wird mit einem ML-DSA-Schlüssel aus OpenBao Transit signiert; die Signatur wird neben der Aufnahme abgelegt.
3. Aufnahme und Signatur werden auf unveränderlichen Speicher (WORM/Object Lock) kopiert; Aufbewahrungsfrist nach Betriebsvereinbarung und Datenschutz.

```bash
bao secrets enable transit
bao write transit/keys/recording-signing type=mldsa-65

# Signieren: input ist base64-kodiert; hash_algorithm gilt nicht für mldsa-*
bao write -field=signature transit/sign/recording-signing \
    input=$(sha256sum "$REC" | cut -d' ' -f1 | base64 -w0) > "$REC.sig"

# Prüfen
bao write transit/verify/recording-signing \
    input=$(sha256sum "$REC" | cut -d' ' -f1 | base64 -w0) signature=$(cat "$REC.sig")
```

Endpunkte, Schlüsseltyp `mldsa-65` und Parameter `input`/`signature`: [Transit-API 2.7](https://openbao.org/docs/api/secret/transit/). Das Skript drumherum (Erkennen des Sitzungsendes, Kopie auf WORM) ist Eigenentwicklung.

Alternative für Echtzeit-Weiterleitung: Seit 1.6.0 kann Guacamole in vorhandene Dateien wie FIFOs schreiben (`recording-write-existing`), sodass ein Prozess die Aufnahme während der Sitzung abgreift ([Release 1.6.0](https://guacamole.apache.org/releases/1.6.0/), [Configuring Guacamole](https://guacamole.apache.org/doc/gug/configuring-guacamole.html)).

### Auswertung

- Im Browser: Historie → Aufnahme abspielen; läuft auch während der Sitzung.
- Video-Export mit `guacenc`, Tastaturprotokoll mit `guaclog` (beide Teil von guacamole-server) ([Recording-Playback](https://guacamole.apache.org/doc/gug/recording-playback.html), [Configuring Guacamole](https://guacamole.apache.org/doc/gug/configuring-guacamole.html)).

## Zero-Trust-Berechtigungskonzept für Linux und Windows

Kein Administrator kennt ein dauerhaftes Zielsystem-Passwort oder besitzt einen dauerhaft gültigen SSH-Schlüssel: Zugangsdaten entstehen pro Sitzung in OpenBao, werden von einem Access-Broker an Guacamole übergeben und verfallen nach Minuten bzw. werden beim Check-in rotiert.

### Grundsätze

1. **Identität pro Sitzung prüfen:** Client-Zertifikat (8 h) plus AD-Gruppenzugehörigkeit bei jeder Anmeldung.
2. **Least Privilege über AD-Gruppen:** Jede Rolle ist eine AD-Gruppe; sie bestimmt Verbindungen in Guacamole und Policies in OpenBao.
3. **Just-in-Time-Zugangsdaten:** SSH-Zertifikate mit 30 min Laufzeit; Windows-Konten aus einer Check-out-Bibliothek, Passwort-Rotation beim Check-in.
4. **Kein direkter Netzweg:** Zielsysteme nehmen SSH/RDP nur von den guacd-Hosts an; Administratoren erreichen nur nginx.
5. **Alles wird aufgezeichnet:** Recording ist Pflichtparameter jeder Verbindung.
6. **Notfallzugang:** Versiegelte Break-Glass-Konten außerhalb des Stacks, Nutzung löst Alarm aus.

### Rollenmatrix (Beispiel)

| AD-Gruppe | Guacamole | Zielkonto | Quelle der Zugangsdaten | Gültigkeit |
| --- | --- | --- | --- | --- |
| `PAM-Linux-Prod-Admin` | Verbindungsgruppe Linux-Prod (SSH) | `adm-linux` | `ssh-client-signer/sign/linux-admin` | 30 min |
| `PAM-Linux-Prod-Read` | Linux-Prod (SSH) | `ro-linux` | `ssh-client-signer/sign/linux-read` | 30 min |
| `PAM-Win-T1-Admin` | Verbindungsgruppe Windows-Server (RDP) | Konto aus Bibliothek `t1-admins` | `ldap/library/t1-admins/check-out` | 2 h, Rotation beim Check-in |
| `PAM-Auditors` | AUDIT-Berechtigung, keine Verbindungen | – | – | – |

### Access-Broker: Zugangsdaten per JSON-Auth an Guacamole übergeben

Guacamole 1.6.0 hat keine OpenBao-Integration; die mitgelieferten Vault-Extensions zielen auf Keeper Secrets Manager ([Release 1.6.0](https://guacamole.apache.org/releases/1.6.0/)). Die Brücke bildet ein kleiner, selbst entwickelter Access-Broker, der die dokumentierte Extension `guacamole-auth-json` nutzt:

1. Benutzer öffnet den Broker hinter nginx (gleiche mTLS-Konfiguration wie oben); der Broker liest den CN aus dem Client-Zertifikat.
2. Broker prüft die AD-Gruppen des Benutzers per LDAPS.
3. Broker holt Zugangsdaten aus OpenBao: erzeugt ein SSH-Schlüsselpaar und lässt den öffentlichen Schlüssel signieren, bzw. checkt ein Windows-Konto aus.
4. Broker baut das JSON mit `username`, `expires` (Unix-Zeit in ms, z. B. jetzt + 5 min) und `connections` (je `protocol` und `parameters`), signiert es mit HMAC-SHA-256, verschlüsselt mit AES-CBC (Null-IV) und schickt es base64- und URL-kodiert als `data` an `POST /api/tokens`.
5. Benutzer wird mit dem erhaltenen Token zu Guacamole weitergeleitet; nach Sitzungsende checkt der Broker das Windows-Konto wieder ein (Passwort wird rotiert).

```json
{
  "username": "jdoe",
  "expires": 1765630000000,
  "connections": {
    "srv-lnx-01 (adm-linux)": {
      "protocol": "ssh",
      "parameters": {
        "hostname": "srv-lnx-01.srv.example.net",
        "username": "adm-linux",
        "private-key": "-----BEGIN OPENSSH PRIVATE KEY-----\n...",
        "public-key": "<Base64 des signierten Zertifikats>",
        "host-key": "srv-lnx-01.srv.example.net ssh-rsa-cert-v01@openssh.com ...",
        "recording-path": "/var/lib/guacamole/recordings/jdoe",
        "create-recording-path": "true",
        "recording-include-keys": "true",
        "typescript-path": "/var/lib/guacamole/recordings/jdoe",
        "create-typescript-path": "true"
      }
    },
    "srv-win-01 (T1)": {
      "protocol": "rdp",
      "parameters": {
        "hostname": "srv-win-01.corp.example.net",
        "domain": "CORP",
        "username": "<ausgechecktes Konto>",
        "password": "<aus OpenBao>",
        "security": "nla",
        "cert-fingerprints": "<Fingerprint>",
        "recording-path": "/var/lib/guacamole/recordings/jdoe",
        "create-recording-path": "true",
        "recording-include-keys": "true"
      }
    }
  }
}
```

```properties
# guacamole.properties – Schlüssel: 32 Hex-Zeichen (128 Bit)
json-secret-key: <32 Hex-Zeichen, in OpenBao KV gespeichert>
```

Belege: JSON-Felder, Signatur, Verschlüsselung, `POST /api/tokens`, `json-secret-key` ([JSON-Auth](https://guacamole.apache.org/doc/gug/json-auth.html)); SSH-Parameter `private-key`, `public-key` (für zertifikatsbasierte Anmeldung, muss zum privaten Schlüssel passen), `host-key`; RDP-Parameter `security=nla`, `cert-fingerprints` (bei Abweichung wird die Verbindung verweigert), `domain` ([Configuring Guacamole](https://guacamole.apache.org/doc/gug/configuring-guacamole.html)). Ohne `expires` laufen JSON-Daten nie ab – der Broker muss es immer setzen. Die Historie-Token `${HISTORY_PATH}`/`${HISTORY_UUID}` sind nur im Zusammenhang mit der Recording-Storage-Extension dokumentiert; ob sie bei JSON-Verbindungen aufgelöst werden, ist offen. Daher feste Pfade pro Benutzer, eindeutige Dateinamen z. B. über recording-name mit ${GUAC\_DATE}-${GUAC\_TIME} (Token belegt in Configuring Guacamole); ob der Browser-Player solche Aufnahmen der Historie zuordnet, ist im Pilot zu prüfen. Ob `host-key` einen Host-CA-Eintrag (`@cert-authority`) akzeptiert, ist nicht dokumentiert; sicher ist ein einzelner known\_hosts-Eintrag des Hosts.

**Hinweis zur Krypto der JSON-Auth:** AES-128 mit HMAC-SHA-256 ist symmetrisch und gilt nicht als quantengefährdet im Sinne von „Harvest now, decrypt later“, der feste Null-IV ist nach eigener Einschätzung aber eine Schwäche der Extension. Der Broker übergibt die Daten deshalb nur über die lokale bzw. TLS-geschützte Strecke und mit `expires` von wenigen Minuten.

### OpenBao: Broker-Anmeldung und Policies

```bash
# Broker meldet sich mit einem eigenen Client-Zertifikat aus pki-pq-svc an
bao auth enable cert
bao write auth/cert/certs/pam-broker display_name=pam-broker \
    policies=pam-broker certificate=@pki-pq-svc-chain.pem ttl=3600

# Login (CLI-Form laut Doku)
bao login -method=cert -ca-cert=openbao-ca.pem \
    -client-cert=broker.pem -client-key=broker.key name=pam-broker
```

```hcl
# pam-broker.hcl  –  bao policy write pam-broker pam-broker.hcl
path "ssh-client-signer/sign/linux-admin" { capabilities = ["create", "update"] }
path "ssh-client-signer/sign/linux-read"  { capabilities = ["create", "update"] }
path "ldap/library/t1-admins/check-out"   { capabilities = ["create", "update"] }
path "ldap/library/t1-admins/check-in"    { capabilities = ["create", "update"] }
path "ldap/library/t1-admins/status"      { capabilities = ["read"] }
```

Belege: Cert-Auth-Rolle und Login ([Cert-Auth 2.7](https://openbao.org/docs/auth/cert/)), Policy-Syntax und Fähigkeiten ([Policies 2.7](https://openbao.org/docs/concepts/policies/)). Der Listener darf dafür `tls_disable_client_certs` nicht auf `true` setzen. Ob ML-DSA-Client-Zertifikate in der Cert-Auth funktionieren, ist nicht dokumentiert; die Release Notes nennen ML-DSA nur für Listener, PKI und Transit – im Zweifel stellt `pki-user` (ECDSA) das Broker-Zertifikat aus.

Der Broker ist damit das zentrale Vertrauensobjekt: Er entscheidet die Gruppen→Rollen-Zuordnung. Er läuft deshalb auf eigenem gehärteten Host, protokolliert jede Ausgabe; zusätzlich sollte in OpenBao ein Audit-Device aktiv sein (dessen Konfiguration ist nicht Teil der hier geprüften Quellen).

### Linux-Zielsysteme

```text
# /etc/ssh/sshd_config (OpenSSH ≥ 10.0)
TrustedUserCAKeys /etc/ssh/trusted-user-ca-keys.pem
AuthorizedPrincipalsFile /etc/ssh/auth_principals/%u
AuthorizedKeysFile none
PasswordAuthentication no
HostKey /etc/ssh/ssh_host_rsa_key
HostCertificate /etc/ssh/ssh_host_rsa_key-cert.pub
RevokedKeys /etc/ssh/revoked_keys
```

```text
# /etc/ssh/auth_principals/adm-linux
adm-linux
```

Belege: alle Direktiven ([sshd\_config](https://man.openbsd.org/sshd_config)), CA-Datei und Hostzertifikat ([Signed SSH Certificates](https://openbao.org/docs/secrets/ssh/signed-ssh-certificates/)). Ein Zertifikat wird nur angenommen, wenn die CA in `TrustedUserCAKeys` steht und ein Principal passt. Achtung: Ist die Datei in `RevokedKeys` nicht lesbar, verweigert sshd jede Public-Key-Anmeldung. `KexAlgorithms` nicht überschreiben – der Default beginnt mit `mlkem768x25519-sha256`. Rechteausweitung (`sudo`) für `adm-linux` bzw. `ro-linux` wird lokal oder per Konfigurationsmanagement geregelt; das ist nicht Teil der hier geprüften Quellen.

### Windows-Zielsysteme

**OpenBao LDAP-Secrets-Engine (in 2.7 ein externes Plugin):**

```hcl
# OpenBao-Serverkonfiguration
plugin_directory = "/opt/openbao/plugins"

plugin "secret" "ldap" {
  command   = "<Binärname laut openbao-plugins-Release>"
  version   = "<Version laut Release>"
  sha256sum = "<SHA-256 laut Release-Seite>"
}
```

```bash
bao secrets enable ldap
bao write ldap/config binddn="CN=svc-openbao,OU=Service,DC=corp,DC=example,DC=net" \
    bindpass="$BIND_PW" url="ldaps://dc01.corp.example.net" schema=ad \
    userdn="OU=T1-Admins,DC=corp,DC=example,DC=net"
bao write -f ldap/rotate-root

bao write ldap/library/t1-admins \
    service_account_names="t1adm01@corp.example.net,t1adm02@corp.example.net" \
    ttl=2h max_ttl=8h disable_check_in_enforcement=false

bao write -f ldap/library/t1-admins/check-out ttl=2h
bao write -f ldap/library/t1-admins/check-in
```

Belege: Plugin-Block mit `command`, `version`, `sha256sum` und `plugin_directory` ([Plugin-Konfiguration 2.7](https://openbao.org/docs/configuration/plugins/), [Plugin-Installation](https://openbao.org/docs/plugins/plugin-installation/)); LDAP-Engine als externes Plugin aus openbao-plugins, `ldap/config` mit `schema=ad`, `rotate-root`, Bibliotheken, Check-out/Check-in ([LDAP-Secrets 2.7](https://openbao.org/docs/secrets/ldap/)). Beim Check-in wird das Passwort rotiert; ohne `disable_check_in_enforcement=true` muss dieselbe Entität einchecken. Nach `rotate-root` kennt nur OpenBao das Bind-Passwort. Binärname, Version und Hash des Plugins müssen von der [openbao-plugins-Release-Seite](https://github.com/openbao/openbao-plugins) übernommen werden; sie stehen nicht in der Doku.

**Schannel: hybride ML-KEM-Gruppen aktivieren (Windows Server 2025, Update KB5099536 vom 14.07.2026 oder neuer):**

```powershell
# Hybride Gruppen an die Spitze der Liste setzen
Enable-TlsEccCurve 'x25519_mlkem768'    -Position 0
Enable-TlsEccCurve 'secp384r1_mlkem1024' -Position 1
Get-TlsEccCurve
# Alternativ per GPO: Computerkonfiguration > Administrative Vorlagen > Netzwerk >
# SSL-Konfigurationseinstellungen > ECC Curve Order
# Wirksam nach dem nächsten Neustart
```

Belege: Gruppennamen und Default „deaktiviert“ ([TLS Supported Groups](https://learn.microsoft.com/en-us/windows/win32/secauthn/tls-supported-groups-in-windows-11-24h2-and-later)); Syntax `Enable-TlsEccCurve [-Name] [-Position]` ([PowerShell-Referenz](https://learn.microsoft.com/en-us/powershell/module/tls/enable-tlsecccurve)); Neustart ([Manage TLS](https://learn.microsoft.com/en-us/windows-server/security/tls/manage-tls)); KB-Nummer ([Microsoft FAQ](https://techcommunity.microsoft.com/blog/post-quantum-crypto-tech-blog/windows-tls-1-3-and-post-quantum-crypto-faq/4556389)). Die Kombination „ML-KEM-Gruppenname als `-Name` von `Enable-TlsEccCurve`“ ist in keiner Quelle ausdrücklich gezeigt; Microsoft verweist für die Aktivierung nur allgemein auf die TLS-Cmdlets. Im Pilot prüfen, alternativ den GPO-Weg nutzen.

**RDP härten:** GPO „Require use of specific security layer for remote (RDP) connections“ auf SSL setzen ([CIS-Benchmark-Eintrag](https://www.tenable.com/audits/items/CIS_Microsoft_Windows_Server_2025_v2.0.0_L1_MS.audit:764dea913485f820d18689f3046dc2c5)); PQC-Schlüsselaustausch gibt es nur mit TLS 1.3 ([Microsoft FAQ](https://techcommunity.microsoft.com/blog/post-quantum-crypto-tech-blog/windows-tls-1-3-and-post-quantum-crypto-faq/4556389)). Guacamole-Seite: `security=nla`, `ignore-cert` nicht setzen, Serverzertifikat per `cert-fingerprints` festnageln. Die Anmeldung per RDP sollte nur Mitgliedern der jeweiligen T1-Gruppe erlaubt sein (Benutzerrecht „Anmelden über Remotedesktopdienste zulassen“); die GPO-Details dazu sind nicht Teil der hier geprüften Quellen.

**Verifikation PQC für RDP:** Von einem Host mit OpenSSL 3.5 `openssl s_client -connect <IP>:3389 -tls1_3 -brief -groups SecP384r1MLKEM1024:SecP256r1MLKEM768` – so testet Microsoft selbst ([RDP-Blog](https://techcommunity.microsoft.com/blog/post-quantum-crypto-tech-blog/remote-desktop-protocol-and-pqc-tls-1-3-hybrid/4562178)). Das belegt die Serverseite; was FreeRDP in guacd aushandelt, muss zusätzlich per Mitschnitt (Wireshark-Filter `tls.handshake.extensions_key_share_group`) geprüft werden.

## Anbindung an Active Directory / LDAP

Active Directory bleibt die einzige Quelle für Identitäten und Rollen (AD-Gruppen); drei Komponenten lesen bzw. schreiben dort, jeweils über LDAPS.

| Komponente | Zweck | Konto im AD | Konfiguration | Rechte im AD |
| --- | --- | --- | --- | --- |
| Guacamole LDAP-Extension | Gruppen für Verbindungsrechte | `svc-guac-ldap` | `ldap-*` in guacamole.properties (Abschnitt Zugriffsschicht) | Lesen in Benutzer- und Gruppen-OU |
| OpenBao LDAP-Secrets (`schema=ad`) | Check-out der T1-Konten, Rotation von Dienstkonten | `svc-openbao` | `ldap/config`, `ldap/library/*` (Abschnitt Zero Trust) | Passwort setzen in der T1-OU (Voraussetzung für Rotation) |
| Access-Broker | Gruppenprüfung vor Ausgabe von Zugangsdaten | `svc-pam-broker` | Eigenentwicklung | Lesen in Benutzer- und Gruppen-OU |
| Keycloak (optional) | Zentrales SSO per OIDC | `svc-keycloak` | User Federation, nicht ausgeführt | Lesen |

### Empfohlene OU- und Gruppenstruktur

- `OU=Admins` – persönliche Konten der Administratoren (CN = `sAMAccountName` = CN im Client-Zertifikat)
- `OU=PAM-Groups` – Rollengruppen `PAM-*` (Wert von `ldap-group-base-dn`)
- `OU=T1-Admins` – unpersönliche T1-Konten für die Check-out-Bibliothek; nur OpenBao kennt die Passwörter
- `OU=Service` – Dienstkonten der Komponenten

### Dienstkonten-Passwörter rotieren

```bash
bao write ldap/static-role/svc-guac-ldap \
    dn="CN=svc-guac-ldap,OU=Service,DC=corp,DC=example,DC=net" \
    username="svc-guac-ldap" rotation_period="24h"
bao read ldap/static-cred/svc-guac-ldap
```

Statische Rollen mit `dn`, `username` und `rotation_period` (minimal 5 s) sind belegt ([LDAP-Secrets 2.7](https://openbao.org/docs/secrets/ldap/)). Das rotierte Passwort muss anschließend in `guacamole.properties` (`ldap-search-bind-password`) landen und Tomcat neu laden; dafür ist eine Automatisierung nötig. OpenBao Agent mit Templates wäre naheliegend, ist aber nicht Teil der hier geprüften Quellen.

### PQC auf den LDAPS-Strecken

- Domain Controller unter Windows Server 2025 bieten ML-KEM-Gruppen erst nach Aktivierung an (siehe Schannel-Konfiguration im Zero-Trust-Abschnitt).
- OpenBao 2.7 kann ausgehend zu Servern mit ML-KEM-Schlüsselaustausch oder ML-DSA-Zertifikaten verbinden ([Release Notes](https://newreleases.io/project/github/openbao/openbao/release/v2.7.0-beta20260909)); ob das für die Verbindungen des externen LDAP-Plugins gilt, ist nicht dokumentiert.
- Die Guacamole-LDAP-Extension läuft in Java; hybrider TLS-Schlüsselaustausch kommt laut Oracle mit JEP 527 in JDK 27 ([Oracle](https://blogs.oracle.com/java/post-quantum-cryptography-in-long-term-support-jdk-releases)). Bis dahin ist diese Strecke klassisch geschützt; sie transportiert Gruppenabfragen, keine Zielsystem-Zugangsdaten.
- `ldap-ssl-protocol` hat in Guacamole 1.6.0 den Default `TLSv1.3` ([LDAP-Doku](https://guacamole.apache.org/doc/gug/ldap-auth.html)).

## Ergänzende Open-Source-Werkzeuge

Neben OpenBao und Guacamole braucht der Stack sechs weitere Open-Source-Bausteine; einer davon (ein PQ-Tunnel) schließt die SSH-Lücke zwischen guacd und Linux.

| Werkzeug | Rolle im Stack | PQC-Bezug | Quelle |
| --- | --- | --- | --- |
| OpenSSL ≥ 3.5 | TLS-Bibliothek für nginx, guacd, FreeRDP | ML-KEM, ML-DSA, SLH-DSA; X25519MLKEM768 als Default-Keyshare | [OpenSSL 3.5](https://openssl-library.org/news/openssl-3.5-notes) |
| nginx | mTLS-Terminierung vor Guacamole und Broker | Hybrid per OpenSSL-Default | [NGINX-Blog](https://blog.nginx.org/blog/pqc-nginx) |
| PostgreSQL | Guacamole-Datenbank (Verbindungen, Rechte, Historie) | über TLS (`postgresql-ssl-mode`) | [Guacamole PostgreSQL](https://guacamole.apache.org/doc/gug/postgresql-auth.html) |
| OpenSSH ≥ 10.0 | sshd auf Linux-Zielen, Notfallzugang | mlkem768x25519-sha256 Default | [OpenSSH PQ](https://www.openssh.com/pq.html) |
| strongSwan ≥ 6.0 | IPsec-Tunnel guacd ↔ Linux-Segment (schließt libssh2-Lücke) | ML-KEM als zusätzlicher Schlüsselaustausch nach RFC 9370 | [strongSwan 6.0.0](https://strongswan.org/blog/2024/12/03/strongswan-6.0.0-released.html) |
| Keycloak (optional) | Zentraler IdP, X.509-Login, OIDC für Guacamole | Java-TLS hybrid erst mit JDK 27; TLS am Proxy terminieren | [Keycloak Reverse Proxy](https://www.keycloak.org/server/reverseproxy) |

Alternative für den Tunnel ist Rosenpass: Es läuft parallel zu WireGuard und speist ein post-quantensicheres Geheimnis als Pre-Shared Key ein ([ArchWiki](https://wiki.archlinux.org/title/Rosenpass)). Rosenpass setzt dafür auf Classic McEliece und Kyber, also nicht ausschließlich auf NIST-standardisierte Verfahren ([NetBird](https://netbird.io/knowledge-hub/the-first-quantum-resistant-mesh-vpn)); für eine FIPS-203-konforme Lösung ist strongSwan mit ML-KEM die naheliegendere Wahl.

### strongSwan: hybrider Vorschlag mit ML-KEM

```text
# swanctl.conf – nur die Algorithmus-Vorschläge; Authentisierung, Peers und
# Traffic-Selektoren gemäß strongSwan-Doku ergänzen
proposals = aes256gcm16-prfsha384-x25519-ke1_mlkem768
esp_proposals = aes256gcm16-x25519-ke1_mlkem768
```

Die Schreibweise `x25519-ke1_mlkem768` (X25519 zuerst, danach ML-KEM-768 als zusätzlicher Austausch) stammt aus der [Release-Ankündigung 6.0.0](https://strongswan.org/blog/2024/12/03/strongswan-6.0.0-released.html); `proposals` ist das Attribut in swanctl.conf ([strongSwan Cipher Suites](https://docs.strongswan.org/docs/5.9/config/IKEv2CipherSuites.html)). Der Schlüsselname `esp_proposals` und die vollständige Verbindungsdefinition sind in den abgerufenen Quellen nicht belegt und müssen aus der swanctl.conf-Referenz übernommen werden.

### Nicht verwendbar: libssh als Ersatz für libssh2

libssh 0.12.0 beherrscht mlkem768x25519-sha256 und weitere hybride Verfahren ([libssh 0.12.0](https://gitlab.com/libssh/libssh-mirror/-/tags/libssh-0.12.0)). guacd ist aber gegen libssh2 gebaut ([Build-Doku](https://guacamole.apache.org/doc/gug/guacamole-native.html)); ein Austausch wäre ein Eingriff in guacamole-server und ist kein Konfigurationsschritt.

## Umsetzungs-Roadmap

Die Umsetzung läuft in vier Phasen; jede endet mit einem messbaren Abnahmekriterium, damit keine unverifizierte Annahme in die nächste Phase übernommen wird.

1. **Phase 1 – Fundament.** OpenBao 2.7 (PostgreSQL-Storage, in 2.7 mit Lese-Skalierung; das file-Backend wurde entfernt), Listener mit `tls_key_exchange_preferences`, Audit-Device, PKI-Hierarchien `pki-root`/`pki-user` und `pki-pq-root`/`pki-pq-svc`, CRL-Veröffentlichung.
   - Abnahme: `openssl s_client -groups X25519MLKEM768` gegen OpenBao zeigt die hybride Gruppe; ein Testzertifikat aus `pki-user` wird von nginx akzeptiert, ein gesperrtes abgelehnt.
2. **Phase 2 – Zugriffsschicht.** nginx mit mTLS, Guacamole 1.6.0 mit SSL-Auth-, LDAP-, PostgreSQL- und Recording-Extension, guacd mit TLS, Session Recording für alle Verbindungen.
   - Abnahme: Anmeldung nur per Zertifikat möglich; Test „LDAP liefert Gruppen für Zertifikats-Benutzer“ dokumentiert; Aufnahme im Browser abspielbar.
3. **Phase 3 – Zero Trust für Linux.** SSH-CA, sshd-Konfiguration auf Zielen, Access-Broker mit JSON-Auth, strongSwan-Tunnel guacd ↔ Linux-Segment, Firewall-Regeln „nur von guacd“.
   - Abnahme: SSH-Zertifikat nach 30 min ungültig; Mitschnitt zeigt ML-KEM im IKE-Handshake; direkter SSH-Zugriff aus dem Admin-Netz scheitert.
4. **Phase 4 – Zero Trust für Windows.** LDAP-Secrets-Plugin, Bibliothek `t1-admins`, Schannel-Gruppen auf Windows Server 2025, RDP auf TLS/NLA, Broker-Integration für RDP.
   - Abnahme: Passwort nach Check-in rotiert; `openssl s_client -connect <IP>:3389 -tls1_3 -groups SecP384r1MLKEM1024` erfolgreich; Wireshark-Mitschnitt guacd → Windows zeigt eine hybride Gruppe (sonst Strecke als „klassisch“ führen und per Tunnel absichern).

Dauer und Aufwand hängen von Anzahl der Zielsysteme und vom Entwicklungsaufwand des Access-Brokers ab und sind hier nicht abgeschätzt.

## Risiken, Grenzen und offene Punkte

Die größten Risiken sind zwei dokumentierte Lücken (libssh2, Browser-Signaturen) und sechs Annahmen, die nur ein Pilot klären kann.

### Dokumentierte Grenzen

| Thema | Auswirkung | Umgang |
| --- | --- | --- |
| libssh2 ohne ML-KEM | SSH guacd → Linux ist gegen „Harvest now, decrypt later“ ungeschützt | strongSwan-Tunnel mit ML-KEM; libssh2-Releases beobachten |
| Browser ohne ML-DSA-X.509 | Client- und Serverzertifikate für Browser bleiben ECDSA | Unkritisch für Vertraulichkeit; Wechsel, sobald Browser PQ-Zertifikate (z. B. MTC) unterstützen |
| OCSP nicht mit ML-DSA | Sperrprüfung interner ML-DSA-Zertifikate nur per CRL | Kurze Laufzeiten, Delta-CRL |
| Schannel-ML-KEM standardmäßig aus | Windows-Strecken bleiben klassisch, bis aktiviert | GPO/PowerShell, Neustart |
| Java ohne hybrides TLS vor JDK 27 | Keycloak, Guacamole-Webapp, LDAP-Extension klassisch | TLS an nginx terminieren, lokale Strecken |
| OpenBao 2.7: LDAP-Auth und LDAP-Secrets nur noch als Plugin, HSM-Distribution eingestellt | Zusätzliche Plugin-Pflege | Plugin-Hashes pinnen, Updates testen |
| JSON-Auth ohne `expires` läuft nie ab | Wiederverwendbare Zugangsdaten | Broker setzt immer `expires` |
| `RevokedKeys` unlesbar | Jede Public-Key-Anmeldung wird verweigert | Datei per Konfigurationsmanagement verteilen und überwachen |

### Im Pilot zu verifizieren

- [ ] Liefert die Guacamole-LDAP-Extension AD-Gruppen für Benutzer, die sich nur per Zertifikat anmelden?
- [ ] Handelt guacd (FreeRDP 3 + OpenSSL 3.5) mit Windows Server 2025 eine hybride Gruppe aus?
- [ ] Handelt die Strecke Webapp → guacd (guacd-SSL) eine hybride Gruppe aus?
- [ ] Akzeptiert `Enable-TlsEccCurve` die ML-KEM-Gruppennamen, oder nur der GPO-Weg?
- [ ] Funktioniert die Kombination `ssl-auth-uri` mit Pfad `/guacamole/`?
- [ ] Umfang der AUDIT-Berechtigung in Guacamole 1.6.0 und Zuordnung von JSON-Auth-Aufnahmen zur Historie.

### Offene Fakten (vor Umsetzung nachlesen)

- Syntax von `/sys/external-keys` und Konfiguration des `kms-pkcs11`-Plugins für HSM-Root-Schlüssel.
- Binärname, Version und SHA-256 des LDAP-Secrets-Plugins aus den openbao-plugins-Releases.
- Vollständige swanctl.conf-Verbindungsdefinition für den Tunnel.
- AD-Rechte-Delegation für `svc-openbao` (Passwort setzen in der T1-OU) und GPO für das RDP-Anmelderecht.

Rechtlicher Hinweis: Session Recording mit Tastaturprotokoll ist in Deutschland mitbestimmungspflichtig (Betriebsrat) und datenschutzrechtlich zu bewerten; das ist keine Rechtsberatung, sondern ein Hinweis auf die Klärung vor dem Rollout.

## Quellen

Alle Seiten wurden im Dezember 2026 abgerufen; Konfigurationswerte im Dokument stammen ausschließlich aus diesen Seiten oder sind ausdrücklich als nicht verifiziert markiert.

**OpenBao (Doku-Version 2.7.x)**

- [TCP-Listener](https://openbao.org/docs/configuration/listener/tcp/) · [PKI-API](https://openbao.org/docs/api/secret/pki/) · [Transit-API](https://openbao.org/docs/api/secret/transit/) · [Cert-Auth](https://openbao.org/docs/auth/cert/) · [Policies](https://openbao.org/docs/concepts/policies/)
- [Signed SSH Certificates](https://openbao.org/docs/secrets/ssh/signed-ssh-certificates/) · [LDAP-Secrets](https://openbao.org/docs/secrets/ldap/) · [Plugin-Konfiguration](https://openbao.org/docs/configuration/plugins/) · [Plugin-Installation](https://openbao.org/docs/plugins/plugin-installation/) · [Plugins](https://openbao.org/docs/plugins/)
- [Release Notes 2.7.0-beta](https://newreleases.io/project/github/openbao/openbao/release/v2.7.0-beta20260909) · [InfoQ zu OpenBao 2.7](https://infoq.com/news/2026/11/vault-fork-openbao-27) · [PQC-Roadmap-RFC](https://openbao.org/community/rfcs/pqc/)

**Apache Guacamole 1.6.0**

- [Release Notes 1.6.0](https://guacamole.apache.org/releases/1.6.0/) · [Configuring Guacamole](https://guacamole.apache.org/doc/gug/configuring-guacamole.html) · [SSL-/Smartcard-Auth](https://guacamole.apache.org/doc/gug/ssl-auth.html) · [LDAP](https://guacamole.apache.org/doc/gug/ldap-auth.html) · [OpenID Connect](https://guacamole.apache.org/doc/gug/openid-auth.html)
- [JSON-Auth](https://guacamole.apache.org/doc/gug/json-auth.html) · [Datenbank-Auth](https://guacamole.apache.org/doc/gug/jdbc-auth.html) · [PostgreSQL](https://guacamole.apache.org/doc/gug/postgresql-auth.html) · [Recording-Playback](https://guacamole.apache.org/doc/gug/recording-playback.html) · [Reverse Proxy](https://guacamole.apache.org/doc/gug/reverse-proxy.html) · [Build/Installation](https://guacamole.apache.org/doc/gug/guacamole-native.html)

**TLS, SSH, IPsec**

- [OpenSSL 3.5 Release Notes](https://openssl-library.org/news/openssl-3.5-notes) · [NGINX PQC-Blog](https://blog.nginx.org/blog/pqc-nginx) · [NGINX PQC-Quickstart](https://docs.nginx.com/nginxaas/aws/quickstart/pqc/) · [ngx\_http\_ssl\_module](https://nginx.org/r/ssl_protocols)
- [OpenSSH Post-Quantum](https://www.openssh.com/pq.html) · [OpenSSH 10.0 Release](https://www.openssh.com/txt/release-10.0) · [sshd\_config(5)](https://man.openbsd.org/sshd_config) · [RFC 10042 (ML-KEM in SSH)](https://www.rfc-editor.org/rfc/rfc10042.html)
- [libssh2](https://libssh2.org/) · [libssh 0.12.0](https://gitlab.com/libssh/libssh-mirror/-/tags/libssh-0.12.0) · [strongSwan 6.0.0](https://strongswan.org/blog/2024/12/03/strongswan-6.0.0-released.html) · [strongSwan Cipher Suites](https://docs.strongswan.org/docs/5.9/config/IKEv2CipherSuites.html) · [Rosenpass (ArchWiki)](https://wiki.archlinux.org/title/Rosenpass)

**Microsoft / Windows**

- [TLS Supported Groups (ML-KEM)](https://learn.microsoft.com/en-us/windows/win32/secauthn/tls-supported-groups-in-windows-11-24h2-and-later) · [Manage TLS](https://learn.microsoft.com/en-us/windows-server/security/tls/manage-tls) · [Enable-TlsEccCurve](https://learn.microsoft.com/en-us/powershell/module/tls/enable-tlsecccurve)
- [RDP und PQC TLS 1.3 Hybrid](https://techcommunity.microsoft.com/blog/post-quantum-crypto-tech-blog/remote-desktop-protocol-and-pqc-tls-1-3-hybrid/4562178) · [Windows TLS 1.3 und PQC FAQ](https://techcommunity.microsoft.com/blog/post-quantum-crypto-tech-blog/windows-tls-1-3-and-post-quantum-crypto-faq/4556389) · [PQC-APIs GA](https://techcommunity.microsoft.com/t5/microsoft-security-community/post-quantum-cryptography-apis-now-generally-available-on/ba-p/4469093) · [CIS-Eintrag RDP Security Layer](https://www.tenable.com/audits/items/CIS_Microsoft_Windows_Server_2025_v2.0.0_L1_MS.audit:764dea913485f820d18689f3046dc2c5)

**Identity, Browser, Java**

- [Keycloak Reverse Proxy](https://www.keycloak.org/server/reverseproxy) · [Red Hat Build of Keycloak: X.509](https://docs.redhat.com/ja/documentation/red_hat_build_of_keycloak/22.0/html/server_administration_guide/x509)
- [Chrome: Quantum-safe HTTPS / MTC](https://security.googleblog.com/2026/02/cultivating-robust-and-efficient.html) · [Oracle: PQC in JDK-LTS](https://blogs.oracle.com/java/post-quantum-cryptography-in-long-term-support-jdk-releases)
- [Red Hat: PQC in OpenSSL (RHEL 10)](https://docs.redhat.com/zh-cn/documentation/Red_Hat_Enterprise_Linux/10/html/securing_networks/post-quantum-cryptography-algorithms-in-openssl) · [Gixy: ssl\_ecdh\_curve und PQC](https://gixy.getpagespeed.com/checks/ssl-ecdh-curve/)
