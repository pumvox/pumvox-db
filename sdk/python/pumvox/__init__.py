"""Read any pump.fun coin the way Pumvox films it: the four screens, the reel of real trades, the cast worked out from
them and the funders behind the top holders. A port of the TypeScript SDK; the cast engine gives the same answers."""

__version__ = "0.1.0"  # set before the imports below, the client sends it in its User-Agent

from .cast import cast_of, result_of, roles_of, wallets_of
from .client import DEFAULT_BASE, Pumvox, PumvoxError, is_mint
from .film import COLORS, frame_of
from .funders import clusters_of, people_of

__all__ = [
    "Pumvox",
    "PumvoxError",
    "DEFAULT_BASE",
    "is_mint",
    "cast_of",
    "roles_of",
    "wallets_of",
    "result_of",
    "clusters_of",
    "people_of",
    "frame_of",
    "COLORS",
    "__version__",
]
