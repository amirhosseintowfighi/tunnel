"""Print what an encrypted FastLane backup holds: backup_open.py FILE PASSWORD"""
import base64, hashlib, json, sys
from cryptography.hazmat.primitives.ciphers.aead import AESGCM

e = json.load(open(sys.argv[1]))
b = base64.b64decode
key = hashlib.scrypt(sys.argv[2].encode(), salt=b(e["salt"]), n=e["n"], r=e["r"], p=e["p"], maxmem=1 << 27, dklen=32)
sys.stdout.buffer.write(AESGCM(key).decrypt(b(e["nonce"]), b(e["data"]), b"fastlane-backup-1"))
