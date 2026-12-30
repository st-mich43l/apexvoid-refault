# Deploys the timetable service:  sh deploy.sh
# Extra arguments go to ansible-playbook.
cd "$(dirname "$0")"
exec ansible-playbook -i inventory.ini site.yml "$@"
