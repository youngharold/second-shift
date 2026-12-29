# Made by tools/build-health.sh. There is nothing in it but the one program.
FROM scratch
COPY health /health
USER 65534:65534
EXPOSE 4246
ENTRYPOINT ["/health"]
