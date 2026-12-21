#!/usr/bin/env python3
from pathlib import Path

for scope in ("cluster", "namespaced"):
    path = Path(scope) / "castai/v1alpha1/zz_scalingpolicy_types.go"
    source = path.read_text()
    tag = 'json:"stabilizationWindowSeconds"'
    replacement = 'json:"stabilizationWindowSeconds,omitzero"'
    if source.count(replacement) == 3 and tag not in source:
        continue
    if source.count(tag) != 3 or replacement in source:
        raise ValueError(f"{path}: expected the scale-down window in parameters, init parameters and observation")
    temporary = path.with_suffix(".tmp")
    temporary.write_text(source.replace(tag, replacement))
    temporary.chmod(path.stat().st_mode)
    temporary.replace(path)
