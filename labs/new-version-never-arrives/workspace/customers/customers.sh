# Plays the people visiting the shop, and says what they got.
while true; do
  one=0 two=0 nothing=0
  for _ in $(seq 20); do
    case $(wget -qO- -T 2 http://cluster:30080/ 2> /dev/null) in
      *"version 1") one=$((one + 1)) ;;
      *"version 2") two=$((two + 1)) ;;
      *) nothing=$((nothing + 1)) ;;
    esac
    sleep 0.5
  done
  echo "last 20 visits: $one saw version 1, $two saw version 2, $nothing got no answer"
done
