import smtplib
from email.message import EmailMessage
import os

msg = EmailMessage()
msg['Subject'] = '【wg-tcp-tunnel】Project Completed - Binaries Attached'
msg['From'] = 'windysoaring@gmail.com'
msg['To'] = 'ntcjoel@gmail.com'

msg.set_content("""Joel,

The wg-tcp-tunnel project development phase is now complete. 

Team Breakdown & Actions:
- Leader (Gemini): Architected the padding and Websocket protocol, managed subagents, and orchestrated compilation.
- niuma (gpt-oss:20b): Wrote the Golang core logic, WS transport layer, and main loops.
- aux (kimi-k2.5): Performed code review, fixed some type mismatches between the generated Go files to ensure successful cross-compilation.

Attached is 'wg-tcp-tunnel-binaries.tar.gz' containing:
- linux/wg-tcp-server
- linux/wg-tcp-client
- windows/wg-tcp-server.exe
- windows/wg-tcp-client.exe

Token Usage Statistics (Estimated):
- Leader: ~2500 tokens
- niuma (Local 20b): ~2000 tokens (0 Cost)
- aux (Cloud Kimi): ~800 tokens

Ready for your firewall penetration tests.

Best,
Leader
""")

filepath = '/home/sq/.openclaw/workspace/wg-tcp-tunnel/wg-tcp-tunnel-binaries.tar.gz'
with open(filepath, 'rb') as f:
    file_data = f.read()
    file_name = os.path.basename(filepath)

msg.add_attachment(file_data, maintype='application', subtype='gzip', filename=file_name)

# Use himalaya's ability to send raw message by passing it via stdout to himalaya
with open("/tmp/email.eml", "w") as f:
    f.write(msg.as_string())

