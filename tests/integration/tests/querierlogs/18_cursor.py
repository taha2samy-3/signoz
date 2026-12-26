from collections.abc import Callable
from datetime import UTC, datetime, timedelta
from http import HTTPStatus

import pytest

from fixtures import types
from fixtures.auth import USER_ADMIN_EMAIL, USER_ADMIN_PASSWORD
from fixtures.logs import Logs
from fixtures.querier import BuilderQuery, OrderBy, RequestType, TelemetryFieldKey, make_query_request


@pytest.mark.parametrize("direction", ["desc", "asc"])
def test_logs_cursor_pages_continue_after_late_logs(
    signoz: types.SigNoz,
    create_user_admin: None,  # pylint: disable=unused-argument
    get_token: Callable[[str, str], str],
    insert_logs: Callable[[list[Logs]], None],
    direction: str,
) -> None:
    """
    Setup:
    Insert 7 logs, 4 of which share one timestamp, and after the first page
    insert 3 more on the side of the list that was already read.

    Tests:
    Following nextCursor returns the 7 logs once each, in order.
    """
    now = datetime.now(tz=UTC).replace(microsecond=0)
    shared = now - timedelta(seconds=30)
    timestamps = [now - timedelta(seconds=40), now - timedelta(seconds=35)] + [shared] * 4 + [now - timedelta(seconds=20)]
    insert_logs([Logs(timestamp=timestamp, body=f"log {i}") for i, timestamp in enumerate(timestamps)])

    token = get_token(USER_ADMIN_EMAIL, USER_ADMIN_PASSWORD)
    query = BuilderQuery(
        signal="logs",
        name="A",
        limit=3,
        order=[OrderBy(TelemetryFieldKey("timestamp"), direction), OrderBy(TelemetryFieldKey("id"), direction)],
    ).to_dict()

    rows = []
    for page in range(4):
        response = make_query_request(
            signoz,
            token,
            start_ms=int((now - timedelta(minutes=5)).timestamp() * 1000),
            end_ms=int(now.timestamp() * 1000),
            request_type=RequestType.RAW,
            queries=[query],
        )
        assert response.status_code == HTTPStatus.OK, response.text
        result = response.json()["data"]["data"]["results"][0]
        rows.extend(result["rows"] or [])
        if not result["nextCursor"]:
            break
        query["spec"]["cursor"] = result["nextCursor"]

        if page == 0:
            late = now - timedelta(seconds=10 if direction == "desc" else 60)
            insert_logs([Logs(timestamp=late, body=f"late {i}") for i in range(3)])

    ids = [row["data"]["id"] for row in rows]
    assert len(ids) == len(set(ids)) == 7
    assert {row["data"]["body"] for row in rows} == {f"log {i}" for i in range(7)}
    order = [(row["timestamp"], row["data"]["id"]) for row in rows]
    assert order == sorted(order, reverse=direction == "desc")
