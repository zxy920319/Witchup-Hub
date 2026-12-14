FROM postgres:17-alpine AS certificates
FROM scratch
COPY --from=certificates /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --chmod=0555 core /core
COPY calendar-dist /web/calendar/
COPY workspace.js /web/workspace.js
USER 65534:65534
ENTRYPOINT ["/core"]
