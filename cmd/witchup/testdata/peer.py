# Ephemeral second-device test client. Only the test configuration arrives on stdin.
import base64
import http.client
import json
import ssl
import sys

config = json.loads(input())
tls = ssl.SSLContext(ssl.PROTOCOL_TLS_CLIENT)
tls.load_verify_locations(cadata=base64.b64decode(config["ca"]).decode("ascii"))
headers = {
    "Authorization": "Bearer " + config["token"],
    "Content-Type": "application/json",
    "Origin": config["origin"],
    "Host": config["origin"].removeprefix("https://"),
    "Witchup-Version": "1",
}
for line in sys.stdin:
    call = json.loads(line)
    assert call["action"] in ("status", "claim", "context")
    body = call["body"]
    body.update(project_id=config["project"], native_id=config["native"])
    conn = http.client.HTTPSConnection("127.0.0.1", config["port"], timeout=12, context=tls)
    conn.request("POST", "/remote/v1/" + call["action"], json.dumps(body), headers)
    response = conn.getresponse()
    assert response.getheader("Witchup-Version") == "1"
    result = json.load(response) if response.status == 200 else {}
    print(json.dumps({"status": response.status, "body": result}), flush=True)
    conn.close()
