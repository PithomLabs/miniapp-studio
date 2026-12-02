#!/bin/sh
# W2 one-time setup: stores non-secret Box/Slack endpoint config in
# plans/w2/.env (gitignored, 0600). No tokens are stored here — only
# the sprite name, folder ID, and the PATH to the Slack token file.
# Everything offers a discovered default; Enter accepts. Re-run
# anytime to update.
set -u

# Defaults from W0 evidence + known config locations (never guessed).
DEF_SPRITE=""
if command -v jq >/dev/null 2>&1 && [ -f plans/w0/evidence/latest-box.json ]; then
  DEF_SPRITE="$(jq -r '.result.sprite // empty' plans/w0/evidence/latest-box.json 2>/dev/null)"
fi
DEF_FOLDER="0"
CANDS=""
for _c in "$HOME/.config/miniapp-studio/slack-bot.token" "$HOME/.config/miniapp-studio/slack-token"; do
  [ -s "$_c" ] && CANDS="$CANDS $_c"
done
CANDS="$(echo "$CANDS" | sed 's/^ //')"
if [ -n "${W0_SLACK_TOKEN_FILE:-}" ] && [ -f "$W0_SLACK_TOKEN_FILE" ]; then
  case " $CANDS " in
    *" $W0_SLACK_TOKEN_FILE "*) ;;
    *) CANDS="$W0_SLACK_TOKEN_FILE $CANDS" ;;
  esac
fi

echo "W2 setup — Enter accepts [defaults]. Nothing secret is stored."
echo
printf 'Box-enabled sprite name [%s]: ' "$DEF_SPRITE"
read -r sprite
sprite="${sprite:-$DEF_SPRITE}"
printf 'Box intake folder ID [%s] (0 = root smoke test): ' "$DEF_FOLDER"
read -r folder
folder="${folder:-$DEF_FOLDER}"

tokfile=""
case "$CANDS" in
  "" )
    printf 'Slack token FILE path: '
    read -r tokfile
    ;;
  *" "* )
    echo "Slack token file — pick one:"
    _i=0
    for _c in $CANDS; do
      _i=$((_i + 1))
      echo "  $_i) $_c"
    done
    printf 'choice [1]: '
    read -r _n
    _n="${_n:-1}"
    _i=0
    for _c in $CANDS; do
      _i=$((_i + 1))
      [ "$_i" = "$_n" ] && tokfile="$_c"
    done
    ;;
  * )
    echo "Slack token file [$CANDS]"
    tokfile="$CANDS"
    ;;
esac

if [ -z "$sprite" ] || [ -z "$folder" ] || [ -z "$tokfile" ]; then
  echo "w2: all three values are required" >&2
  exit 1
fi
if [ ! -f "$tokfile" ]; then
  echo "w2: token file not found: $tokfile" >&2
  exit 1
fi
OUT="plans/w2/.env"
mkdir -p plans/w2
{
  echo "# W2 local endpoints (managed by: task w2:setup). No secrets."
  echo "W2_SPRITE=$sprite"
  echo "W2_BOX_FOLDER_ID=$folder"
  echo "W2_SLACK_TOKEN_FILE=$tokfile"
} > "$OUT"
chmod 600 "$OUT"
echo "wrote $OUT — now run: task w2:probe:box && task w2:probe:slack"
