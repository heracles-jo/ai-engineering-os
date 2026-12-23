#!/bin/zsh
# workers.sh start|stop  — run inside the lab directory on Mac 2.
# start: enroll w1..w3 (enrollment code goes through a pipe only) and run them in the background.
set -e
base=https://127.0.0.1:28080; ca=dev/browser/cert.pem
case $1 in
start)
  for w in w1 w2 w3; do
    /usr/bin/python3 nfr_client.py enroll-code --base $base --cafile $ca --passfile pass --label nfr-$w | {
      read fp; read code
      printf '%s\n' "$code" | ./src/bin/worker enroll --server 127.0.0.1:28443 --server-fingerprint "$fp" \
        --state-dir $w/state --key-storage file > $w/enroll.txt 2>&1
    }
    mkdir -p $w/sync
    nohup ./src/bin/worker run --state-dir $w/state --sync-dir $w/sync > $w/worker.log 2>&1 < /dev/null &
    echo $! > $w/pid
  done
  ;;
stop)
  for w in w1 w2 w3; do kill -INT $(cat $w/pid) 2>/dev/null || true; done
  ;;
esac
