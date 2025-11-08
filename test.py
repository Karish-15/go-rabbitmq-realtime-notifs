import aiohttp
import asyncio
import random
import string
import json
import sys

URL = "http://localhost:8080/send"

def random_message(length=12):
    return ''.join(random.choice(string.ascii_letters) for _ in range(length))

async def send_one(session, user_id):
    payload = {
        "user_id": user_id,
        "msg": f"msg: {random_message()}"
    }

    try:
        async with session.get(URL, json=payload) as resp:
            print(f"Sent to {user_id}: {payload['msg']} → {resp.status}")
    except Exception as e:
        print("Request failed:", e)

async def send_batch(session, user_id, batch_size=10):
    tasks = [send_one(session, user_id) for _ in range(batch_size)]
    await asyncio.gather(*tasks)

async def main():
    if len(sys.argv) < 2:
        print("Usage: python sender_async.py <user_id>")
        return

    try:
        user_id = int(sys.argv[1])
    except ValueError:
        print("user_id must be an integer")
        return

    print(f"Starting async sender for user_id={user_id} ... Press CTRL+C to stop.")

    async with aiohttp.ClientSession() as session:
        try:
            while True:
                await send_batch(session, user_id, batch_size=10)
                await asyncio.sleep(0.1)
        except KeyboardInterrupt:
            print("\nStopped safely.")

if __name__ == "__main__":
    asyncio.run(main())
