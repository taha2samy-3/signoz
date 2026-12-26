from collections.abc import Callable
from http import HTTPStatus

import requests
from selenium import webdriver

from fixtures.auth import USER_ADMIN_EMAIL, USER_ADMIN_PASSWORD, assert_user_has_role
from fixtures.idp import perform_saml_login
from fixtures.types import Operation, SigNoz, TestContainerIDP

# SigNoz is served under /signoz, so the SAML ACS registered with the IdP must
# include the prefix to match the backend-generated AssertionConsumerServiceURL.
BASE_PATH = "/signoz"
SAML_CALLBACK_PATH = f"{BASE_PATH}/api/v1/complete/saml"


def test_create_auth_domain(
    signoz: SigNoz,
    idp: TestContainerIDP,  # pylint: disable=unused-argument
    create_user_admin: Operation,  # pylint: disable=unused-argument
    create_saml_client: Callable[[str, str], None],
    get_saml_settings: Callable[[], dict],
    get_token: Callable[[str, str], str],
) -> None:
    """
    Creates a SAML auth domain in SigNoz served under a base path. The ACS
    registered with the IdP carries the /signoz prefix.
    """
    # Create a saml client in the idp with the prefixed ACS.
    create_saml_client("saml.basepath.test", SAML_CALLBACK_PATH)

    # Get the saml settings from keycloak.
    settings = get_saml_settings()

    admin_token = get_token(USER_ADMIN_EMAIL, USER_ADMIN_PASSWORD)

    response = requests.post(
        signoz.self.host_configs["8080"].get("/signoz/api/v2/auth_domains"),
        json={
            "name": "saml.basepath.test",
            "enabled": True,
            "config": {
                "kind": "saml",
                "spec": {
                    "entityId": settings["entityID"],
                    "location": settings["singleSignOnServiceLocation"],
                    "certificate": settings["certificate"],
                },
            },
        },
        headers={"Authorization": f"Bearer {admin_token}"},
        timeout=2,
    )

    assert response.status_code == HTTPStatus.CREATED


def test_saml_authn(
    signoz: SigNoz,
    idp: TestContainerIDP,  # pylint: disable=unused-argument
    driver: webdriver.Chrome,
    create_user_idp: Callable[[str, str, bool, str, str], None],
    idp_login: Callable[[str, str], None],
    get_token: Callable[[str, str], str],
) -> None:
    """
    Tests the SAML authn flow when SigNoz is served under a base path. The
    AssertionConsumerServiceURL in the AuthnRequest carries the /signoz prefix;
    the e2e browser login must complete and create the user.
    """
    # Create a user in the idp.
    create_user_idp("viewer@saml.basepath.test", "password", True)

    perform_saml_login(signoz, driver, idp_login, "viewer@saml.basepath.test", "password", base_path=BASE_PATH)

    # Assert that the user was created in signoz (lookup under the base path).
    admin_token = get_token(USER_ADMIN_EMAIL, USER_ADMIN_PASSWORD)

    users = requests.get(
        signoz.self.host_configs["8080"].get("/signoz/api/v2/users"),
        headers={"Authorization": f"Bearer {admin_token}"},
        timeout=5,
    )
    assert users.status_code == HTTPStatus.OK, users.text
    user = next((u for u in users.json()["data"] if u["email"] == "viewer@saml.basepath.test"), None)
    assert user is not None, "User with email 'viewer@saml.basepath.test' not found"

    user_with_roles = requests.get(
        signoz.self.host_configs["8080"].get(f"/signoz/api/v2/users/{user['id']}"),
        headers={"Authorization": f"Bearer {admin_token}"},
        timeout=5,
    )
    assert user_with_roles.status_code == HTTPStatus.OK, user_with_roles.text
    assert_user_has_role(user_with_roles.json()["data"], "signoz-viewer")
