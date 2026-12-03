#!/usr/bin/env bash
# Tells you exactly why a Supabase sign-in is refused, without Drive in the way.
# Usage: SUPABASE_URL=https://base.millitop.net SUPABASE_ANON_KEY=... scripts/check-login.sh you@millitop.net
# It asks for the password without showing it and never prints it or the token it gets back.
set -euo pipefail
EMAIL="${1:?usage: check-login.sh you@example.com}"
: "${SUPABASE_URL:?set SUPABASE_URL}"
: "${SUPABASE_ANON_KEY:?set SUPABASE_ANON_KEY}"
EMAIL="$(printf '%s' "$EMAIL" | tr 'A-Z' 'a-z' | tr -d ' ')"
read -r -s -p "Password for $EMAIL: " PW; echo
BODY="$(printf '{"email":"%s","password":%s}' "$EMAIL" "$(printf '%s' "$PW" | python3 -c 'import json,sys;print(json.dumps(sys.stdin.read()))')")"
OUT="$(mktemp)"; trap 'rm -f "$OUT"' EXIT
CODE="$(curl -sS -o "$OUT" -w '%{http_code}' -X POST "${SUPABASE_URL%/}/auth/v1/token?grant_type=password" \
  -H "apikey: $SUPABASE_ANON_KEY" -H 'Content-Type: application/json' -d "$BODY" || true)"
echo "HTTP $CODE"
python3 - "$OUT" <<'PY'
import json, sys
try:
    d = json.load(open(sys.argv[1]))
except Exception:
    print("The server did not answer with JSON. Is SUPABASE_URL right, and reachable from here?"); sys.exit(0)
if d.get("access_token"):
    u = d.get("user") or {}
    print("Sign-in WORKS in Supabase for", u.get("email"))
    print("  email confirmed:", bool(u.get("email_confirmed_at")))
    print("  drive_admin flag:", (u.get("app_metadata") or {}).get("drive_admin", False))
    print("If Drive still refuses, the cause is Drive's own settings: check auth.supabaseAllowedDomains and the Drive log.")
else:
    print("Supabase refused it:", d.get("error_code") or d.get("error") or "unknown", "-", d.get("msg") or d.get("error_description") or "")
    hints = {
      "invalid_credentials": "Wrong email or password, or this email has no account in this Supabase project.",
      "email_not_confirmed": "The account exists but its email was never confirmed. Confirm it in Supabase Studio > Authentication > Users.",
      "user_banned": "The account is disabled in Supabase.",
    }
    print(" ", hints.get(d.get("error_code"), "See Supabase Studio > Authentication > Users and the auth container log."))
PY
