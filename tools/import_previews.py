#!/usr/bin/env python3
# tools/import_previews.py
# System: arena-site
# Writes content/data/maps.yaml and copies gallery previews out of the Godot project's map_previews.zip.

import zipfile
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
ZIP = ROOT / "map_previews.zip"
OUT = ROOT / "static/img/maps"
YAML = ROOT / "content/data/maps.yaml"

# code, source key, name, author, teams, floor, span, availability, summary, notes
CTF = [
    ("CTF01", "CORE01", "Data Core Delta", "Al Dente", "3v3", "2,816 m²", "111.8 m", "Season draw",
     "A midfield fight is not a reason to give the run back. The outer walkways are the long way around.",
     ["Suggested size is 3v3. Season draws can use it."]),
    ("CTF02", "CORE02", "Phase Relay", "Collision", "6v6", "4,250 m²", "110.9 m", "Season draw", "", []),
    ("CTF03", "CORE03", "Avalon", "RoSKing", "6v6", "4,857 m²", "106.5 m", "Season draw",
     "The map Capture the Flag opens on. In Deathball the ball replaces the blue armor.",
     ["The game’s default CTF arena."]),
    ("CTF04", "CORE04", "Frozen Chaos", "Lexi Mayfield", "5v5", "4,167 m²", "102.7 m", "Season draw", "", []),
    ("CTF05", "CORE05", "Solar Station", "Collision", "8v8", "6,019 m²", "126.0 m", "Season draw",
     "Deathball also has a separate layout, CTF05B.", []),
    ("CTF06", "CORE06", "Circuit Course", "Infer", "6v6", "3,968 m²", "122.5 m", "Season draw", "", []),
    ("CTF07", "CORE07", "Hazzard Zone", "Al Dente", "2v2", "2,242 m²", "100.5 m", "Season draw", "", []),
    ("CTF08", "MAP08", "Something Epic", "Lexi Mayfield", "4v4", "3,797 m²", "91.0 m", "Season draw",
     "One of the two Capture the Flag championship venues, with Mephitic Waste.",
     ["From the stand, a rocket jump clears the front section. The rear upper route is the other way out."]),
    ("CTF09", "CORE09", "Obsidian Outpost", "Caution", "3v3", "2,519 m²", "119.9 m", "Season draw",
     "Volcanic ridges and a red galaxy. Craters erupt from midfield.", []),
    ("CTF10", "CORE10", "Closer", "Infer", "3v3", "3,383 m²", "77.7 m", "Season draw", "", []),
    ("CTF11", "CORE11", "Isolation", "RoSKing", "5v5", "2,679 m²", "144.4 m", "Season draw",
     "A rift hangs over the river. The flag-to-flag span is one of the longer runs in the 5v5 band.", []),
    ("CTF12", "SCHUTZEN", "Schutzen", "GaX", "7v7", "5,737 m²", "107.1 m", "Exhibition",
     "Exhibition only. Season draws skip it.", []),
    ("CTF13", "CORE13", "E.F.O.", "Infer", "3v3", "2,334 m²", "118.3 m", "Season draw", "", []),
    ("CTF14", "CORE39", "Carribean Catastrophe", "Caution", "7v7", "4,630 m²", "119.1 m", "Season draw",
     "The name is spelled the way the map has always been spelled.", []),
    ("CTF15", "CORE15", "Andromeda Installation", "RoSKing", "8v8", "5,290 m²", "145.5 m", "Season draw", "", []),
    ("CTF16", "CORET", "[CORE]T Facility", "Al Dente", "5v5", "3,423 m²", "115.6 m", "Season draw", "", []),
    ("CTF17", "CORE08", "Periphery of Phobos", "RoSKing and Al Dente", "5v5", "4,221 m²", "102.3 m", "Season draw",
     "Time the high route for the Soulsphere. Deathball has a separate layout at CTF17B.",
     ["A lowered platform can be called from below. At mid, the switch spoils a takeoff only when the lane is clear of teammates."]),
    ("CTF18", "CORE18", "The Chaos Encounter", "Shane", "2v2", "2,301 m²", "89.2 m", "Season draw", "", []),
    ("CTF19", "CORE19", "Wanderlust", "RoSKing", "6v6", "5,116 m²", "89.7 m", "Season draw",
     "The plasma path slopes from the rock shelf to the crest lift. Press Use on the down arrow to call it.", []),
    ("CTF20", "CORE20", "The Hex Core", "Infer", "8v8", "4,515 m²", "160.6 m", "Season draw", "", []),
    ("CTF21", "CORE21", "Duality", "RoSKing", "2v2", "2,201 m²", "103.9 m", "Season draw",
     "Contest the central Soulsphere from the upper walkway or by calling the lift.",
     ["Railguns sit on the upper circuit-board landings. Launchers are on the lower routes."]),
    ("CTF22", "CORE33", "Tundra Terminal", "Caution", "5v5", "3,863 m²", "112.4 m", "Season draw",
     "The flying arena TV is largest here, over the icefall in a break in the cavern roof.", []),
    ("CTF23", "ACIDTRIP", "Acid Trip", "RoSKing and Caution", "6v6", "6,018 m²", "84.0 m", "Season draw",
     "Glass runs from the ramp around the back of either base to the lift. An orange galaxy shows through the storm.",
     ["One defender can take the rear railgun and green armor after spawning, if the base is clear."]),
    ("CTF24", "CORE24", "Towering Gardens", "Lexi Mayfield", "7v7", "5,568 m²", "114.8 m", "Season draw", "", []),
    ("CTF25", "CORE25", "Data Core Alpha", "Al Dente and RoSKing", "6v6", "4,226 m²", "122.7 m", "Season draw",
     "Translucent barriers stop players, and the binary skyline scrolls behind the windows.",
     ["The arena TV floats over the beam between the two halves of the city."]),
    ("CTF26", "CORE26", "Mephitic Waste", "RoSKing", "3v3", "4,189 m²", "63.0 m", "Season draw",
     "A Capture the Flag championship venue. The launcher is the fast way onto the upper deck.",
     ["With health and room, rocket jump to the upper deck and strafe jump across. The lifts are the safe alternative."]),
    ("CTF27", "CORE43", "Orion's Onslaught", "RoSKing and Collision", "4v4", "5,258 m²", "70.0 m", "Season draw", "", []),
    ("CTF28", "CORE28", "Titania", "JCD", "4v4", "2,271 m²", "129.1 m", "Season draw", "", []),
    ("CTF29", "CORE29", "Toxic Refineries", "Fsn76", "7v7", "5,891 m²", "114.3 m", "Season draw", "", []),
    ("CTF30", "CORE30", "Sunrise", "Oxyde", "6v6", "6,341 m²", "82.2 m", "Season draw", "", []),
    ("CTF31", "CORE31", "Reign of Atonement", "RoSKing", "7v7", "7,282 m²", "92.9 m", "Season draw",
     "The design allows rocket jumps. A healthy runner can cross the low trench onto the enemy flag deck.", []),
    ("CTF32", "CORE36", "Red Shift", "JCD", "5v5", "4,562 m²", "89.2 m", "Season draw", "", []),
    ("CTF33", "CORE40", "Invicto", "Infer", "4v4", "3,824 m²", "93.0 m", "Season draw", "", []),
    ("CTF34", "OBELISK", "Obelisk", "Capt.J3 and RoSKing", "8v8", "5,887 m²", "153.2 m", "Season draw",
     "The largest suggested CTF arena in the rotation, built for 8v8.", []),
    ("CODEX1", "NET01", "codex1", "Codex", "3v3", "4,393 m²", "64.0 m", "Exhibition",
     "Exhibition only. Rocket boosts are off. Rockets still hurt the shooter and knock opponents back.",
     ["Eight starts a side. Heavy armor is on the bridge and mega health is directly below it."]),
    ("CTFX1", "CTFX1", "CTFX1", "Al Dente and RoSKing", "8v8", "5,556 m²", "145.2 m", "Exhibition",
     "Exhibition only. An 8v8 palace with flag halls, low channels and winding galleries.",
     ["The octagonal platform drops four metres and rises on its own. In Deathball the ball starts beside it."]),
]

COURTS = [
    ("DB01", "DB01", "The Caverns", "Collision", "2v2", "3,695 m²", "58.2 m", "Deathball rotation",
     "Deathball opens here. Two tunnels let a pair split at kickoff. The metal pads in the water are spring pads.", []),
    ("DB02", "DB02", "The Battle Ship", "Metalhead", "8v8", "5,691 m²", "162.6 m", "Deathball rotation", "", []),
    ("DB03", "DB06", "Grassy Run", "Stewboy", "7v7", "4,490 m²", "131.2 m", "Deathball rotation",
     "The public code is DB03. Older seasons knew this court as DB06.", []),
    ("DB04", "DB09", "UAC Center", "Xaver", "5v5", "2,796 m²", "131.8 m", "Deathball rotation", "", []),
    ("DB05", "DB14", "UAC Compound", "Xaver", "3v3", "2,599 m²", "115.9 m", "Deathball rotation", "", []),
    ("DB06", "DB15", "Desert Sniper", "Collision", "8v8", "34,354 m²", "107.7 m", "Deathball rotation",
     "The widest floor in the court list, by a long way.", []),
    ("DB07", "DB17", "Morgate Courtyard", "Gosimer and RoSKing", "2v2", "4,978 m²", "30.2 m", "Deathball rotation",
     "A short pit-to-pit span. The floor is large for a 2v2 suggestion because the survey counts the decks.", []),
    ("DB08", "DB20", "Power Shock", "Remmirath and RoSKing", "5v5", "3,467 m²", "119.7 m", "Deathball rotation",
     "The ball starts in the glowing ring on the bridge. Press Use on the center column to lower it.", []),
    ("DB09", "DB25", "Asunder", "RoSKing", "7v7", "6,178 m²", "106.3 m", "Deathball rotation",
     "Look below the armor for the ball.", []),
    ("CTF05B", "DB19", "Solar Station (Deathball)", "Collision and RoSKing", "7v7", "6,691 m²", "135.2 m", "Deathball layout",
     "The Deathball layout of Solar Station, separate from CTF05.", []),
    ("CTF17B", "DB12", "Periphery of Phobos (Deathball)", "RoSKing and Al Dente", "6v6", "4,784 m²", "137.8 m", "Deathball layout",
     "The Deathball layout of Periphery of Phobos, separate from CTF17.", []),
]

FRAG = [
    ("DM01", "LAZ12", "Event Horizon", "Al Dente", "2v2", "1,830 m²", "41.8 m", "Frag modes",
     "A black hole, inspired by TON 618, hangs over the asteroid base. The disk bends around the shadow.",
     ["Duel, Deathmatch, Team Deathmatch, King of the Hill and Freeze Tag."]),
    ("DM02", "LAZ13", "Lazarus 13", "Chain and Al Dente", "2v2", "1,555 m²", "22.7 m", "Frag modes", "", []),
    ("DM03", "LAZ14", "Tower of Torment", "Al Dente", "2v2", "1,431 m²", "18.0 m", "Frag modes", "", []),
    ("DM04", "LAZ22", "Lazarus 22", "Al Dente", "2v2", "1,593 m²", "68.4 m", "Frag modes", "", []),
    ("DM05", "LAZ23", "Lazarus 23", "Al Dente", "2v2", "1,573 m²", "44.6 m", "Frag modes", "", []),
    ("DM06", "LAZ06", "Green Water", "Lazarus team", "2v2", "1,250 m²", "6.8 m", "Team Deathmatch and Duel",
     "Not in the Deathmatch, King of the Hill or Freeze Tag pools.",
     ["Watch the door to the medikit alcove. The BFG lift is the way out of the chemical pool."]),
    ("DUEL04", "UPTDM20", "Suppose to be in Lazarus", "Al Dente", "2v2", "1,237 m²", "45.5 m", "Frag modes",
     "Listed with the Duel gallery as DUEL04, and it also plays in the four other frag modes.", []),
]

DUEL = [
    ("DUEL01", "ROSDUEL", "Ros Duel", "RoSKing", "1v1", "", "", "Duel", "Duel opens here.", []),
    ("DUEL02", "SIPOOMA", "Sipooma", "Al Dente", "1v1", "", "", "Duel",
     "Bots can call the lift beside the shotgun.", []),
    ("DUEL03", "UPDUEL07", "Alpha Complex", "RoSKing", "1v1", "", "", "Duel", "", []),
    ("DUEL05", "REGEN", "Regeneration", "Hopes", "1v1", "", "", "Duel exhibitions",
     "Exhibitions only. Season draws replace a Regeneration fixture with another arena in the same mode.", []),
]

SHARED = ["Capture the Flag", "Deathball"]
COURT_MODES = ["Deathball"]
FRAG_MODES = ["Duel", "Deathmatch", "Team Deathmatch", "King of the Hill", "Freeze Tag"]


def q(s):
    return '"' + s.replace("\\", "\\\\").replace('"', '\\"') + '"'


def block(rows, group, modes):
    lines = []
    for code, _key, name, author, teams, floor, span, avail, summary, notes in rows:
        use = modes
        if code == "DM06":
            use = ["Team Deathmatch", "Duel"]
        elif code in ("DUEL01", "DUEL02", "DUEL03", "DUEL05"):
            use = ["Duel"]
        slug = code.lower()
        lines.append(f"  - id: {slug}")
        lines.append(f"    code: {q(code)}")
        lines.append(f"    name: {q(name)}")
        lines.append(f"    author: {q(author)}")
        lines.append(f"    group: {group}")
        lines.append(f"    teams: {q(teams)}")
        lines.append(f"    floor: {q(floor)}")
        lines.append(f"    span: {q(span)}")
        lines.append(f"    availability: {q(avail)}")
        lines.append("    modes: [" + ", ".join(q(m) for m in use) + "]")
        text = summary or f"{name} by {author}. Suggested teams: {teams}."
        lines.append(f"    summary: {q(text)}")
        if notes:
            lines.append("    notes:")
            for n in notes:
                lines.append(f"      - {q(n)}")
        lines.append("    screenshot: true")
    return lines


def main():
    OUT.mkdir(parents=True, exist_ok=True)
    rows = [("ctf", SHARED, CTF), ("court", COURT_MODES, COURTS), ("frag", FRAG_MODES, FRAG), ("duel", ["Duel"], DUEL)]
    names = set()
    with zipfile.ZipFile(ZIP) as zf:
        have = set(zf.namelist())
        for _group, _modes, table in rows:
            for code, key, *_rest in table:
                full, thumb = f"{key}.webp", f"thumbs/{key}.webp"
                if full not in have or thumb not in have:
                    raise SystemExit(f"missing preview for {code} ({key})")
                slug = code.lower()
                (OUT / f"{slug}.webp").write_bytes(zf.read(full))
                (OUT / f"{slug}-thumb.webp").write_bytes(zf.read(thumb))
                names.add(slug)
    lines = [
        "# Generated by tools/import_previews.py from the Godot gallery previews",
        "# and the public map list in the Arena README and docs/MAP_SIZES.md.",
        "default: ctf03",
        "maps:",
    ]
    for group, modes, table in rows:
        lines.extend(block(table, group, modes))
    YAML.write_text("\n".join(lines) + "\n")
    print(f"wrote {len(names)} maps to {YAML}")


if __name__ == "__main__":
    main()
