"""The most room the copies of one check can take, from the limits and not from an example.

python3 context/evidence/P1-003J/scan_place/worst_space.py
The numbers are those of internal/configrepo/scanwhole.go and policy.go; a page is one of the file system's (tmpfs on Linux: 4 KiB).
"""
import functools

PAGE = 4096
PIECE, OVERLAP, SEEK, LEAD, END = 90_000, 25_000, 10_000, 64, 45
FILE, FILES, TOTAL, COMMIT = 1 << 20, 2001, 16 << 20, 8 << 10  # 2,000 and the manifest; what breaks a rule is scanned too
AROUND = LEAD + END


def pages(size):
    return -(-size // PAGE)


# A piece that is not the last has 80,001 to 90,000 bytes and the next begins 25,000 to 34,999 before its end. For each
# number of pages a piece can have, the least the next one can be further on: less of the file is used up by nothing else.
STEPS = {}
for length in range(PIECE - SEEK + 1, PIECE + 1):
    STEPS.setdefault(pages(length + AROUND), length - OVERLAP - SEEK + 1)


@functools.lru_cache(None)
def in_pieces(size):
    if size <= PIECE:
        return pages(size + AROUND)
    return max(cost + in_pieces(size - step) for cost, step in STEPS.items())


def one_file(size, uncut=True):
    return in_pieces(size) + (pages(size) if uncut and size > PIECE else 0)


def most(uncut, copies=1):
    # Every file takes a page though it is empty. What is above that is bought with bytes, at the best price a file can have.
    price = max((one_file(size, uncut) - 1) / size for size in range(1, FILE + 1, 1))
    return copies * (FILES + int(TOTAL * price)), price


def show(what, n):
    print(f"{what}: {n} pages, {n * PAGE / (1 << 20):.1f} MiB; for four checks {4 * n * PAGE / (1 << 20):.0f} MiB")


if __name__ == "__main__":
    import sys
    sys.setrecursionlimit(10_000)
    print("a piece of", ", ".join(f"{cost} pages: the next begins {step} bytes further on" for cost, step in STEPS.items()))
    print(f"a file of 1 MiB: {one_file(FILE, False)} pages in pieces, {pages(FILE)} uncut")
    bound, price = most(True)
    show("neutral names, at most (with the commit and the rules)", bound + pages(COMMIT + AROUND) + 1)
    show("  reached by 16 files of 1 MiB and 1,985 empty ones", 16 * one_file(FILE) + 1985 + pages(COMMIT + AROUND) + 1)
    show("their own names, at most (with the rules)", bound + 1)
    show("the question, at most: a file for each of two looks", 2 * FILES + 1)
    show("names it passes over, at most", most(False)[0] + 1)
    show("before (4ea8d2c), names it passes over: two copies of each", most(False, 2)[0] + 1)
