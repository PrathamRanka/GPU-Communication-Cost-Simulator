# Copy Granularity Lab

A small Go tool that turns one finding from a recent distributed-inference paper into an experiment you can inspect and vary.

**Research:** Jason Miller, Alex Lozano, Haoxiang Huang, Amro Awad, and Noa Zilberman, [Characterizing Communication in Distributed Large Language Model Inference](https://arxiv.org/abs/2612.27520), December 16, 2026. See Sections 3 and 5, especially Figure 8.

## The question

Can an inference workload move fewer bytes but still issue far more GPU copy operations?

The paper measures KV-cache transfers from prefill workers to four decode GPUs in its disaggregated-serving experiment:

| Model | KV data transferred | Copies per GB | Average copy size |
|---|---:|---:|---:|
| DeepSeek-V3 | 22.22 GB | 7,468 | 133.9 KB |
| Qwen3-235B | 14.94 GB | 244,141 | 4.096 KB |

Derived from the rounded values, Qwen moves **32.8% fewer bytes** but issues approximately **22× as many total copy operations**. The copy count is estimated as `data_gb × copies_per_gb`.

## Run it

Requires Go 1.23 or newer. No third-party Go dependencies.

```bash
go run ./cmd/copycost -profile paper
```

Expected core output:

```text
MODEL               DATA (GB)   AVG COPY (KB)    COPIES / GB     TOTAL COPIES
DeepSeek-V3             22.22         133.900          7,468          165,939
Qwen3-235B              14.94           4.096        244,141        3,647,467

Qwen moves 32.8% fewer bytes, but generates 21.98x as many total copy operations.
```

Compare equal data volumes while changing only granularity. This is a synthetic scenario, not a paper measurement:

```bash
go run ./cmd/copycost -profile same-bytes
```

Try your own profile:

```bash
go run ./cmd/copycost -profile custom \
  -data-gb 16 \
  -copies-per-gb 50000 \
  -avg-copy-kb 20
```

Export results:

```bash
go run ./cmd/copycost -profile paper -csv results.csv
go run ./cmd/copycost -profile paper -json
```

Run tests:

```bash
go test ./...
```

## Optional first-order cost model

The default command reports paper-derived transfer statistics only. Add `-simulate` to explore assumptions:

```bash
go run ./cmd/copycost -profile paper -simulate \
  -bandwidth-gbps 100 -submit-us 2.2 -in-flight 4
```

It reports two quantities separately:

1. **Data-transfer floor** = decimal GB / assumed effective bandwidth in GB/s.
2. **Serialized submission budget** = derived copy count × assumed per-copy submission cost / assumed independent submission lanes.

These are deliberately simple estimates, not measured end-to-end latency. The defaults are user-controlled assumptions. The paper reports median CUDA submission times of 2.15–2.24 µs across its tested models, but a median submission time alone cannot predict runtime.

**This project is not a GPU benchmark and does not reproduce the paper's runtime.** Real transfers overlap. CUDA submission, command-buffer waits, queues, topology, concurrency, runtime scheduling, memory registration and compute/communication overlap all matter. Do not add the two estimates and present the sum as wall-clock latency.

The paper separately reports 29.30 seconds of summed CUDA API time across four workers for Qwen3-235B, including 15.48 seconds of command-buffer waits. This tool does not attempt to reconstruct that measurement.

## What this experiment demonstrates

Total bytes are not enough to describe a communication workload. Transfer granularity and operation count matter too. The paper also finds that prefill contributes most collective communication bytes, while decode contributes most collective calls in its disaggregated workloads.

## Possible next experiments

- Add per-worker queues and configurable queue depth.
- Model asynchronous completion and bounded in-flight operations.
- Compare coalescing strategies while keeping total payload fixed.
- Replay real Nsight Systems traces instead of aggregate profiles.
- Measure how transfer granularity interacts with NVLink topology and the serving runtime.

## Citation

Miller et al., *Characterizing Communication in Distributed Large Language Model Inference*, arXiv:2612.27520 (2026). https://arxiv.org/abs/2612.27520
