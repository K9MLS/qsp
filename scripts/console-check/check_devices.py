"""The Overview's device lists and Links & services.

Each check names what it protects. To see one fail, undo the thing its
docstring names in console/static/console.js and run this again.
"""
from harness import Page


def peer(**extra):
    p = {"id": 315544, "callsign": "KD9EJA", "callsign_source": "operator", "protocol": "ipsc",
         "state": "connected", "ready": True, "connected_for": "25m", "idle_for": "3s",
         "color_code": "1", "location": "Cumberland, WI"}
    p.update(extra)
    return p


def peers(list_, **extra):
    body = {"enabled": True, "forwarding": True, "peers": list_, "active_calls": [],
            "recent_calls": [], "refused": [], "traffic": {}}
    body.update(extra)
    return lambda rq: (200, body)


def health(results):
    return lambda rq: (200, {"status": "healthy", "results": results})


def open_overview(api):
    return Page("", api=api)


def check_a_dmr_device_keeps_every_fact_in_fewer_columns():
    """Ten columns became four, and nothing was dropped: kind and ID under the
    name, up and heard in Link, colour code and place together.

    Break it: leave peerPlace out of the row in renderPeers."""
    p = open_overview({("GET", "/api/peers"): peers([peer()])})
    try:
        assert p.page.text_content("#peers-title") == "Connected DMR devices"
        row = p.page.locator("#peers-body tbody tr").inner_text()
        for want in ("KD9EJA", "IPSC", "315544", "up 25m", "heard 3s ago", "CC 1", "Cumberland, WI"):
            assert want in row, (want, row)
        heads = p.page.locator("#peers-body thead th").all_inner_texts()
        assert [h.lower() for h in heads] == ["device", "link", "colour code · location"], heads
        assert not p.errors, p.errors
    finally:
        p.close()


def check_a_device_still_logging_in_says_so_in_words():
    """A peer part-way through logging in is amber, and its state is written
    out: colour is never the only way to tell.

    Break it: draw linkUp for every peer whatever p.ready says."""
    half = peer(id=3155413, callsign="KB9TYC", protocol="homebrew", ready=False, state="authenticating",
                connected_for="", color_code="", location="")
    p = open_overview({("GET", "/api/peers"): peers([half])})
    try:
        row = p.page.locator("#peers-body tbody tr").inner_text().lower()
        assert "authenticating" in row, row
        assert p.page.locator("#peers-body .device__dot--warn").count() == 1
        assert not p.errors, p.errors
    finally:
        p.close()


def check_links_and_services_lists_what_this_server_runs():
    """Zello, the transcoders and links to other servers report to Health at
    the foot of the page; a stopped transcoder is a Zello user who hears
    nothing, so they are listed near the devices. A switched-off service is
    not listed: it is not running, so nothing about it is wrong.

    Break it: drop the `status === "unavailable"` test in renderServices."""
    results = [
        {"name": "upstream:BCARA", "status": "healthy", "summary": "linked, carrying TG 9"},
        {"name": "transcoder:dongle", "status": "degraded", "summary": "reconnecting to AMBEserver"},
        {"name": "zello", "status": "unavailable", "summary": "Zello is switched off on this server."},
        {"name": "routing", "status": "healthy", "summary": "forwarding"},
    ]
    p = open_overview({("GET", "/api/peers"): peers([]), ("GET", "/healthz"): health(results)})
    try:
        assert p.page.is_visible("#services"), "Links & services is not shown"
        rows = [r.lower() for r in p.page.locator("#services-body .service").all_inner_texts()]
        assert len(rows) == 2, rows
        assert "link to bcara" in rows[0] and "carrying tg 9" in rows[0], rows[0]
        assert "ambe transcoder dongle" in rows[1] and "degraded" in rows[1], rows[1]
        assert p.page.text_content("#services-count") == "1 of 2 healthy"
        assert not p.errors, p.errors
    finally:
        p.close()


def check_no_services_means_no_panel():
    """A server with no links, no transcoder and Zello off has nothing to
    list, and an empty panel would read as something missing.

    Break it: never set servicesPanel.hidden."""
    results = [{"name": "zello", "status": "unavailable", "summary": "off"},
               {"name": "process", "status": "healthy", "summary": "running"}]
    p = open_overview({("GET", "/api/peers"): peers([]), ("GET", "/healthz"): health(results)})
    try:
        assert not p.page.is_visible("#services"), "an empty Links & services panel shows"
        assert not p.errors, p.errors
    finally:
        p.close()


def check_the_devices_come_before_the_counters():
    """The question the page is opened with is what is connected; the
    counters are for when something looks wrong.

    Break it: put the traffic section back above #peers in index.html."""
    p = open_overview({("GET", "/api/peers"): peers([peer()])})
    try:
        order = p.page.evaluate(
            "() => [...document.querySelectorAll('main > section.panel')].map(s => s.id)")
        assert order.index("onair") < order.index("peers") < order.index("p25-devices") \
            < order.index("services") < order.index("traffic"), order
        assert not p.errors, p.errors
    finally:
        p.close()
