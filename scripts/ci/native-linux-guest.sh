#!/usr/bin/env bash
# Run real kernel VPN tests in a disposable Linux guest, retaining its serial
# console even if the guest kernel stalls. Never touch production services.
set -euo pipefail
mode="${1:?expected l2tp, combined or network-intelligence}"
case "$mode" in l2tp|combined|network-intelligence) ;; *) exit 2 ;; esac
[ "$(id -u)" -eq 0 ] || { echo 'Run as root' >&2; exit 2; }
: "${RUNNER_TEMP:?}"
if [ "$mode" = network-intelligence ]; then
  : "${ANTIMAGE_NI_TEST_BINARY:?}"
  : "${ANTIMAGE_NI_RESOURCE_TEST_BINARY:?}"
  : "${ANTIMAGE_NI_NODE_TEST_BINARY:?}"
  : "${ANTIMAGE_NI_NODE_RESOURCE_TEST_BINARY:?}"
else
  : "${ANTIMAGE_L2TP_TEST_BINARY:?}"
  : "${ANTIMAGE_L2TP_PANEL_TEST_BINARY:?}"
  : "${ANTIMAGE_L2TP_API_TEST_BINARY:?}"
  : "${ANTIMAGE_NODE_HELPER_BINARY:?}"
fi
test -c /dev/kvm || { echo 'KVM is required for the native Linux guest' >&2; exit 1; }
root="$(mktemp -d "$RUNNER_TEMP/native-linux-guest.XXXXXX")"
evidence="$RUNNER_TEMP/antimage-guest-failure"
mkdir -p "$evidence" "$root/package/scripts" "$root/package/bin"
vm_pid=''
test_pid=''
cleanup() {
  local rc=$?
  trap - EXIT
  if [ -n "$vm_pid" ]; then
    kill -TERM "$vm_pid" 2>/dev/null || true
    for _ in $(seq 1 50); do
      state="$(ps -o stat= -p "$vm_pid" 2>/dev/null | tr -d ' ' || true)"
      if [ -z "$state" ] || [[ "$state" == Z* ]]; then break; fi
      sleep .1
    done
    kill -KILL "$vm_pid" 2>/dev/null || true
    wait "$vm_pid" 2>/dev/null || true
  fi
  if [ -n "$test_pid" ]; then
    kill -TERM "$test_pid" 2>/dev/null || true
    kill -KILL "$test_pid" 2>/dev/null || true
    wait "$test_pid" 2>/dev/null || true
  fi
  # The image and SSH key are disposable, never evidence artifacts.
  rm -f -- "$root/key" "$root/key.pub" "$root/disk.qcow2" "$root/seed.img" "$root/base.img"
  chmod -R a+rX "$evidence"
  exit "$rc"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM HUP
image='https://cloud-images.ubuntu.com/jammy/20261025/jammy-server-cloudimg-amd64.img'
curl --fail --location --retry 3 "$image" -o "$root/base.img"
echo "58be26aa7452f3005a4f7370a43928bfb33a7f35a77a8f3b264bf00266a17ca0  $root/base.img" | sha256sum -c -
qemu-img create -f qcow2 -F qcow2 -b "$root/base.img" "$root/disk.qcow2" 16G
ssh-keygen -q -t ed25519 -N '' -f "$root/key"
cat >"$root/user-data" <<EOF
#cloud-config
disable_root: false
ssh_pwauth: false
users:
  - name: root
    lock_passwd: true
    ssh_authorized_keys:
      - $(cat "$root/key.pub")
EOF
printf 'instance-id: antimage-native\nlocal-hostname: antimage-native\n' >"$root/meta-data"
cloud-localds "$root/seed.img" "$root/user-data" "$root/meta-data"
port="$(python3 -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1",0)); print(s.getsockname()[1]); s.close()')"
memory=3072
if [ "$mode" = network-intelligence ]; then memory=2048; fi
qemu-system-x86_64 -enable-kvm -cpu host -smp 2 -m "$memory" -display none -no-reboot \
  -serial "file:$evidence/serial.log" \
  -drive "file=$root/disk.qcow2,format=qcow2,if=virtio" \
  -drive "file=$root/seed.img,format=raw,if=virtio" \
  -netdev "user,id=net0,host=10.31.0.1,net=10.31.0.0/24,hostfwd=tcp:127.0.0.1:$port-:22" -device virtio-net-pci,netdev=net0 \
  >"$evidence/qemu.log" 2>&1 &
vm_pid=$!
ssh_args=(-i "$root/key" -p "$port" -o BatchMode=yes -o StrictHostKeyChecking=yes
  -o UserKnownHostsFile="$root/known_hosts" -o ConnectTimeout=5)
# Trust only the fresh guest's host key, obtained through its local forwarded
# port. This key and port are never reused for a production host.
ready=0
for _ in $(seq 1 120); do
  kill -0 "$vm_pid" 2>/dev/null || { cat "$evidence/qemu.log"; exit 1; }
  if ssh-keyscan -T 2 -p "$port" 127.0.0.1 >"$root/known_hosts" 2>/dev/null &&
    ssh "${ssh_args[@]}" root@127.0.0.1 'test -f /var/lib/cloud/instance/boot-finished'; then ready=1; break; fi
  sleep 2
done
[ "$ready" -eq 1 ] || { tail -100 "$evidence/serial.log"; exit 1; }
ssh "${ssh_args[@]}" root@127.0.0.1 'set -eu; uname -a; apt-get update; DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends iproute2 iptables nftables iputils-ping tcpdump ppp xl2tpd strongswan pptp-linux pptpd wireguard-tools openvpn openssl netcat-openbsd python3 "linux-modules-extra-$(uname -r)"' \
  2>&1 | tee "$evidence/provision.log"
cp -a scripts/ci "$root/package/scripts/"
if [ "$mode" = network-intelligence ]; then
  install -m 0755 "$ANTIMAGE_NI_TEST_BINARY" "$root/package/bin/networkintelligence.test"
  install -m 0755 "$ANTIMAGE_NI_RESOURCE_TEST_BINARY" "$root/package/bin/networkintelligence-resource.test"
  install -m 0755 "$ANTIMAGE_NI_NODE_TEST_BINARY" "$root/package/bin/nodeagent.test"
  install -m 0755 "$ANTIMAGE_NI_NODE_RESOURCE_TEST_BINARY" "$root/package/bin/nodeagent-resource.test"
  if [ -n "${ANTIMAGE_NI_API_TEST_BINARY:-}" ]; then
    : "${ANTIMAGE_NI_NODE_BINARY:?}"
    install -m 0755 "$ANTIMAGE_NI_API_TEST_BINARY" "$root/package/bin/api.test"
    install -m 0755 "$ANTIMAGE_NI_NODE_BINARY" "$root/package/bin/node"
    : "${ANTIMAGE_NI_SYSTEMD_NODE_BINARY:?}"
    install -m 0755 "$ANTIMAGE_NI_SYSTEMD_NODE_BINARY" "$root/package/bin/antimage-node"
    mkdir -p "$root/package/dashboard/node_modules/@playwright" "$root/package/dashboard/e2e"
    cp -a dashboard/build "$root/package/dashboard/"
    cp -a dashboard/e2e/network-intelligence-live.mjs "$root/package/dashboard/e2e/"
    cp -a dashboard/node_modules/playwright dashboard/node_modules/playwright-core "$root/package/dashboard/node_modules/"
    cp -a dashboard/node_modules/@playwright/test "$root/package/dashboard/node_modules/@playwright/"
  fi
else
  install -m 0755 "$ANTIMAGE_L2TP_TEST_BINARY" "$root/package/bin/nodeagent.test"
  install -m 0755 "$ANTIMAGE_L2TP_PANEL_TEST_BINARY" "$root/package/bin/nodecontroller.test"
  install -m 0755 "$ANTIMAGE_L2TP_API_TEST_BINARY" "$root/package/bin/api.test"
  install -m 0755 "$ANTIMAGE_NODE_HELPER_BINARY" "$root/package/bin/node-helper"
fi
cat >"$root/package/run.sh" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail
cd /root/antimage-native
export RUNNER_TEMP="$PWD/evidence"
mkdir -p "$RUNNER_TEMP"
if [ "$1" = network-intelligence ]; then
  # This marker exists only in the fresh disposable VM created above.
  touch /run/antimage-disposable-network-lab
  export ANTIMAGE_WIREGUARD_NI_E2E=1 ANTIMAGE_CAPTURE_E2E=1
  export ANTIMAGE_NI_TEST_NODE_ADDRESS="$(ip -o -4 addr show scope global | awk '$2 != "lo" { split($4, address, "/"); if (address[1] != "") { print address[1]; exit } }')"
  test -n "$ANTIMAGE_NI_TEST_NODE_ADDRESS" || { echo 'Disposable guest has no global IPv4 address' >&2; exit 1; }
  if [ -x bin/api.test ]; then
    export PATH="$PWD/bin:$PATH"
    export ANTIMAGE_NI_BROWSER_PANEL_TEST="$PWD/bin/api.test"
    export ANTIMAGE_NI_BROWSER_DASHBOARD="$PWD/dashboard"
    export ANTIMAGE_DISPOSABLE_GUEST=1
    export ANTIMAGE_NI_SYSTEMD_NODE="$PWD/bin/antimage-node"
    node dashboard/node_modules/playwright/cli.js install --with-deps chromium
  fi
  bin/networkintelligence.test -test.run '^TestCaptureLoopbackRealTCPUDP$' -test.count=20 -test.v
  bin/networkintelligence.test -test.v
  ANTIMAGE_NI_RESOURCE_E2E=1 ANTIMAGE_NI_RESOURCE_PACED=1 \
    bin/networkintelligence-resource.test -test.run '^TestCaptureResourceComparison$' -test.v \
    | tee evidence/network-intelligence-resource.log
  bin/api.test -test.v -test.run '^TestNetworkOptimizationAuditRollbackIsIdempotent$'
  bin/nodeagent.test -test.v -test.run 'TestNetworkIntelligence|TestNetworkInfrastructure|TestNetworkHistory'
  bin/nodeagent-resource.test -test.run '^$' -test.bench '^BenchmarkNetworkHistorySamplerUDP$' -test.benchmem -test.benchtime=1s \
    | tee evidence/network-intelligence-udp-history-resource.log
  ANTIMAGE_NI_WG_RESOURCE_E2E=1 bin/nodeagent-resource.test -test.run '^TestNetworkIntelligenceWireGuardForwardingResourceComparison$' -test.v \
    | tee evidence/network-intelligence-wireguard-forwarding-resource.log
  ANTIMAGE_NI_WG_RESOURCE_E2E=1 ANTIMAGE_NI_WG_HISTORY_RESOURCE_E2E=1 bin/nodeagent-resource.test \
    -test.run '^TestNetworkIntelligenceWireGuardHistoryResourceComparison$' -test.v \
    | tee evidence/network-intelligence-wireguard-history-resource.log
  ANTIMAGE_NI_WG_RESOURCE_E2E=1 ANTIMAGE_NI_WG_PROFILE=1 bin/nodeagent-resource.test \
    -test.run '^TestNetworkIntelligenceWireGuardForwardingResourceComparison$' -test.v \
    -test.cpuprofile=evidence/wireguard-collector.cpu.pprof \
    -test.memprofile=evidence/wireguard-collector.heap.pprof \
    | tee evidence/network-intelligence-wireguard-profile.log
  exit
fi
export ANTIMAGE_L2TP_TEST_BINARY="$PWD/bin/nodeagent.test"
export ANTIMAGE_L2TP_PANEL_TEST_BINARY="$PWD/bin/nodecontroller.test"
export ANTIMAGE_L2TP_API_TEST_BINARY="$PWD/bin/api.test"
export ANTIMAGE_NODE_HELPER_BINARY="$PWD/bin/node-helper"
export ANTIMAGE_WIREGUARD_TEST_BINARY="$ANTIMAGE_L2TP_TEST_BINARY"
export ANTIMAGE_OPENVPN_TEST_BINARY="$ANTIMAGE_L2TP_TEST_BINARY"
export ANTIMAGE_VPN_PANEL_TEST_BINARY="$ANTIMAGE_L2TP_PANEL_TEST_BINARY"
export ANTIMAGE_VPN_API_TEST_BINARY="$ANTIMAGE_L2TP_API_TEST_BINARY"
export ANTIMAGE_PPTP_TEST_BINARY="$ANTIMAGE_L2TP_TEST_BINARY"
export ANTIMAGE_PPTP_PANEL_TEST_BINARY="$ANTIMAGE_L2TP_PANEL_TEST_BINARY"
export ANTIMAGE_PPTP_API_TEST_BINARY="$ANTIMAGE_L2TP_API_TEST_BINARY"
python3 scripts/ci/test-native-isolated-run.py
if [ "$1" = combined ]; then python3 scripts/ci/native-isolated-run.py bash scripts/ci/native-vpn-drivers.sh; fi
python3 scripts/ci/native-isolated-run.py bash scripts/ci/native-l2tp-driver.sh
if [ "$1" = combined ]; then python3 scripts/ci/native-isolated-run.py bash scripts/ci/native-pptp-driver.sh; fi
EOF
tar -C "$root/package" -cf - . | ssh "${ssh_args[@]}" root@127.0.0.1 'mkdir -p /root/antimage-native; tar -C /root/antimage-native -xf -'
set +e
ssh "${ssh_args[@]}" root@127.0.0.1 "bash /root/antimage-native/run.sh $mode" >"$evidence/test.log" 2>&1 &
test_pid=$!
while kill -0 "$test_pid" 2>/dev/null; do
  if ! kill -0 "$vm_pid" 2>/dev/null || grep -Eq 'Kernel panic|BUG: soft lockup|watchdog:.*hard LOCKUP' "$evidence/serial.log"; then
    echo 'Guest kernel failed; retaining serial console evidence' >&2
    tail -100 "$evidence/serial.log"
    kill -TERM "$test_pid" 2>/dev/null
    break
  fi
  sleep 1
done
wait "$test_pid"
rc=$?
test_pid=''
cat "$evidence/test.log"
set -o pipefail
ssh "${ssh_args[@]}" root@127.0.0.1 \
  'tar -C /root/antimage-native/evidence -cf - .' |
  tar -C "$evidence" -xf -
set -e
exit "$rc"
