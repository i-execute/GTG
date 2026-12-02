# Typed codec borrowed decode benchmark

The four workload families are Message, Updates, `updates.difference`, and the `messages.messages` response used by `messages.getHistory`. Each fixture is encoded by the generated typed registry. Dynamic decoding uses the retained pinned dynamic registry with `DecodeZeroCopy`; typed decoding uses `DecodeBorrowed`.

The retained raw sequence is A/B/A/B with `-count=20`: dynamic A, typed A, dynamic B, typed B. `typed-ab-a.txt` and `typed-ab-b.txt` are `benchstat` reports. The normalized dynamic files differ only in benchmark labels so that each dynamic result has the same comparison key as its typed counterpart; raw results are retained unchanged.

The speed verdict threshold is a 95% confidence result whose typed median is at least 5% lower than dynamic, or a non-significant result no worse than 5%. The allocation gate is zero allocations/op for a borrowed hot decode.

A pass is stable for Message, Updates, and messages history: typed median time improves by 18% to 28% in both passes. `updates.difference` improves 7% in A and is statistically indistinguishable in B, so it meets the no-worse-than-5% threshold but not the stronger improvement threshold. Typed allocation counts are lower than the current dynamic decoder but remain nonzero: Message 3, Updates 4, `updates.difference` 7, and messages history 5 allocations/op. Therefore the zero-allocation borrowed-decode gate is not met by this generic reflection implementation.

No third-party codec is benchmarked or compared.
