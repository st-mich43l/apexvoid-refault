FROM node:24.24.0-alpine3.25
COPY inbox/ /app/
COPY box/supervise.js /box/
COPY box/tools/ /usr/local/bin/
RUN chmod +x /usr/local/bin/send /usr/local/bin/desk
CMD ["node", "/box/supervise.js"]
