#!/bin/zsh
# mem_sampler.sh <compose project> <seconds> <label>
# Every 5 s: docker stats of the project's containers. Every 15 s: host-side Docker VM process
# (RSS from ps, physical footprint from top) and the VM's /proc/meminfo read through the db container.
# Prints JSON lines on stdout. No admin rights.
p=$1; dur=$2; label=$3
end=$(( $(date +%s) + dur )); i=0
while (( $(date +%s) < end )); do
  t=$(python3 -c 'import time;print(time.time())')
  docker stats --no-stream --format '{{.Name}}|{{.CPUPerc}}|{{.MemUsage}}' $p-control-1 $p-db-1 2>/dev/null | while IFS='|' read n c m; do
    echo "{\"label\":\"$label\",\"t\":$t,\"kind\":\"container\",\"name\":\"${n#$p-}\",\"cpu\":\"$c\",\"mem\":\"$m\"}"
  done
  if (( i % 3 == 0 )); then
    vm=$(pgrep -f 'com.apple.Virtualization.VirtualMachine' | head -1)
    rss=$(ps -o rss= -p $vm 2>/dev/null | tr -d ' ')
    fp=$(top -l 1 -pid $vm -stats mem 2>/dev/null | tail -1 | tr -d ' ')
    dsum=$(ps -axo rss=,args= | grep -E '/Applications/Docker.app/' | grep -v grep | grep -v Virtualization.VirtualMachine | awk '{s+=$1} END {print s+0}')
    mi=$(docker exec $p-db-1 sh -c 'grep -E "^(MemTotal|MemFree|MemAvailable|Cached|Buffers):" /proc/meminfo' 2>/dev/null | awk '{k=$1; sub(":","",k); printf "\"%s_kB\":%s,", k, $2}')
    echo "{\"label\":\"$label\",\"t\":$t,\"kind\":\"host\",\"vm_rss_kB\":${rss:-null},\"vm_footprint\":\"$fp\",\"docker_other_procs_rss_kB\":$dsum,${mi}\"x\":0}"
  fi
  i=$((i+1)); sleep 5
done
