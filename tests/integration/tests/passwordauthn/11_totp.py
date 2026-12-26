import secrets
from collections.abc import Callable
from http import HTTPStatus

import requests

from fixtures import types
from fixtures.auth import (
    USER_ADMIN_EMAIL,
    USER_ADMIN_PASSWORD,
    USERS_BASE,
)
from fixtures.totp import current_totp_step, totp_code

MY_TOTP = f"{USERS_BASE}/me/factor_totp"
LOGIN = "/api/v2/sessions/email_password"
PASSWORD = "password123Z$"


def test_totp_setup_login_and_disable(
    signoz: types.SigNoz,
    get_token: Callable[[str, str], str],
    get_session_context: Callable[[str], dict],
    create_user: Callable[..., str],
) -> None:
    host = signoz.self.host_configs["8080"]
    email = f"totp+{secrets.token_hex(4)}@integration.test"
    create_user(email=email, role="signoz-viewer", password=PASSWORD)
    headers = {"Authorization": f"Bearer {get_token(email, PASSWORD)}"}
    login = {"email": email, "password": PASSWORD, "orgId": get_session_context(email)["orgs"][0]["id"]}

    response = requests.get(host.get(MY_TOTP), headers=headers, timeout=5)
    assert response.status_code == HTTPStatus.OK, response.text
    assert response.json()["data"] == {"enabled": False, "recoveryCodesRemaining": 0}

    response = requests.post(host.get(MY_TOTP), json={"password": "wrong"}, headers=headers, timeout=5)
    assert response.status_code == HTTPStatus.BAD_REQUEST, response.text
    assert response.json()["error"]["code"] == "incorrect_password"

    response = requests.post(host.get(MY_TOTP), json={"password": PASSWORD}, headers=headers, timeout=5)
    assert response.status_code == HTTPStatus.CREATED, response.text
    assert response.headers["Cache-Control"] == "no-store"
    secret = response.json()["data"]["secret"]
    assert f"secret={secret}" in response.json()["data"]["uri"]

    # A setup that is not confirmed has no effect on the login.
    response = requests.post(host.get(LOGIN), json=login, timeout=5)
    assert response.status_code == HTTPStatus.OK, response.text

    step = current_totp_step()
    code = totp_code(secret, step)
    response = requests.post(host.get(f"{MY_TOTP}/confirm"), json={"code": code}, headers=headers, timeout=5)
    assert response.status_code == HTTPStatus.OK, response.text
    assert response.headers["Cache-Control"] == "no-store"
    recovery_codes = response.json()["data"]["recoveryCodes"]
    assert len(set(recovery_codes)) == 10

    response = requests.post(host.get(LOGIN), json=login, timeout=5)
    assert response.status_code == HTTPStatus.UNAUTHORIZED, response.text
    assert response.json()["error"]["code"] == "totp_required"

    # A wrong password does not reveal that the user has two-factor codes.
    response = requests.post(host.get(LOGIN), json={**login, "password": "wrong"}, timeout=5)
    assert response.status_code == HTTPStatus.UNAUTHORIZED, response.text
    assert response.json()["error"]["code"] == "incorrect_password"

    # The code that confirmed the setup was used.
    response = requests.post(host.get(LOGIN), json={**login, "code": code}, timeout=5)
    assert response.status_code == HTTPStatus.UNAUTHORIZED, response.text
    assert response.json()["error"]["code"] == "totp_invalid_code"

    next_code = totp_code(secret, step + 1)
    response = requests.post(host.get(LOGIN), json={**login, "code": next_code}, timeout=5)
    assert response.status_code == HTTPStatus.OK, response.text
    assert response.json()["data"]["accessToken"]

    response = requests.post(host.get(LOGIN), json={**login, "code": recovery_codes[0]}, timeout=5)
    assert response.status_code == HTTPStatus.OK, response.text

    response = requests.post(host.get(LOGIN), json={**login, "code": recovery_codes[0]}, timeout=5)
    assert response.status_code == HTTPStatus.UNAUTHORIZED, response.text
    assert response.json()["error"]["code"] == "totp_invalid_code"

    response = requests.get(host.get(MY_TOTP), headers=headers, timeout=5)
    assert response.json()["data"] == {"enabled": True, "recoveryCodesRemaining": 9}

    response = requests.post(
        host.get(f"{MY_TOTP}/recovery_codes"),
        json={"password": PASSWORD, "code": recovery_codes[1]},
        headers=headers,
        timeout=5,
    )
    assert response.status_code == HTTPStatus.OK, response.text
    new_recovery_codes = response.json()["data"]["recoveryCodes"]

    response = requests.post(
        host.get(f"{MY_TOTP}/disable"),
        json={"password": PASSWORD, "code": recovery_codes[2]},
        headers=headers,
        timeout=5,
    )
    assert response.status_code == HTTPStatus.BAD_REQUEST, response.text
    assert response.json()["error"]["code"] == "totp_invalid_code"

    response = requests.post(
        host.get(f"{MY_TOTP}/disable"),
        json={"password": PASSWORD, "code": new_recovery_codes[0]},
        headers=headers,
        timeout=5,
    )
    assert response.status_code == HTTPStatus.NO_CONTENT, response.text

    response = requests.post(host.get(LOGIN), json=login, timeout=5)
    assert response.status_code == HTTPStatus.OK, response.text


def test_totp_lockout_and_removal_by_admin(
    signoz: types.SigNoz,
    get_token: Callable[[str, str], str],
    get_session_context: Callable[[str], dict],
    create_user: Callable[..., str],
) -> None:
    host = signoz.self.host_configs["8080"]
    email = f"totp+{secrets.token_hex(4)}@integration.test"
    user_id = create_user(email=email, role="signoz-viewer", password=PASSWORD)
    headers = {"Authorization": f"Bearer {get_token(email, PASSWORD)}"}
    admin_headers = {"Authorization": f"Bearer {get_token(USER_ADMIN_EMAIL, USER_ADMIN_PASSWORD)}"}
    login = {"email": email, "password": PASSWORD, "orgId": get_session_context(email)["orgs"][0]["id"]}

    response = requests.delete(host.get(f"{USERS_BASE}/{user_id}/factor_totp"), headers=admin_headers, timeout=5)
    assert response.status_code == HTTPStatus.NOT_FOUND, response.text
    assert response.json()["error"]["code"] == "totp_not_found"

    response = requests.post(host.get(MY_TOTP), json={"password": PASSWORD}, headers=headers, timeout=5)
    assert response.status_code == HTTPStatus.CREATED, response.text
    code = totp_code(response.json()["data"]["secret"], current_totp_step())
    response = requests.post(host.get(f"{MY_TOTP}/confirm"), json={"code": code}, headers=headers, timeout=5)
    assert response.status_code == HTTPStatus.OK, response.text
    recovery_code = response.json()["data"]["recoveryCodes"][0]

    for _ in range(5):
        response = requests.post(host.get(LOGIN), json={**login, "code": "AAAA-AAAA-AAAA-AAAA"}, timeout=5)
        assert response.status_code == HTTPStatus.UNAUTHORIZED, response.text
        assert response.json()["error"]["code"] == "totp_invalid_code"

    response = requests.post(host.get(LOGIN), json={**login, "code": recovery_code}, timeout=5)
    assert response.status_code == HTTPStatus.TOO_MANY_REQUESTS, response.text
    assert response.json()["error"]["code"] == "totp_too_many_attempts"
    assert 0 < int(response.headers["Retry-After"]) <= 15 * 60

    response = requests.post(host.get(LOGIN), json={**login, "password": "wrong"}, timeout=5)
    assert response.status_code == HTTPStatus.UNAUTHORIZED, response.text
    assert response.json()["error"]["code"] == "incorrect_password"

    response = requests.delete(host.get(f"{USERS_BASE}/{user_id}/factor_totp"), headers=headers, timeout=5)
    assert response.status_code == HTTPStatus.FORBIDDEN, response.text

    response = requests.delete(host.get(f"{USERS_BASE}/{user_id}/factor_totp"), headers=admin_headers, timeout=5)
    assert response.status_code == HTTPStatus.NO_CONTENT, response.text

    response = requests.post(host.get(LOGIN), json=login, timeout=5)
    assert response.status_code == HTTPStatus.OK, response.text


def test_delete_user_with_totp(
    signoz: types.SigNoz,
    get_token: Callable[[str, str], str],
    create_user: Callable[..., str],
) -> None:
    host = signoz.self.host_configs["8080"]
    email = f"totp+{secrets.token_hex(4)}@integration.test"
    user_id = create_user(email=email, role="signoz-viewer", password=PASSWORD)
    headers = {"Authorization": f"Bearer {get_token(email, PASSWORD)}"}
    admin_headers = {"Authorization": f"Bearer {get_token(USER_ADMIN_EMAIL, USER_ADMIN_PASSWORD)}"}

    response = requests.post(host.get(MY_TOTP), json={"password": PASSWORD}, headers=headers, timeout=5)
    assert response.status_code == HTTPStatus.CREATED, response.text
    code = totp_code(response.json()["data"]["secret"], current_totp_step())
    response = requests.post(host.get(f"{MY_TOTP}/confirm"), json={"code": code}, headers=headers, timeout=5)
    assert response.status_code == HTTPStatus.OK, response.text

    response = requests.delete(host.get(f"{USERS_BASE}/{user_id}"), headers=admin_headers, timeout=5)
    assert response.status_code == HTTPStatus.NO_CONTENT, response.text
