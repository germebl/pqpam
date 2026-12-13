# Produktkonzept PQC-PAM-Plattform (Arbeitstitel)

Dec 13, 2026 · @Someone

## Zusammenfassung und Grundsatzentscheidungen

PQPAM (Arbeitstitel) ist eine selbst gehostete, PQC-fähige Privileged-Access-Plattform im Funktionsumfang von Teleport und CyberArk: eigene Go-Komponenten bilden Control Plane, Access-Gateway und Agents, OpenBao 2.7, Apache Guacamole 1.6.0, Keycloak 26.8 und PostgreSQL liefern die Basisdienste.

**Warum ein Eigenbau statt Teleport oder Warpgate:** Teleport-Binärdateien und -Images stehen seit Version 16 unter einer kommerziellen Community-Lizenz, die Unternehmen ab 100 Mitarbeitenden oder 10 Mio. USD Umsatz ausschließt und Weiterverkauf oder Einbettung verbietet; der Quellcode bleibt AGPLv3 ([Teleport-Lizenz](https://goteleport.com/blog/teleport-community-license)). Warpgate (Apache 2.0) deckt SSH, HTTPS, Kubernetes, MySQL, PostgreSQL, RDP und VNC ab ([Warpgate](https://github.com/warp-tech/warpgate)), ist aber noch vor 1.0, Version 0.29.0 brachte erneut Breaking API Changes ([Releases](https://github.com/warp-tech/warpgate/releases)), und sein PQC-Status ist nicht dokumentiert. Eigene Go-Komponenten erlauben dagegen vollständige PQC: Go 1.27 bringt ML-DSA in `crypto/x509` und `crypto/tls` ([Go 1.27](https://go.dev/doc/go1.27)), `x/crypto/ssh` kennt mlkem768x25519-sha256 ab Go 1.24 ([x/crypto](https://go.googlesource.com/crypto/+/626e40fc986f72b464ecb2063e02e7923bf3025d/ssh/common.go)).

### Getroffene Entscheidungen

| Thema | Entscheidung | Quelle der Entscheidung |
| --- | --- | --- |
| Funktionsumfang V1 | SSH, RDP, Datenbanken (PostgreSQL, MySQL), Kubernetes; Session Recording; Access Requests mit Genehmigung; Live-Überwachung und Join; Credential-Rotation für Fremdsysteme | Auftraggeber |
| Betrieb ohne Kubernetes | Docker Compose pro Knoten, Rollen über Compose-Profile verteilt | Auftraggeber |
| Kubernetes | K3s (und jede CNCF-konforme Distribution) per Helm | Auftraggeber |
| GitOps | Flux, optional | Auftraggeber |
| Sprache eigener Komponenten | Go (Backend, Gateway, Agents, CLI), TypeScript/React (UI) | Auftraggeber |
| Passwörter | Keine manuelle Passworthandhabung: Zugangsdaten werden ausschließlich vom System erzeugt, injiziert und rotiert | Auftraggeber |
| Bring your own | PKI, Keycloak/OIDC-IdP und LDAP/AD-Schema optional vom Kunden | Auftraggeber |
| Lizenz des Produkts | Empfehlung Apache 2.0 (kompatibel mit Guacamole, Keycloak, Warpgate); vor Projektstart zu bestätigen | Vorschlag |
| Produktname | „PQPAM“ ist Platzhalter | Offen |

### Kernaussagen

- **PQC durchgängig in eigenen Komponenten:** Alle eigenen Dienste sprechen TLS 1.3 mit hybridem ML-KEM und ML-DSA-Zertifikaten sowie SSH mit mlkem768x25519-sha256. Die libssh2-Lücke in guacd wird durch einen lokalen Go-SSH-Relay neben guacd geschlossen statt durch einen IPsec-Tunnel.
- **Keine Passwörter in Menschenhand:** Linux per SSH-Zertifikat (Minuten), Windows per OpenBao-Check-out mit Rotation beim Check-in, Datenbanken per dynamischer Nutzer, Kubernetes per kurzlebigem Service-Account-Token aus OpenBao.
- **Ein Versionsstand für alles:** Eine Bill of Materials (`versions.yaml`) pinnt jede Komponente per Digest; Renovate schlägt Updates vor, eine mehrstufige Testpipeline (bis zu Upgrade- und PQC-Konformitätstests) entscheidet über die Freigabe.
- **Geführt von Anfang an:** Ein Setup-Assistent erzeugt Compose-, Helm- oder Flux-Konfiguration, das UI verwaltet alles Weitere; jede Einstellung ist im generierten Konfigurations-Handbuch dokumentiert.

## Produktumfang V1 und Abgrenzung zu Teleport und CyberArk

V1 deckt die Kernfunktionen von Teleport Enterprise und CyberArk PAM ab, die der Auftraggeber gewählt hat; Funktionen, die Teleport nur in der Enterprise-Edition bietet (Session-Moderation, JIT-Requests in der UI, OIDC/SAML-SSO), sind in PQPAM Teil des Open-Source-Kerns.

| Fähigkeit | PQPAM V1 | Teleport Community | Teleport Enterprise | CyberArk PAM | Umsetzung in PQPAM |
| --- | --- | --- | --- | --- | --- |
| SSH-Zugriff | Ja | Ja | Ja | Ja (PSM/PSMP) | Gateway (Go) und Browser über Guacamole |
| RDP-Zugriff | Ja (Browser) | Ja | Ja | Ja (PSM) | Guacamole 1.6.0 mit FreeRDP 3 |
| Datenbanken | PostgreSQL, MySQL | Ja (ohne Oracle) | Ja | k. A. in geprüften Quellen | Gateway mit Wire-Protokoll-Proxy |
| Kubernetes | Ja | Ja | Ja | k. A. | Gateway als Kubernetes-API-Proxy |
| Session Recording | Ja, signiert (ML-DSA) | Ja | Ja | Ja, nicht manipulierbar laut Anwenderbericht | Guacamole-Recording + Gateway-Recorder |
| Live-Ansicht laufender Sitzungen | Ja | Ja | Ja | Ja | UI-Live-View |
| Session-Sharing/Moderation | Ja | Nein | Ja | Ja (Überwachung, Beenden) | Join read-only, Beenden |
| Just-in-Time Access Requests | Ja, UI + Genehmigung | Nur CLI | Ja (Identity Governance) | Ja | Request-Workflow im Core |
| Request-Benachrichtigungen | E-Mail, Webhook (Mattermost, Slack, Teams) | Plugins | Plugins + ITSM | k. A. | Notification-Modul |
| SSO | Jeder OIDC-IdP, Keycloak gebündelt | Nur GitHub | OIDC, SAML u. a. | SAML, Smartcards | OIDC + optional mTLS |
| Passwort-Tresor und Rotation | Ja (AD, Linux, DB, Plugin-Rotatoren) | Nicht in der Matrix | Nicht in der Matrix | Kernfunktion (Passwörter, SSH-Keys) | OpenBao-Engines + Rotator-Framework |
| Credential-Injektion ohne Kenntnis des Nutzers | Ja | – | – | Ja (PSM als Proxy) | JSON-Auth für Guacamole, Gateway |
| Strukturierte Audit-Logs, SIEM-Export | Ja | Ja | Ja | Ja (SIEM, SNMP, Mail) | Audit-Stream, Syslog/OTel |
| Post-Quanten-Kryptografie | Durchgängig (Ausnahmen dokumentiert) | k. A. | k. A. | k. A. | Siehe PQC-Konzept |

Quellen: Teleport-Spalten aus der [Teleport Feature Matrix](https://goteleport.com/docs/feature-matrix/); CyberArk aus [AWS-Marketplace-Listing](https://aws.amazon.com/marketplace/pp/prodview-tdokbga4o5ssg), [KuppingerCole](https://www.kuppingercole.com/research/ev79034/cyberark-privileged-session-manager-for-cloud), [CyberArk-Datenblatt](https://query.prod.cms.rt.microsoft.com/cms/api/am/binary/RW1lCv7) und [Anwenderbericht](https://aws.amazon.com/marketplace/reviews/reviews-list/prodview-tdokbga4o5ssg?page=5). „k. A.“ bedeutet: in den geprüften Quellen nicht genannt, nicht: nicht vorhanden.

### Nicht in V1

- Oracle- und MSSQL-Datenbankzugriff: OpenBao führt das MSSQL-Datenbank-Plugin nur noch als extern/community-gepflegt ([Plugin-Policy](https://openbao.org/community/policies/plugins/)); TDS-Proxy wäre Eigenentwicklung.
- Device Trust, SCIM, ITSM-Integrationen (ServiceNow, Jira), Access Graph.
- HTTP/Web-Anwendungszugriff (Teleport „App Access“).
- Mandantenfähigkeit (eine Installation = ein Mandant).
- Netzwerkgeräte-Rotation über herstellerspezifische Vorlagen über das generische SSH-Rotator-Plugin hinaus.

## Gesamtarchitektur

Benutzer erreichen Zielsysteme ausschließlich über die Edge (nginx für den Browser, Gateway für native Clients) und die Access-Rolle; Core, OpenBao, PostgreSQL und IdP liegen im internen Netz und sind untereinander per mTLS mit ML-DSA-Zertifikaten und hybridem ML-KEM verbunden.

> Diagramm „Zielarchitektur PQPAM mit PQC-Status je Strecke“ ist nur im Original-Dokument enthalten (https://claude.ai/artifact/Km6yiy315LB5VL1HtA7vuL). Claude Code erstellt es in M0 als Mermaid-Diagramm neu.

Der Core steuert Gateway, Access-Rolle, Recorder und Agents über die interne gRPC-API (zur Übersicht nicht gezeichnet). Gelb markierte Strecken hängen von Fremdsoftware ab (FreeRDP in guacd, TLS-Stack der Ziel-Datenbank bzw. des Kubernetes-API-Servers) und werden in den PQC-Konformitätstests gemessen.

## Komponenten und gepinnte Versionsmatrix

Der erste Release-Stand „BOM 2026.12“ pinnt jede Fremdkomponente auf den neuesten geprüften Patch-Stand vom 13.12.2026; alle Images werden per Digest referenziert und in einer einzigen Datei `versions.yaml` geführt (siehe Versions- und Kompatibilitätstests).

### Fremdkomponenten

| Komponente | Rolle | Version BOM 2026.12 | Stand / Quelle | Hinweis für Kompatibilität |
| --- | --- | --- | --- | --- |
| OpenBao | PKI, SSH-CA, Secrets, Rotation, Transit | 2.7.3 | 19.11.2026 ([Release Notes](https://openbao.org/community/release-notes/2-7-0/)) | 2.7.0 entfernte LDAP-Auth/-Secrets, Kerberos, RADIUS aus dem Binär (jetzt Plugins), entfernte `file`-Storage; `plugin_auto_register` Default `true` |
| openbao-plugins (LDAP-Secrets, LDAP-Auth) | AD-Check-out, Rotation | Version laut openbao-plugins-Release, per SHA-256 gepinnt | Sicherheitsfix für LDAP-/RADIUS-Auth-Plugin in 0.2.0 ([Advisory Watch](https://buttondown.com/openbao-advisory-watch/archive/openbao-security-fixes-in-272/)) | Plugin-Updates werden getrennt vom Server getestet |
| Apache Guacamole (guacd + Webapp) | Browser-RDP/-SSH, Recording | 1.6.0 | aktuelle Version laut [guacamole.apache.org](https://guacamole.apache.org/) | guacd wird selbst auf Debian 13 gebaut (OpenSSL 3.5, FreeRDP 3), siehe unten |
| Keycloak (optional gebündelt) | OIDC-IdP, LDAP-Föderation | 26.8.2 | 05.11.2026 ([Keycloak](https://www.keycloak.org/2026/11/keycloak-2682-released)) | 26.8.2 verlangt für die Admin-REST-API Tokens mit neuer Kennzeichnung ([Skycloak](https://skycloak.io/blog/whats-new-in-keycloak-26-8/)) – Beispiel für Breaking Change im Patch |
| PostgreSQL | Datenbank für Core, Guacamole, Keycloak, OpenBao-Storage | 18.7 | 12.11.2026 ([PostgreSQL](https://www.postgresql.org/about/news/postgresql-187-1712-1616-1520-and-1425-released-3442/)) | PostgreSQL 19 ist seit 19.11.2026 GA ([PostgreSQL 19](https://postgresql.org/about/news/postgresql-19-released-3449)) und läuft zunächst nur in der Testmatrix |
| nginx | Edge: mTLS für Browser, Guacamole-Frontend | 1.30.9 (stable) | 09.12.2026 ([nginx news](https://sea.eastasia.cloudapp.azure.com/news.html)) | Seit 1.30 spricht `proxy` standardmäßig HTTP/1.1 mit Keep-Alive zum Backend ([heise](https://heise.de/-11259137)) |
| OpenSSL (in eigenen Images) | TLS für nginx, guacd, FreeRDP | 3.5.8 (LTS bis 08.04.2030) | 25.08.2026 ([OpenSSL 3.5](https://www.openssl-library.org/news/openssl-3.5-notes/)) | X25519MLKEM768 als Default-Keyshare |
| Go-Toolchain | eigene Komponenten | 1.27.x | Go 1.27 erschienen am 19.08.2026 ([Go-Blog](https://go.googlesource.com/website/+/refs/heads/master/_content/blog/go1.27.md)) | ML-DSA in x509/TLS; Go 1.26 aktivierte zusätzlich SecP256r1/SecP384r1-MLKEM per Default ([defaults.go](https://tip.golang.org/src/crypto/tls/defaults.go)) |
| K3s | Referenz-Kubernetes | v1.36.7+k3s1 | aktuelle Linien v1.37.3, v1.36.7, v1.35.11 ([newreleases](https://newreleases.io/project/github/k3s-io/k3s/release/v1.35.11%2Bk3s1)) | Flux 2.10 unterstützt Kubernetes 1.35–1.37 |
| Flux | GitOps (optional) | 2.10.0 | 26.10.2026 ([Flux-Blog](https://v2-9.docs.fluxcd.io/blog/)) | Kompatibilität laut Release: 1.35 ≥ 1.35.2, 1.36 ≥ 1.36.1, 1.37 ([Release Notes](https://gitlab.com/sylva-projects/sylva-core/-/merge_requests/9965)) |
| OpenBao Helm-Chart | Kubernetes-Deployment OpenBao | Version laut Chart-Repo, OCI unter `ghcr.io/openbao/charts/openbao` | [openbao-helm](https://openbao.github.io/openbao-helm) | Chart gilt als „under significant development“, `--dry-run` vor jedem Upgrade ([Doku](https://openbao.org/docs/platform/k8s/helm/)) |

### Voraussetzungen auf Zielsystemen

| Zielsystem | Mindeststand | Grund |
| --- | --- | --- |
| Linux | OpenSSH ≥ 10.0 (z. B. RHEL 10, Debian 13) | mlkem768x25519-sha256 als Default ([OpenSSH](https://www.openssh.com/txt/release-10.0)) |
| Linux (Minimum mit Warnung) | OpenSSH ≥ 9.9 | ML-KEM verfügbar, aber nicht Default |
| Windows | Windows Server 2025 mit Update KB5099536 oder neuer | Schannel-ML-KEM ([Microsoft FAQ](https://techcommunity.microsoft.com/blog/post-quantum-crypto-tech-blog/windows-tls-1-3-and-post-quantum-crypto-faq/4556389)); ältere Windows-Versionen nur ohne PQC-Garantie |
| Datenbanken | PostgreSQL und MySQL mit TLS 1.3 | Gateway → DB-Strecke; PQC nur, wenn die DB gegen OpenSSL ≥ 3.5 gebaut ist (MariaDB/MySQL-Beispiele: [MariaDB](https://mariadb.com/docs/server/security/encryption/data-in-transit-encryption/post-quantum-cryptography-in-mariadb-tls)) |
| Kubernetes-Ziele | API-Server erreichbar für das Gateway bzw. den Cluster-Agent | Kubernetes-API-Server-TLS ist Go-basiert; PQC-Status hängt von der Go-Version der Kubernetes-Distribution ab |

### Eigene Images

Alle eigenen Images (Core, Gateway, Agent, UI-Server, guacd, nginx-Edge) basieren auf Debian 13, das OpenSSL 3.5 mitbringt ([Gixy-Tabelle](https://gixy.getpagespeed.com/checks/ssl-ecdh-curve/)). guacd wird aus dem Guacamole-1.6.0-Quellpaket gebaut, weil nur so OpenSSL-Version und FreeRDP-Version garantiert sind; die offizielle Build-Doku nennt FreeRDP ≥ 2.0, die Release Notes 1.6.0 ergänzen FreeRDP-3-Unterstützung ([Build-Doku](https://guacamole.apache.org/doc/gug/guacamole-native.html), [1.6.0](https://guacamole.apache.org/releases/1.6.0/)). Welche FreeRDP-Version Debian 13 paketiert, ist vor M1 zu prüfen; notfalls wird FreeRDP 3 ebenfalls aus dem Quellcode gebaut. Die Guacamole-Webapp kann das offizielle Image `guacamole/guacamole` nutzen, weil sie hinter nginx liegt und kein TLS selbst terminiert ([Docker-Doku](https://guacamole.apache.org/doc/gug/guacamole-docker.html)).

## Bring your own: PKI, IdP und LDAP/AD-Schema

Jede der drei Integrationen hat einen „gebündelten“ Modus für Neuinstallationen und einen oder mehrere „BYO“-Modi für vorhandene Infrastruktur; der Setup-Assistent fragt den Modus ab und schreibt ihn in die PQPAM-Konfiguration (Schema unten, Eigenentwurf).

### PKI

| Modus | Ablauf | OpenBao-Mechanik (belegt) | PQC-Folge |
| --- | --- | --- | --- |
| `managed` | OpenBao erzeugt zwei Roots: ECDSA P-384 (browser-tauglich) und ML-DSA-65 (intern) | `root/generate/internal`, `key_type=ec`/`mldsa` | Intern vollständig PQC |
| `byo-intermediate` | OpenBao erzeugt Intermediate-CSR, Kunden-CA signiert, Zertifikat wird zurückgespielt | `intermediate/generate/:type`, dann `intermediate/set-signed` mit `certificate` | PQC nur, wenn die Kunden-CA ML-DSA signiert; sonst bleibt die interne ML-DSA-Kette OpenBao-verwaltet |
| `byo-import` | Vorhandene Issuer inkl. Schlüssel werden importiert | `issuers/import/bundle` oder `config/ca` | wie Quell-CA |
| `hsm` | Root-/Issuer-Schlüssel bleiben im HSM | Typ `kms` + External Keys, Plugin `kms-pkcs11` | ML-DSA nur, wenn das HSM es unterstützt (vor Projekt zu prüfen) |

Belege: [PKI-API 2.7](https://openbao.org/docs/api/secret/pki/), [Release Notes 2.7](https://openbao.org/community/release-notes/2-7-0/). AD CS auf Windows Server 2025 kann seit Mai 2026 ML-DSA-CA-Hierarchien aufbauen und ML-DSA-Zertifikate ausstellen ([Encryption Consulting](https://www.encryptionconsulting.com/windows-and-pqc/)); damit ist auch eine kundeneigene PQC-Root über `byo-intermediate` möglich. Browser-seitige Zertifikate (Edge-Server, Benutzer-Client-Zertifikate) bleiben in jedem Modus klassisch, weil Browser keine ML-DSA-X.509-Zertifikate prüfen.

Zusätzlich kann der Kunde das öffentliche Edge-Zertifikat (z. B. von einer öffentlichen CA) als Datei oder Kubernetes-Secret mitbringen; dann stellt PQPAM nur noch interne Zertifikate aus.

### Identitätsanbieter (IdP)

| Modus | Beschreibung | Belegte Mechanik |
| --- | --- | --- |
| `bundled-keycloak` | PQPAM startet Keycloak 26.8.2 und importiert Realm „pqpam“ beim Start | `kc.sh start --import-realm` liest `.json` aus `/opt/keycloak/data/import`; Platzhalter `${VAR}` aus Umgebungsvariablen; existiert der Realm, wird der Import übersprungen ([Keycloak Import](https://www.keycloak.org/server/importExport)) |
| `byo-keycloak` | Kunde hat Keycloak; PQPAM liefert Client-Definitionen und Mapper als JSON/Terraform-Vorlage, Kunde importiert | Gleiches Realm-JSON-Format; nur Clients statt ganzem Realm, weil vorhandene Realms nicht überschrieben werden |
| `byo-oidc` | Beliebiger OIDC-Anbieter (z. B. Entra ID) | Discovery-URL, Client-ID/Secret, Gruppen-Claim; fehlt der Gruppen-Claim, löst PQPAM Gruppen per LDAP auf |

OpenBao selbst wird nur für den Administrator-Notfallzugang direkt an den IdP angebunden: `bao auth enable oidc`, `auth/oidc/config` mit `oidc_discovery_url`, `oidc_client_id`, `oidc_client_secret`, `default_role`; Rolle mit `user_claim`, `groups_claim`, `allowed_redirect_uris`, `oidc_scopes` ([JWT/OIDC-Auth 2.7](https://openbao.org/docs/auth/jwt/)). Erforderliche Redirect-URIs beim IdP: `https://<bao>/ui/vault/auth/oidc/oidc/callback` und für die CLI `http://localhost:8250/oidc/callback`; sie müssen exakt übereinstimmen.

Der PQPAM-Core ist der einzige reguläre OIDC-Client für Benutzer. Optional verlangt die Edge zusätzlich ein Client-Zertifikat (mTLS) als Geräte- oder Smartcard-Faktor.

### LDAP/AD-Schema

PQPAM schreibt kein Schema vor, sondern bildet das vorhandene über ein Mapping ab. Voreinstellungen gibt es für Active Directory und OpenLDAP; jedes Feld ist überschreibbar.

| Feld | AD-Voreinstellung | OpenLDAP-Voreinstellung | Nutzer |
| --- | --- | --- | --- |
| `userBaseDN` | vom Kunden | vom Kunden | Core, Keycloak-Föderation |
| `userObjectFilter` | `(&(objectClass=user)(objectCategory=person))` | `(objectClass=inetOrgPerson)` | Core |
| `usernameAttribute` | `sAMAccountName` | `uid` | Core, Zertifikats-CN |
| `upnAttribute` | `userPrincipalName` | – | Abgleich mit OIDC-Claim |
| `groupBaseDN` | vom Kunden | vom Kunden | Core |
| `groupObjectFilter` | `(objectClass=group)` | `(objectClass=groupOfNames)` | Core |
| `groupMembershipAttribute` | `member` | `member` (oder `memberUid` bei `posixGroup`) | Core |
| `membershipValueType` | `dn` | `dn` bzw. `uid` | Core |
| `nestedGroups` | `true` (Matching-Rule-in-Chain) | `false` | Core |
| `secretsSchema` | `ad` | `openldap` | OpenBao LDAP-Secrets (`schema` kennt `openldap`, `ad`, `racf`) |

Belege für `schema`-Werte: [OpenBao LDAP-Secrets](https://openbao.org/docs/secrets/ldap/) und [HashiCorp-Vorlage](https://developer.hashicorp.com/vault/docs/secrets/ldap). Die Filter- und Attributnamen sind übliche AD/OpenLDAP-Bezeichner; der Assistent testet jedes Mapping live (Bind, Benutzersuche, Gruppensuche für einen Testbenutzer), bevor es gespeichert wird.

### Konfigurationsausschnitt (PQPAM-Schema, Eigenentwurf)

```yaml
apiVersion: pqpam.io/v1
kind: PlatformConfig
spec:
  pki:
    mode: byo-intermediate            # managed | byo-intermediate | byo-import | hsm
    userChain: { keyType: ec, keyBits: 384 }
    serviceChain: { keyType: mldsa, keyBits: 65 }
    revocation: { crlExpiry: 24h, deltaCRL: true }
  identity:
    idp:
      mode: byo-oidc                  # bundled-keycloak | byo-keycloak | byo-oidc
      discoveryURL: https://login.example.net/realms/corp
      clientID: pqpam
      clientSecretRef: openbao://kv/pqpam/idp#clientSecret
      groupsClaim: groups
    mtls: { required: true, trustBundleRef: pki://user-chain }
    ldap:
      preset: activeDirectory         # activeDirectory | openLDAP | custom
      url: ldaps://dc01.corp.example.net
      bindDN: CN=svc-pqpam,OU=Service,DC=corp,DC=example,DC=net
      bindPasswordRef: openbao://ldap/static-cred/svc-pqpam
      userBaseDN: OU=Admins,DC=corp,DC=example,DC=net
      groupBaseDN: OU=PAM-Groups,DC=corp,DC=example,DC=net
      overrides: {}                   # beliebige Felder aus der Mapping-Tabelle
```

Secrets stehen nie im Klartext in der Konfiguration, sondern als Referenz auf OpenBao; dadurch kann die Konfiguration unverändert in Git liegen (GitOps).

## Eigene Komponenten: Dienste, Datenmodell und Schnittstellen

PQPAM besteht aus sieben eigenen Go-Binärdateien und einer React-Anwendung; alle Dienste sind zustandslos bis auf PostgreSQL und OpenBao und kommunizieren intern ausschließlich über mTLS mit ML-DSA-Zertifikaten und hybridem ML-KEM.

### Dienste

| Dienst | Aufgabe | Schnittstellen | Zustand |
| --- | --- | --- | --- |
| `pqpam-core` | Control Plane: Benutzer, Gruppen-Mapping, Ressourcen, Richtlinien, Access Requests, Sitzungs-Broker, Credential-Orchestrierung, Audit, Konfiguration | REST/JSON (OpenAPI 3.1) für UI, CLI, Automatisierung; gRPC intern | PostgreSQL |
| `pqpam-ui` | Self-Service-Portal, Admin-Konsole, Setup-Assistent (statische React-App, vom Core ausgeliefert) | ruft Core-REST | keiner |
| `pqpam-gateway` | Protokoll-Proxy für native Clients: SSH, PostgreSQL, MySQL, Kubernetes-API; Aufzeichnung; Live-Fan-out | TLS-/SSH-Listener; gRPC zum Core | keiner (Aufnahmen → Recorder) |
| `pqpam-sshrelay` | Läuft im selben Pod/Host wie guacd; nimmt guacd-SSH (libssh2, klassisch, nur localhost) an und baut zum Ziel PQC-SSH auf | SSH auf 127.0.0.1; gRPC zum Core | keiner |
| `pqpam-recorder` | Nimmt Aufnahmen von Gateway und guacd entgegen, hasht, signiert per OpenBao Transit (ML-DSA-65), legt sie in Objekt-/Dateispeicher | gRPC, Dateisystem/S3 | Speicher |
| `pqpam-agent` | Optional auf Zielsystemen/Standorten: ausgehender Reverse-Tunnel zum Gateway, sshd-Konfiguration, lokale Konten-Rotation, Inventar | ausgehendes mTLS (TCP 443) | lokal minimal |
| `pqpam-kube-agent` | Optional im Ziel-Cluster: Reverse-Tunnel zum API-Server, Service-Account für die OpenBao-Kubernetes-Engine | ausgehendes mTLS | keiner |
| `pqpamctl` | CLI für Benutzer (login, ssh, db connect, kube login) und Admins (config apply/diff/export) | REST | lokaler Zertifikats-Cache |

### TLS-Grundkonfiguration aller Go-Dienste

```go
// Gemeinsames Paket internal/pqtls (Go 1.27)
cfg := &tls.Config{
    MinVersion:       tls.VersionTLS13,
    CurvePreferences: []tls.CurveID{tls.X25519MLKEM768, tls.SecP384r1MLKEM1024},
    ClientAuth:       tls.RequireAndVerifyClientCert, // intern immer mTLS
    // Zertifikate: ML-DSA-65 aus pki-pq-svc, Rotation alle 30 Tage durch den Core
}
// Nach dem Handshake prüfen und andernfalls die Verbindung verwerfen:
// state.CurveID muss eine PQ-Gruppe sein (Testbarkeit: siehe PQC-Konformitätstests)
```

Grundlage: X25519MLKEM768 und SecP256r1MLKEM768/SecP384r1MLKEM1024 sind Go-Defaults ([defaults.go](https://go.googlesource.com/go/+/afcf04cb6401b439ce9bdcd18448c512f5bfda77/src/crypto/tls/defaults.go)); `isPQKeyExchange` kennt X25519MLKEM768, SecP256r1MLKEM768, SecP384r1MLKEM1024 ([common.go](https://go.googlesource.com/go/+/HEAD/src/crypto/tls/common.go)); ML-DSA in TLS 1.3 mit den Signaturschemata MLDSA44/65/87 ab Go 1.27 ([Release Notes](https://go.googlesource.com/website/+show/refs/heads/master/_content/doc/go1.27.md)). Die exakten Bezeichner `tls.X25519MLKEM768` und `tls.SecP384r1MLKEM1024` stehen in der Go-Quelle; die Eigenschaft `ConnectionState.CurveID` ist vor M1 gegen die Go-1.27-API-Doku zu prüfen. Für SSH setzen Gateway und Relay `KeyExchanges` explizit auf `mlkem768x25519-sha256` mit klassischem Fallback, weil die Doku zum Default-Verhalten von x/crypto/ssh widersprüchlich ist ([x/crypto common.go](https://go.googlesource.com/crypto/+/626e40fc986f72b464ecb2063e02e7923bf3025d/ssh/common.go), [GitLab-Issue](https://gitlab.com/gitlab-org/gitlab/-/issues/568265)).

### Datenmodell (Kern, PostgreSQL)

| Entität | Wichtige Felder | Beziehungen |
| --- | --- | --- |
| `User` | id, externalSubject (OIDC `sub`), username, upn, displayName, status | Mitglied in `Group` (synchronisiert) |
| `Group` | id, externalID (DN oder Claim-Wert), source (oidc/ldap) | → `RoleBinding` |
| `Role` | id, name, Rechte (Liste von `Permission`), maxSessionTTL, requiresRequest, recordingMode | ← `RoleBinding` |
| `RoleBinding` | group → role, optional zeitlich begrenzt |  |
| `Resource` | id, kind (`ssh`, `rdp`, `postgres`, `mysql`, `kubernetes`, `account`), address, siteID, labels (Key/Value), hostKey/fingerprint, status | gehört zu `Site`; hat `Login` |
| `Login` | resourceID, principal (Linux-User, DB-Rolle, K8s-Gruppe, AD-Konto-Bibliothek), credentialSource (`ssh-cert`, `bao-ldap-library`, `bao-database-role`, `bao-kubernetes-role`, `rotated-static`) | → `CredentialAccount` |
| `Permission` | Selektor auf Ressourcen-Labels + erlaubte Logins + Aktionen (`connect`, `join`, `view-recording`, `approve`) |  |
| `AccessRequest` | requester, angefragte Rolle/Ressourcen, Begründung, Ticket-ID, Dauer, Status, Genehmigungen | → `Approval` |
| `Session` | id, user, resource, login, protocol, start/end, gatewayNode, recordingID, Status | → `Recording`, `AuditEvent` |
| `Recording` | id, format (guac, asciicast, pg-wire-log, k8s-exec), sha256, Signatur, Speicherort, Aufbewahrung |  |
| `CredentialAccount` | Zielsystem, Kontoname, Rotationsrichtlinie, letzter Rotationsstatus, OpenBao-Pfad |  |
| `Agent` | id, Typ, siteID, Version, Zertifikats-Seriennummer, lastSeen |  |
| `Site` | Netzbereich/Standort, Erreichbarkeit (direkt oder Agent-Tunnel) |  |
| `AuditEvent` | Zeit, Akteur, Aktion, Objekt, Ergebnis, Hash-Kette (vorheriger Hash) |  |
| `ConfigRevision` | Version, Autor, Diff, Quelle (UI, API, Git) |  |

Audit-Ereignisse sind per Hash-Kette verkettet; jede Stunde wird der aktuelle Kettenkopf per OpenBao Transit (ML-DSA) signiert, damit nachträgliche Manipulation erkennbar ist.

### Schnittstellen

- **Öffentliche REST-API** (`/api/v1`), versioniert, OpenAPI-Spezifikation ist Teil des Releases; UI und CLI nutzen ausschließlich diese API. Breaking Changes nur mit neuer Hauptversion `/api/v2`.
- **Interne gRPC-API** zwischen Core, Gateway, Relay, Recorder und Agents; Protobuf-Definitionen versioniert, Rückwärtskompatibilität über eine Minor-Version (Agents dürfen eine Version älter sein).
- **Adapter zu Fremdkomponenten** als eigene Go-Pakete mit Vertragstests: `adapters/openbao`, `adapters/guacamole` (JSON-Auth + REST), `adapters/keycloak`, `adapters/ldap`. Jeder Adapter deklariert die unterstützten Versionsbereiche der Fremdkomponente; der Core prüft beim Start die tatsächlichen Versionen und verweigert unbekannte Major-Versionen.

## Zugriffsprotokolle: SSH, RDP, Datenbanken, Kubernetes

Jede Verbindung läuft über genau einen von zwei Wegen – Browser (Guacamole) oder nativer Client (Gateway) – und erhält pro Sitzung frische Zugangsdaten, die der Benutzer nie sieht.

### Übersicht

| Protokoll | Browser-Weg | Nativer Weg | Zugangsdaten zum Ziel | Aufzeichnung |
| --- | --- | --- | --- | --- |
| SSH | Guacamole → guacd → `pqpam-sshrelay` → Ziel | OpenSSH-Client → Gateway → Ziel | SSH-Zertifikat aus OpenBao, 5–30 min, pro Sitzung neues Schlüsselpaar | Guacamole-Grafik + Typescript bzw. Gateway-Asciicast |
| RDP | Guacamole → guacd (FreeRDP 3) → Windows | – (V2) | AD-Konto aus OpenBao-LDAP-Bibliothek (Check-out), Rotation beim Check-in; lokales Konto per Agent-Rotation | Guacamole-Grafik inkl. Tastatur |
| PostgreSQL | – | psql/IDE → `pqpamctl`-Lokalproxy → Gateway → DB | Dynamischer DB-Benutzer aus OpenBao-Database-Engine | Wire-Protokoll-Log (Statements, Zeit, Ergebnisgröße) |
| MySQL | – | mysql/IDE → Lokalproxy → Gateway → DB | Dynamischer DB-Benutzer aus OpenBao | Wire-Protokoll-Log |
| Kubernetes | optional Guacamole-Protokoll `kubernetes` (Pod-Terminal) | kubectl → Gateway (API-Proxy) → API-Server | Service-Account-Token aus OpenBao-Kubernetes-Engine | API-Audit + Aufzeichnung von exec/attach |

### SSH im Detail

**Browser-Weg (schließt die libssh2-Lücke):**

1. Core erstellt ein Sitzungsticket und erzeugt im Relay-Kontext ein frisches Ed25519-Schlüsselpaar; OpenBao signiert den öffentlichen Schlüssel (`ssh-client-signer/sign/<rolle>`, `valid_principals` = Ziel-Login, TTL ≤ 30 min).
2. Core übergibt Guacamole per JSON-Auth eine Verbindung mit `hostname=127.0.0.1`, `port=<Relay-Port>`, `username=<Ticket-ID>`, `password=<Einmalgeheimnis>` und den Recording-Parametern.
3. guacd verbindet sich per libssh2 (klassischer Schlüsselaustausch, aber nur über localhost bzw. innerhalb desselben Pods) mit dem Relay.
4. Das Relay löst das Ticket beim Core ein, verbindet sich mit `mlkem768x25519-sha256` zum Ziel und prüft den Hostschlüssel gegen die Host-CA bzw. den hinterlegten Fingerprint.

Damit verlässt keine klassisch geschützte SSH-Verbindung den Host. Guacamole unterstützt SSH-Zertifikate seit 1.6.0 und den Parameter `public-key` ([Release 1.6.0](https://guacamole.apache.org/releases/1.6.0/), [Configuring Guacamole](https://guacamole.apache.org/doc/gug/configuring-guacamole.html)); im Relay-Modell braucht guacd sie aber nicht, weil das Relay die Zielanmeldung übernimmt.

**Nativer Weg:** `pqpamctl login` holt nach OIDC-Anmeldung ein Benutzer-SSH-Zertifikat (TTL = Rollenmaximum, z. B. 8 h) von der PQPAM-Benutzer-SSH-CA. Der OpenSSH-Client (≥ 10.0) verbindet sich mit dem Gateway-SSH-Listener (`mlkem768x25519-sha256`). Das Gateway terminiert, zeichnet auf und baut wie das Relay eine zweite SSH-Verbindung mit Sitzungszertifikat zum Ziel. `~/.ssh/config` wird von `pqpamctl` mit einem `ProxyJump`- bzw. `Match`-Block ergänzt.

### RDP im Detail

1. Core prüft Berechtigung (ggf. genehmigter Access Request) und checkt ein Konto aus der passenden Bibliothek aus: `bao write -f ldap/library/<set>/check-out ttl=<Sitzungsdauer>` ([LDAP-Secrets](https://openbao.org/docs/secrets/ldap/)).
2. Core übergibt Guacamole per JSON-Auth `username`, `password`, `domain`, `security=nla`, `cert-fingerprints` und Recording-Parameter; `expires` liegt wenige Minuten in der Zukunft ([JSON-Auth](https://guacamole.apache.org/doc/gug/json-auth.html)).
3. Bei Sitzungsende (Guacamole-Historie bzw. Verbindungsende) checkt der Core das Konto wieder ein; OpenBao rotiert dabei das Passwort.
4. Für lokale Windows-Konten (nicht domänengebunden) rotiert der Windows-Agent das Passwort vor und nach der Sitzung; das Passwort liegt nur in OpenBao.

PQC: Schannel-ML-KEM-Gruppen müssen auf dem Ziel aktiviert sein (Onboarding-Skript); ob FreeRDP 3 in guacd eine hybride Gruppe aushandelt, wird im PQC-Konformitätstest gemessen. Fällt der Test negativ aus, wird die Strecke im Statusbericht als „klassisch“ geführt und kann über einen Standort-Agent-Tunnel (PQC-TLS) geführt werden.

### Datenbanken im Detail

1. `pqpamctl db connect prod-pg` startet einen lokalen Listener auf 127.0.0.1, sodass `psql` oder eine IDE ohne Zertifikatskonfiguration funktioniert; die Strecke Lokalproxy → Gateway ist mTLS mit hybridem ML-KEM (Go).
2. Das Gateway fordert bei OpenBao dynamische Zugangsdaten an (`database/creds/<rolle>`); PostgreSQL und MySQL sind eingebaute Plugins ([Plugin-Policy](https://openbao.org/community/policies/plugins/), [PostgreSQL-Plugin](https://openbao.org/docs/secrets/databases/postgresql/)).
3. Das Gateway spricht das Wire-Protokoll beider Seiten: PostgreSQL über `pgproto3` (Frontend/Backend aus pgx v5, ausdrücklich für Proxies gedacht, [pgproto3](https://pkg.go.dev/github.com/jackc/pgx/v5@v5.3.1/pgproto3)), MySQL über das `server`-Paket von go-mysql (für MySQL-kompatible Server und Proxies, [go-mysql](https://docsearch.algolia.com/mcp/docs/repo/go-mysql-org/go-mysql)).
4. Aufgezeichnet werden Statement-Text, Parameteranzahl, Zeitstempel, Dauer, Fehlercodes und Zeilenzahlen, nicht die Ergebnisdaten (Datenschutz; konfigurierbar).
5. Bei Sitzungsende widerruft der Core die Lease; OpenBao löscht den dynamischen Benutzer.

Nicht in V1: MSSQL (TDS), Oracle.

### Kubernetes im Detail

1. `pqpamctl kube login <cluster>` schreibt eine kubeconfig mit Exec-Credential-Plugin, das kurzlebige Client-Zertifikate vom Core holt.
2. Das Gateway arbeitet als Kubernetes-API-Reverse-Proxy: Es prüft Benutzer und Rolle, protokolliert jede Anfrage und leitet sie mit einem Service-Account-Token an den API-Server weiter, den OpenBao pro Sitzung erzeugt. Die Kubernetes-Engine erzeugt Tokens mit konfigurierbarer TTL und löscht angelegte Objekte bei Lease-Ende ([Kubernetes-Engine](https://openbao.org/docs/secrets/kubernetes/)).
3. `exec`, `attach` und `port-forward` werden als Stream mitgeschnitten (asciicast-ähnliches Format) und sind live beobachtbar.
4. Liegt der Cluster nicht im Netz des Gateways, öffnet `pqpam-kube-agent` einen ausgehenden Tunnel.

Der OpenBao-Doku-Hinweis, mit der Kubernetes-Engine erzeugte Tokens nicht für die Kubernetes-Auth-Methode von OpenBao zu verwenden, wird eingehalten: Die Tokens dienen ausschließlich dem Zugriff auf den Ziel-Cluster.

## Access Requests mit Genehmigung

Rollen mit `requiresRequest=true` geben erst nach genehmigtem Antrag Zugriff; der Core ist der einzige Ort, der Zugangsdaten freigibt, und er tut das nur für Sitzungen innerhalb eines gültigen Genehmigungsfensters.

### Zustände

| Zustand | Bedeutung | Übergang |
| --- | --- | --- |
| `pending` | Antrag gestellt (Rolle oder einzelne Ressourcen, Dauer, Begründung, optional Ticket-ID) | → `approved`, `denied`, `expired`, `withdrawn` |
| `approved` | Genug Genehmigungen; Zugriffsfenster beginnt (sofort oder zum Wunschzeitpunkt) | → `active` beim ersten Verbindungsaufbau, → `expired` |
| `active` | Mindestens eine Sitzung läuft im Fenster | → `completed`, `revoked` |
| `denied` / `withdrawn` / `expired` / `revoked` / `completed` | Endzustände; alle offenen Leases und Check-outs werden zurückgegeben | – |

### Genehmigungsrichtlinie (pro Rolle)

- `approvers`: Liste von Gruppen; `minApprovals` (n von m); Selbstgenehmigung immer ausgeschlossen.
- `maxDuration` (z. B. 4 h), `allowedTimeWindows` (z. B. Werktags 07–20 Uhr), `requireTicket` mit Regex für die Ticket-ID.
- `autoApprove`-Regeln für eng gefasste Fälle (z. B. Bereitschaftsgruppe außerhalb der Geschäftszeit), immer mit Benachrichtigung.
- `breakGlass`: Sofortzugriff ohne Genehmigung, löst Alarm an alle Genehmigenden und den SIEM-Export aus und verlangt nachträgliche Begründung.
- Widerruf jederzeit durch Genehmigende oder Auditoren: laufende Sitzungen werden beendet, Leases widerrufen, Konten eingecheckt.

### Benachrichtigung und Entscheidung

- Kanäle: UI-Inbox, E-Mail (SMTP), generische Webhooks mit Vorlagen für Mattermost, Slack und Microsoft Teams. Genehmigen per Link führt immer in die UI mit erneuter Anmeldung (keine Ein-Klick-Genehmigung per Mail).
- Erinnerung nach konfigurierbarer Zeit, Eskalation an Vertretungsgruppe.

### Zweite Durchsetzungsebene in OpenBao (optional)

OpenBao 2.7 führte „Control Groups“ ein: einen ACL-Policy-Abschnitt `control_group`, der festlegt, wann eine zweite Partei eine Anfrage auf einen Pfad genehmigen muss ([Release Notes 2.7](https://openbao.org/community/release-notes/2-7-0/)). Damit kann zusätzlich verhindert werden, dass ein kompromittierter Core allein Zugangsdaten für Hochrisiko-Rollen ausstellt. Ablauf, Faktoren und Genehmigungs-Endpunkte sind in den abgerufenen Quellen nicht beschrieben; vor einer Umsetzung ist die Control-Groups-Doku zu prüfen. V1 setzt deshalb auf die Durchsetzung im Core und plant Control Groups als Option für „Kronjuwelen“-Rollen in M6 ein.

### Audit

Jeder Zustandswechsel, jede Genehmigung (mit Begründung) und jede ausgestellte Zugangsberechtigung wird als `AuditEvent` gespeichert und mit der Sitzung und ihrer Aufzeichnung verknüpft, sodass ein Auditor von der Aufnahme zurück zum Antrag und zur Genehmigung navigieren kann.

## Live-Überwachung, Session-Join und Beenden von Sitzungen

Auditoren und berechtigte Kollegen sehen jede laufende Sitzung in der UI, können ihr lesend beitreten und sie beenden; für Hochrisiko-Rollen kann eine moderierte Sitzung erzwungen werden, die erst mit anwesendem Beobachter startet.

| Funktion | Browser-Sitzungen (Guacamole) | Native Sitzungen (Gateway) |
| --- | --- | --- |
| Liste aktiver Sitzungen | Core führt eigene Sitzungstabelle; Abgleich mit Guacamoles aktiven Verbindungen | Gateway meldet Start/Ende per gRPC |
| Lesend beitreten | JSON-Auth-Verbindung mit `join` statt `protocol` (Ziel = `id` der laufenden Verbindung), Sharing-Profil mit `read-only` | Gateway verteilt den Datenstrom an Beobachter (WebSocket zur UI); Eingaben von Beobachtern werden verworfen |
| Beenden | Guacamole-„Active Sessions“ kann Sitzungen beenden; per API über den aktiven-Verbindungen-Endpunkt | Gateway schließt beide Verbindungen sofort |
| Moderierte Sitzung | Verbindung wird erst nach Beitritt eines Beobachters an den Benutzer ausgegeben | Gateway hält die Zielverbindung, bis ein Moderator beigetreten ist; Abbruch, wenn der Moderator geht (konfigurierbar) |
| Live-Hinweise | Tastatur-Ereignisse im Recording (Guacamole 1.6.0) | Befehlszeilen-Erkennung im SSH-Strom, SQL-Statements, kubectl-Verben |

Belege: `join` mit Ziel-`id` in der [JSON-Auth-Doku](https://guacamole.apache.org/doc/gug/json-auth.html); Beenden aktiver Sitzungen in der [Administrations-Doku](https://guacamole.apache.org/doc/gug/administration.html); Sharing-Profile und `ActiveConnection` mit Sharing-Profil-Bezug in der [Guacamole-ext-API](https://guacamole.apache.org/doc/guacamole-ext/org/apache/guacamole/net/auth/ActiveConnection.html). Der REST-Endpunkt zum Beenden aktiver Verbindungen ist nicht offiziell dokumentiert; es existiert nur eine inoffizielle OpenAPI-Beschreibung ([apis.io](https://apis.io/apis/apache-guacamole/apache-guacamole-connections-api/)). Der Guacamole-Adapter kapselt diesen Endpunkt deshalb und wird bei jedem Guacamole-Update durch einen Vertragstest geprüft. Ob ein `read-only`-Parameter im Sharing-Profil per JSON-Auth gesetzt werden kann, ist vor M5 zu verifizieren.

### Regeln

- Beitreten dürfen nur Rollen mit Recht `join`; der beobachtete Benutzer sieht einen Hinweis „Sitzung wird beobachtet“ (Banner im Terminal bzw. Overlay).
- Jeder Beitritt und jede Beendigung ist ein Audit-Ereignis mit Begründungspflicht für das Beenden.
- Automatische Beendigung bei: Ablauf des Genehmigungsfensters, Widerruf des Antrags, Deaktivierung des Benutzers im IdP (Abgleich alle 60 s), Verletzung einer Befehlsregel (optional, nur Gateway).

## Credential-Rotation für Fremdsysteme

Wo OpenBao eine passende Engine hat, rotiert OpenBao; für alle anderen Systeme führt der Core ein Rotator-Framework mit Plug-ins aus, das Passwörter erzeugt, setzt, verifiziert und erst nach erfolgreicher Prüfung in OpenBao festschreibt.

### Zuordnung Zielsystem → Mechanismus

| Zielsystem | Mechanismus | Auslöser | Beleg/Status |
| --- | --- | --- | --- |
| AD-Konten (Admin-Pools) | OpenBao LDAP-Secrets, Bibliothek mit Check-out/Check-in | Check-in rotiert | Belegt ([LDAP-Secrets](https://openbao.org/docs/secrets/ldap/)) |
| AD-/LDAP-Dienstkonten | OpenBao LDAP-Secrets, statische Rolle mit `rotation_period` | Zeitplan | Belegt |
| PostgreSQL/MySQL-Konten | OpenBao Database-Engine: dynamische Benutzer; statische Rollen für bestehende Konten; Root-Credential-Rotation | Sitzung bzw. Zeitplan | Belegt für PostgreSQL (Root-Rotation, dynamische und statische Rollen, [PostgreSQL-Plugin](https://openbao.org/docs/secrets/databases/postgresql/)); MySQL eingebaut, Details vor M6 prüfen |
| Linux lokale Konten (root, Notfallkonten) | `pqpam-agent` setzt Passwort lokal, Secret in OpenBao KV v2 | Zeitplan, nach Break-Glass-Nutzung | Eigenentwicklung |
| Windows lokale Konten | Windows-Agent (Go-Dienst) setzt Passwort, Secret in OpenBao KV v2 | Zeitplan, vor/nach Sitzung | Eigenentwicklung; Windows LAPS als Alternative nicht geprüft |
| Netzwerkgeräte, Appliances | Rotator-Plug-in „SSH-Kommando“ mit herstellerspezifischer Vorlage, ausgeführt vom Gateway | Zeitplan, nach Sitzung | Eigenentwicklung; V1 liefert Framework + 2 Referenzvorlagen |
| Web-/API-Konten | Rotator-Plug-in „HTTP“ (REST-Aufruf-Vorlage) | Zeitplan | Eigenentwicklung |
| Kubernetes | Keine statischen Geheimnisse: Tokens pro Sitzung aus der Kubernetes-Engine | Sitzung | Belegt |

### Ablauf einer Rotation (Rotator-Framework)

1. Neues Geheimnis erzeugen (Zufallsgenerator des Betriebssystems, Länge und Zeichenklassen aus der Kontorichtlinie).
2. Neues Geheimnis als neue, noch nicht aktive Version in OpenBao KV v2 ablegen (Status `pending`).
3. Geheimnis auf dem Zielsystem setzen (Plug-in `Set`).
4. Mit dem neuen Geheimnis anmelden (Plug-in `Verify`).
5. Erfolg → Version in OpenBao als `current` markieren; Fehler → mit der vorherigen Version erneut anmelden, Zielsystem zurücksetzen (`Rollback`), Alarm.
6. Audit-Ereignis mit Ergebnis, aber ohne Geheimnis.

```go
// Plug-in-Schnittstelle (Eigenentwurf), Plug-ins laufen als eigener Prozess
type Rotator interface {
    Describe() Capabilities                                  // unterstützte Zielsysteme, Parameter-Schema
    Set(ctx context.Context, t Target, a Account, next Secret) error
    Verify(ctx context.Context, t Target, a Account, s Secret) error
    Rollback(ctx context.Context, t Target, a Account, prev Secret) error
}
```

### Drift-Erkennung

Ein täglicher Job prüft per `Verify`, ob das in OpenBao gespeicherte Geheimnis noch gilt. Weicht es ab (jemand hat das Passwort am Ziel geändert), wird sofort rotiert und ein Sicherheitsereignis erzeugt – das entspricht dem Verhalten klassischer PAM-Tresore.

### Was nie passiert

- Kein Mensch bekommt ein Geheimnis angezeigt; die UI hat keine „Passwort anzeigen“-Funktion. Ausnahme ist ausschließlich Break-Glass mit Vier-Augen-Freigabe, Alarm und sofortiger Rotation nach Nutzung.
- Geheimnisse erscheinen nicht in Logs, Recordings-Metadaten, Fehlermeldungen oder Audit-Ereignissen (Testfall in der Pipeline: Log-Scan auf Testgeheimnisse).

## Einfaches Onboarding von Zielsystemen

Jedes Zielsystem wird mit einem einzigen, in der UI erzeugten Befehl oder Formular angebunden; ein kurzlebiges Join-Token (Einmalnutzung, 1 h) bindet das System an genau eine Site, eine Label-Vorlage und eine Rolle.

### Linux

```bash
# In der UI unter „Ziel hinzufügen → Linux“ erzeugt; Paket ist signiert (deb/rpm)
sudo apt install ./pqpam-agent_<version>_amd64.deb      # oder dnf install ...
sudo pqpam-agent join --server https://pqpam.example.net \
     --token <join-token> --labels env=prod,team=db
```

Der Agent erledigt danach automatisch:

1. CA-Vertrauensanker abholen und Zertifikat für sich selbst beantragen (mTLS zum Core).
2. `/etc/ssh/trusted-user-ca-keys.pem` schreiben, Hostschlüssel von der Host-CA signieren lassen.
3. sshd-Konfiguration als Drop-in-Datei setzen und mit `sshd -t` prüfen, erst dann neu laden:
   - `TrustedUserCAKeys /etc/ssh/trusted-user-ca-keys.pem`
   - `AuthorizedPrincipalsFile /etc/ssh/auth_principals/%u`
   - `HostCertificate /etc/ssh/ssh_host_ed25519_key-cert.pub`
   - `RevokedKeys /etc/ssh/pqpam-revoked-keys` (Datei wird vom Agent aktuell und lesbar gehalten, weil eine unlesbare Datei jede Public-Key-Anmeldung sperrt)
4. Principals-Dateien für die in PQPAM definierten Logins anlegen, lokale Konten auf Wunsch anlegen.
5. OpenSSH-Version prüfen und melden; unter 10.0 Status „PQC eingeschränkt“.
6. Optional Reverse-Tunnel zum Gateway öffnen, wenn das Ziel nicht direkt erreichbar ist.

Direktiven und Verhalten laut [sshd\_config(5)](https://man.openbsd.org/sshd_config) und [OpenBao Signed SSH Certificates](https://openbao.org/docs/secrets/ssh/signed-ssh-certificates/). Agentloser Modus: Der Assistent erzeugt stattdessen ein Ansible-Playbook mit denselben Schritten.

### Windows

```powershell
# Signiertes Skript, in der UI mit Token vorbefüllt
.\Install-PqpamAgent.ps1 -Server https://pqpam.example.net -Token <join-token> -Labels env=prod
```

Das Skript installiert den Windows-Agent als Dienst und:

1. Prüft Version und Patchstand (Windows Server 2025, KB5099536 oder neuer).
2. Aktiviert die hybriden Schannel-Gruppen an erster Stelle: `Enable-TlsEccCurve 'x25519_mlkem768' -Position 0` und `Enable-TlsEccCurve 'secp384r1_mlkem1024' -Position 1`; meldet „Neustart erforderlich“ ([TLS-Gruppen](https://learn.microsoft.com/en-us/windows/win32/secauthn/tls-supported-groups-in-windows-11-24h2-and-later), [Enable-TlsEccCurve](https://learn.microsoft.com/en-us/powershell/module/tls/enable-tlsecccurve), [Manage TLS](https://learn.microsoft.com/en-us/windows-server/security/tls/manage-tls)). Dass die Cmdlets ML-KEM-Gruppennamen annehmen, ist nicht ausdrücklich dokumentiert; schlägt der Aufruf fehl, meldet das Skript den GPO-Weg.
3. Stellt RDP auf SSL/TLS-Sicherheitsschicht und NLA um, ermittelt den Zertifikats-Fingerprint des RDP-Listeners und meldet ihn an den Core (für `cert-fingerprints`).
4. Legt bei Bedarf lokale PAM-Konten an und übernimmt deren Rotation.

Für domänenweites Rollout erzeugt der Assistent alternativ ein GPO-Paket mit denselben Einstellungen (ECC Curve Order, RDP-Sicherheitsschicht) und einen Startskript-Eintrag für die Agent-Installation.

### Datenbanken

Formular in der UI: Typ, Adresse, TLS-Modus, Administrationskonto (wird einmalig eingegeben und sofort per Root-Rotation durch OpenBao ersetzt), gewünschte Rollen (z. B. `readonly`, `readwrite`, `ddl`) mit vorbelegten Erstellungs-Statements. Der Core legt `database/config/<name>` und `database/roles/<rolle>` in OpenBao an und testet eine dynamische Anmeldung, bevor die Ressource aktiv wird.

### Kubernetes

```bash
helm install pqpam-kube-agent oci://<registry>/charts/pqpam-kube-agent \
     --namespace pqpam-system --create-namespace \
     --set join.token=<join-token> --set join.server=https://pqpam.example.net
```

Der Agent legt den Service-Account mit den Rechten an, die die OpenBao-Kubernetes-Engine zum Erzeugen von Tokens (und optional Service-Accounts, Roles, RoleBindings) braucht ([Kubernetes-Engine](https://openbao.org/docs/secrets/kubernetes/)), und öffnet den Tunnel zum Gateway.

### Massen-Onboarding und Inventar

- CSV-/YAML-Import (Name, Adresse, Typ, Labels, Site).
- AD-Import von Computerobjekten aus einer OU mit Label-Regeln (z. B. OU → `env`).
- Label-Regeln erzeugen Ressourcen-Zuordnungen automatisch; neue Ziele erben so Rollen ohne manuelles Rechtemanagement.
- Status-Ansicht pro Ziel: Erreichbarkeit, Agent-Version, OpenSSH-/Windows-Stand, PQC-Status (grün/gelb/rot nach gemessenem Schlüsselaustausch).

## Konfigurations-UI und geführter Setup-Assistent

Die gesamte Konfiguration hat genau eine Quelle der Wahrheit – ein versioniertes, per JSON-Schema beschriebenes Konfigurationsmodell im Core; UI, CLI, API und Git sind nur verschiedene Wege, dieses Modell zu ändern, und jedes Feld trägt seine Dokumentation aus dem Schema mit.

### Setup-Assistent (Erstinstallation)

Der Assistent läuft zweistufig: Stufe A als Kommandozeile (`pqpamctl init`), weil vor der Installation noch kein Dienst läuft; Stufe B im Browser, sobald Core und OpenBao laufen.

| Schritt | Stufe | Inhalt | Prüfung vor dem Weiter |
| --- | --- | --- | --- |
| 1. Zielplattform | A | Compose (ein Knoten / mehrere Knoten mit Rollenverteilung), Kubernetes (Helm), Kubernetes + Flux | Docker-/Compose-Version bzw. `kubectl`-Zugriff vorhanden |
| 2. Knoten und Rollen | A | Pro Knoten: Rollen (edge, core, vault, access, data, idp), Hostnamen, IP | DNS-Auflösung, Ports frei |
| 3. PKI-Modus | A | managed / byo-intermediate / byo-import / hsm | Bei BYO: CSR-Export und Rückimport |
| 4. Datenbank | A | Gebündeltes PostgreSQL oder vorhandenes (BYO) | Verbindungstest, Version, TLS |
| 5. Ausgabe | A | Generiert Compose-Dateien + `.env` pro Knoten, Helm-Values oder ein Flux-Repository-Gerüst | Schema-Validierung, Trockenlauf (`docker compose config` bzw. `helm template`) |
| 6. Start und Unseal | A | Startet den Stack; OpenBao-Selbstinitialisierung legt Audit-Device, Policies und den ersten Admin-Zugang an | Health-Checks aller Dienste |
| 7. Identität | B | IdP-Modus, LDAP-Mapping, Test-Login | Live-Test mit Testbenutzer, Gruppenauflösung sichtbar |
| 8. Rollen-Grundgerüst | B | Vorlagen: Linux-Admin, Windows-T1-Admin, DB-Readonly, K8s-Viewer, Auditor, Genehmiger | Mindestens ein Auditor und ein Plattform-Admin aus verschiedenen Gruppen |
| 9. Erstes Ziel | B | Geführtes Onboarding eines Linux- oder Windows-Ziels | Erfolgreiche Testsitzung mit Aufzeichnung |
| 10. Abschluss | B | Zusammenfassung, PQC-Statusbericht, Export der Konfiguration (Git) | PQC-Konformitätstest grün oder Abweichungen bestätigt |

OpenBao unterstützt seit 2.4 deklarative Selbstinitialisierung über `initialize`-Blöcke in der Serverkonfiguration, die beim ersten Start einmalig ausgeführt und auditiert werden; seit 2.6 mit CEL, `text/template` und bedingtem `when` ([Self-Init-Doku](https://openbao.org/docs/configuration/self-init/), [OpenBao-Blog](https://openbao.org/blog/features-declarative-configuration/), [Changelog 2.6](https://raw.githubusercontent.com/openbao/openbao/v2.6.2/CHANGELOG.md)). Damit entfällt das manuelle Init/Unseal-Ritual im Assistenten; die genaue Syntax der `initialize`-Blöcke wird in M1 gegen die 2.7-Doku umgesetzt.

### Bereiche der UI

| Bereich | Zielgruppe | Inhalte |
| --- | --- | --- |
| Mein Zugang | alle Benutzer | Verfügbare Ressourcen, Verbinden (Browser/nativ mit Befehlsvorschlag), Anträge stellen, eigene Sitzungen |
| Genehmigungen | Genehmigende | Offene Anträge, Kontext (Ressource, Risiko, Historie), Entscheidung mit Begründung |
| Sitzungen | Auditoren, Admins | Live-Liste, Beitreten, Beenden, Aufnahmen mit Suche (Tastatur, Befehle, SQL) |
| Ressourcen | Plattform-Admins | Ziele, Labels, Sites, Agents, Onboarding-Assistenten, PQC-Status |
| Zugriffsmodell | Sicherheits-Admins | Rollen, Rollenbindungen, Genehmigungsrichtlinien, Break-Glass |
| Credentials | Sicherheits-Admins | Konten, Rotationsrichtlinien, Rotationshistorie (ohne Geheimnisse), Drift-Meldungen |
| Integrationen | Plattform-Admins | IdP, LDAP-Mapping, PKI, Benachrichtigungen, SIEM |
| System | Plattform-Admins | Versionen (BOM), Updates, Sicherheitsstatus (CVE-Lage des installierten Releases), Backups, Konfigurationshistorie mit Diff |

### Regeln für die Konfiguration

- **Validierung zweistufig:** Schema-Validierung im Browser; semantische Validierung im Core (z. B. „Rolle verweist auf nicht existierende Gruppe“, „LDAP-Bind schlägt fehl“).
- **Änderungsvorschau:** Jede Änderung zeigt einen Diff und die betroffenen Benutzer/Ressourcen, bevor sie gespeichert wird.
- **Vier-Augen-Prinzip optional** für Änderungen an Rollen, Genehmigungsrichtlinien und Integrationen.
- **GitOps-Modus:** Ist Git als Quelle aktiviert, werden die deklarativen Bereiche (Rollen, Richtlinien, Ressourcen-Vorlagen, Integrationen) in der UI schreibgeschützt angezeigt; die UI erzeugt stattdessen einen Pull Request mit der Änderung. Betriebsdaten (Sitzungen, Anträge, Rotationen) bleiben in der Datenbank.
- **Admin-Rollen:** Plattform-Admin, Sicherheits-Admin, Auditor, Genehmiger – getrennt; kein Konto darf gleichzeitig Sicherheits-Admin und Auditor sein (Konfigurationsregel).
- **Sprachen:** Deutsch und Englisch ab V1; Barrierefreiheit nach WCAG 2.2 AA als Abnahmekriterium.

## Deployment: Compose pro Knoten, K3s/Helm, GitOps mit Flux

Ein und dasselbe Release wird in drei Formen ausgeliefert – Compose-Bundle, Helm-Umbrella-Chart und Flux-Vorlage – die alle aus `versions.yaml` und denselben Konfigurations-Templates generiert werden, sodass Image-Digests und Parameter in allen drei Formen identisch sind.

### Rollen

| Rolle | Dienste | Mindestanzahl HA | Netz |
| --- | --- | --- | --- |
| `edge` | nginx (mTLS, Browser), `pqpam-gateway` (native Clients) | 2 | öffentlich/DMZ: 443 (HTTPS), 22 bzw. 2222 (SSH), 5432/3306 (DB, optional über 443-Multiplexing) |
| `core` | `pqpam-core` (inkl. UI), `pqpam-recorder` | 2 | intern |
| `vault` | OpenBao 2.7.3 (+ Plugins) | 3 (Raft) bzw. 2+ mit PostgreSQL-Storage | intern |
| `access` | Guacamole-Webapp, guacd, `pqpam-sshrelay` (immer zusammen) | 2 | intern; ausgehend zu Zielsystemen |
| `data` | PostgreSQL 18 (gebündelt) oder BYO | 1 (gebündelt) bzw. BYO-HA | intern |
| `idp` | Keycloak 26.8.2 (nur bei `bundled-keycloak`) | 2 | intern, über Edge veröffentlicht |

### Docker Compose pro Knoten

Ein einziges Compose-Projekt enthält alle Dienste; jeder Dienst gehört über `profiles` zu seiner Rolle. Auf jedem Knoten bestimmt `COMPOSE_PROFILES` in der knotenspezifischen `.env`, welche Rollen dort laufen. Dienste ohne Profil starten immer – deshalb hat in PQPAM jeder Dienst ein Profil ([Compose-Profile](https://docs.docker.com/compose/how-tos/profiles/)).

```yaml
# compose.yaml (Auszug, generiert aus versions.yaml)
services:
  openbao:
    image: ghcr.io/openbao/openbao@sha256:<digest-2.7.3>
    profiles: [vault]
    command: ["server", "-config=/openbao/config/openbao.hcl"]
    volumes: ["./openbao:/openbao/config:ro", "bao-data:/openbao/data"]
  guacd:
    image: registry.example.net/pqpam/guacd@sha256:<digest-1.6.0-deb13>
    profiles: [access]
  sshrelay:
    image: registry.example.net/pqpam/sshrelay@sha256:<digest>
    profiles: [access]
    network_mode: "service:guacd"     # Relay teilt den Netz-Namespace mit guacd: nur localhost
  core:
    image: registry.example.net/pqpam/core@sha256:<digest>
    profiles: [core]
```

```bash
# Knoten A (.env):  COMPOSE_PROFILES=edge,core,access
# Knoten B (.env):  COMPOSE_PROFILES=vault,data
docker compose up -d
```

Regeln für den Mehrknotenbetrieb ohne Orchestrator:

- Dienste verschiedener Knoten sprechen über feste Hostnamen/Ports miteinander, immer mit mTLS (ML-DSA, hybrides ML-KEM); es gibt kein Overlay-Netz.
- Der Assistent erzeugt pro Knoten `.env`, Zertifikats-Bootstrap-Token und eine Portliste für die Firewall.
- `pqpamctl node status` prüft von jedem Knoten aus die Erreichbarkeit der anderen Rollen.
- Rolling Update: Knoten nacheinander `docker compose pull && docker compose up -d`; Core und Gateway sind versions-tolerant über eine Minor-Version (siehe Schnittstellen).
- Das OpenBao-Image heißt im Beispiel `ghcr.io/openbao/openbao`; der offizielle Image-Pfad und der Konfigurationspfad `/openbao/config/openbao.hcl` sind vor M1 gegen die OpenBao-Installationsdoku zu prüfen (der Konfigurationspfad ist im [Operator-Quickstart](https://openbao.org/docs/next/get-started/operator-qs/) belegt).

### Kubernetes (K3s und andere) per Helm

- Umbrella-Chart `pqpam` mit Unter-Charts: offizielles OpenBao-Chart (OCI `ghcr.io/openbao/charts/openbao`, [openbao-helm](https://openbao.github.io/openbao-helm)), eigene Charts für Core, Gateway, Access (Guacamole + guacd + Relay als ein Pod), Recorder, Keycloak (optional), PostgreSQL (optional, sonst BYO).
- Jede Rolle aus der Compose-Variante ist ein `values`-Block mit `enabled`, Replikas und Ressourcen.
- Ingress: Der Edge-nginx wird als eigener Dienst mit `LoadBalancer`/`NodePort` ausgeliefert, weil er Client-Zertifikate selbst prüfen und PQC-Gruppen erzwingen muss; ein vorhandener Cluster-Ingress (bei K3s Traefik) wird für PQPAM nicht verwendet. K3s v1.35.6 brachte ein Traefik-Chart-Update mit Breaking Change ([K3s-Release-Notes](https://documentation.suse.com/en-us/cloudnative/k3s/latest/de/release-notes/v1.35.X.html)) – ein Grund mehr, nicht vom Cluster-Ingress abzuhängen.
- Das OpenBao-Chart verlangt laut Doku `--dry-run` vor jeder Installation/Aktualisierung ([Helm-Doku](https://openbao.org/docs/platform/k8s/helm/)); die Release-Pipeline führt `helm template` + Schema-Validierung + Upgrade-Test aus.

### GitOps mit Flux (optional)

Der Assistent erzeugt ein Git-Repository mit folgender Struktur; Flux zieht das PQPAM-Release als OCI-Artefakt und wendet die kundenspezifischen Werte an.

```yaml
# clusters/prod/pqpam.yaml (Gerüst)
apiVersion: source.toolkit.fluxcd.io/v1
kind: OCIRepository
metadata: { name: pqpam-release, namespace: flux-system }
spec:
  interval: 1h
  url: oci://registry.example.net/pqpam/release
  ref: { tag: "2026.12.0" }          # BOM-Version, Updates per Pull Request
---
apiVersion: kustomize.toolkit.fluxcd.io/v1
kind: Kustomization
metadata: { name: pqpam, namespace: flux-system }
spec:
  interval: 10m
  sourceRef: { kind: OCIRepository, name: pqpam-release }
  path: ./deploy/kubernetes
  prune: true
  postBuild:
    substitute: { CLUSTER_NAME: "prod" }
    substituteFrom:
      - kind: ConfigMap
        name: pqpam-site-values
```

Belege: `OCIRepository` als Quelle für `Kustomization` ([Flux OCI-Cheatsheet](https://v2-6.docs.fluxcd.io/flux/cheatsheets/oci-artifacts/)), `postBuild.substitute`/`substituteFrom` und deren Überwachung auf Änderungen ab Flux 2.7 ([Flux 2.7](https://v2-9.docs.fluxcd.io/blog/2025/09/flux-v2.7.0/)). Die PQPAM-Konfiguration (Rollen, Richtlinien, Integrationen) liegt als eigene Custom Resources bzw. ConfigMaps im selben Repository; der Core liest sie ein und zeigt sie in der UI schreibgeschützt an. Secrets liegen nie im Repository, nur Referenzen auf OpenBao. Für die Bootstrap-Geheimnisse vor dem ersten OpenBao-Start ist SOPS-Verschlüsselung vorgesehen; Flux 2.9 unterstützt SOPS mit der post-quantensicheren Age-Variante ([Flux 2.9.0](https://sourceforge.net/projects/flux-cd.mirror/files/v2.9.0/)).

## Versions- und Kompatibilitätstests für Patch-, Minor- und Major-Updates

Jede neue Version einer enthaltenen Komponente wird automatisch erkannt, als Pull Request gegen `versions.yaml` vorgeschlagen und durch eine nach Update-Typ gestaffelte Testpipeline geprüft; Patch-Updates mit grüner Pipeline werden automatisch zu einem Release, Minor- und Major-Updates brauchen eine menschliche Freigabe.

### Bill of Materials (`versions.yaml`)

```yaml
bom: 2026.12.0
components:
  openbao:      { version: 2.7.3,  image: ghcr.io/openbao/openbao, digest: "sha256:...", supported: ">=2.7.0 <2.8.0" }
  guacamole:    { version: 1.6.0,  image: registry.example.net/pqpam/guacd, source: guacamole-server-1.6.0.tar.gz, sha256: "..." }
  keycloak:     { version: 26.8.2, image: quay.io/keycloak/keycloak, digest: "sha256:..." }
  postgresql:   { version: "18.7", image: postgres, digest: "sha256:...", testAlso: ["19.0"] }
  nginx:        { version: 1.30.9, build: { openssl: 3.5.8 } }
  go:           { version: 1.27.x }
  k3s:          { version: v1.36.7+k3s1, testAlso: [v1.35.11+k3s1, v1.37.3+k3s1] }
  flux:         { version: 2.10.0 }
  openbao-plugin-secrets-ldap: { version: "<lt. Release>", sha256sum: "..." }
```

Alle Artefakte (Compose-Dateien, Helm-Values, Flux-Vorlagen, Dokumentationstabellen, die „System → Versionen“-Seite der UI) werden aus dieser Datei generiert; ein CI-Check verhindert Abweichungen. Die Image-Namen für OpenBao und Keycloak sind vor M0 gegen die offiziellen Installationsseiten zu prüfen.

### Erkennen neuer Versionen (Renovate)

```json5
{
  "customManagers": [{
    "customType": "regex",
    "managerFilePatterns": ["/^versions\\.yaml$/"],
    "matchStrings": ["(?<depName>[a-z0-9-]+):\\s*\\{\\s*version:\\s*(?<currentValue>[^,\\s]+),\\s*image:\\s*(?<packageName>[^,\\s]+)"],
    "datasourceTemplate": "docker"
  }],
  "separateMajorMinor": true,
  "separateMinorPatch": true,
  "minimumReleaseAge": "3 days",
  "dependencyDashboard": true,
  "packageRules": [
    { "matchUpdateTypes": ["patch", "digest"], "automerge": true, "labels": ["bom:patch"] },
    { "matchUpdateTypes": ["minor"], "automerge": false, "labels": ["bom:minor"] },
    { "matchUpdateTypes": ["major"], "automerge": false, "labels": ["bom:major", "needs-adr"] }
  ]
}
```

Optionsnamen laut [Renovate-Konfigurationsreferenz](https://docs.renovatebot.com/configuration-options/): `customManagers` mit `customType`, `matchStrings`, `datasourceTemplate`; `managerFilePatterns`; `packageRules` mit `matchUpdateTypes`; `automerge`, `separateMajorMinor`, `separateMinorPatch`, `minimumReleaseAge`, `dependencyDashboard`, `labels`. Der abgerufene Ausschnitt bestätigt `matchUpdateTypes`-Werte `minor`, `patch`, `pin`, `digest`; `major` ist vor M0 in der Referenz nachzuprüfen. Für Komponenten ohne Container-Datasource (guacamole-server-Quellpaket, OpenSSL, nginx-Quellen, openbao-plugins-Binärdateien) ergänzt ein kleiner eigener „Release-Watcher“ (GitHub-Releases bzw. Projektseiten) die Erkennung und öffnet gleichartige Pull Requests. Sicherheits-Updates umgehen `minimumReleaseAge` (siehe Schwachstellen-Management).

### Teststufen

| Stufe | Inhalt | Patch | Minor | Major |
| --- | --- | --- | --- | --- |
| L0 Statik | Lint, Schema-Validierung aller generierten Artefakte, `helm template`, `docker compose config` | ✓ | ✓ | ✓ |
| L1 Unit | Go- und UI-Unit-Tests | ✓ | ✓ | ✓ |
| L2 Vertragstests | Adapter gegen die echte neue Komponente in Containern: OpenBao-Pfade/Parameter, Guacamole JSON-Auth + REST, Keycloak-Admin-API, LDAP (OpenLDAP und Samba-AD-DC als AD-Ersatz) | ✓ | ✓ | ✓ |
| L3 PQC-Konformität | Jeder TLS-Endpunkt: ausgehandelte Gruppe muss PQ-Gruppe sein (Go-Testclient prüft `CurveID`; zusätzlich `openssl s_client -groups X25519MLKEM768`); SSH: ausgehandelter KEX `mlkem768x25519-sha256`; Zertifikate intern ML-DSA | ✓ | ✓ | ✓ |
| L4 E2E Compose (1 Knoten) | Komplettinstallation über `pqpamctl init`, Login per OIDC, SSH-/RDP-/DB-/K8s-Sitzung, Aufnahme prüfen, Access Request genehmigen, Rotation | ✓ | ✓ | ✓ |
| L5 E2E verteilt | Compose auf 3 Knoten und K3s-Matrix (1.35/1.36/1.37) mit Flux | – | ✓ | ✓ |
| L6 Upgrade | Vorheriges Release mit Testdaten installieren, auf Kandidat aktualisieren, Daten/Sitzungen/Aufnahmen/Secrets prüfen; Rückrollen testen | ✓ (nur betroffene Komponente) | ✓ | ✓ |
| L7 UI-E2E | Browser-Tests aller Assistenten und Hauptabläufe | – | ✓ | ✓ |
| L8 Windows nightly | Windows Server 2025-VM: Schannel-Gruppen, RDP mit NLA, Mitschnitt des Handshakes guacd → Windows | ✓ (nächtlich) | ✓ | ✓ |
| L9 Soak | 24 h Last (gleichzeitige Sitzungen, Rotationen), Speicher-/Leak-Prüfung | – | – | ✓ |

RDP-Prüfmethode wie bei Microsoft: `openssl s_client -connect <IP>:3389 -tls1_3 -brief -groups SecP384r1MLKEM1024:SecP256r1MLKEM768` und Wireshark-Filter `tls.handshake.extensions_key_share_group` ([RDP-Blog](https://techcommunity.microsoft.com/blog/post-quantum-crypto-tech-blog/remote-desktop-protocol-and-pqc-tls-1-3-hybrid/4562178)). „Samba-AD-DC als AD-Ersatz“ ist eine Annahme zur Testbarkeit im Container; ein echter Windows-DC läuft in L8.

### Entscheidung und Release

- **Patch:** alle Pflichtstufen grün → automatischer Merge → automatischer Build eines Patch-Releases `BOM YYYY.MM.n+1` mit Changelog, SBOM und Kompatibilitätsbericht.
- **Minor:** alle Pflichtstufen grün → Pull Request wartet auf Freigabe durch eine/n Maintainer/in; Changelog der Fremdkomponente wird automatisch in den PR übernommen und auf Schlüsselwörter („breaking“, „removed“, „deprecated“) markiert.
- **Major:** zusätzlich Architekturentscheidung (ADR), Migrationshinweise, Soak-Test, Freigabe durch zwei Maintainer.
- **Rot:** Der PR bleibt offen, ein Issue mit fehlgeschlagener Stufe und Logauszug wird erzeugt; die alte Version bleibt im BOM.

Warum diese Strenge nötig ist, zeigen reale Beispiele aus 2026: Keycloak 26.8.2 änderte als Patch die Token-Anforderungen der Admin-REST-API ([Skycloak](https://skycloak.io/blog/whats-new-in-keycloak-26-8/)); OpenBao 2.7.0 verschob LDAP-Auth und -Secrets in Plugins ([Release Notes](https://openbao.org/community/release-notes/2-7-0/)); nginx 1.30 änderte das Default-Protokoll zum Backend ([heise](https://heise.de/-11259137)).

### Kompatibilitätsbericht

Jedes Release enthält eine generierte Matrix „getestete Kombinationen“ (Komponente × Version × Plattform × Teststufe) und den PQC-Status je Strecke; dieselbe Matrix erscheint in der Doku und in der UI unter „System“.

## Schwachstellen-Management und automatische Security-Releases

Ein täglicher Job „vuln-watch“ prüft jede Komponente jedes unterstützten Releases gegen mehrere CVE-Quellen, stuft jeden Fund nach Ausnutzbarkeit ein und führt dringende Fälle vollautomatisch bis zum getesteten Security-Release – inklusive aktivem Warten, wenn der Hersteller noch keinen Fix veröffentlicht hat.

### 1. Inventar: Was genau ist im Release?

- **SBOM pro Image** (CycloneDX), erzeugt im Build, z. B. mit `trivy image --format cyclonedx` ([Trivy VEX/SBOM](https://trivy.dev/docs/v0.50/supply-chain/vex/)).
- **Komponenten-SBOM aus `versions.yaml`**: Aus Quellen gebaute Teile (guacamole-server, FreeRDP, nginx, OpenSSL, OpenBao-Plugins) tauchen in Paket-Scans nicht zuverlässig auf. Deshalb erzeugt der Build für jede BOM-Komponente einen SBOM-Eintrag mit Package-URL und CPE-Namen.
- **Unterstützte Releases:** aktuelles Release und die beiden vorherigen Minor-Releases (Supportfenster als Vorschlag).

### 2. Tägliche Prüfung (Quellen)

| Quelle | Wofür | Mechanik (belegt) |
| --- | --- | --- |
| Trivy-SBOM-Scan | Betriebssystempakete und Bibliotheken in allen Images | `trivy sbom <sbom> --vex <vex>`; VEX-Status `not_affected` filtert Funde ([Trivy VEX](https://trivy.dev/docs/v0.53/supply-chain/vex/), [CLI](https://trivy.dev/docs/dev/references/configuration/cli/trivy_sbom/)) |
| govulncheck | Go-Code der eigenen Komponenten, mit Erreichbarkeitsanalyse | meldet nur, was die Anwendung tatsächlich erreichen kann; für Binärdateien eingeschränkt ([govulncheck](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck)) |
| OSV.dev | Abfrage per Package-URL für alle SBOM-Einträge | `POST https://api.osv.dev/v1/querybatch`; entweder Version oder versionierte Package-URL, nicht beides ([OSV querybatch](https://google.github.io/osv.dev/post-v1-querybatch)) |
| NVD-API 2.0 | CPE-basierte Treffer für aus Quellen gebaute Komponenten | `https://services.nvd.nist.gov/rest/json/cves/2.0` mit `cpeName` und `lastModStartDate`/`lastModEndDate`; API-Key im Header ([NVD-API](https://nvd.nist.gov/developers/vulnerabilities), [API-2.0-Hinweise](https://nvd.nist.gov/general/news/api-20-announcements)) |
| Hersteller-Advisories | Funde, die in Datenbanken fehlen oder spät erscheinen | Release Notes/Advisories von OpenBao, Keycloak, Guacamole, nginx, OpenSSL, PostgreSQL, Go |
| Renovate | Sicherheits-PRs für direkte Abhängigkeiten | `vulnerabilityAlerts` und `osvVulnerabilityAlerts` (OSV nur für direkte Abhängigkeiten) ([Renovate-Diskussion](https://github.com/renovatebot/renovate/discussions/23243), [Renovate-Commit](https://git.shivering-isles.com/github-mirror/renovatebot/renovate/-/commit/a91ca62b466b57aa9a18f4e15bd04eb5552278b1.diff)) |

Warum Hersteller-Advisories eine eigene Quelle sein müssen: Keycloak 26.8.2 enthielt laut Release Notes 33 Sicherheitsfixes mit eigener CVE, von denen keiner im GitHub-Advisory-Feed von Keycloak stand ([Keycloak Advisory Watch](https://buttondown.com/keycloak-advisory-watch/archive/keycloak-security-fixes-in-2682-8042/)). Ebenso brauchten nach OpenBao 2.7.2 die ausgelagerten LDAP-/RADIUS-Auth-Plugins ein eigenes Update auf 0.2.0 ([OpenBao Advisory Watch](https://buttondown.com/openbao-advisory-watch/archive/openbao-security-fixes-in-272/)). Der Advisory-Parser wird pro Hersteller als Adapter mit eigenem Vertragstest gebaut.

### 3. Einstufung: Was muss sofort passieren?

| Klasse | Kriterium (eines reicht) | Reaktion | Ziel-Frist ab verfügbarem Fix |
| --- | --- | --- | --- |
| P0 – sofort | Eintrag im CISA-KEV-Katalog; oder CVSS ≥ 9,0 und Komponente netzseitig erreichbar und Code erreichbar; oder EPSS ≥ 0,1 bei netzseitig erreichbarer Komponente | Vollautomatischer Security-Pfad, Bereitschaft wird alarmiert | Release ≤ 24 h |
| P1 – dringend | CVSS ≥ 7,0 und erreichbar; oder EPSS ≥ 0,01 | Automatischer Security-Pfad, Freigabe am selben Werktag | ≤ 7 Tage |
| P2 – regulär | Alles Übrige mit Fix | Nächstes reguläres Patch-Release | ≤ 30 Tage |
| P3 – nicht betroffen | Code nicht erreichbar oder Funktion nicht genutzt | VEX-Aussage `not_affected` mit Begründung, Review durch zwei Personen | – |

Daten: CISA-KEV als JSON unter `https://www.cisa.gov/sites/default/files/feeds/known_exploited_vulnerabilities.json` bzw. Spiegel `github.com/cisagov/kev-data` ([kev-data](https://github.com/cisagov/kev-data), [Feed-URL](https://apis.apievangelist.com/store/kev)); EPSS täglich über `https://api.first.org/data/v1/epss` ([FIRST API](https://api.first.org/epss)). FIRST veröffentlicht EPSS-Werte täglich kurz nach 13:30 UTC und empfiehlt für Massenabgleiche die tägliche CSV statt der API ([Safeguard](https://www.safeguard.sh/resources/blog/epss-api-or-daily-csv-which-to-use)); vuln-watch läuft deshalb täglich um 14:00 UTC und nutzt die CSV. Die Schwellenwerte (CVSS, EPSS) sind Vorschläge und in `security-policy.yaml` konfigurierbar. „Erreichbar“ bewertet ein Exposure-Modell pro Komponente (z. B. nginx: Internet; OpenBao: intern; Keycloak: über Edge) plus govulncheck-Erreichbarkeit für Go.

### 4. Fix suchen

Für jeden P0/P1-Fund ermittelt vuln-watch die kleinste Version, die den Fehler behebt: aus dem OSV-Eintrag (betroffene Bereiche mit „fixed“-Version), aus Hersteller-Advisories und aus dem Abgleich mit verfügbaren Releases (Container-Registry-Tags, Release-Seiten). Bevorzugt wird ein Patch in der aktuellen Minor-Linie; erst wenn es keinen gibt, die nächste Minor-, zuletzt die nächste Major-Version. Für Debian-Pakete im Basis-Image genügt der tägliche Neubau aller eigenen Images mit aktuellen Sicherheitsupdates; zeigt der SBOM-Diff behobene CVEs, läuft derselbe Security-Pfad.

### 5. Kein Fix verfügbar: aktiv warten

- Fund geht in den Zustand `waiting-for-fix` mit Ticket und täglicher Statuszeile im Dependency-Dashboard.
- Prüfintervall auf neue Versionen: P0 stündlich, P1 alle 6 Stunden, P2 täglich.
- Sofort: Mitigation prüfen (Konfigurations-Workaround, Funktion deaktivieren, Edge-Regel) und als Konfigurations-Patch ausliefern, wenn möglich; VEX-Status `affected` mit Mitigationshinweis veröffentlichen; Kunden-Advisory mit Workaround.
- Erscheint der Fix, springt der Fund automatisch in Schritt 6.

### 6. Security-Pfad: testen und Release bauen

1. Security-PR gegen `versions.yaml` (Label `security`, umgeht `minimumReleaseAge`, höchste CI-Priorität).
2. Pipeline mindestens L0–L4, L6 (Upgrade) und L3 (PQC); bei Minor/Major-Fix zusätzlich deren Pflichtstufen.
3. Alles grün und Patch-Fix: automatischer Merge, Release `BOM YYYY.MM.n+1`, signierte Artefakte, SBOM, VEX-Dokument und Advisory.
4. Alles grün, aber Minor/Major-Fix: Release-Kandidat wird vollständig vorbereitet; veröffentlicht wird nach Freigabe durch eine/n Maintainer/in (P0: Bereitschaft, Ziel ≤ 24 h).
5. Rot: Bereitschaft wird alarmiert; bis zur Korrektur gilt Schritt 5 (Mitigation, Advisory).
6. Backport: Der gleiche Ablauf läuft für jedes unterstützte ältere Release, sofern die Komponente dort betroffen ist.

### 7. Auf Kundenseite

- Jede Installation kennt ihre BOM-Version; die UI lädt täglich einen signierten Advisory-Feed des Anbieters (offline importierbar) und zeigt unter „System → Sicherheitsstatus“ betroffene Komponenten, Klasse, Mitigation und verfügbares Release.
- Optionales Auto-Update: Compose-Installationen über `pqpamctl upgrade --security-only` per Zeitplan; Flux-Installationen über eine SemVer-Regel auf Patch-Releases.

### Ablauf auf einen Blick

> Diagramm „vuln-watch: vom täglichen Scan zum Security-Release“ ist nur im Original-Dokument enthalten (https://claude.ai/artifact/Km6yiy315LB5VL1HtA7vuL). Claude Code erstellt es in M0 als Mermaid-Diagramm neu.

Der einzige Weg ohne menschlichen Eingriff ist „P0/P1 → Fix als Patch verfügbar → alle Tests grün“; Minor-/Major-Fixes und rote Tests landen immer bei einer Person, mit fertig vorbereitetem Kandidaten bzw. aktiver Mitigation.

## Sicherheit, Hochverfügbarkeit, Backup und Betrieb

Die wichtigste Sicherheitsannahme ist, dass kein einzelner kompromittierter Dienst allein Zugangsdaten für beliebige Ziele erzeugen kann; die zweitwichtigste, dass sich jede Aktion lückenlos und manipulationssicher nachvollziehen lässt.

### Bedrohungsmodell (Kurzfassung)

| Angreifer kontrolliert | Was er erreichen könnte | Gegenmaßnahme |
| --- | --- | --- |
| Edge (nginx/Gateway) | Sitzungen mitlesen, die gerade laufen | Keine Langzeit-Geheimnisse auf der Edge; Gateway erhält nur Sitzungs-Credentials mit Minuten-TTL; Edge in DMZ getrennt von Core/Vault |
| Core | Zugangsdaten für Rollen ausstellen | OpenBao-Policies begrenzen den Core auf definierte Pfade; für Kronjuwelen-Rollen zusätzlich OpenBao Control Groups; Audit-Hash-Kette mit ML-DSA-Signatur |
| Ein Agent | Zugriff auf sein eigenes Zielsystem | Agent-Zertifikat auf Site und System begrenzt; Agent kann keine anderen Ziele anfordern |
| Ein Benutzerkonto | Zugriff gemäß Rolle | MFA am IdP, optional mTLS-Gerätezertifikat, Access Requests für Hochrisiko-Rollen, Live-Überwachung |
| Lieferkette | Manipulierte Images | Gepinnte Digests, SBOM, signierte Release-Artefakte, reproduzierbarer Build eigener Komponenten |
| Quantencomputer (später) | Mitgeschnittene Sitzungen entschlüsseln | Hybrides ML-KEM auf allen Strecken, die PQPAM kontrolliert; bekannte Ausnahmen werden im PQC-Statusbericht ausgewiesen |

### Hochverfügbarkeit

- **OpenBao:** Integrierter Raft-Speicher (laut Plugin-Policy der einzige vollständig unterstützte Speicher neben Test-Backends) oder PostgreSQL-Speicher, der ab 2.7 horizontale Lese-Skalierung bietet ([Plugin-Policy](https://openbao.org/community/policies/plugins/), [PostgreSQL-Storage](https://openbao.org/docs/configuration/storage/postgresql/)). Empfehlung: Raft mit 3 Knoten für Compose-Mehrknoten und Kubernetes; PostgreSQL-Storage nur, wenn ohnehin ein HA-PostgreSQL vorhanden ist.
- **Unseal:** Statischer Unseal-Schlüssel (einfach, Schlüssel liegt außerhalb des Stacks), Transit-Seal gegen ein zweites OpenBao, oder PKCS#11 über das externe Seal-Plugin (in 2.7 nicht mehr eingebaut, [Release Notes](https://openbao.org/community/release-notes/2-7-0/)). Der Assistent fragt die Variante ab.
- **Core, Gateway, Recorder, Access-Rolle:** zustandslos, mindestens zwei Instanzen; laufende Sitzungen auf einem ausfallenden Knoten brechen ab und können neu aufgebaut werden.
- **PostgreSQL:** gebündelt als Einzelinstanz mit Backups; für HA wird BYO-PostgreSQL (vorhandener Cluster) empfohlen.

### Backup und Wiederherstellung

| Was | Wie | Hinweis |
| --- | --- | --- |
| PostgreSQL (Core, Guacamole, Keycloak) | Logisches Backup täglich + WAL-Archivierung bei BYO | Wiederherstellungstest monatlich automatisiert |
| OpenBao | Speicher-Backup der gewählten Storage-Variante; Unseal-/Recovery-Schlüssel separat und offline | Ohne Unseal-Schlüssel ist ein OpenBao-Backup wertlos ([GitLab-OpenBao-Chart](https://docs.gitlab.com/charts/charts/openbao/)); exakte Snapshot-Befehle für Raft vor M7 gegen die OpenBao-Doku prüfen |
| Aufnahmen | Objektspeicher mit Unveränderlichkeit (Object Lock/WORM) oder Dateisystem + Replikation | Aufbewahrungsfristen konfigurierbar, Löschung nur nach Fristablauf und protokolliert |
| Konfiguration | Git (GitOps) bzw. Export aus der UI | Jede Revision im Core versioniert |

### Betrieb

- **Metriken** im Prometheus-Format von allen eigenen Diensten (Sitzungen, Latenz, Rotationsfehler, Zertifikatsablauf, PQC-Anteil ausgehandelter Verbindungen).
- **Logs und Audit** strukturiert (JSON), Export über Syslog (RFC 5424 über TLS) und OpenTelemetry an das SIEM des Kunden.
- **Zertifikatslebenszyklus** vollautomatisch: Dienst-Zertifikate 30 Tage, Benutzer- und Sitzungszertifikate Minuten bis Stunden; Warnung bei < 7 Tagen Restlaufzeit.
- **Härtung** aller eigenen Container: nicht als root, schreibgeschütztes Root-Dateisystem, minimale Capabilities; guacd und Relay in einem eigenen Netz-Namespace ohne eingehende Verbindungen von außen.
- **Kapazität:** Sizing-Tabellen werden aus den Soak-Tests (L9) abgeleitet und sind Teil der Release-Doku; vorher keine Zahlenangaben.

## Dokumentationskonzept

Die Dokumentation liegt im selben Repository wie der Code, wird mit jedem Release versioniert gebaut, und alle Referenzteile (Konfigurationsoptionen, API, Versionsmatrix, PQC-Status) werden generiert statt geschrieben, damit sie nie vom Code abweichen.

### Aufbau (vier Arten nach dem Diátaxis-Schema)

| Art | Zweck | Inhalte PQPAM |
| --- | --- | --- |
| Tutorials | Erster Erfolg in 30 Minuten | „Einzelknoten mit Compose“, „K3s mit Flux“, „Erstes Linux-Ziel“, „Erster Access Request“ |
| Anleitungen | Konkrete Aufgaben | BYO-PKI, BYO-Keycloak, Entra-ID anbinden, AD-Schema anpassen, Windows per GPO onboarden, Rotator-Vorlage schreiben, Upgrade, Backup/Restore, Security-Update einspielen |
| Referenz (generiert) | Nachschlagen | Jede Konfigurationsoption mit Typ, Default, Beispiel, ab welcher Version; REST-API (OpenAPI); CLI-Befehle; Metriken; Audit-Ereignistypen; Versions-/Kompatibilitätsmatrix; PQC-Status je Strecke |
| Erklärungen | Verstehen | Architektur, Sicherheitsmodell, PQC-Konzept, Zero-Trust-Modell, Datenflüsse, Bedrohungsmodell |

### Generierung und Qualitätssicherung

- Das JSON-Schema des Konfigurationsmodells ist Quelle für UI-Formulare, Validierung und Referenzseiten; jedes Feld braucht Beschreibung, Beispiel und „seit Version“ – ein CI-Check lässt Schemata ohne diese Angaben nicht durch.
- Code-Beispiele in Tutorials und Anleitungen werden in Teststufe L4 ausgeführt („ausführbare Doku“); ein Beispiel, das nicht läuft, bricht den Build.
- Linkprüfung und Rechtschreibprüfung (DE/EN) im CI.
- Jede Seite verlinkt auf die Quelle der Fremdkomponente, wenn sie deren Verhalten beschreibt (gleiche Regel wie in diesem Konzept).
- Versionierung: Doku-Version = BOM-Version; ältere unterstützte Versionen bleiben online; Upgrade-Hinweise pro Version („Was ändert sich für mich“).

### Kontextsensitive Hilfe

Jedes Formularfeld der UI zeigt Kurzhilfe aus dem Schema und verlinkt auf die Referenzseite derselben Version; der Setup-Assistent verlinkt jeden Schritt auf die passende Anleitung.

## Implementierungsplan für Claude Code

Claude Code arbeitet in einem Monorepo Meilenstein für Meilenstein; jeder Meilenstein beginnt mit einer Spezifikationsdatei und endet erst, wenn seine Abnahmetests automatisiert grün sind – „fertig“ ist ausschließlich, was die Pipeline beweist.

### Repository-Struktur

```text
pqpam/
├─ CLAUDE.md                  # Arbeitsregeln für Claude Code (s. u.)
├─ versions.yaml              # Bill of Materials – einzige Versionsquelle
├─ security-policy.yaml       # CVE-Einstufung, Fristen, Supportfenster
├─ docs/
│  ├─ adr/                    # Architekturentscheidungen (ADR-0001 …)
│  ├─ specs/                  # Spezifikation je Meilenstein (M0.md … M8.md)
│  └─ site/                   # Benutzer-Doku (Diátaxis)
├─ api/                       # OpenAPI (REST) + Protobuf (gRPC)
├─ schema/                    # JSON-Schemata des Konfigurationsmodells
├─ cmd/                       # core, gateway, sshrelay, recorder, agent, kube-agent, pqpamctl, vuln-watch, release-watcher
├─ internal/
│  ├─ pqtls/ pqssh/           # PQC-Konfiguration TLS und SSH (zentral, getestet)
│  ├─ adapters/               # openbao, guacamole, keycloak, ldap, advisories/*
│  ├─ policy/ requests/ sessions/ rotation/ audit/ config/
│  └─ protocols/              # ssh, postgres, mysql, kubernetes
├─ ui/                        # React/TypeScript
├─ images/                    # Dockerfiles (Debian 13): guacd, nginx-edge, eigene Dienste
├─ deploy/
│  ├─ compose/                # generiert aus Templates + versions.yaml
│  ├─ helm/pqpam/             # Umbrella-Chart
│  └─ flux/                   # Vorlagen für Kunden-Repositories
├─ test/
│  ├─ contract/ e2e/ pqc/ upgrade/ soak/ fixtures/
│  └─ targets/                # Testziele: OpenSSH 10, OpenSSH 9.6, PostgreSQL, MySQL, k3s, Samba-AD
└─ .github/ bzw. .ci/         # Pipelines L0–L9, vuln-watch, Release
```

### Inhalt von CLAUDE.md (verbindliche Regeln)

1. **Keine unbelegte Fremdkonfiguration.** Jeder Parameter, Pfad, API-Aufruf oder Befehl einer Fremdkomponente braucht im Code-Kommentar oder Adapter-README einen Link auf die offizielle Doku der in `versions.yaml` gepinnten Version. Ist keine Quelle auffindbar, wird ein Vertragstest geschrieben, der das Verhalten gegen die echte Komponente nachweist, und das Ergebnis in `docs/specs` vermerkt.
2. **Spezifikation zuerst:** Vor Code für einen Meilenstein existiert `docs/specs/Mx.md` mit Abnahmekriterien als prüfbare Aussagen; Tests werden vor oder mit dem Code geschrieben.
3. **PQC ist nicht verhandelbar:** TLS und SSH nur über `internal/pqtls` bzw. `internal/pqssh`; neue Endpunkte werden automatisch in den PQC-Konformitätstest aufgenommen.
4. **Keine Geheimnisse in Logs, Fehlern, Tests oder Fixtures;** der Log-Scan-Test bleibt aktiv.
5. **Versionen nur in `versions.yaml`;** generierte Dateien werden nie von Hand geändert.
6. **Breaking Changes** an REST/gRPC/Konfiguration nur mit ADR und Migrationspfad.
7. **Jede Aufgabe endet mit:** Tests grün, Doku-Referenz aktualisiert, Changelog-Eintrag.

### Meilensteine

| Meilenstein | Lieferumfang | Abnahmekriterien (automatisiert) |
| --- | --- | --- |
| M0 Fundament | Repo, CLAUDE.md, `versions.yaml` + Generatoren, CI L0/L1, Renovate, Release-Watcher-Gerüst, vuln-watch-Gerüst (nur Scan + Bericht), SBOM pro Image | Generierte Compose/Helm-Dateien validieren; täglicher Scanbericht entsteht; Renovate-PR für eine Test-Abhängigkeit läuft durch L0/L1 |
| M1 PKI & Basisdienste | OpenBao mit Self-Init, PKI-Hierarchien (EC + ML-DSA), SSH-CAs, `internal/pqtls`/`pqssh`, eigene Images (guacd, nginx) auf Debian 13 | L3: alle Endpunkte handeln PQ-Gruppen aus; ML-DSA-Dienstzertifikate werden ausgestellt und rotiert |
| M2 Core & Identität | Core mit Datenmodell, OIDC (Keycloak gebündelt + BYO-OIDC), LDAP-Mapping mit Presets, Rollen/Bindungen, Audit-Hash-Kette, REST-API, UI-Grundgerüst, `pqpamctl init` (Stufe A) | Login über Keycloak und über externen OIDC-Testanbieter; Gruppenauflösung OpenLDAP und Samba-AD; Audit-Kette verifizierbar |
| M3 SSH | Relay, Gateway-SSH, Guacamole-JSON-Auth-Adapter, Linux-Agent + Onboarding, Recording + Signatur | E2E: Browser- und native SSH-Sitzung auf OpenSSH-10-Ziel, KEX `mlkem768x25519-sha256` auf beiden Strecken, signierte Aufnahme abspielbar |
| M4 RDP & Windows | Windows-Agent/Skript, LDAP-Secrets-Plugin, Check-out/Check-in, RDP über Guacamole, GPO-Export | L8: RDP-Sitzung auf Windows Server 2025, Passwort nach Sitzung rotiert, Schannel-Gruppe im Mitschnitt dokumentiert |
| M5 Requests & Live | Access Requests, Benachrichtigungen, Live-Ansicht, Join, Beenden, moderierte Sitzungen | E2E: Antrag → Genehmigung → Sitzung → Widerruf beendet Sitzung; Beobachter sieht Live-Strom |
| M6 DB, K8s, Rotation | PostgreSQL-/MySQL-Proxy, Kubernetes-API-Proxy + kube-agent, Rotator-Framework + Plug-ins, Drift-Erkennung, optional Control Groups | E2E mit dynamischen DB-Benutzern und SA-Tokens; Rotations-Rollback-Test; Drift wird erkannt |
| M7 Deployment & Betrieb | Compose-Mehrknoten, Helm-Umbrella, Flux-Vorlagen, Backup/Restore, Upgrade-Tests, Metriken, SIEM-Export, Setup-Assistent komplett | L5/L6 grün auf Compose-3-Knoten und K3s 1.35/1.36/1.37; Restore-Test; Upgrade N-1→N |
| M8 Security-Automatik & Release | vuln-watch komplett (Einstufung, Fix-Suche, Warten, Security-PR, Auto-Release, Advisory-Feed), Kunden-Sicherheitsstatus in der UI, Doku vollständig, Soak-Test | Simulierter P0-Fund (Test-CVE auf Test-Abhängigkeit) führt ohne Eingriff zu Security-Release; „Kein Fix“-Fall wartet und löst später aus; L9 grün |

### Arbeitsweise mit Claude Code

- Pro Meilenstein eine Sitzung mit klarer Spezifikation; größere Meilensteine werden in Teilaufgaben von höchstens einem Paket bzw. einem Ablauf zerlegt.
- Jeder Adapter zu einer Fremdkomponente entsteht zuerst als Vertragstest gegen den echten Container, dann als Implementierung.
- Nach jedem Meilenstein: Review-Durchgang mit einem zweiten, unabhängigen Agenten (Sicherheitsreview, Abgleich mit diesem Konzept), Ergebnis als ADR oder Issue.
- Offene Punkte aus „Risiken und offene Punkte“ werden dem Meilenstein zugeordnet, in dem sie zuerst relevant sind, und dort als erste Aufgabe geklärt.

## Entwicklungszentrale (privat, lokal unter Windows)

Neben dem öffentlichen Produkt gibt es eine private „Zentrale“: ein einzelnes Go-Programm mit Web-Oberfläche auf `http://127.0.0.1`, das auf dem Windows-PC des Produktverantwortlichen läuft und jederzeit den Stand von Entwicklung, Releases, Abhängigkeiten und Sicherheit zeigt – vor und nach Version 1.

### Aufteilung der Repositories

| Repository | Sichtbarkeit | Inhalt | Entwickelt mit |
| --- | --- | --- | --- |
| `pqpam` auf GitHub | öffentlich | Produkt, Konzept, Spezifikationen, CI, Releases, Status-Vertrag (`status/schema`) | Claude Code in der Cloud (claude.ai/code) und GitHub Actions |
| `pqpam-central` auf GitHub | privat | Zentrale (Windows-App), privater vuln-watch-Lauf in GitHub Actions | Claude Code in der Cloud; Windows-Tests auf GitHub-gehosteten `windows-latest`-Runnern, Endabnahme lokal |

### Was die Zentrale zeigt

| Bereich | Inhalt | Quelle |
| --- | --- | --- |
| Fortschritt | Meilensteine M0–M8, offene/erledigte Aufgaben, offene Fakten aus dem Konzept, blockierte Punkte | GitHub-Meilensteine und Issues |
| Arbeit von Claude Code | Offene Branches und Pull Requests, CI-Status je Teststufe, zuletzt gemergte Änderungen | GitHub Pull Requests, Actions-Läufe |
| Versionen | BOM-Stand je Komponente, neueste Upstream-Version, offene Renovate-PRs, Update-Typ | `versions.yaml`, Renovate-PRs |
| Sicherheit | Offene Funde nach P0–P3, „wartet auf Fix“, Fristen, veröffentlichte Advisories | privater vuln-watch-Lauf in `pqpam-central` (GitHub Actions) + GitHub-Advisories |
| PQC-Status | Gemessene Gruppen je Strecke aus dem letzten Konformitätslauf | Status-Artefakte der CI |
| Releases | Veröffentlichte Releases, Kompatibilitätsmatrix, Changelog | GitHub Releases, Status-Artefakte |
| Nach V1 | Issue-Eingang, Antwortzeiten, Downloads/Nutzung soweit über die API verfügbar | GitHub-API |

### Status-Vertrag

Das Produkt-Repository veröffentlicht maschinenlesbare Statusdaten nach einem festen JSON-Schema (`status/schema/status.schema.json`): BOM, Testergebnisse je Stufe, PQC-Messungen, Kompatibilitätsmatrix. Die Zentrale liest nur dieses Schema und die GitHub-API; Änderungen am Schema sind versioniert.

### Sicherheitsrelevante Trennung

Details zu ausnutzbaren, noch nicht behobenen Schwachstellen gehören nicht in ein öffentliches Repository. Deshalb läuft der detaillierte vuln-watch-Lauf (Einstufung, Erreichbarkeit, Wartelisten) täglich in GitHub Actions des privaten Repositorys `pqpam-central` (unabhängig davon, ob der PC läuft); ins öffentliche Repository gelangen nur die Security-Pull-Requests mit dem Fix und das Advisory zur Veröffentlichung. Der vuln-watch-Code selbst ist öffentlich (`pkg/vulnwatch`), damit Zentrale und Produkt dieselbe Logik nutzen.

## Risiken und offene Punkte

Die größten Risiken liegen in drei Fremdschnittstellen ohne offizielle Doku (Guacamole-REST, Schannel-Cmdlets mit ML-KEM, FreeRDP-PQC) und im Entwicklungsumfang der eigenen Protokoll-Proxies; alle offenen Fakten sind dem Meilenstein zugeordnet, in dem sie geklärt werden.

### Risiken

| Risiko | Auswirkung | Gegenmaßnahme |
| --- | --- | --- |
| Guacamole-REST-Endpunkt für aktive Verbindungen ist nicht offiziell dokumentiert | Beenden von Browser-Sitzungen bricht bei Updates | Vertragstest in L2; Fallback: Sitzung über Ablauf der JSON-Auth-Daten und Konto-Check-in beenden |
| FreeRDP 3 in guacd handelt kein ML-KEM aus | RDP-Strecke bleibt klassisch | Messung in L8; Fallback PQC-Tunnel über Standort-Agent |
| Umfang eigener Proxies (SSH, PostgreSQL, MySQL, Kubernetes) | Zeitplan M3/M6 | Bewährte Bibliotheken (x/crypto/ssh, pgproto3, go-mysql); Warpgate (Apache 2.0) als Referenz für Protokolldetails |
| Fremdkomponenten ändern Verhalten im Patch (Beispiel Keycloak 26.8.2) | Ausfall nach Update | Gestaffelte Tests, keine Automerges ohne grüne Vertragstests |
| OpenBao-Helm-Chart in aktiver Entwicklung | Upgrade-Probleme auf Kubernetes | Chart-Version separat pinnen, Upgrade-Test L6 |
| Advisory-Quellen ohne maschinenlesbares Format | Verspätete Erkennung von CVEs | Hersteller-Adapter mit Vertragstest; zusätzlich NVD/OSV |
| Browser unterstützen keine PQ-Signaturen | Authentisierung Browser ↔ Edge bleibt klassisch (Vertraulichkeit ist PQ-geschützt) | Beobachten (Chrome-MTC-Programm), später Umstellung |
| Rechtliche Anforderungen an Session Recording (Mitbestimmung, Datenschutz) | Einführung verzögert sich beim Kunden | Konfigurierbare Aufzeichnungsumfänge, Aufbewahrungsfristen, Vier-Augen-Zugriff auf Aufnahmen; keine Rechtsberatung |

### Offene Fakten (vor dem genannten Meilenstein zu klären)

- [ ] M0: Offizielle Image-Namen von OpenBao und Keycloak; `matchUpdateTypes`-Wert `major` in Renovate.
- [ ] M0: Produktlizenz (Vorschlag Apache 2.0) und Produktname.
- [ ] M1: Syntax der OpenBao-`initialize`-Blöcke in 2.7; CA-Schlüsseltypen der SSH-Engine (Ed25519?); `ext_key_usage`-Wertname `ClientAuth`; Debian-13-Version von FreeRDP.
- [ ] M1: Go-1.27-API: `tls.ConnectionState.CurveID` und Verhalten von `KeyExchanges` in x/crypto/ssh.
- [ ] M3: Auflösung von `${HISTORY_PATH}`/`${HISTORY_UUID}` bei JSON-Auth-Verbindungen; Abspielbarkeit im Guacamole-Player.
- [ ] M4: ML-KEM-Gruppennamen in `Enable-TlsEccCurve`; LDAP-Secrets-Plugin: Binärname, Version, Hash.
- [ ] M5: `read-only`-Sharing per JSON-Auth `join`; OpenBao-Control-Groups-Ablauf.
- [ ] M6: Details der MySQL-Database-Engine (statische Rollen); ML-DSA-Client-Zertifikate in OpenBao Cert-Auth.
- [ ] M7: OpenBao-Raft-Snapshot-Befehle; External-Keys-Syntax für HSM.
- [ ] M8: Advisory-Formate der Hersteller (Parser je Hersteller).

## Quellen

Abgerufen im Dezember 2026. Konfigurationsdetails zu PKI, Guacamole-Anbindung, nginx und Zielsystem-Härtung sind zusätzlich im Begleitdokument „PQC-ready Privileged-Access-Stack mit OpenBao und Apache Guacamole“ belegt.

**Vorbilder und Alternativen:** [Teleport Feature Matrix](https://goteleport.com/docs/feature-matrix/) · [Teleport-Lizenzänderung](https://goteleport.com/blog/teleport-community-license) · [Warpgate](https://github.com/warp-tech/warpgate) · [Warpgate Releases](https://github.com/warp-tech/warpgate/releases) · [CyberArk PAM (AWS Marketplace)](https://aws.amazon.com/marketplace/pp/prodview-tdokbga4o5ssg) · [KuppingerCole zu CyberArk PSM](https://www.kuppingercole.com/research/ev79034/cyberark-privileged-session-manager-for-cloud)

**OpenBao:** [Release Notes 2.7](https://openbao.org/community/release-notes/2-7-0/) · [Plugin-Policy](https://openbao.org/community/policies/plugins/) · [Plugin-Konfiguration](https://openbao.org/docs/configuration/plugins/) · [Self-Init](https://openbao.org/docs/configuration/self-init/) · [JWT/OIDC-Auth](https://openbao.org/docs/auth/jwt/) · [PKI-API](https://openbao.org/docs/api/secret/pki/) · [Transit-API](https://openbao.org/docs/api/secret/transit/) · [LDAP-Secrets](https://openbao.org/docs/secrets/ldap/) · [Databases](https://openbao.org/docs/secrets/databases/) · [PostgreSQL-Plugin](https://openbao.org/docs/secrets/databases/postgresql/) · [Kubernetes-Engine](https://openbao.org/docs/secrets/kubernetes/) · [PostgreSQL-Storage](https://openbao.org/docs/configuration/storage/postgresql/) · [Helm-Chart](https://openbao.org/docs/platform/k8s/helm/) · [Advisory Watch 2.7.2](https://buttondown.com/openbao-advisory-watch/archive/openbao-security-fixes-in-272/)

**Guacamole:** [Release 1.6.0](https://guacamole.apache.org/releases/1.6.0/) · [JSON-Auth](https://guacamole.apache.org/doc/gug/json-auth.html) · [Administration](https://guacamole.apache.org/doc/gug/administration.html) · [Docker](https://guacamole.apache.org/doc/gug/guacamole-docker.html) · [Build](https://guacamole.apache.org/doc/gug/guacamole-native.html) · [Configuring Guacamole](https://guacamole.apache.org/doc/gug/configuring-guacamole.html) · [ActiveConnection-API](https://guacamole.apache.org/doc/guacamole-ext/org/apache/guacamole/net/auth/ActiveConnection.html)

**Keycloak:** [26.8.2](https://www.keycloak.org/2026/11/keycloak-2682-released) · [Import/Export](https://www.keycloak.org/server/importExport) · [Reverse Proxy](https://www.keycloak.org/server/reverseproxy) · [Was ist neu in 26.8](https://skycloak.io/blog/whats-new-in-keycloak-26-8/) · [Advisory Watch 26.8.2](https://buttondown.com/keycloak-advisory-watch/archive/keycloak-security-fixes-in-2682-8042/)

**Go und PQC-Bibliotheken:** [Go 1.27 Release Notes](https://go.dev/doc/go1.27) · [Go-1.27-Blog](https://go.googlesource.com/website/+/refs/heads/master/_content/blog/go1.27.md) · [crypto/tls defaults.go](https://tip.golang.org/src/crypto/tls/defaults.go) · [x/crypto/ssh](https://go.googlesource.com/crypto/+/626e40fc986f72b464ecb2063e02e7923bf3025d/ssh/common.go) · [pgproto3](https://pkg.go.dev/github.com/jackc/pgx/v5@v5.3.1/pgproto3) · [go-mysql](https://docsearch.algolia.com/mcp/docs/repo/go-mysql-org/go-mysql) · [libssh 0.12.0](https://gitlab.com/libssh/libssh-mirror/-/tags/libssh-0.12.0)

**Plattform und Deployment:** [Compose-Profile](https://docs.docker.com/compose/how-tos/profiles/) · [Flux 2.9](https://fluxcd.io/blog/2026/06/flux-v2.9.0/) · [Flux-Blog (2.10)](https://v2-9.docs.fluxcd.io/blog/) · [Flux 2.7](https://v2-9.docs.fluxcd.io/blog/2025/09/flux-v2.7.0/) · [Flux OCI](https://v2-6.docs.fluxcd.io/flux/cheatsheets/oci-artifacts/) · [K3s 1.35-Notes](https://documentation.suse.com/en-us/cloudnative/k3s/latest/de/release-notes/v1.35.X.html) · [K3s-Releases](https://newreleases.io/project/github/k3s-io/k3s/release/v1.35.11%2Bk3s1) · [PostgreSQL 19](https://postgresql.org/about/news/postgresql-19-released-3449) · [PostgreSQL 18.7](https://www.postgresql.org/about/news/postgresql-187-1712-1616-1520-and-1425-released-3442/) · [nginx-News](https://sea.eastasia.cloudapp.azure.com/news.html) · [OpenSSL 3.5](https://www.openssl-library.org/news/openssl-3.5-notes/)

**Windows:** [TLS-Gruppen](https://learn.microsoft.com/en-us/windows/win32/secauthn/tls-supported-groups-in-windows-11-24h2-and-later) · [Enable-TlsEccCurve](https://learn.microsoft.com/en-us/powershell/module/tls/enable-tlsecccurve) · [Manage TLS](https://learn.microsoft.com/en-us/windows-server/security/tls/manage-tls) · [RDP und PQC](https://techcommunity.microsoft.com/blog/post-quantum-crypto-tech-blog/remote-desktop-protocol-and-pqc-tls-1-3-hybrid/4562178) · [Windows-PQC-FAQ](https://techcommunity.microsoft.com/blog/post-quantum-crypto-tech-blog/windows-tls-1-3-and-post-quantum-crypto-faq/4556389) · [AD CS ML-DSA](https://www.encryptionconsulting.com/windows-and-pqc/)

**Schwachstellen-Management und Abhängigkeiten:** [Renovate-Optionen](https://docs.renovatebot.com/configuration-options/) · [Renovate OSV-Alerts](https://github.com/renovatebot/renovate/discussions/23243) · [Trivy VEX](https://trivy.dev/docs/v0.53/supply-chain/vex/) · [Trivy sbom CLI](https://trivy.dev/docs/dev/references/configuration/cli/trivy_sbom/) · [govulncheck](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck) · [OSV querybatch](https://google.github.io/osv.dev/post-v1-querybatch) · [NVD-API](https://nvd.nist.gov/developers/vulnerabilities) · [CISA KEV Daten](https://github.com/cisagov/kev-data) · [FIRST EPSS-API](https://api.first.org/epss) · [EPSS API vs. CSV](https://www.safeguard.sh/resources/blog/epss-api-or-daily-csv-which-to-use)
