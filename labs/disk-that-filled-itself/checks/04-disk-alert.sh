# Gives the monitor a small private disk and fills it step by step.
failed=0

monitor() {
    DATA_DIR=/scratch MIN_FREE_PERCENT="$1" timeout 20 sh /app/check_disk.sh < /dev/null > /dev/null 2>&1
}
fill() {  # Puts $1 blocks of 64 KB on the 4 MB disk, replacing what was there.
    dd if=/dev/zero of=/scratch/filler bs=64k count="$1" 2> /dev/null
    free=$((100 - $(df -P /scratch | awk 'NR == 2 { sub(/%/, "", $5); print $5 }')))
}
must_pass() {
    if ! monitor "$1"; then
        echo "check_disk.sh raises an alert with $free% of its disk free and MIN_FREE_PERCENT=$1."
        failed=1
    fi
}
must_alert() {
    if monitor "$1"; then
        echo "check_disk.sh reports OK with $free% of its disk free and MIN_FREE_PERCENT=$1."
        failed=1
    fi
}

fill 0
free=100
must_pass 20
fill 56
must_alert 20
fill 40
must_pass 20
must_alert 50
fill 0

exit "$failed"
