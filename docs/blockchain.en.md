# Blockchain in Chase: what fits, what it adds and what is rejected

[Versión en español](blockchain.md)

> **Verdict in one sentence:** from blockchain technology, Chase benefits
> from **verifiable trust without an intermediary** —signed identity, hash
> chains, public anchoring of roots, machine-to-machine payments and an
> agent registry— and not from speculation: **no token of its own, no
> NFTs, no personal data on-chain and no dependency on any network to
> work**.

Chase was born to spend almost nothing and run on humble hardware, with
no mandatory server. Any blockchain piece that enters must pass that same
gate: free or nearly free, off by default if it touches the network, no
custody of other people's money, and a license that allows monetizing
tomorrow (see [licencias-monetizacion.md](licencias-monetizacion.md)).

## The farm example

Think of the farm's account book. Today a page can be torn out and nobody
notices. With a **hash chain**, every line carries the fingerprint
(SHA-256) of the previous line: if someone deletes or changes an old
line, every later fingerprint stops matching and the fraud shows up on
verification. That needs no blockchain and no internet: it is local math,
at zero tokens.

Blockchain adds exactly one extra thing: **a witness nobody controls**.
Every so often the summary fingerprint of the whole book (the Merkle
root) is anchored to Bitcoin for free through OpenTimestamps: thousands
of fingerprints travel in a single transaction, so it costs zero and
needs no wallet and no gas. Afterwards, not even the disk owner can
rewrite the book unnoticed, because the old fingerprint already sits in a
public block. Only a salted 32-byte fingerprint ever leaves: **never the
content, never personal data**.

## What is adopted, what is experimented with and what is rejected

| Piece | Verdict | What it does for Chase | Cost |
|---|---|---|---|
| Signed hash chain (`internal/chainlog`) | ✅ Adopt | Mission, budget and audit ledger proof against silent edit/deletion; signed subagent work receipts and swarm votes | 0, local, offline |
| `did:key` Ed25519 identity | ✅ Adopt | Each Chase instance signs its work with an identity verifiable with no server and no registry; basis for receipts and reputation | 0, Go standard library |
| OpenTimestamps anchoring to Bitcoin | ✅ Adopt, opt-in | Free public witness of the ledger root, a manuscript or a release; proof of existence at a date | Free, no account, no wallet |
| ERC-8004 agent card | ✅ Adopt the card; on-chain registration later | Agent-to-agent discovery: who Chase is, which services it offers (MCP/A2A/web) and which trust models it supports | Card is free; on-chain registration costs gas and needs owner approval |
| x402 payments (HTTP 402 + stablecoin) | 🧪 Experiment behind policy | Chase pays cents for a datum or an API with no account or subscription, and a client Chase charges per request | Real micropayments: only with a pre-approved ceiling and confirmation |
| ERC-8004 reputation/validation | 🧪 Experiment | Public client and validator signals about an agent; useful once there are managed agents for clients | Gas per signal; Sybil risk; standard still a draft |
| C2PA provenance + anchoring | 🧪 Experiment | Signed manifest inside books/videos + fingerprint anchored outside: authorship and date without depending on a platform | 0 with OpenTimestamps |
| Sigstore/Rekor for releases | 🧪 Experiment | Installer signing transparency, on top of today's `SHA256SUMS` | Free (OpenSSF public infrastructure) |
| Chase's own token | ❌ Reject | Adds no function; adds legal risk, speculation and distraction | — |
| Book or identity NFTs | ❌ Reject | Authorship is proven with hash + signature + DOI/Zenodo; an NFT proves no rights and costs more | — |
| Decentralized inference (Bittensor/Akash and similar) | ❌ Reject for now | More latency, no SLA and irregular quality versus a cheap API or Chase's own local model; contradicts the efficiency north star | — |
| Memory, personal or field data on-chain | ❌ Reject always | Public means permanent: never names, farms, internal codes or conversations on a chain | — |
| Smart-contract custody/escrow | ❌ Reject for now | Custodying client money demands legal and security review that is not justified today | — |
| DAO/token governance | ❌ Reject | Chase has an owner and judgment; it needs no speculator voting | — |

## How it fits each part of the system

```mermaid
flowchart LR
    subgraph Local["On your machine, offline, zero tokens"]
        ID[did:key identity<br/>Ed25519] --> LOG[Hash chain<br/>missions · budget · audit]
        SW[Swarm and subagents] -->|signed receipts| LOG
        PL[Plasmids/skills] -->|hash + signature| LOG
        LOG --> ROOT[Merkle root]
    end
    ROOT -->|salted fingerprint only, opt-in| OTS[OpenTimestamps<br/>Bitcoin anchoring, free]
    ID --> CARD[ERC-8004 card<br/>agent discovery]
    CARD -.->|future registration, with approval| REG[On-chain registry<br/>identity · reputation]
    X[x402: HTTP 402 offer] --> POL[Spend policy<br/>ceiling + confirmation]
    POL -.->|never pays alone| PAY[Stablecoin payment<br/>with chain receipt]
```

- **Ledger and missions:** every closed mission, budget spend and
  consequential action leaves a signed line. Verifying the chain is local
  and detects edit, deletion and reordering.
- **Swarm and subagents:** each subagent returns a signed receipt (task,
  result hash, role). The bacterial quorum already votes; now the vote
  carries proof of who said what, feeding reputation without inventing a
  token.
- **Bacterial design:** a plasmid (a skill travelling between Chase
  instances) travels with the issuer's hash and signature: if someone
  swaps the skill on the way, the signature stops matching. That is the
  defense against skill and connector *rug pulls*.
- **Books and work:** manuscript fingerprint anchored with
  OpenTimestamps + DOI on Zenodo + author signature. It complements,
  never replaces, legal registration (DNDA/ISBN when the author decides).
  The chain proves that exact file existed at that date; by itself it
  proves neither legal authorship nor content truth.
- **Releases:** each version's `SHA256SUMS` root can be anchored the same
  way, and Sigstore/Rekor can record installer signing in a public
  transparency log.
- **Donations:** crypto channels already exist by the author's decision.
  Blockchain changes nothing here: it is documented and declared as it
  should be (see the Colombia note below).
- **Managed agents for clients (future):** ERC-8004 card so a client can
  discover and evaluate the agent, signed receipts for every job and,
  only with legal review, per-request charging with x402.
- **Field work and traceability:** a lot's or delivery document's
  fingerprint can be anchored to prove date and integrity **without
  publishing any data**: no names, no farms, no internal codes leave the
  machine. The salted fingerprint reveals nothing about the content.

## What is already built and tested

Package `internal/chainlog`, Go standard library only, zero new
dependencies:

- Ed25519 identity with a `did:key` that resolves with no network.
- Signed JSONL chain: verification detects edit, deletion, reordering and
  forged signatures; opening a tampered chain fails loudly instead of
  extending it.
- Merkle root and inclusion proofs: prove one line without revealing the
  others.
- OpenTimestamps client: sends only the 32-byte digest to the free public
  calendars and stores the partial proofs.
- ERC-8004 agent card generated from the identity.
- x402 offer parser + spend policy: the zero policy **never pays**;
  everything returns for owner confirmation, like every consequential
  action in Chase.

Honest status: the package is tested as a library and ships in the next
joint release with regenerated installers; it is not yet wired into the
daily mission flow and anchors nothing on its own. None of this spends
money, moves funds or publishes data.

## Risks and limits, unvarnished

- **The chain proves integrity and date, not truth.** False data recorded
  stays false (the oracle problem). Verification against the source
  still rules.
- **Lost key = lost identity.** The Ed25519 seed is kept like an API key:
  0600 file, owner backup, never in GitHub or chat.
- **Anchored means permanent.** Salted fingerprints only; never content
  or personal data. Not even an unsalted hash of guessable data.
- **ERC-8004 is a young draft.** The card is useful now; on-chain
  registration waits for the standard to settle and for an explicit owner
  decision, because it costs gas and open reputation suffers Sybil
  attacks (fake accounts inflating each other).
- **x402 moves real money.** Per-request ceiling, allowed networks,
  confirmation above the threshold and a signed receipt for every
  payment. With no pre-approved policy, Chase always asks.
- **Colombia:** crypto assets are not legal tender; the DIAN treats them
  as intangible assets that form part of one's patrimony, whose sale can
  generate income or occasional gain depending on holding time. Donations
  or stablecoin payments are declared like any income. This is general
  information, not tax advice.

## Roadmap with gates

1. **Phase 0 (done):** tested library + this documentation.
2. **Phase 1:** wire the chain into the real mission/budget ledger in the
   joint release; natural-language command "verify my chain" at zero
   tokens; manual opt-in anchoring "anchor my chain".
3. **Phase 2:** signed subagent/swarm receipts and signed plasmids;
   ERC-8004 card served from the showcase site; anchoring of manuscripts
   and release roots.
4. **Phase 3 (only with adoption and legal review):** on-chain ERC-8004
   registration, public reputation and x402 charge/pay for client
   agents. Gate: demonstrated real use, not enthusiasm.

Metrics that rule: cost per anchor (goal: 0), local verification time,
zero personal data off the machine and zero payments without confirmation
outside the pre-approved envelope.

## Sources consulted (2026-12-16)

- ERC-8004 Trustless Agents, draft and three registries:
  https://eips-wg.github.io/EIPs/8004/ ·
  https://www.alchemy.com/overviews/erc-8004
- x402, open Apache-2.0 HTTP micropayment protocol:
  https://rnwy.com/learn/what-is-x402 ·
  https://www.spark.money/research/x402-protocol-ai-agent-payments
- OpenTimestamps, free Bitcoin anchoring:
  https://www.spark.money/tools/bitcoin-timestamp-server-explained ·
  https://research.dnzn.dev/technology/anchoring/
- Transparency logs versus blockchain (Sigstore/Rekor, CT):
  https://www.findas.org/blogs/articles/the-role-of-blockchain-in-cybersecurity ·
  https://agledger.ai/tamper-evident-logging/
- W3C DID identity and verifiable credentials:
  https://www.bitatlas.com/blog/agent-identity-blockchain-did-standards
- C2PA provenance and its relation to DLT/NFTs:
  https://spec.c2pa.org/specifications/specifications/1.2/guidance/_attachments/Guidance.pdf
- Decentralized inference, cost and reliability:
  https://www.misar.blog/@synor/articles/what-is-decentralized-ai
- Colombia/DIAN tax treatment of crypto assets:
  https://cryptonizate.com/impuestos/declarar-criptomonedas-dian-colombia/ ·
  https://ligalabogados.com/es/criptoactivos-declarar-renta-patrimonio-colombia
