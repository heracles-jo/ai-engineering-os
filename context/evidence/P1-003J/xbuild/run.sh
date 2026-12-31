#!/bin/sh
# The cross-build runs of P1-003J (owner's decision 29, item 5).
#
#   XB_HOME=<an empty scratch directory> XB_REPO=<this repository> sh run.sh prep
#     (with the Go of the repository: mise exec -- sh run.sh prep; XB_DEVS="" leaves the trees of section i out)
#   XB_HOME=... sh run.sh all        (or one section: a b c d e f g h i j k l m)
#   python3 analyse_af.py "$XB_HOME/xbrun"; python3 analyse_gi.py "$XB_HOME/xbrun"; python3 analyse_k.py "$XB_HOME/xbrun"; python3 analyse_l.py "$XB_HOME/xbrun"; python3 analyse_m.py "$XB_HOME/xbrun"
#
# prep checks out a tree of each build under XB_HOME, copies the driver
# into its package and builds its test binary. Nothing is written in the
# repository. The runs take about two hours on a loaded laptop.
S=${XB_HOME:?set XB_HOME to a scratch directory}
R=${XB_RUNS:-$S/xbrun}
HERE=$(cd "$(dirname "$0")" && pwd)
MAIN=${XB_MAIN:-b0eca3d}      # the Worker of main
NEW=${XB_NEW:-f70a3ac}       # this build (the head of the branch when the runs were made)
DEVS=${XB_DEVS-86c0978 d02c806 a47726a ad319a7 ea32584 851c537 9a1f65f}
PREV=${XB_PREV:-72c3912e}    # the build of this branch before review round 23 (section l)
M=main_$MAIN; N=new_$NEW; P=prev_$PREV

# prep1 <commit> <name>: a tree of the commit with the driver in it, and its test binary
prep1() {
  c=$1; b=$2; t=$S/$b; d=$t/internal/worker/configsync
  if [ ! -d "$t" ]; then mkdir -p "$t" && (cd "${XB_REPO:?set XB_REPO to the repository}" && git archive "$c" go.mod go.sum internal cmd | tar -x -C "$t"); fi
  mkdir -p "$S/xbbin"
  cp "$HERE/driver_test.go.txt" "$d/xb_test.go"; cp "$HERE/quiet_common.go.txt" "$d/xb_quiet_common_test.go"
  # the scenario at rest: with the paths that wait and the proposal not answered where the build has them
  cp "$HERE/quiet_new.go.txt" "$d/xb_quiet_test.go"; cp "$HERE/unanswered.go.txt" "$d/xb_unanswered_test.go"
  if ! (cd "$t" && go test -c -o "$S/xbbin/$b.test" ./internal/worker/configsync/ >/dev/null 2>&1); then
    cp "$HERE/quiet_main.go.txt" "$d/xb_quiet_test.go"
    (cd "$t" && go test -c -o "$S/xbbin/$b.test" ./internal/worker/configsync/) && echo "$c: built with main's scenario at rest"
  else echo "$c: built"; fi
}

# xb <build> <scenario> <do> [arg]: one build's driver in one scenario directory
xb() {
  build=$1; name=$2; do=$3; arg=$4
  mkdir -p "$R/$name"
  _k=$(ls "$R/$name" | grep -c '^result-')
  out=$R/$name/result-$_k-$build-$do.json
  (cd "$S/$build/internal/worker/configsync" && AEOS_XB_DIR=$R/$name AEOS_XB_DO=$do AEOS_XB_ARG=$arg AEOS_XB_OUT=$out "$S/xbbin/$build.test" -test.run '^TestXB$' -test.count=1 -test.v 2>&1) > "$R/$name/log-$_k-$build-$do.txt"
  echo "$name $build $do $arg -> $(tail -1 "$R/$name/log-$_k-$build-$do.txt")"
}

# A. upgrade at rest: main goes on on its copy (the reference), this build on the other
sec_a() { xb $M mq-a write-quiet; xb $M mq-b write-quiet; xb $M mq-a follow; xb $N mq-b follow; }
# B. main stopped in an application, at every step; plain, and with the user's saves after the stop
sec_b() {
  for i in 7 8 9 10 11 12 13 14 15 16 17; do
    for v in "" "-saved"; do
      xb $M mj$v-$i-a write-stop$v $i; xb $M mj$v-$i-b write-stop$v $i
      xb $M mj$v-$i-a follow; xb $N mj$v-$i-b follow
    done
  done
}
# C. this build's first look on main's stop fails at its first step; main meets what is left; this build returns
sec_c() {
  for i in 10 13 16; do
    xb $M mx-$i write-stop-saved $i; xb $N mx-$i follow-faulted; xb $M mx-$i refuse; xb $N mx-$i follow
  done
}
# D. downgrade at rest
sec_d() {
  xb $N nq write-quiet; xb $M nq refuse; xb $N nq follow
  xb $N nq2 write-quiet; xb $M nq2 refuse plant-tmp
  xb $N nq3 write-quiet; xb $M nq3 dropped
  xb $N nq4 write-quiet; xb $M nq4 dropped plant-tmp
}
# E. this build stopped in an application, at every step: main meets it, this build returns
sec_e() {
  i=7; while [ $i -le 64 ]; do
    xb $N nj-$i write-stop $i; xb $M nj-$i refuse; xb $N nj-$i follow
    i=$((i+1))
  done
}
# F. this build's journal beside a record main reads (made by hand: the record's version set back to 2)
sec_f() {
  for i in 8 16 33 40 50 60; do
    xb $N njv2-$i write-stop $i
    for f in "$R"/njv2-$i/state/config/*/state.json; do sed -i.bak 's/"version": 3/"version": 2/' "$f" && rm "$f.bak"; done
    xb $M njv2-$i refuse
  done
}
# G. the upgrade itself stopped dead, at every step of this build's first look on main's stop
sec_g() {
  for i in 13 16; do
    n=0
    while [ $n -le 60 ]; do
      xb $M mx3-$i-$n write-stop-saved $i
      xb $N mx3-$i-$n follow-crash $n
      if grep -q 'crashed=false' "$R"/mx3-$i-$n/log-1-*.txt; then break; fi
      xb $M mx3-$i-$n refuse; xb $N mx3-$i-$n follow
      n=$((n+1))
    done
  done
}
# H. a directory of kept files (.aeos-kept) and each build
sec_h() {
  xb $N nq5 write-quiet; xb $M nq5 dropped plant-kept
  xb $M mq6 write-quiet; xb $M mq6 follow plant-kept
  xb $N nq7 write-quiet; xb $N nq7 follow plant-kept
}
# I. the development builds of this branch: what each left, met by this build
sec_i() {
  for c in 86c0978 d02c806; do
    for i in 8 12 16 20 24 28 32 36 40 44 48; do
      xb dev_$c dj-$c-$i write-stop $i; xb $N dj-$c-$i refuse; xb $N dj-$c-$i follow
    done
  done
  for c in a47726a ad319a7 ea32584; do
    i=7; while [ $i -le 61 ]; do
      for v in "" "-saved"; do xb dev_$c dj$v-$c-$i write-stop$v $i; xb $N dj$v-$c-$i follow; done
      i=$((i+3))
    done
    xb dev_$c dq-$c write-quiet; xb $N dq-$c follow
  done
  for c in 851c537 9a1f65f; do
    i=7; while [ $i -le 63 ]; do
      for v in "" "-saved"; do xb dev_$c dj$v-$c-$i write-stop$v $i; xb $N dj$v-$c-$i follow; done
      i=$((i+1))
    done
    xb dev_$c dq-$c write-quiet; xb $N dq-$c follow
  done
}
# J. (2026-12-27, journal version 5, main at 7f88986) main stopped at every step of an application, met by this
# build, which does nothing there; main then goes on. The reference is main alone. And the way out: a directory
# renamed after the stop, the head back at the first revision, and the scope moved aside before this build starts.
sec_j() {
  i=7; while [ $i -le 17 ]; do
    xb $M j-$i-a write-stop $i; xb $M j-$i-a follow
    xb $M j-$i-b write-stop $i; xb $N j-$i-b refuse; xb $M j-$i-b follow; xb $N j-$i-b follow
    i=$((i+1))
  done
  for i in 10 13 16; do
    xb $M jw-$i write-stop $i
    mv "$R/jw-$i/sync/personal/d" "$R/jw-$i/sync/personal/other"
    xb $M jw-$i head-back; xb $N jw-$i refuse
    s=$(basename "$(dirname "$(grep -l '"kind": "user"' "$R"/jw-$i/state/config/*/state.json)")")
    mkdir "$R/jw-$i/aside"; mv "$R/jw-$i/sync/personal" "$R/jw-$i/aside/personal"; mv "$R/jw-$i/state/config/$s" "$R/jw-$i/aside/$s"
    xb $N jw-$i follow
  done
  # main has no step between the record and the removal of its journal: its journal and its staging directory of the
  # stop before the record are put back after main itself ended the application, which is what a stop there leaves
  xb $M je write-stop 17; j=$(ls "$R"/je/state/config/*/journal.json)
  mkdir "$R/je/aside"; cp "$j" "$R/je/aside/"; cp -R "$R/je/sync/personal/.aeos-tmp" "$R/je/aside/tmp"
  xb $M je follow; cp "$R/je/aside/journal.json" "$j"; cp -R "$R/je/aside/tmp" "$R/je/sync/personal/.aeos-tmp"
  xb $N je follow
}
# K. (2026-12-28, owner's decision 36) the way back to main's build as RECOVERY has it, and back again. This build
# ends and settles all that waits, both scopes and their records are moved aside, main's build receives the head and
# works, and this build takes over from main (up) or goes on with what was moved aside (back). What was moved aside
# is held against itself at the end. From a PC at rest with one of everything that waits, and from this build
# stopped at six steps of an application.
tree() { (cd "$1" && find . -type f -print0 | sort -z | xargs -0 shasum -a 256; find . | sort); }
away() { mkdir -p "$2/sync" "$2/config"; mv "$1/sync/personal" "$1/sync/shared" "$2/sync/"; mv "$1"/state/config/*-* "$2/config/"; }
sec_k() {
  for v in up back; do
    for i in quiet 8 16 33 40 50 60; do
      n=k-$v-$i; h=$R/$n
      if [ $i = quiet ]; then xb $N $n write-quiet; else xb $N $n write-stop-saved $i; fi
      xb $N $n settle
      ls "$h"/state/config/*/journal.json "$h"/sync/*/.aeos-tmp > "$h/left.txt" 2>/dev/null
      away "$h" "$h/aside"; tree "$h/aside" > "$h/aside-before.txt"
      xb $M $n follow; xb $M $n work under-main
      if [ $v = back ]; then
        tree "$h/aside" > "$h/aside-after.txt"
        away "$h" "$h/of-main"; mv "$h/aside/sync/"* "$h/sync/"; mv "$h/aside/config/"* "$h/state/config/"
      fi
      xb $N $n follow; xb $N $n work under-this-build
      if [ $v = up ]; then tree "$h/aside" > "$h/aside-after.txt"; fi
    done
  done
}

# L. (2026-12-29, review round 23) the build of this branch before that round and this one: their records have the same
# version, and each goes on with what the other left, at rest and stopped in an application, both ways. Beside the
# file that is held another case of its name is made (where the volume tells cases apart): this build holds both.
sec_l() {
  for o in new prev; do
    if [ $o = new ]; then x=$N; y=$P; else x=$P; y=$N; fi
    xb $x l-$o-quiet write-quiet; xb $x l-$o-quiet follow plant-twin; xb $y l-$o-quiet follow; xb $x l-$o-quiet follow; xb $y l-$o-quiet work over
    for i in 8 16 24 33 40 50 60; do
      xb $x l-$o-$i write-stop-saved $i; xb $y l-$o-$i follow; xb $x l-$o-$i follow; xb $y l-$o-$i work over
    done
  done
}

# M. (2026-12-31, owner's decision 42, 2) what this build does with what was sent and not answered under the build of main
# and under the build of this branch that kept it (sent.bundle). The user saved on after the sending, seen by that build
# or not. What was sent never lands, or lands before this build's first look, or after one or two of its looks. Then the
# way back to that build as RECOVERY has it, and to this one again. The reference is that build going on by itself (-ref).
sec_m() {
  for o in main prev; do
    if [ $o = main ]; then y=$M; else y=$P; fi
    for s in unseen looked; do
      for w in never first-before last-before first-between last-between first-after last-after; do
        n=m-$o-$s-$w; h=$R/$n
        xb $y $n-ref write-unanswered $s; xb $y $n-ref take-over $w
        xb $y $n write-unanswered $s; ls "$h"/state/config/*/sent.bundle > "$h/kept.txt" 2>/dev/null
        xb $N $n take-over $w
        xb $N $n settle
        ls "$h"/state/config/*/journal.json "$h"/sync/*/.aeos-tmp > "$h/left.txt" 2>/dev/null
        away "$h" "$h/aside"; tree "$h/aside" > "$h/aside-before.txt"
        xb $y $n follow; xb $y $n work under-the-other
        xb $N $n follow; xb $N $n work under-this-build
        tree "$h/aside" > "$h/aside-after.txt"
      done
    done
  done
}

case "$1" in
  prep) prep1 $MAIN $M; prep1 $NEW $N; prep1 $PREV $P; for c in $DEVS; do prep1 $c dev_$c; done ;;
  all) for s in a b c d e f g h i j k l m; do sec_$s; done ;;
  a|b|c|d|e|f|g|h|i|j|k|l|m) sec_$1 ;;
  *) echo "usage: run.sh prep | all | a..l" >&2; exit 2 ;;
esac
