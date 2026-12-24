#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""OPS-015: 단정하는 낱말의 훑기 (독립 리뷰 2차 뒤, ADR-035 결정 7).

이 변경이 더한 줄(Reference 분석, 차이 분석, ADR-039, task catalog)과 증거
README에서 단정하는 낱말이 든 문장을 뽑는다. E의 clone을 열지 않는다: 문장이
source와 맞는지는 이 script가 보지 못한다.

  python3 sweep.py list  BASE [REV]   뽑은 문장을 TSV로 낸다(REV가 없으면 작업 tree)
  python3 sweep.py check BASE [REV]   뽑은 문장마다 sweep_results.tsv에 결과가
                                       있는지 보고 수를 낸다. 없는 것이 있으면 exit 1

문장의 id는 문서의 약자와 문장의 SHA-1 앞 여덟 글자다. 문장이 한 글자라도
바뀌면 id가 바뀌므로, 고친 문장은 결과를 새로 적어야 한다.

결과의 종류(sweep_results.tsv의 둘째 칸):
  S  E에 대한 문장이고, 낱말이 덮는 범위가 읽은 줄로 받쳐진다(셋째 칸이 그 줄)
  B  E에 대한 문장이고, 한정하는 꼴이다(셋째 칸이 한정하는 말)
  R  E에 대한 문장이고, 지금의 글에 없다: 뺐거나 고쳐 적었다(셋째 칸이 어떻게
     되었는가다. 앞선 commit의 목록에만 있다)
  N  E에 대한 문장이 아니다(AEOS, 이 문서, 이 작업, 소유자의 지시, 리뷰에 대한 말)
  P  E에 대한 문장이고, 항을 가리킨다(독립 리뷰 5차 뒤에 더했다): 그 문장을
     source가 아니라 Reference 분석 5.4·5.5의 번호가 붙은 항(동-n)에 대어
     보았다는 뜻이다(셋째 칸이 그 번호들). E가 무엇을 하는지를 적는 자리
     (Reference 분석 5.1–5.5, 5.7)의 밖에 있는 문장에는 S를 쓰지 않는다:
     checks.py가 그 꼴을 본다. 문장이 그 항보다 세지 않은가는 작성 agent의
     읽기다.

S는 작성 agent의 읽기이고 검증이 아니다(독립 리뷰 3차 뒤에 적었다): 작성
agent가 그 문장을 그 줄과 나란히 읽고 맞다고 보았다는 데까지다. 3차 리뷰는
S로 적힌 문장 둘이 틀렸음을 보였다. 4차 리뷰는 S로 적힌 문장 넷이 인용한
줄보다 셌거나 넓었고(부르는 줄로 불린 쪽이 하는 일을 적었다, 한 길의 값의
출처를 여러 길이 쓰는 table의 합에 붙였다) 하나는 근거의 종류가 틀렸음을
보였다. 4차 뒤에 새로 적은 결과에서 S는 그 문장이 말하는 일을 그 줄이 하는
것에만 붙였다: 그 구분도 작성 agent의 읽기다. 5차 리뷰는 S로 적힌 문장 여덟이
틀렸거나 문장보다 좁은 줄에 기댔음을 보였다(일이 닿는 대상, 조건, 값이 없을
때, 앞뒤의 처리 가운데 하나가 틀렸고, 한 자리 밖에서 줄여 다시 적은 글이
한 자리의 글보다 셌다). 5차 뒤로 S는 E를 적는 한 자리의 문장에만 붙이고 그
밖의 문장은 P로 항에 댄다. 6차 리뷰는 P로 적힌 문장 셋이 조건을 빠뜨렸거나
틀린 항을 가리켰음을 보였다: P의 근거 칸에 있는 번호가 있는 항인지만
checks.py가 보고, 문장이 그 항과 같은 말인지는 작성 agent의 읽기다.
이 script는 결과가 적혀 있는지를 볼 뿐이다.
"""
import hashlib
import os
import re
import subprocess
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.normpath(os.path.join(HERE, "..", "..", ".."))
RESULTS = os.path.join(HERE, "sweep_results.tsv")

FILES = [
    ("RA", "docs/architecture/REFERENCE_ANALYSIS.md"),
    ("GAP", "docs/architecture/COMMAND_CENTER_GAP.md"),
    ("ADR", "docs/adr/ADR-039.md"),
    ("CAT", "docs/TASK_CATALOG.md"),
    ("EV", "context/evidence/OPS-015/README.md"),
]

# 판정의 낱말과 이 작업이 하지 않은 일을 적는 과거형은 단정하는 낱말로 세지
# 않는다: 낱말을 찾기 전에 문장에서 지운다.
STRIP = [
    r"대응하는 결정 없음",
    r"새것 없음",
    r"채택하지 않[가-힣]*",
    r"가져오지 않[가-힣]*",
    r"[가-힣]+지 않았[가-힣]*",
    r"[가-힣]+지 못했[가-힣]*",
]

TOKENS = [
    ("유일", r"유일"),
    ("전부", r"전부"),
    ("모두", r"모두"),
    ("모든", r"모든"),
    ("전체", r"전체"),
    ("통째", r"통째"),
    ("항상", r"항상"),
    ("언제나", r"언제나"),
    ("늘", r"(?<![가-힣])늘(?![가-힣])"),
    ("결코", r"결코|절대"),
    ("반드시", r"반드시"),
    (
        "만",
        r"(?<=[가-힣A-Za-z0-9`)\]])만"
        r"(?=[\s.,:)]|으로|이다|이고|이라|이며|을|은|의|에|도|$)",
    ),
    ("뿐", r"뿐"),
    ("없", r"없"),
    ("못", r"못\s?[하한할해]|지 못"),
    ("수 없", r"수\s?없"),
    ("대부분", r"대부분|대개|거의"),
    ("같은 기계", r"같은 기계"),
    ("어느…도", r"어느 [^.]{0,14}도(?![가-힣])|어디에도|아무"),
    ("하나도", r"하나도"),
    ("않", r"않"),
]
NOT_MAN = re.compile(r"만(든|들|큼)")
SPLIT = re.compile(r"(?<=[.?!])\s+(?=\S)")


def sh(*args):
    return subprocess.run(
        args, cwd=ROOT, check=True, capture_output=True, text=True
    ).stdout


def added_lines(base, rev, path):
    args = ["git", "diff", "-U0", base]
    if rev:
        args.append(rev)
    args += ["--", path]
    nums = set()
    for m in re.finditer(r"^@@ -\S+ \+(\d+)(?:,(\d+))? @@", sh(*args), re.M):
        start = int(m.group(1))
        count = int(m.group(2)) if m.group(2) is not None else 1
        nums.update(range(start, start + count))
    return nums


def text_of(rev, path):
    if rev:
        return sh("git", "show", "%s:%s" % (rev, path))
    with open(os.path.join(ROOT, path), encoding="utf-8") as f:
        return f.read()


def sentences(line):
    line = line.strip()
    if line.startswith("|"):
        cells = [c.strip() for c in line.strip("|").split(" | ")]
    else:
        cells = [line]
    for cell in cells:
        for s in SPLIT.split(cell):
            s = s.strip()
            if s:
                yield s


def words_in(sentence):
    s = sentence
    for pat in STRIP:
        s = re.sub(pat, " ", s)
    s = NOT_MAN.sub(" ", s)
    return [name for name, pat in TOKENS if re.search(pat, s)]


def listing(base, rev):
    """[(id, 'CODE:line', [words], sentence)] in document order, one per id."""
    out = []
    seen = set()
    for code, path in FILES:
        lines = text_of(rev, path).split("\n")
        added = added_lines(base, rev, path)
        for num, line in enumerate(lines, 1):
            if num not in added:
                continue
            for s in sentences(line):
                words = words_in(s)
                if not words:
                    continue
                sid = code + "-" + hashlib.sha1(s.encode("utf-8")).hexdigest()[:8]
                if sid in seen:
                    continue
                seen.add(sid)
                out.append((sid, "%s:%d" % (code, num), words, s))
    return out


def load_results():
    res = {}
    if not os.path.exists(RESULTS):
        return res
    with open(RESULTS, encoding="utf-8") as f:
        for raw in f:
            raw = raw.rstrip("\n")
            if not raw or raw.startswith("#"):
                continue
            parts = raw.split("\t")
            if len(parts) < 2 or parts[1] not in ("S", "B", "R", "N", "P"):
                sys.exit("sweep_results.tsv: 잘못된 줄: %r" % raw[:60])
            if parts[0] in res:
                sys.exit("sweep_results.tsv: id가 두 번 나온다: %s" % parts[0])
            res[parts[0]] = (parts[1], parts[2] if len(parts) > 2 else "")
    return res


def main():
    if len(sys.argv) < 3 or sys.argv[1] not in ("list", "check"):
        sys.exit(__doc__)
    mode, base = sys.argv[1], sys.argv[2]
    rev = sys.argv[3] if len(sys.argv) > 3 else None
    rows = listing(base, rev)
    res = load_results()
    counts = {"S": 0, "B": 0, "R": 0, "N": 0, "P": 0, "?": 0}
    missing = []
    for sid, loc, words, s in rows:
        cls, basis = res.get(sid, ("?", ""))
        counts[cls] += 1
        if cls == "?":
            missing.append((sid, loc))
        if cls in ("S", "B", "P") and not basis.strip():
            missing.append((sid, loc + " (근거가 비어 있다)"))
        if mode == "list":
            cut = 60 if cls == "N" else 170
            text = s if len(s) <= cut else s[:cut] + "…"
            print("\t".join([sid, loc, ",".join(words), cls, basis, text]))
    if mode == "check":
        about_e = counts["S"] + counts["B"] + counts["R"] + counts["P"]
        print("대상: %s" % (rev or "작업 tree"))
        print("뽑은 문장: %d" % len(rows))
        print("E에 대한 문장이 아니다(N): %d" % counts["N"])
        print("E에 대한 문장: %d" % about_e)
        print("  줄로 받쳐진다(S): %d" % counts["S"])
        print("  한정하는 꼴이다(B): %d" % counts["B"])
        print("  항을 가리킨다(P): %d" % counts["P"])
        print("  지금의 글에 없다(R): %d" % counts["R"])
        print("결과가 적히지 않은 문장: %d" % len(missing))
        for sid, loc in missing[:40]:
            print("  %s %s" % (sid, loc))
        if missing:
            sys.exit(1)
        print("RESULT: PASS")


if __name__ == "__main__":
    main()
