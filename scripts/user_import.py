def create_user(user_id, name, age, address, phone, email, password):
    print("add user", user_id, name, age, address, phone, email, password)
    return {"id": user_id, "name": name, "password": password}


def create_safe_user(params):
    return {"id": params["id"], "name": params["name"]}
