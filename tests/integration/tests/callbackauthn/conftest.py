import pytest
from testcontainers.core.container import Network

from fixtures import types
from fixtures.idp import SAML_HOST
from fixtures.network import free_port
from fixtures.signoz import create_signoz


@pytest.fixture(name="signoz", scope="package")
def signoz_external_url(  # pylint: disable=too-many-arguments,too-many-positional-arguments
    network: Network,
    zeus: types.TestContainerDocker,
    gateway: types.TestContainerDocker,
    sqlstore: types.TestContainerSQL,
    clickhouse: types.TestContainerClickhouse,
    tls: types.TLS,
    request: pytest.FixtureRequest,
    pytestconfig: pytest.Config,
) -> types.SigNoz:
    """Package-scoped SigNoz with an external URL, which SAML logins need."""
    port = free_port()
    return create_signoz(
        network=network,
        zeus=zeus,
        gateway=gateway,
        sqlstore=sqlstore,
        clickhouse=clickhouse,
        request=request,
        pytestconfig=pytestconfig,
        cache_key="signoz_callbackauthn",
        env_overrides={"SIGNOZ_GLOBAL_EXTERNAL__URL": f"http://{SAML_HOST}:{port}"},
        tls=tls,
        host_port=port,
    )
