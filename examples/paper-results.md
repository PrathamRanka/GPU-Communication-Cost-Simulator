# Paper-derived inputs and calculations

Source: Miller et al., *Characterizing Communication in Distributed Large Language Model Inference*, arXiv:2612.27520, Section 5 / Figure 8.

| Model | KV transfer | Copies per GB | Average copy size | Derived total copies |
|---|---:|---:|---:|---:|
| DeepSeek-V3 | 22.22 GB | 7,468 | 133.9 KB | 165,939 |
| Qwen3-235B | 14.94 GB | 244,141 | 4.096 KB | 3,647,467 |

Calculations from rounded values:

- Data reduction: `1 - 14.94 / 22.22 = 32.76%`.
- DeepSeek-V3 total copies: `22.22 × 7,468 ≈ 165,939`.
- Qwen3-235B total copies: `14.94 × 244,141 ≈ 3,647,467`.
- Total copy-count ratio: `3,647,467 / 165,939 ≈ 21.98×`.

The source values cover KV-cache transfers across four decode GPUs in the measured disaggregated workload. They are not per-request figures. Derived totals are approximate because the published inputs are rounded.
