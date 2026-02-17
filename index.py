def handler(event):
    a = event.get("a")
    b = event.get("b")

    if not isinstance(a, (int, float)) or not isinstance(b, (int, float)):
        raise Exception("a and b must be numbers")

    return a * b
