#!/usr/bin/env sh
set -eu

CAM="$1"       
PROFILE="$2"    
REQ_PATH="$3"   
PORT="$4"       

IN_URL="rtsp://127.0.0.1:${PORT}/snl/live/${CAM}/src"
OUT_URL="rtsp://127.0.0.1:${PORT}/${REQ_PATH}"


case "$PROFILE" in
  1)
    # H.264 High, 1080p, 30 fps, 1024 kbps
    W=1920; H=1080; VB=1024k; AB=128k; FPS=30; GOP=$((FPS*2))
    VENC=libx264; VPROF=high; VLEVEL=4.1
    XPARAMS='-x264-params nal-hrd=cbr:scenecut=0:keyint='"$GOP"':min-keyint='"$FPS"
    ;;
  2)
    # H.264 High, 720p, 30 fps, 4096 kbps
    W=1280; H=720; VB=4096k; AB=128k; FPS=30; GOP=$((FPS*2))
    VENC=libx264; VPROF=high; VLEVEL=4.1
    XPARAMS='-x264-params nal-hrd=cbr:scenecut=0:keyint='"$GOP"':min-keyint='"$FPS"
    ;;
  3)
    # H.265 Main, CIF (352x240), 25 fps, 256 kbps
    W=352; H=240; VB=256k; AB=64k; FPS=25; GOP=$((FPS*2))
    VENC=libx265; VPROF=main; VLEVEL=3.1
    # x265 usa -x265-params (hrd=cbr para CBR-like)
    XPARAMS='-x265-params hrd=cbr:scenecut=0:keyint='"$GOP"':min-keyint='"$FPS"
    ;;
  *)
    # fallback
    W=1280; H=720; VB=1500k; AB=96k; FPS=25; GOP=$((FPS*2))
    VENC=libx264; VPROF=main; VLEVEL=4.0
    XPARAMS='-x264-params nal-hrd=cbr:scenecut=0:keyint='"$GOP"':min-keyint='"$FPS"
    ;;
esac

exec ffmpeg -hide_banner -loglevel error -rtsp_transport tcp -i "$IN_URL" \
  -vf "scale=w=${W}:h=${H}:force_original_aspect_ratio=decrease" \
  -c:v "$VENC" -preset veryfast -tune zerolatency -profile:v "$VPROF" -level:v "$VLEVEL" -pix_fmt yuv420p \
  -r "$FPS" -g "$GOP" -keyint_min "$FPS" -sc_threshold 0 \
  $XPARAMS \
  -b:v "$VB" -maxrate "$VB" -bufsize "$VB" \
  -c:a aac -b:a "$AB" -f rtsp "$OUT_URL"
