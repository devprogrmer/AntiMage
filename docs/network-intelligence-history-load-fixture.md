# Sustained WireGuard history sampling fixture

`TestNetworkIntelligenceWireGuardHistoryResourceComparison` supplements the
unchanged unpaced OFF/ON forwarding benchmark. It uses only the same explicitly
marked disposable Linux VM, fixture-owned namespaces, WireGuard links and routes.
It requires both `ANTIMAGE_NI_WG_RESOURCE_E2E=1` and
`ANTIMAGE_NI_WG_HISTORY_RESOURCE_E2E=1`; ordinary tests do not enable it.

Three paired OFF/ON trials each exchange 5000 real encrypted request/reply
datagrams. Every datagram remains 1024 bytes, with the existing 64-request batch,
50ms reply deadline, zero-loss oracle and exact 10000 captured/published packets
in ON trials. The separate history scenario spaces batches across six seconds
so the production five-second background timer must execute during live traffic.
The original unpaced Python client and echo loop retain their original hot-path
operations and are still executed independently.

History-mode packets are STUN Binding headers with matching transaction IDs,
XOR-MAPPED-ADDRESS responses and bounded PADDING attributes as described in
[RFC 5780 section 7.6](https://www.rfc-editor.org/rfc/rfc5780.html#section-7.6).
The fixture implements the required exchange for transaction timing, not a full
public STUN/NAT-discovery service or a game client. Only its isolated peer's
request address is encoded in its reply. Nothing is transmitted to an external
server. Matching the shared protocol is not game recognition.

ON trials use the real both-flags-gated Node Agent background sampler and the
same live capture tracker. After stopping/joining the sampler, reading retained
history with no live flows must find correctly scoped, positive measured UDP
transaction timing and unavailable packet loss. That final read cannot create
the samples being asserted. Reported fields include actual retained sample count,
history JSON bytes, CPU, heap, RSS, packet rate, loss and capture/NIC drops.

This paced fixture measures resource cost and capture completeness while the
timer runs; its pacing-limited throughput must not be interpreted as peak
forwarding capacity or proof of zero performance impact. It does not yet measure
panel persistence/SQL load, multi-user TCP concurrency, systemd recovery or an
actual game executable. Keep those acceptance criteria distinct.

Local validation: Linux amd64 test-binary cross-compilation, Python program
syntax and exact datagram/header/transaction-ID layout passed. Actual privileged
Linux execution is pending CI; compile success is not a load-test pass.
