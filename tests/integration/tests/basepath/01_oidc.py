from collections.abc import Callable
from http import HTTPStatus
from urllib.parse import urlparse

import requests
from selenium import webdriver

from fixtures.auth import USER_ADMIN_EMAIL, USER_ADMIN_PASSWORD, assert_user_has_role
from fixtures.idp import open_oidc_login
from fixtures.types import Operation, SigNoz, TestContainerIDP

# SigNoz is served under /signoz, so the OIDC callback registered with the IdP
# must include the prefix to match the backend-generated redirect URI.
BASE_PATH = "/signoz"
OIDC_CALLBACK_PATH = f"{BASE_PATH}/api/v1/complete/oidc"


def test_create_auth_domain(
    signoz: SigNoz,
    idp: TestContainerIDP,  # pylint: disable=unused-argument
    create_user_admin: Operation,  # pylint: disable=unused-argument
    create_oidc_client: Callable[[str, str], None],
    get_oidc_settings: Callable[[str], dict],
    get_token: Callable[[str, str], str],
) -> None:
    """
    Creates an OIDC auth domain in SigNoz served under a base path. The callback
    registered with the IdP carries the /signoz prefix.
    """
    client_id = f"oidc.basepath.test.{signoz.self.host_configs['8080'].address}:{signoz.self.host_configs['8080'].port}"
    # Create an oidc client in the idp with the prefixed callback.
    create_oidc_client(client_id, OIDC_CALLBACK_PATH)

    # Get the oidc settings from keycloak.
    settings = get_oidc_settings(client_id)

    admin_token = get_token(USER_ADMIN_EMAIL, USER_ADMIN_PASSWORD)

    response = requests.post(
        signoz.self.host_configs["8080"].get("/signoz/api/v2/auth_domains"),
        json={
            "name": "oidc.basepath.test",
            "enabled": True,
            "config": {
                "kind": "oidc",
                "spec": {
                    "clientId": settings["client_id"],
                    "clientSecret": settings["client_secret"],
                    # Change the hostname of the issuer to the internal resolvable hostname of the idp
                    "issuer": f"{idp.container.container_configs['6060'].get(urlparse(settings['issuer']).path)}",
                    "issuerAlias": settings["issuer"],
                    "getUserInfo": True,
                },
            },
        },
        headers={"Authorization": f"Bearer {admin_token}"},
        timeout=2,
    )

    assert response.status_code == HTTPStatus.CREATED


def test_oidc_authn(
    signoz: SigNoz,
    idp: TestContainerIDP,
    driver: webdriver.Chrome,
    create_user_idp: Callable[[str, str, bool, str, str], None],
    idp_login: Callable[[str, str], None],
    get_token: Callable[[str, str], str],
) -> None:
    """
    Tests the OIDC authn flow when SigNoz is served under a base path. The login
    URL the backend produces (and thus the IdP callback) carries the /signoz
    prefix; the e2e browser login must complete and create the user.
    """
    # Create a user in the idp.
    create_user_idp("viewer@oidc.basepath.test", "password123", True)

    open_oidc_login(signoz, idp, driver, "viewer@oidc.basepath.test", base_path=BASE_PATH)
    idp_login("viewer@oidc.basepath.test", "password123")

    # Assert that the user was created in signoz (lookup under the base path).
    admin_token = get_token(USER_ADMIN_EMAIL, USER_ADMIN_PASSWORD)

    users = requests.get(
        signoz.self.host_configs["8080"].get("/signoz/api/v2/users"),
        headers={"Authorization": f"Bearer {admin_token}"},
        timeout=5,
    )
    assert users.status_code == HTTPStatus.OK, users.text
    user = next((u for u in users.json()["data"] if u["email"] == "viewer@oidc.basepath.test"), None)
    assert user is not None, "User with email 'viewer@oidc.basepath.test' not found"

    user_with_roles = requests.get(
        signoz.self.host_configs["8080"].get(f"/signoz/api/v2/users/{user['id']}"),
        headers={"Authorization": f"Bearer {admin_token}"},
        timeout=5,
    )
    assert user_with_roles.status_code == HTTPStatus.OK, user_with_roles.text
    assert_user_has_role(user_with_roles.json()["data"], "signoz-viewer")
