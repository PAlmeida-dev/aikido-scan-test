FROM jrottenberg/ffmpeg:7-alpine

RUN apk add --no-cache bash

COPY run_streams.sh /usr/local/bin/run_streams.sh

RUN sed -i 's/\r$//' /usr/local/bin/run_streams.sh \
 && chmod +x /usr/local/bin/run_streams.sh

ENTRYPOINT ["/bin/bash", "/usr/local/bin/run_streams.sh"]
