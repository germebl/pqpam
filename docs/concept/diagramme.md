# Diagramme zum Produktkonzept

Neu erstellt in M0 als Mermaid (die Originale lagen nur im Konzept-Artefakt vor). Grundlage sind die Texte in
[`produktkonzept.md`](produktkonzept.md), Abschnitte „Gesamtarchitektur“, „Zugriffsprotokolle“ und
„Schwachstellen-Management“.

## Zielarchitektur mit PQC-Status je Strecke

Legende: **PQ** = hybrides ML-KEM, intern zusätzlich ML-DSA-Zertifikate (eigene Komponenten);
**PQ?** = hängt von Fremdsoftware ab und wird im PQC-Konformitätstest (L3/L8) gemessen;
**klassisch** = bekannte Ausnahme, auf den Host bzw. Pod begrenzt.
Die interne gRPC-Steuerung durch den Core (Gateway, Access-Rolle, Recorder, Agents) ist zur Übersicht nicht gezeichnet.

```mermaid
flowchart LR
  subgraph Nutzer
    B[Browser]
    N["Native Clients<br/>OpenSSH ≥ 10, psql, kubectl"]
  end

  subgraph Edge["Rolle edge (DMZ)"]
    NG["nginx-Edge<br/>OpenSSL 3.5"]
    GW[pqpam-gateway]
  end

  subgraph Intern["internes Netz – mTLS, ML-DSA, hybrides ML-KEM"]
    CORE["pqpam-core + UI"]
    REC[pqpam-recorder]
    BAO["OpenBao 2.7<br/>PKI, SSH-CA, Secrets, Transit"]
    PG[(PostgreSQL 18)]
    IDP["Keycloak 26.8<br/>oder eigener OIDC-IdP"]
    subgraph Access["Rolle access – ein Pod/Host"]
      GWEB[Guacamole-Webapp]
      GUACD["guacd<br/>FreeRDP 3"]
      RELAY[pqpam-sshrelay]
    end
  end

  subgraph Ziele
    LNX["Linux<br/>OpenSSH ≥ 10"]
    WIN["Windows Server 2025<br/>Schannel"]
    DB[(PostgreSQL / MySQL)]
    K8S[Kubernetes-API]
  end

  B -- "TLS 1.3, X25519MLKEM768 (PQ)" --> NG
  N -- "SSH mlkem768x25519 / TLS (PQ)" --> GW
  NG -- "PQ" --> CORE
  NG -- "PQ" --> GWEB
  NG -- "PQ" --> IDP
  CORE -- "PQ" --> BAO
  CORE -- "PQ" --> PG
  CORE -- "PQ" --> IDP
  GW -- "PQ" --> REC
  GUACD -- "PQ" --> REC
  REC -- "PQ" --> BAO
  GWEB -- "localhost" --> GUACD
  GUACD -- "SSH libssh2, klassisch, nur 127.0.0.1" --> RELAY
  RELAY -- "SSH mlkem768x25519-sha256 (PQ)" --> LNX
  GW -- "SSH mlkem768x25519-sha256 (PQ)" --> LNX
  GUACD -- "RDP über TLS 1.3 (PQ?)" --> WIN
  GW -- "TLS der Datenbank (PQ?)" --> DB
  GW -- "TLS des API-Servers (PQ?)" --> K8S

  classDef pqfraglich fill:#fff4c2,stroke:#b38f00;
  class WIN,DB,K8S pqfraglich;
```

## vuln-watch: vom täglichen Scan zum Security-Release

```mermaid
flowchart TD
  S["Täglich 14:00 UTC<br/>(nach EPSS-Veröffentlichung)"] --> INV["Inventar: SBOM je Image (CycloneDX)<br/>+ Komponenten-SBOM aus versions.yaml"]
  INV --> Q["Quellen abfragen<br/>Trivy, govulncheck, OSV querybatch,<br/>NVD-API 2.0, Hersteller-Advisories"]
  Q --> E["Anreichern: CISA KEV, FIRST EPSS,<br/>Exposure-Modell, Erreichbarkeit"]
  E --> K{"Einstufung<br/>security-policy.yaml"}
  K -- "P3: nicht betroffen" --> VEX["VEX not_affected<br/>Review durch zwei Personen"]
  K -- "P2" --> REG["nächstes reguläres<br/>Patch-Release (≤ 30 Tage)"]
  K -- "P0 / P1" --> FIX{"Fix verfügbar?"}
  FIX -- "nein" --> WAIT["waiting-for-fix<br/>Mitigation, VEX affected, Advisory<br/>Prüfung P0 1 h / P1 6 h / P2 24 h"]
  WAIT --> FIX
  FIX -- "ja" --> PR["Security-PR gegen versions.yaml<br/>Label security, ohne minimumReleaseAge"]
  PR --> T{"L0–L4, L3, L6<br/>grün?"}
  T -- "nein" --> ALARM["Bereitschaft alarmieren<br/>Mitigation bleibt aktiv"]
  ALARM --> WAIT
  T -- "ja" --> TYP{"Patch-Fix?"}
  TYP -- "ja" --> AUTO["automatischer Merge<br/>Release BOM YYYY.MM.n+1<br/>SBOM, VEX, Advisory"]
  TYP -- "nein (Minor/Major)" --> MAN["Release-Kandidat vorbereitet<br/>Freigabe durch Maintainer<br/>(P0: ≤ 24 h)"]
  AUTO --> BP["Backport auf unterstützte Releases"]
  MAN --> BP
```

Stand M0: Umgesetzt sind Inventar (SBOM für `images/base`), OSV querybatch und der Bericht
(`pkg/vulnwatch`, `cmd/vuln-watch`); Einstufung, Fix-Suche, Warten und Security-PRs folgen in M8.
