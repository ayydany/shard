"""One adapter per desktop. `base.Adapter` says what each has to provide."""
from __future__ import annotations

import sys

from ..core import ShardError
from .base import Adapter


def current(platform: str = sys.platform) -> Adapter:
    if platform == "darwin":
        from .macos import MacOS

        return MacOS()
    if platform.startswith("linux"):
        from .kde import Kde

        return Kde()
    raise ShardError(f"Shard has no adapter for {platform} yet.")
