# Logical CPU interval observations

The existing opt-in infrastructure sampler reads optional `/proc/stat` CPU
counters alongside network observations. No additional worker or packet-path
operation is introduced. Existing aggregate reported CPU/resource telemetry
retains its own source/window; the new table labels its observation interval.
At most128 logical CPUs and a1MiB input are read. CPU-source failure omits only
CPU evidence, preserving independent network counters.

For each logical CPU, differences of user/nice/system/idle/iowait/irq/softirq/
steal counters form the denominator. Guest counters are not added a second time.
Execution excludes idle, iowait and steal. SoftIRQ is a subset of execution,
not an extra component to add to that percentage. First/missing/reset/overflow,
unchanged tick totals, backward timestamps and intervals over60s have no CPU
percentage. Raw ticks are never exposed as network events/s. A backwards Sample
also cannot return cached future evidence. Missing/invalid UI values show N/A.

I/O wait is explicitly described as approximate kernel accounting and is not a
proof of a bottleneck or cause of game lag. The kernel documents that iowait can
even decrease: [Linux5.15 procfs documentation](https://docs.kernel.org/5.15/filesystems/proc.html).
Such a decrease invalidates the interval rather than creating a negative rate.

Local validation: full node suite26.138s, TypeScript/lint, all10 Network
Intelligence Playwright cases26.2s, Linux cross-build and independent read-only
source review pass. Final production build passes and compiled JS/locales match
the final help text. These are kernel-visible CPU observations, not per-process
or container-quota measurements. The new actual procfs test runs only in the explicitly
marked disposable Linux guest, reads two real samples and validates percentages
and backward-cache behavior. Its execution and current-source forwarding
benchmarks remain mandatory CI gates; compilation is not runtime evidence.
