#!/usr/bin/env python3
"""Recover a token from a v1 one-time credential pair."""

from __future__ import annotations

import argparse
import base64
import sys

from argon2.low_level import Type, hash_secret_raw
from cryptography.hazmat.primitives.ciphers.aead import AESGCM


TOKEN_CREDENTIAL_AAD_PREFIX = "new-api/token-wrap/v1"
TOKEN_CREDENTIAL_USERNAME_TAG = "nu1_"
TOKEN_CREDENTIAL_PASSWORD_TAG = "np1"
TOKEN_CREDENTIAL_SALT_LEN = 16
TOKEN_CREDENTIAL_NONCE_LEN = 12
TOKEN_CREDENTIAL_SECRET_LEN = 32
TOKEN_CREDENTIAL_ARGON_MEM_KIB = 19456
TOKEN_CREDENTIAL_ARGON_TIME = 2
TOKEN_CREDENTIAL_ARGON_LANES = 1
TOKEN_CREDENTIAL_ARGON_OUT_LEN = 32


def recover_token_from_credential_v1(username: str, password: str) -> str:
    if not username.startswith(TOKEN_CREDENTIAL_USERNAME_TAG):
        raise ValueError("invalid credential username")

    parts = password.split(".")
    if len(parts) != 5 or parts[0] != TOKEN_CREDENTIAL_PASSWORD_TAG:
        raise ValueError("invalid credential password")

    salt = _decode_b64url(parts[1])
    nonce = _decode_b64url(parts[2])
    secret = _decode_b64url(parts[3])
    sealed = _decode_b64url(parts[4])

    if len(salt) != TOKEN_CREDENTIAL_SALT_LEN:
        raise ValueError("invalid credential salt length")
    if len(nonce) != TOKEN_CREDENTIAL_NONCE_LEN:
        raise ValueError("invalid credential nonce length")
    if len(secret) != TOKEN_CREDENTIAL_SECRET_LEN:
        raise ValueError("invalid credential secret length")
    if not sealed:
        raise ValueError("invalid credential payload")

    key = _derive_key(secret, username, salt)
    aad = f"{TOKEN_CREDENTIAL_AAD_PREFIX}|{username}".encode("utf-8")
    plaintext = AESGCM(key).decrypt(nonce, sealed, aad)
    if not plaintext:
        raise ValueError("empty token")
    return plaintext.decode("utf-8")


def _derive_key(secret: bytes, username: str, salt: bytes) -> bytes:
    password_input = secret + bytes([0x1F]) + username.encode("utf-8")
    return hash_secret_raw(
        secret=password_input,
        salt=salt,
        time_cost=TOKEN_CREDENTIAL_ARGON_TIME,
        memory_cost=TOKEN_CREDENTIAL_ARGON_MEM_KIB,
        parallelism=TOKEN_CREDENTIAL_ARGON_LANES,
        hash_len=TOKEN_CREDENTIAL_ARGON_OUT_LEN,
        type=Type.ID,
    )


def _decode_b64url(value: str) -> bytes:
    padding = "=" * (-len(value) % 4)
    return base64.urlsafe_b64decode(value + padding)


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(
        description="Recover a v1 wrapped token from username/password."
    )
    parser.add_argument("--username", required=True, help="Credential username")
    parser.add_argument("--password", required=True, help="Credential password")
    parser.add_argument(
        "--prefix-sk",
        action="store_true",
        help="Print the recovered token with the sk- prefix.",
    )
    args = parser.parse_args(argv)

    try:
        token = recover_token_from_credential_v1(args.username, args.password)
    except Exception as exc:  # noqa: BLE001
        print(f"error: {exc}", file=sys.stderr)
        return 1

    if args.prefix_sk:
        print(f"sk-{token}")
    else:
        print(token)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
