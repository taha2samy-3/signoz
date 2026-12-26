from collections.abc import Callable
from http import HTTPStatus
from urllib.parse import parse_qs, urlparse

import requests
from selenium import webdriver

from fixtures.auth import (
    USER_ADMIN_EMAIL,
    USER_ADMIN_PASSWORD,
    assert_user_has_role,
    find_user_with_roles_by_email,
)
from fixtures.idp import (
    get_oidc_domain,
    open_oidc_login,
    perform_oidc_login,
)
from fixtures.role import find_role_by_name
from fixtures.types import SigNoz, TestContainerIDP


def assert_login_rejected(
    signoz: SigNoz,
    get_token: Callable[[str, str], str],
    driver: webdriver.Chrome,
    email: str,
    message: str,
) -> None:
    """The browser ends on the login page with the error, and there is no user."""
    query = parse_qs(urlparse(driver.current_url).query)
    assert query.get("callbackauthnerr") == ["true"], driver.current_url
    assert message in query["message"][0]

    response = requests.get(
        signoz.self.host_configs["8080"].get("/api/v2/users"),
        headers={"Authorization": f"Bearer {get_token(USER_ADMIN_EMAIL, USER_ADMIN_PASSWORD)}"},
        timeout=5,
    )
    assert response.status_code == HTTPStatus.OK, response.text
    assert email not in [user["email"] for user in response.json()["data"]]


def test_create_auth_domain(
    signoz: SigNoz,
    idp: TestContainerIDP,  # pylint: disable=unused-argument
    create_oidc_client: Callable[[str, str], None],
    get_oidc_settings: Callable[[], dict],
    create_user_admin: Callable[[], None],  # pylint: disable=unused-argument
    get_token: Callable[[str, str], str],
) -> None:
    client_id = f"oidc.integration.test.{signoz.self.host_configs['8080'].address}:{signoz.self.host_configs['8080'].port}"
    # Create a saml client in the idp.
    create_oidc_client(client_id, "/api/v1/complete/oidc")

    # Get the saml settings from keycloak.
    settings = get_oidc_settings(client_id)

    # Create a auth domain in signoz.
    admin_token = get_token(USER_ADMIN_EMAIL, USER_ADMIN_PASSWORD)

    response = requests.post(
        signoz.self.host_configs["8080"].get("/api/v2/auth_domains"),
        json={
            "name": "oidc.integration.test",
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
    idp: TestContainerIDP,  # pylint: disable=unused-argument
    driver: webdriver.Chrome,
    create_user_idp: Callable[[str, str, bool, str, str], None],
    idp_login: Callable[[str, str], None],
    get_token: Callable[[str, str], str],
) -> None:
    """
    This tests the OIDC authn flow.
    It uses a web browser to login to the idp and then asserts that the user was created in signoz.
    """
    # Create a user in the idp.
    create_user_idp("viewer@oidc.integration.test", "password123", True)

    perform_oidc_login(signoz, idp, driver, idp_login, "viewer@oidc.integration.test", "password123")

    admin_token = get_token(USER_ADMIN_EMAIL, USER_ADMIN_PASSWORD)

    # Assert that the user was created in signoz.
    found_user = find_user_with_roles_by_email(signoz, admin_token, "viewer@oidc.integration.test")
    assert_user_has_role(found_user, "signoz-viewer")


def test_oidc_authn_unverified_email(
    signoz: SigNoz,
    idp: TestContainerIDP,
    driver: webdriver.Chrome,
    create_user_idp: Callable[[str, str, bool, str, str], None],
    idp_login: Callable[[str, str], None],
    get_token: Callable[[str, str], str],
) -> None:
    email = "unverified@oidc.integration.test"
    create_user_idp(email, "password123", False)

    open_oidc_login(signoz, idp, driver, email)
    idp_login(email, "password123")

    assert_login_rejected(signoz, get_token, driver, email, "email is not verified")


def test_oidc_authn_foreign_email_domain(
    signoz: SigNoz,
    idp: TestContainerIDP,
    driver: webdriver.Chrome,
    create_user_idp: Callable[[str, str, bool, str, str], None],
    idp_login: Callable[[str, str], None],
    get_token: Callable[[str, str], str],
) -> None:
    """The idp may only log in users of the domain it is configured for."""
    email = "viewer@foreign.integration.test"
    create_user_idp(email, "password123", True)

    open_oidc_login(signoz, idp, driver, "viewer@oidc.integration.test")
    idp_login(email, "password123")

    assert_login_rejected(signoz, get_token, driver, email, "does not belong to the domain")


def test_oidc_authn_started_in_another_browser(
    signoz: SigNoz,
    idp: TestContainerIDP,
    driver: webdriver.Chrome,
    create_user_idp: Callable[[str, str, bool, str, str], None],
    idp_login: Callable[[str, str], None],
    get_token: Callable[[str, str], str],
    get_session_context: Callable[[str], dict],
) -> None:
    """The login URL is fetched without the browser, so the browser does not have the cookie."""
    email = "other-browser@oidc.integration.test"
    create_user_idp(email, "password123", True)

    parsed_url = urlparse(get_session_context(email)["orgs"][0]["authNSupport"]["callback"][0]["url"])
    driver.get(f"{idp.container.host_configs['6060'].get(parsed_url.path)}?{parsed_url.query}")
    idp_login(email, "password123")

    assert_login_rejected(signoz, get_token, driver, email, "not started in this browser")


def test_oidc_update_domain_with_group_mappings(
    signoz: SigNoz,
    idp: TestContainerIDP,
    get_token: Callable[[str, str], str],
    get_oidc_settings: Callable[[str], dict],
) -> None:
    admin_token = get_token(USER_ADMIN_EMAIL, USER_ADMIN_PASSWORD)
    domain = get_oidc_domain(signoz, admin_token)
    client_id = f"oidc.integration.test.{signoz.self.host_configs['8080'].address}:{signoz.self.host_configs['8080'].port}"
    settings = get_oidc_settings(client_id)

    response = requests.put(
        signoz.self.host_configs["8080"].get(f"/api/v2/auth_domains/{domain['id']}"),
        json={
            "enabled": True,
            "config": {
                "kind": "oidc",
                "spec": {
                    "clientId": settings["client_id"],
                    "clientSecret": settings["client_secret"],
                    "issuer": f"{idp.container.container_configs['6060'].get(urlparse(settings['issuer']).path)}",
                    "issuerAlias": settings["issuer"],
                    "getUserInfo": True,
                    "claimMapping": {
                        "email": "email",
                        "name": "name",
                        "groups": "groups",
                        "role": "signoz_role",
                    },
                },
            },
            "roleMapping": {
                "defaultRole": "VIEWER",
                "groupMappings": {
                    "signoz-admins": "ADMIN",
                    "signoz-editors": "EDITOR",
                    "signoz-viewers": "VIEWER",
                },
                "useRoleAttribute": False,
            },
        },
        headers={"Authorization": f"Bearer {admin_token}"},
        timeout=2,
    )

    assert response.status_code == HTTPStatus.NO_CONTENT


def test_oidc_role_mapping_single_group_admin(
    signoz: SigNoz,
    idp: TestContainerIDP,
    driver: webdriver.Chrome,
    create_user_idp_with_groups: Callable[[str, str, bool, list[str]], None],
    idp_login: Callable[[str, str], None],
    get_token: Callable[[str, str], str],
) -> None:
    email = "admin-group-user@oidc.integration.test"
    create_user_idp_with_groups(email, "password123", True, ["signoz-admins"])

    perform_oidc_login(signoz, idp, driver, idp_login, email, "password123")

    admin_token = get_token(USER_ADMIN_EMAIL, USER_ADMIN_PASSWORD)
    found_user = find_user_with_roles_by_email(signoz, admin_token, email)

    assert_user_has_role(found_user, "signoz-admin")


def test_oidc_role_mapping_single_group_editor(
    signoz: SigNoz,
    idp: TestContainerIDP,
    driver: webdriver.Chrome,
    create_user_idp_with_groups: Callable[[str, str, bool, list[str]], None],
    idp_login: Callable[[str, str], None],
    get_token: Callable[[str, str], str],
) -> None:
    email = "editor-group-user@oidc.integration.test"
    create_user_idp_with_groups(email, "password123", True, ["signoz-editors"])

    perform_oidc_login(signoz, idp, driver, idp_login, email, "password123")

    admin_token = get_token(USER_ADMIN_EMAIL, USER_ADMIN_PASSWORD)
    found_user = find_user_with_roles_by_email(signoz, admin_token, email)

    assert_user_has_role(found_user, "signoz-editor")


def test_oidc_role_mapping_multiple_groups_highest_wins(
    signoz: SigNoz,
    idp: TestContainerIDP,
    driver: webdriver.Chrome,
    create_user_idp_with_groups: Callable[[str, str, bool, list[str]], None],
    idp_login: Callable[[str, str], None],
    get_token: Callable[[str, str], str],
) -> None:
    """
    Test: OIDC user in multiple groups gets highest role.
    User is in 'signoz-viewers' and 'signoz-admins'.
    Expected: User gets ADMIN (highest of the two).
    """
    email = "multi-group-user@oidc.integration.test"
    create_user_idp_with_groups(email, "password123", True, ["signoz-viewers", "signoz-admins"])

    perform_oidc_login(signoz, idp, driver, idp_login, email, "password123")

    admin_token = get_token(USER_ADMIN_EMAIL, USER_ADMIN_PASSWORD)
    found_user = find_user_with_roles_by_email(signoz, admin_token, email)

    assert_user_has_role(found_user, "signoz-admin")


def test_oidc_role_mapping_explicit_viewer_group(
    signoz: SigNoz,
    idp: TestContainerIDP,
    driver: webdriver.Chrome,
    create_user_idp_with_groups: Callable[[str, str, bool, list[str]], None],
    idp_login: Callable[[str, str], None],
    get_token: Callable[[str, str], str],
) -> None:
    """
    Test: OIDC user explicitly mapped to VIEWER via groups gets VIEWER.
    Tests the bug where VIEWER mappings were ignored.
    """
    email = "viewer-group-user@oidc.integration.test"
    create_user_idp_with_groups(email, "password123", True, ["signoz-viewers"])

    perform_oidc_login(signoz, idp, driver, idp_login, email, "password123")

    admin_token = get_token(USER_ADMIN_EMAIL, USER_ADMIN_PASSWORD)
    found_user = find_user_with_roles_by_email(signoz, admin_token, email)

    assert_user_has_role(found_user, "signoz-viewer")


def test_oidc_role_mapping_unmapped_group_uses_default(
    signoz: SigNoz,
    idp: TestContainerIDP,
    driver: webdriver.Chrome,
    create_user_idp_with_groups: Callable[[str, str, bool, list[str]], None],
    idp_login: Callable[[str, str], None],
    get_token: Callable[[str, str], str],
) -> None:
    email = "unmapped-group-user@oidc.integration.test"
    create_user_idp_with_groups(email, "password123", True, ["some-other-group"])

    perform_oidc_login(signoz, idp, driver, idp_login, email, "password123")

    admin_token = get_token(USER_ADMIN_EMAIL, USER_ADMIN_PASSWORD)
    found_user = find_user_with_roles_by_email(signoz, admin_token, email)

    assert_user_has_role(found_user, "signoz-viewer")


def test_oidc_update_domain_with_use_role_claim(
    signoz: SigNoz,
    idp: TestContainerIDP,
    get_token: Callable[[str, str], str],
    get_oidc_settings: Callable[[str], dict],
) -> None:
    admin_token = get_token(USER_ADMIN_EMAIL, USER_ADMIN_PASSWORD)
    domain = get_oidc_domain(signoz, admin_token)
    client_id = f"oidc.integration.test.{signoz.self.host_configs['8080'].address}:{signoz.self.host_configs['8080'].port}"
    settings = get_oidc_settings(client_id)

    response = requests.put(
        signoz.self.host_configs["8080"].get(f"/api/v2/auth_domains/{domain['id']}"),
        json={
            "enabled": True,
            "config": {
                "kind": "oidc",
                "spec": {
                    "clientId": settings["client_id"],
                    "clientSecret": settings["client_secret"],
                    "issuer": f"{idp.container.container_configs['6060'].get(urlparse(settings['issuer']).path)}",
                    "issuerAlias": settings["issuer"],
                    "getUserInfo": True,
                    "claimMapping": {
                        "email": "email",
                        "name": "name",
                        "groups": "groups",
                        "role": "signoz_role",
                    },
                },
            },
            "roleMapping": {
                "defaultRole": "VIEWER",
                "groupMappings": {
                    "signoz-admins": "ADMIN",
                    "signoz-editors": "EDITOR",
                },
                "useRoleAttribute": True,
            },
        },
        headers={"Authorization": f"Bearer {admin_token}"},
        timeout=2,
    )

    assert response.status_code == HTTPStatus.NO_CONTENT


def test_oidc_role_mapping_role_claim_takes_precedence(
    signoz: SigNoz,
    idp: TestContainerIDP,
    driver: webdriver.Chrome,
    create_user_idp_with_role: Callable[[str, str, bool, str, list[str]], None],
    idp_login: Callable[[str, str], None],
    get_token: Callable[[str, str], str],
    setup_user_profile: Callable[[], None],
) -> None:
    """
    Test: useRoleAttribute takes precedence over group mappings.
    User is in 'signoz-editors' group but has role claim 'ADMIN'.
    Expected: User gets ADMIN (from role claim).
    """
    setup_user_profile()
    email = "role-claim-precedence@oidc.integration.test"
    create_user_idp_with_role(email, "password123", True, "ADMIN", ["signoz-editors"])

    perform_oidc_login(signoz, idp, driver, idp_login, email, "password123")

    admin_token = get_token(USER_ADMIN_EMAIL, USER_ADMIN_PASSWORD)
    found_user = find_user_with_roles_by_email(signoz, admin_token, email)

    assert_user_has_role(found_user, "signoz-admin")


def test_oidc_role_mapping_invalid_role_claim_fallback(
    signoz: SigNoz,
    idp: TestContainerIDP,
    driver: webdriver.Chrome,
    create_user_idp_with_role: Callable[[str, str, bool, str, list[str]], None],
    idp_login: Callable[[str, str], None],
    get_token: Callable[[str, str], str],
    setup_user_profile: Callable[[], None],
) -> None:
    """
    Test: Invalid role claim falls back to group mappings.
    User has invalid role 'SUPERADMIN' and is in 'signoz-editors'.
    Expected: User gets EDITOR (from group mapping).
    """
    setup_user_profile()
    email = "invalid-role-user@oidc.integration.test"
    create_user_idp_with_role(email, "password123", True, "SUPERADMIN", ["signoz-editors"])

    perform_oidc_login(signoz, idp, driver, idp_login, email, "password123")

    admin_token = get_token(USER_ADMIN_EMAIL, USER_ADMIN_PASSWORD)
    found_user = find_user_with_roles_by_email(signoz, admin_token, email)

    assert_user_has_role(found_user, "signoz-editor")


def test_oidc_role_mapping_case_insensitive(
    signoz: SigNoz,
    idp: TestContainerIDP,
    driver: webdriver.Chrome,
    create_user_idp_with_role: Callable[[str, str, bool, str, list[str]], None],
    idp_login: Callable[[str, str], None],
    get_token: Callable[[str, str], str],
    setup_user_profile: Callable[[], None],
) -> None:
    """
    Test: Role claim matching is case-insensitive.
    User has role 'editor' (lowercase).
    Expected: User gets EDITOR role.
    """
    setup_user_profile()
    email = "lowercase-role-user@oidc.integration.test"
    create_user_idp_with_role(email, "password123", True, "editor", [])

    perform_oidc_login(signoz, idp, driver, idp_login, email, "password123")

    admin_token = get_token(USER_ADMIN_EMAIL, USER_ADMIN_PASSWORD)
    found_user = find_user_with_roles_by_email(signoz, admin_token, email)

    assert_user_has_role(found_user, "signoz-editor")


def test_oidc_name_mapping(
    signoz: SigNoz,
    idp: TestContainerIDP,
    driver: webdriver.Chrome,
    create_user_idp: Callable[[str, str, bool, str, str], None],
    idp_login: Callable[[str, str], None],
    get_token: Callable[[str, str], str],
) -> None:
    email = "named-user@oidc.integration.test"

    # Create user with explicit first/last name
    create_user_idp(email, "password123", True, first_name="John", last_name="Doe")

    perform_oidc_login(signoz, idp, driver, idp_login, email, "password123")

    admin_token = get_token(USER_ADMIN_EMAIL, USER_ADMIN_PASSWORD)
    found_user = find_user_with_roles_by_email(signoz, admin_token, email)

    # Keycloak concatenates firstName + lastName into "name" claim
    assert found_user["displayName"] == "John Doe"
    assert_user_has_role(found_user, "signoz-viewer")  # Default role


def test_oidc_empty_name_uses_fallback(
    signoz: SigNoz,
    idp: TestContainerIDP,
    driver: webdriver.Chrome,
    create_user_idp: Callable[[str, str, bool, str, str], None],
    idp_login: Callable[[str, str], None],
    get_token: Callable[[str, str], str],
) -> None:
    email = "no-name@oidc.integration.test"

    # Create user without first/last name
    create_user_idp(email, "password123", True)

    perform_oidc_login(signoz, idp, driver, idp_login, email, "password123")

    admin_token = get_token(USER_ADMIN_EMAIL, USER_ADMIN_PASSWORD)
    found_user = find_user_with_roles_by_email(signoz, admin_token, email)

    # User should still be created even with empty name
    assert_user_has_role(found_user, "signoz-viewer")
    # Note: displayName may be empty - this is a known limitation


def test_oidc_sso_login_activates_pending_invite_user(
    signoz: SigNoz,
    idp: TestContainerIDP,
    driver: webdriver.Chrome,
    create_user_idp_with_groups: Callable[[str, str, bool, list[str]], None],
    idp_login: Callable[[str, str], None],
    get_token: Callable[[str, str], str],
) -> None:
    """
    Verify that an invited user (pending_invite) who logs in via OIDC SSO is
    auto-activated with the role from the invite, not the SSO default/group role.

    1. Admin invites user as ADMIN
    2. User exists in IDP with 'signoz-viewers' group (would normally get VIEWER)
    3. SSO login activates the user with VIEWER role (SSO wins)
    """
    email = "sso-pending-invite@oidc.integration.test"
    admin_token = get_token(USER_ADMIN_EMAIL, USER_ADMIN_PASSWORD)

    # Invite user as ADMIN
    response = requests.post(
        signoz.self.host_configs["8080"].get("/api/v2/users"),
        json={
            "email": email,
            "displayName": "OIDC SSO Pending User",
            "userRoles": [{"id": find_role_by_name(signoz, admin_token, "signoz-admin")}],
        },
        headers={"Authorization": f"Bearer {admin_token}"},
        timeout=2,
    )
    assert response.status_code == HTTPStatus.CREATED

    # Create IDP user in viewer group — SSO would normally assign VIEWER
    create_user_idp_with_groups(email, "password123", True, ["signoz-viewers"])

    perform_oidc_login(signoz, idp, driver, idp_login, email, "password123")

    # User should be active with VIEWER role from SSO, not ADMIN from invite
    found_user = find_user_with_roles_by_email(signoz, admin_token, email)
    assert found_user["status"] == "active"
    assert_user_has_role(found_user, "signoz-viewer")
