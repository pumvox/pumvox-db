import re

from pumvox import cast_of, frame_of, roles_of

TRADES = [
    {"t": 0, "buy": True, "usd": 10, "px": 0.001, "amt": 10000, "w": "dev", "mev": False},
    {"t": 10, "buy": True, "usd": 50, "px": 0.004, "amt": 12500, "w": "whale", "mev": False},
    {"t": 20, "buy": False, "usd": 40, "px": 0.01, "amt": 4000, "w": "dev", "mev": False},
    {"t": 30, "buy": False, "usd": 5, "px": 0.002, "amt": 2500, "w": "x", "mev": False},
]


def test_draws_height_lines_of_width_cells_with_the_price_axis():
    lines = frame_of(TRADES, width=20, height=6, color=False)
    assert len(lines) == 6
    assert re.search(r"\$0\.010 │", lines[0])
    for line in lines:
        assert len(line.split("│")[1]) == 20


def test_a_frame_stops_at_up_to_and_marks_each_role_once():
    cast = cast_of(TRADES, dev="dev")
    early = "\n".join(frame_of(TRADES, width=20, height=6, color=False, up_to=5))
    assert len(re.findall(r"[■█▪·DW]", early)) == 1
    whole = "\n".join(frame_of(TRADES, width=20, height=6, color=False, roles=roles_of(cast)))
    assert whole.count("D") == 1


def test_colour_codes_appear_only_when_asked():
    assert "\x1b[38;2;63;155;255m" in "".join(frame_of(TRADES, width=10, height=4))
    assert "\x1b[" not in "".join(frame_of(TRADES, width=10, height=4, color=False))


def test_the_same_frames_the_typescript_sdk_draws():
    # printed by frameOf in sdk/typescript for the same trades
    assert frame_of(TRADES, width=20, height=6, color=False, roles=roles_of(cast_of(TRADES, dev="dev"))) == [
        "    $0.010 │             D      ",
        "           │                    ",
        "           │      W             ",
        "           │                   ▪",
        "           │                    ",
        "   $0.0010 │▪                   ",
    ]
    dim, buy, sell, end = "\x1b[38;2;160;168;233m", "\x1b[38;2;63;155;255m", "\x1b[38;2;255;59;78m", "\x1b[0m"
    assert frame_of(TRADES, width=12, height=4) == [
        dim + "    $0.010" + end + " │        " + sell + "█" + end + "   ",
        dim + "          " + end + " │    " + buy + "█" + end + "       ",
        dim + "          " + end + " │           " + sell + "▪" + end,
        dim + "   $0.0010" + end + " │" + buy + "▪" + end + "           ",
    ]
