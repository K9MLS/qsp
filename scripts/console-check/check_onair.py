"""The Overview's On air section: a row per live call, DMR and P25 at once.

Each check names what it protects. To see one fail, undo the thing its
docstring names in console/static/console.js and run this again.
"""
from datetime import datetime, timedelta, timezone

from harness import Page


def iso(seconds_ago):
    at = datetime.now(timezone.utc) - timedelta(seconds=seconds_ago)
    return at.strftime("%Y-%m-%dT%H:%M:%S.%f")[:-3] + "Z"


def dmr_call(**extra):
    c = {"source": 315544, "source_name": "KD9EJA", "target": 3100, "group": True,
         "timeslot": 1, "mode": "DMR", "duration": "7s", "frames": 117, "voice": True,
         "started_at": iso(7)}
    c.update(extra)
    return c


def p25_call(**extra):
    c = {"source": 3127045, "source_name": "AD0MI", "target": 10200, "group": True,
         "mode": "P25", "via": "AD0MI", "duration": "14s", "frames": 78, "voice": True,
         "started_at": iso(14)}
    c.update(extra)
    return c


def peers(active, recent=None, enabled=True, p25=True):
    traffic = {"p25": {"gateways": []}} if p25 else {}
    return lambda rq: (200, {"enabled": enabled, "forwarding": True, "peers": [],
                             "active_calls": active, "recent_calls": recent or [],
                             "traffic": traffic, "refused": []})


def rows(p):
    return p.page.locator("#onair-body .onair__row").all_inner_texts()


def check_both_modes_show_newest_first():
    """A DMR and a P25 call at the same moment are two rows, newest on top,
    each with its mode written out. One banner could show only one.

    Break it: draw only live[0] in renderOnAir."""
    p = Page("", api={("GET", "/api/peers"): peers([p25_call(), dmr_call()])})
    try:
        got = rows(p)
        assert len(got) == 2, got
        assert got[0].startswith("DMR") and "KD9EJA" in got[0] and "TG 3100" in got[0], got[0]
        assert "Timeslot 1" in got[0], got[0]
        assert got[1].startswith("P25") and "AD0MI" in got[1] and "via AD0MI" in got[1], got[1]
        assert p.page.text_content("#onair-count") == "2 calls"
        assert p.page.locator("#onair-body .onair__row--dmr").count() == 1
        assert p.page.locator("#onair-body .onair__row--p25").count() == 1
        assert not p.errors, p.errors
    finally:
        p.close()


def check_the_clock_counts_between_refreshes():
    """The page polls every ten seconds. A clock built on duration stood
    still for ten and jumped; it counts from started_at instead.

    Break it: stop setting the tickOnAir interval."""
    p = Page("", api={("GET", "/api/peers"): peers([dmr_call()])}, clock=True)
    try:
        first = p.page.text_content(".onair__clock")
        p.pass_time(3)
        later = p.page.text_content(".onair__clock")
        a = int(first.split(":")[1])
        b = int(later.split(":")[1])
        assert 2 <= b - a <= 4, (first, later)
        assert not p.errors, p.errors
    finally:
        p.close()


def check_an_older_server_still_counts():
    """A server without started_at still says how long, from its own
    duration, and not from 1970.

    Break it: in liveSeconds, use started_at alone."""
    old = dmr_call(duration="7s")
    del old["started_at"]
    p = Page("", api={("GET", "/api/peers"): peers([old])})
    try:
        assert p.page.text_content(".onair__clock") == "0:07", p.page.text_content(".onair__clock")
        assert not p.errors, p.errors
    finally:
        p.close()


def check_a_text_message_is_not_on_air():
    """A text message is one-frame data bursts, each its own call. On air is
    for somebody talking.

    Break it: drop the voice filter in liveVoice."""
    burst = dmr_call(voice=False, frames=1, duration="0s")
    p = Page("", api={("GET", "/api/peers"): peers([burst])})
    try:
        assert rows(p) == [], rows(p)
        assert p.page.text_content("#onair-count") == "quiet"
        assert not p.errors, p.errors
    finally:
        p.close()


def check_quiet_says_how_long_and_who_was_last():
    """Nothing keyed up is one line: how long it has been quiet, and the last
    call, so "has anybody been on?" is still answered.

    Break it: return the quiet line without the last call."""
    last = p25_call(duration="1m6s", ended_at=iso(720), started_at=iso(786))
    p = Page("", api={("GET", "/api/peers"): peers([], [last])})
    try:
        text = p.page.inner_text("#onair-body")
        assert "Nothing on air" in text, text
        assert "Quiet for 12m" in text, text
        assert "Last call AD0MI" in text and "TG 10200" in text and "P25" in text and "1m6s" in text, text
        assert not p.errors, p.errors
    finally:
        p.close()


def check_the_tab_says_who_is_talking():
    """A net control with the console in a background tab sees a call begin
    in the tab's title, and the title goes back when it ends.

    Break it: never set document.title in renderOnAir."""
    state = {"live": True}

    def answer(rq):
        return peers([dmr_call()] if state["live"] else [])(rq)
    p = Page("", api={("GET", "/api/peers"): answer}, clock=True)
    try:
        title = p.page.title()
        assert title.startswith("\u25cf KD9EJA \u00b7 TG 3100"), title
        state["live"] = False
        p.pass_time(11)
        assert not p.page.title().startswith("\u25cf"), p.page.title()
        assert not p.errors, p.errors
    finally:
        p.close()


def check_no_listener_means_no_section():
    """With no listener there is nothing to hear, and "nothing on air" would
    describe a switched-off radio as a quiet one.

    Break it: leave onAir.hidden false in the disabled branch."""
    p = Page("", api={("GET", "/api/peers"): peers([], enabled=False, p25=False)})
    try:
        assert not p.page.is_visible("#onair"), "On air shows with no listener"
        assert not p.errors, p.errors
    finally:
        p.close()


def check_a_phone_keeps_the_row_inside_the_screen():
    """On a phone the row wraps under the talker instead of running off the
    right edge.

    Break it: remove the max-width: 767px rule for .onair__row."""
    p = Page("", api={("GET", "/api/peers"): peers([p25_call(), dmr_call()])}, viewport=(390, 844))
    try:
        over = p.page.evaluate("""() => [...document.querySelectorAll('.onair__row')]
            .some(r => r.scrollWidth > r.clientWidth + 1 || r.getBoundingClientRect().right > innerWidth)""")
        assert not over, "an On air row runs past the screen on a phone"
        assert not p.errors, p.errors
    finally:
        p.close()


def check_a_server_clock_that_disagrees_does_not_move_the_timer():
    """The clock counted from started_at by the browser's clock, so a server
    five minutes ahead of the desktop showed 0:00. It counts the server's own
    duration on from when it arrived.

    Break it: in liveSeconds, prefer started_at to duration."""
    ahead = dmr_call(duration="7s", started_at=iso(-300))
    p = Page("", api={("GET", "/api/peers"): peers([ahead])})
    try:
        got = p.page.text_content(".onair__clock")
        assert got in ("0:07", "0:08"), got
        assert not p.errors, p.errors
    finally:
        p.close()


def check_quiet_counts_up_between_refreshes():
    """"Quiet for 4s" stood still for ten seconds and then jumped.

    Break it: in tickOnAir, select only .onair__clock."""
    last = p25_call(duration="9s", ago="4s", ended_at=iso(4), started_at=iso(13))
    p = Page("", api={("GET", "/api/peers"): peers([], [last])}, clock=True)
    try:
        assert p.page.text_content(".onair__quiet-for") == "Quiet for 4s"
        p.pass_time(3)
        got = p.page.text_content(".onair__quiet-for")
        assert got in ("Quiet for 7s", "Quiet for 6s", "Quiet for 8s"), got
        assert not p.errors, p.errors
    finally:
        p.close()
