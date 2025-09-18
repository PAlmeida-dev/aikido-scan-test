#!/bin/bash
set -euo pipefail

REPEAT_PER_FILE=${REPEAT_PER_FILE:-1}
USE_COPY=${USE_COPY:-0}
VBITRATE=${VBITRATE:-1200k}
ABITRATE=${ABITRATE:-128k}
PRESET=${PRESET:-veryfast}

# Substreams 
USE_SUBSTREAMS=${USE_SUBSTREAMS:-1}
SUB1_BR=${SUB1_BR:-2500k}  
SUB2_BR=${SUB2_BR:-1200k}   
SUB3_BR=${SUB3_BR:-400k}    
SUB3_ABR=${SUB3_ABR:-96k}   
FPS=${FPS:-25}
GOP=$((FPS*2))

# Host/IP 
PUBLIC_HOST=${PUBLIC_HOST:-localhost}

OUTDIR=${OUTDIR:-/outputs}
OUTFILE="$OUTDIR/published_streams.txt"
mkdir -p "$OUTDIR"
: > "$OUTFILE"

shopt -s nullglob
FILES=(/videos/*)
shopt -u nullglob

# extensões aceitas 
ALLOWED_EXT="mp4 mov mkv ts m3u8 mpg avi"

if [ ${#FILES[@]} -eq 0 ]; then
  echo "No files found in /videos - nothing to publish"
  exec sleep infinity
fi

sanitize() {
  local s="$1"
  s=$(basename "$s")
  s="${s%.*}"
  s="${s// /_}"
  s=$(echo "$s" | tr -cd '[:alnum:]_-')
  echo "$s"
}

pids=()

for f in "${FILES[@]}"; do
  [ -f "$f" ] || continue
  ext="${f##*.}"; ext=$(echo "$ext" | awk '{print tolower($0)}')
  if ! echo "$ALLOWED_EXT" | grep -qw "$ext"; then
    echo "Skipping non-media file: $f"
    continue
  fi

  base=$(basename "$f")
  cam_id=$(sanitize "$base")   
  for i in $(seq 1 "$REPEAT_PER_FILE"); do
    camera="$cam_id"
    if [ "$REPEAT_PER_FILE" -gt 1 ]; then
      camera="${cam_id}_$i"
    fi

    # Caminho final: /snl/live/<camera-id>/src
    PUB_URL="rtsp://mediamtx:8554/snl/live/${camera}/src"
    SRC_PLAY_URL="rtsp://${PUBLIC_HOST}:8554/snl/live/${camera}/src"

    echo "Starting base stream '${camera}/src' from file '$f' (USE_COPY=${USE_COPY})"

    {
      echo "----- ${camera} -----"
      echo "source_file: $f"
      echo "publish_url (container->MediaMTX): $PUB_URL"
      echo "src_play_url (client->MediaMTX):   $SRC_PLAY_URL"
      echo "play_1: rtsp://${PUBLIC_HOST}:8554/snl/live/${camera}/1"
      echo "play_2: rtsp://${PUBLIC_HOST}:8554/snl/live/${camera}/2"
      echo "play_3: rtsp://${PUBLIC_HOST}:8554/snl/live/${camera}/3"
      echo
    } >> "$OUTFILE"

    if [ "$USE_COPY" = "1" ]; then
      ffmpeg -re -stream_loop -1 -fflags +genpts -avoid_negative_ts make_zero \
        -i "$f" -c copy \
        -f rtsp -rtsp_transport tcp "$PUB_URL" \
        > /proc/1/fd/1 2>/proc/1/fd/2 & pids+=($!)
    else
      ffmpeg -re -stream_loop -1 -fflags +genpts -avoid_negative_ts make_zero \
        -i "$f" \
        -map 0:v:0 -map 0:a\? \
        -c:v libx264 -preset "$PRESET" -profile:v baseline -level 3.0 -pix_fmt yuv420p \
        -r "$FPS" -g "$GOP" -keyint_min "$FPS" -sc_threshold 0 \
        -b:v "$VBITRATE" -maxrate "$VBITRATE" -bufsize 2400k \
        -c:a aac -ac 2 -ar 44100 -b:a "$ABITRATE" \
        -f rtsp -rtsp_transport tcp "$PUB_URL" \
        > /proc/1/fd/1 2>/proc/1/fd/2 & pids+=($!)
    fi

    # SUBSTREAMS
    if [ "$USE_SUBSTREAMS" = "1" ]; then
      # /1
      ffmpeg -re -stream_loop -1 -fflags +genpts -avoid_negative_ts make_zero \
        -i "$f" \
        -map 0:v:0 -map 0:a\? \
        -c:v libx264 -preset "$PRESET" -profile:v baseline -level 3.0 -pix_fmt yuv420p \
        -r "$FPS" -g "$GOP" -keyint_min "$FPS" -sc_threshold 0 \
        -vf "scale=1920:-2" -b:v "$SUB1_BR" -maxrate "$SUB1_BR" -bufsize $((2*${SUB1_BR%k}))k \
        -c:a aac -ac 2 -ar 44100 -b:a "$ABITRATE" \
        -f rtsp -rtsp_transport tcp "rtsp://mediamtx:8554/snl/live/${camera}/1" \
        > /proc/1/fd/1 2>/proc/1/fd/2 & pids+=($!)

      # /2 
      ffmpeg -re -stream_loop -1 -fflags +genpts -avoid_negative_ts make_zero \
        -i "$f" \
        -map 0:v:0 -map 0:a\? \
        -c:v libx264 -preset "$PRESET" -profile:v baseline -level 3.0 -pix_fmt yuv420p \
        -r "$FPS" -g "$GOP" -keyint_min "$FPS" -sc_threshold 0 \
        -vf "scale=1280:-2" -b:v "$SUB2_BR" -maxrate "$SUB2_BR" -bufsize $((2*${SUB2_BR%k}))k \
        -c:a aac -ac 2 -ar 44100 -b:a "$ABITRATE" \
        -f rtsp -rtsp_transport tcp "rtsp://mediamtx:8554/snl/live/${camera}/2" \
        > /proc/1/fd/1 2>/proc/1/fd/2 & pids+=($!)

      # /3
      ffmpeg -re -stream_loop -1 -fflags +genpts -avoid_negative_ts make_zero \
        -i "$f" \
        -map 0:v:0 -map 0:a\? \
        -c:v libx264 -preset "$PRESET" -profile:v baseline -level 3.0 -pix_fmt yuv420p \
        -r "$FPS" -g "$GOP" -keyint_min "$FPS" -sc_threshold 0 \
        -vf "scale=640:-2" -b:v "$SUB3_BR" -maxrate "$SUB3_BR" -bufsize $((2*${SUB3_BR%k}))k \
        -c:a aac -ac 2 -ar 44100 -b:a "$SUB3_ABR" \
        -f rtsp -rtsp_transport tcp "rtsp://mediamtx:8554/snl/live/${camera}/3" \
        > /proc/1/fd/1 2>/proc/1/fd/2 & pids+=($!)
    fi
  done
done

trap "echo 'Stopping streams...'; kill ${pids[*]} 2>/dev/null || true; wait; exit 0" SIGINT SIGTERM
wait
