#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
if [ -e .env ]; then
  echo '已有 .env，保留原有凭据。'
  exit 0
fi
umask 077
set -C
# 每次全新部署分别生成密钥，重启时复用。
db=$(openssl rand -hex 24)
redis=$(openssl rand -hex 24)
admin=$(openssl rand -hex 16)
jwt=$(openssl rand -hex 32)
totp=$(openssl rand -hex 32)
cat > .env <<END
ADMIN_EMAIL=admin@orbital.local
ADMIN_PASSWORD=$admin
POSTGRES_PASSWORD=$db
REDIS_PASSWORD=$redis
JWT_SECRET=$jwt
TOTP_ENCRYPTION_KEY=$totp
END
