#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""OPS-015: 인용한 줄이 "읽었다고 적은 범위" 안에 있는지의 대조.

Reference 분석 5.2(표의 세 열과 표 아래의 목록)가 읽었다고 적은 범위를 모으고,
5절의 나머지, "옮기면서 바꾼 것"의 E 부분, 차이 분석 6절, ADR-039 "Reference E의
추가", 증거 README가 `파일:줄`의 꼴로 인용한 줄이 그 안에 있는지 본다.

E의 clone을 열지 않는다: 문서끼리의 대조다. 인용한 줄에 그 내용이 있는지는
이 script가 보지 못한다.

  python3 cite_ranges.py        범위 밖의 인용이 있으면 exit 1

5.2의 꼴: `경로` 뒤에 범위(a–b, 가운뎃점이나 쉼표로 잇는다)나 "전체"를 적는다.
괄호 안은 설명이고 범위로 세지 않는다. 인용의 꼴: `경로:a–b,c`. 경로가 없는
`:a–b`는 그 줄에서 바로 앞에 인용한 파일을 잇는다.

세는 것은 E의 source의 경로다(확장자 js, ts, tsx, json, yml과 LICENSE). 이
저장소의 문서(.md)를 가리키는 인용은 세지 않는다. 경로와 범위를 따로 적은 것
(`경로` a–b: 증거 README의 문장 재확인 표가 읽은 줄을 적는 꼴)도 세지 않는다.
훑기의 결과 파일(sweep_results.tsv)이 근거로 적은 인용도 함께 본다.
3차 뒤의 표 둘(branches.tsv, flows.tsv)이 적은 인용도 함께 본다.
4차 뒤의 결론의 표(conclusions.tsv)가 적은 인용도 함께 본다.

"읽었다고 적은 범위"는 5.2의 표의 세 열(조사 agent가 읽은 것, 작성 agent가 다시
읽은 것, test)과 표 아래의 목록을 합친 것이다. 그래서 조사 agent만 읽은 범위에
기대는 인용도 지난다. 그런 인용이 몇인지를 따로 센다: 표에서 조사 agent의 열을
빼고 모은 범위 밖에 있는 인용이다(test의 열과 표 아래의 목록은 누가 읽었는지로
가르지 않았다: 그 둘에 든 조사 agent의 범위는 이 수에 잡히지 않는다). 이 수는
0이 아니어도 실패가 아니다: 알리는 수다.
"""
import os
import re
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.normpath(os.path.join(HERE, "..", "..", ".."))
RA = "docs/architecture/REFERENCE_ANALYSIS.md"
GAP = "docs/architecture/COMMAND_CENTER_GAP.md"
ADR = "docs/adr/ADR-039.md"
EV = "context/evidence/OPS-015/README.md"
SW = "context/evidence/OPS-015/sweep_results.tsv"
BR = "context/evidence/OPS-015/branches.tsv"
FL = "context/evidence/OPS-015/flows.tsv"
CN = "context/evidence/OPS-015/conclusions.tsv"

ALIAS = {
    "hooks.js": "server/routes/hooks.js",
    "db.js": "server/db.js",
}
INF = 10 ** 9
DASH = "\u2013"
PATH = r"[A-Za-z0-9_.\-/]+\.(?:js|ts|tsx|json|yml)|LICENSE"
TICK = re.compile(r"`([^`]*)`")
NUMS = re.compile(r"(\d+)(?:" + DASH + r"(\d+))?")
CITE = re.compile(r"^(" + PATH + r")?:(\d[\d" + DASH + r",\s]*)$")


def read(path):
    with open(os.path.join(ROOT, path), encoding="utf-8") as f:
        return f.read().split("\n")


def section(lines, start_pat, end_pat):
    """(first, last) 1-based line numbers of the block that starts at start_pat."""
    first = None
    for i, line in enumerate(lines, 1):
        if first is None:
            if re.match(start_pat, line):
                first = i
        elif re.match(end_pat, line):
            return first, i - 1
    if first is None:
        sys.exit("자리를 찾지 못했다: %s" % start_pat)
    return first, len(lines)


def strip_parens(text):
    prev = None
    while prev != text:
        prev = text
        text = re.sub(r"\([^()]*\)", " ", text)
    return text


def norm(path, known=None):
    path = ALIAS.get(path, path)
    if known is not None and path not in known and "/" not in path:
        hits = [k for k in known if k.endswith("/" + path)]
        if len(hits) == 1:
            return hits[0]
    return path


def without_survey(line):
    """A row of the 5.2 table with the survey agent's column (the second) emptied."""
    if not line.startswith("|"):
        return line
    cells = line.split(" | ")
    if len(cells) < 4:
        return line
    return " | ".join(cells[:1] + [""] + cells[2:])


def read_ranges(lines, survey=True):
    """5.2: {path: [(a, b), ...]}. survey=False leaves the survey agent's column out."""
    out = {}
    for line in lines:
        text = strip_parens(line if survey else without_survey(line))
        parts = TICK.split(text)
        # parts: text, code, text, code, ... ; a code span that is a path owns
        # the text that follows it up to the next code span.
        for i in range(1, len(parts), 2):
            code = parts[i].strip()
            if not re.fullmatch(PATH, code):
                continue
            tail = parts[i + 1] if i + 1 < len(parts) else ""
            got = out.setdefault(norm(code), [])
            if "전체" in tail:
                got.append((1, INF))
            for m in NUMS.finditer(tail):
                a = int(m.group(1))
                b = int(m.group(2)) if m.group(2) else a
                got.append((a, b))
    return out


def citations(lines, first, last, known):
    """[(lineno, path, a, b)] for every `path:a–b,c` in lines first..last."""
    out = []
    for num in range(first, last + 1):
        prev = None
        for m in TICK.finditer(lines[num - 1]):
            code = m.group(1).strip()
            c = CITE.match(code)
            if not c:
                if re.fullmatch(PATH, code):
                    prev = norm(code, known)
                continue
            path = norm(c.group(1), known) if c.group(1) else prev
            prev = path
            for n in NUMS.finditer(c.group(2)):
                a = int(n.group(1))
                b = int(n.group(2)) if n.group(2) else a
                out.append((num, path, a, b))
    return out


def inside(ranges, a, b):
    """True when every line a..b lies in the union of ranges."""
    need = a
    for lo, hi in sorted(ranges):
        if lo > need:
            break
        if hi >= need:
            need = hi + 1
            if need > b:
                return True
    return need > b


def main():
    ra = read(RA)
    s52 = section(ra, r"^### 5\.2 ", r"^### 5\.3 ")
    ranges = read_ranges(ra[s52[0] - 1 : s52[1]])
    not_survey = read_ranges(ra[s52[0] - 1 : s52[1]], survey=False)
    known = set(ranges)

    blocks = []
    s5 = section(ra, r"^## 5\. ", r"^## ")
    blocks.append((RA, s5[0], s52[0] - 1))
    blocks.append((RA, s52[1] + 1, s5[1]))
    blocks.append((RA,) + section(ra, r"^\*\*Reference E\(5절\)를 옮기면서 바꾼 것", r"^## "))
    gap = read(GAP)
    blocks.append((GAP,) + section(gap, r"^## 6\. ", r"^## "))
    adr = read(ADR)
    blocks.append((ADR,) + section(adr, r"^## Reference E의 추가", r"^## "))
    ev = read(EV)
    blocks.append((EV, 1, len(ev)))
    texts = {RA: ra, GAP: gap, ADR: adr, EV: ev}
    for extra in (SW, BR, FL, CN):
        if os.path.exists(os.path.join(ROOT, extra)):
            body = read(extra)
            blocks.append((extra, 1, len(body)))
            texts[extra] = body

    total = 0
    bad = []
    survey_only = []
    per_doc = {}
    for doc, first, last in blocks:
        for num, path, a, b in citations(texts[doc], first, last, known):
            total += 1
            per_doc[doc] = per_doc.get(doc, 0) + 1
            if path is None:
                bad.append((doc, num, "(파일 없음)", a, b, "앞에 인용한 파일이 없다"))
            elif path not in ranges:
                bad.append((doc, num, path, a, b, "5.2에 그 파일이 없다"))
            elif not inside(ranges[path], a, b):
                bad.append((doc, num, path, a, b, "5.2의 범위 밖이다"))
            elif not inside(not_survey.get(path, []), a, b):
                survey_only.append((doc, num, path, a, b))

    print("5.2가 범위를 적은 파일: %d" % len([p for p in ranges if ranges[p]]))
    for p in sorted(ranges):
        if not ranges[p]:
            continue
        spans = []
        for lo, hi in sorted(set(ranges[p])):
            spans.append("전체" if hi == INF else ("%d" % lo if lo == hi else "%d-%d" % (lo, hi)))
        print("  %s: %s" % (p, ", ".join(spans)))
    print("본 인용(`파일:줄`의 범위 하나하나): %d" % total)
    for doc in (RA, GAP, ADR, EV, SW, BR, FL, CN):
        print("  %s: %d" % (doc, per_doc.get(doc, 0)))
    print("조사 agent의 열에만 있는 범위에 기대는 인용(실패가 아니다): %d" % len(survey_only))
    for doc, num, path, a, b in survey_only:
        span = "%d" % a if a == b else "%d-%d" % (a, b)
        print("  %s:%d  %s:%s" % (doc, num, path, span))
    print("5.2의 범위 밖의 인용: %d" % len(bad))
    for doc, num, path, a, b, why in bad:
        span = "%d" % a if a == b else "%d-%d" % (a, b)
        print("  %s:%d  %s:%s  %s" % (doc, num, path, span, why))
    if bad:
        sys.exit(1)
    print("RESULT: PASS")


if __name__ == "__main__":
    main()
