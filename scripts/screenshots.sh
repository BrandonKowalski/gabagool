#!/bin/sh
set -u
OUTDIR="${1:?usage: screenshots.sh OUTDIR}"
mkdir -p "$OUTDIR"
go build -o "$OUTDIR/.gallery" ./examples/gallery || exit 1
missing=0
for scenario in list-basic list-scrolled list-long-text list-multiselect list-empty list-images list-statusbar-footer list-custom-side; do
  for res in 640x480 1024x768 1280x720; do
    w=${res%x*}
    h=${res#*x}
    out="$OUTDIR/$scenario-$res.png"
    rm -f "$out"
    ENVIRONMENT=DEV WINDOW_WIDTH=$w WINDOW_HEIGHT=$h SCREENSHOT_PATH="$out" "$OUTDIR/.gallery" -scenario "$scenario"
    if [ ! -f "$out" ]; then
      echo "missing $out" >&2
      missing=1
    fi
  done
done
for scenario in confirm-text confirm-image select-3 process-text process-image process-progress opts-basic; do
  for res in 640x480 720x720 1024x768 1280x720; do
    w=${res%x*}
    h=${res#*x}
    out="$OUTDIR/$scenario-$res.png"
    rm -f "$out"
    ENVIRONMENT=DEV WINDOW_WIDTH=$w WINDOW_HEIGHT=$h SCREENSHOT_PATH="$out" "$OUTDIR/.gallery" -scenario "$scenario"
    if [ ! -f "$out" ]; then
      echo "missing $out" >&2
      missing=1
    fi
  done
done
for scenario in kb-general kb-url-5 kb-url-10 kb-numeric kb-general-symbols; do
  for res in 640x480 720x720 1024x768 1280x720; do
    w=${res%x*}
    h=${res#*x}
    out="$OUTDIR/$scenario-$res.png"
    rm -f "$out"
    ENVIRONMENT=DEV WINDOW_WIDTH=$w WINDOW_HEIGHT=$h SCREENSHOT_PATH="$out" "$OUTDIR/.gallery" -scenario "$scenario"
    if [ ! -f "$out" ]; then
      echo "missing $out" >&2
      missing=1
    fi
  done
done
rm -f "$OUTDIR/.gallery"
exit $missing
