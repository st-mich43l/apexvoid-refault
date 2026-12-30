# Python, SSH and Ansible. The servers and the deployment machine share it.
# Only this build needs the internet.
FROM python:3.13.18-alpine3.25
RUN apk add --no-cache openssh-client openssh-server \
 && pip install --no-cache-dir ansible-core==2.22.1 \
 && ssh-keygen -A \
 && mkdir -p /root/.ssh /etc/timetable \
 && ssh-keygen -q -t ed25519 -N '' -f /root/.ssh/id_ed25519 \
 && cp /root/.ssh/id_ed25519.pub /root/.ssh/authorized_keys \
 && sed -i 's/^root:[^:]*:/root:*:/' /etc/shadow
ENV PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1 \
    ANSIBLE_HOST_KEY_CHECKING=False ANSIBLE_PYTHON_INTERPRETER=/usr/local/bin/python3 \
    ANSIBLE_LOCAL_TEMP=/tmp/ansible ANSIBLE_NOCOLOR=1
COPY . /box
RUN cp /box/timetablectl /usr/local/bin/timetablectl && chmod 755 /usr/local/bin/timetablectl
