import json
from concurrent.futures import ThreadPoolExecutor
from urllib.request import Request, urlopen

def create_user(i):
    data = json.dumps({"name": f"User-{i}"}).encode()

    request = Request(
        "http://localhost:8080/users",
        data=data,
        headers={"Content-Type": "application/json"},
        method="POST",
    )

    with urlopen(request) as response:
        return response.status
    
def get_all_users(i):
    # data = json.dumps({"name": f"User-{i}"}).encode()

    request = Request(
        "http://localhost:8080/users",
        method="GET",
    )

    with urlopen(request) as response:
        return response.status
    
def get_user(i):
    # data = json.dumps({"name": f"User-{i}"}).encode()
    
    i = 2
    request = Request(
        f"http://localhost:8080/users/{i}",
        method="GET",
    )

    with urlopen(request) as response:
        return response.status
    
def delete_user(i):
    # data = json.dumps({"name": f"User-{i}"}).encode()
    request = Request(
        f"http://localhost:8080/users/{i}",
        method="DELETE",
    )

    with urlopen(request) as response:
        return response.status

with ThreadPoolExecutor(max_workers=50) as executor:
    results = list(executor.map(delete_user, range(1, 50)))

print("Requests completed:", len(results))