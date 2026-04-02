FROM alpine:3.18
RUN apk add --no-cache snort iproute2
WORKDIR /etc/snort
# Basic configuration placeholders
RUN mkdir -p /var/log/snort /etc/snort/rules
RUN touch /etc/snort/snort.conf
RUN echo 'alert tcp any any -> any 80 (msg:"Potential Attack Detected"; sid:1000001; rev:1;)' > /etc/snort/rules/local.rules
CMD ["snort", "-i", "eth0", "-c", "/etc/snort/snort.conf", "-A", "json", "-l", "/var/log/snort"]
