from collections.abc import Callable
from datetime import UTC, datetime, timedelta
from http import HTTPStatus

import pytest

from fixtures import types
from fixtures.auth import USER_ADMIN_EMAIL, USER_ADMIN_PASSWORD
from fixtures.metrics import Metrics
from fixtures.querier import (
    build_builder_query,
    get_all_warnings,
    get_series_values,
    make_query_request,
)


# Two pods report 1 each, so every point of the sum must be 2: a lower one means
# that a step was too short to hold a sample of both.
@pytest.mark.parametrize(
    "pod_intervals, requested_step, expected_step",
    [
        ((10, 10), 10, 10),
        ((10, 10), 5, 10),
        ((10, 30), 10, 30),
        ((10, 60), 10, 60),
    ],
    ids=["same_as_reporting", "below_reporting", "one_slower_pod", "one_pod_every_minute"],
)
def test_step_below_a_minute(
    signoz: types.SigNoz,
    create_user_admin: None,  # pylint: disable=unused-argument
    get_token: Callable[[str, str], str],
    insert_metrics: Callable[[list[Metrics]], None],
    pod_intervals: tuple[int, int],
    requested_step: int,
    expected_step: int,
) -> None:
    now = datetime.now(tz=UTC).replace(second=0, microsecond=0)
    start = now - timedelta(minutes=15)
    metric_name = f"test_short_step_{pod_intervals[1]}_{requested_step}"
    insert_metrics(
        [
            Metrics(
                metric_name=metric_name,
                labels={"pod": f"pod-{index}"},
                timestamp=start + timedelta(seconds=second + 3 * index),
                value=1.0,
                type_="Gauge",
                is_monotonic=False,
            )
            for index, interval in enumerate(pod_intervals)
            for second in range(0, 15 * 60, interval)
        ]
    )

    token = get_token(USER_ADMIN_EMAIL, USER_ADMIN_PASSWORD)
    response = make_query_request(
        signoz,
        token,
        int(start.timestamp() * 1000),
        int(now.timestamp() * 1000),
        [build_builder_query("A", metric_name, "latest", "sum", temporality="unspecified", step_interval=requested_step)],
    )

    assert response.status_code == HTTPStatus.OK
    data = response.json()
    assert data["data"]["meta"]["stepIntervals"] == {"A": expected_step}
    assert len(get_all_warnings(data)) == (0 if requested_step == expected_step else 1)
    values = get_series_values(data, "A")
    assert len(values) == 15 * 60 // expected_step
    assert {value["value"] for value in values} == {2}
