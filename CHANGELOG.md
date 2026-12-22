# Changelog

All notable changes to QSP. Dates are UTC.

## [Unreleased]

### Fixed

- **`scripts/overview-screenshot` photographs the Overview again.** Since
  ADR-0056 a fresh server sends every page to setup, so the script took a
  picture of the setup form. It now creates its throwaway administrator with
  the one-time token from the server's log, and still photographs the page
  signed out. `HANDOVER.md` and `PROJECT_MEMORY.md` (8t) cover 0.1.352 to
  0.1.358.
- **The DMR listener's health recovers on its own after a failed send.** It
  was degraded from the first response QSP could not send until it was
  restarted, so one hotspot dropping off mid-reply left an amber line that
  nothing cleared. It is degraded while a send has failed in the last five
  minutes, and the total is kept in the detail as `write_errors`.
- **A working transcoder no longer reads degraded after a restart.** Both
  transcoder checks were healthy only once audio had crossed both ways
  since QSP started, so a working Zello link and its AMBE dongle were amber
  until somebody happened to talk from each side, with fix text admitting
  it was "expected, not a fault". `transcoder-audio` is now healthy unless
  the vocoder encodes frames radios will not play, and names the direction
  not yet used in its summary; `transcoder` is healthy whenever the chip is
  reachable and failing when it is not. The top Health pill and `/healthz`
  follow, so a monitor watching them gets no false alert after a restart.
- **On air showed a DMR or Zello call late, or never.** A DMR over opens
  with a voice LC header before its first voice frame, and the call was not
  voice until that frame arrived; the console asks the moment a call starts,
  so On air left it out until the next poll ten seconds later, and a short
  over never appeared. A call opened by a voice header is now voice to the
  console. A text message opens with a data header and stays out. The call
  record and the merging of data bursts are unchanged.
- **On air's clock no longer depends on the server's and the browser's
  clocks agreeing.** It starts from the server's own duration and counts on
  in the browser, so a desktop a few minutes off no longer shows 0:00. "Quiet
  for" counts up between refreshes the same way, from the server's ago.
- **A connected device is one line.** Each device row was 74px, with a
  second line under each fact; what was underneath now follows on the same
  line, and a row is about 41px.

### Changed

- **Connected DMR devices and Connected P25 devices, as two lists under On
  air, with Links & services after them.** The DMR list is the old
  Connected peers table in four columns instead of ten, and keeps every
  fact: kind and radio ID under the callsign, up and last heard in Link,
  colour code and location together, talkgroups and address when there are
  any. The P25 gateways and repeaters leave the folded Stations line inside
  Traffic for a panel of their own, always open, with what is linked summed
  on one line and the RT/RT sentence under the list. Links & services lists
  the links to other servers, the AMBE transcoders and Zello from the
  Health report, only those this server runs. Traffic moves below them. A
  link that is up has a dot that beats once each refresh; one still logging
  in is amber and says its state. The stations section's stored open or
  closed choice is gone with the fold.
- **On air, at the top of the Overview: one row per live call, DMR and P25
  at once.** Each row gives the mode (DMR in blue, P25 in amber, always
  with the word beside the colour), who is talking with their radio ID,
  the talkgroup or private call, the timeslot, where a P25 call came in,
  "not carried" when it lost the turn, the frame count, and a clock that
  counts every second from the call's start. Newest first. Text messages
  are left to Last heard. When nobody is keyed up the section is one line:
  how long it has been quiet and the last call. The browser tab's title
  names the live call, so a call is seen to begin from a background tab.
  On a phone each row wraps under the talker. Hidden when no listener is
  on. Two colour tokens, `--color-mode-dmr` and `--color-mode-p25`, are
  held to the 4.5:1 floor by a new test, and the token test now reads names
  with digits in them, which it could not before.
- **A live call says when it began.** Each call in `/api/peers` carries
  `started_at` (UTC), DMR and P25 alike, so the console can count a call's
  time every second instead of showing a figure that was fresh only when the
  page last polled. Absent when the start is not known.

### Added

- **A DVSwitch guide for node owners, at `/dvswitch` on every server.** The
  Join page's AllStar section was all settings and never said why anybody
  would want them. It is now one paragraph saying what DVSwitch gets an
  AllStar owner, with a link to a guide. The guide opens with four routes,
  each saying who sets it up and how far it can be trusted:
  - **AllStar to DMR**: FM users on the node talk on this network's DMR
    talkgroups.
  - **AllStar to P25**: the same on the P25 side, heard by P25 hotspots and
    the Motorola repeaters linked here.
  - **YSF, D-STAR or NXDN onto DMR**, for the administrator.
  - **DMR and P25 as one conversation**, for the administrator.

  Then it covers what you need (DVSwitch, a vocoder, an admitted DMR ID) and
  the settings for DMR and for P25, with this server's address, ports and
  talkgroups filled in. Talkgroups are shown as they arrive, which is the
  number a node sets. The P25 steps appear only when the server accepts P25
  gateways; otherwise the guide says so rather than giving a port nothing
  answers on. Every route is marked **Published** or **Not known**, because
  nobody has linked DVSwitch to QSP yet, and the guide says that too. The
  join API now carries the P25 port. The AllStar doc becomes
  `docs/DVSWITCH.md`, the operator's half, covering all four routes.
- **AllStar links through DVSwitch, and QSP no longer promises a connector.**
  The health report said AllStar was "planned for roadmap phase 5". It is
  not planned: an AllStar node reaches QSP through DVSwitch, whose
  MMDVM_Bridge logs in exactly as a hotspot does and transcodes on the
  node's own vocoder, so it takes nothing from the AMBE dongle Zello uses.
  The check is gone, as EchoLink's went in 0.1.260, and a test keeps it from
  returning as "planned". The Join page has a folded **Linking an AllStar
  node** section with this server's address and port filled into the
  `MMDVM_Bridge.ini` values, and `docs/DVSWITCH.md` (then `ALLSTAR.md`) covers the server's half
  and why there is no native connector. Both say plainly that no node has
  been linked to QSP this way yet.
- **Last heard is a window ten rows tall.** All fifty calls are kept, and the
  panel no longer runs the length of the Overview: about 600 pixels where it
  was 2,400. The column headings stay put while the rows scroll, the caption
  above says how many calls there are and "scroll for more" while there are,
  and a soft fade at the foot shows there is more below and goes at the end.
  When the list refreshes with new calls, **the call you were reading stays
  where it was** rather than sliding down a row for every arrival; at the
  top, new calls appear in view. Eight rows on a phone.
- **The Join page tells members which text format to use.** A member's BTech,
  set to "DMR Standard", texted his Motorola 6550 and nothing showed, and the
  network was suspected first. QSP carries a text exactly as the sending
  radio packed it, so the sender's format decides who can read it. A new
  **Text messages** section after the steps says to choose **M-SMS**, shows
  which radios read each format (M-SMS, DMR Standard, H-M), and covers the
  CAI network of 12 and turning off a single-network hotspot's automatic
  rewrite rules. The README says the same.
- **The Overview's P25 stations fold to one line.** Every gateway and
  repeater was a sentence in one paragraph under the P25 counters, so two
  repeaters took four lines of the page on every visit. They are now a
  **Stations** line: how many repeaters are linked, how many gateways, and who
  was heard last, in chips. Click it, or press Enter on it, and a table opens
  with one row per station: its link (with how long it has been up), the last
  radio heard, calls, and frames heard, carried and sent. Anything that needs
  doing is never folded away: an amber chip counts it, and the sentence
  saying what to change stays below the line, open or not. The page
  remembers whether you keep it open, the ten-second refresh no longer
  replaces the section unless something in it changed, and a keyboard user
  on it keeps their place when it does.
- **QSP says when a repeater's calls go one way, and why.** A Quantar whose
  codeplug has RT/RT Configuration disabled marks every call it puts on the
  wireline that way, and another repeater with it enabled does not transmit
  them: the link is up, the calls arrive, and nothing is heard. Found on
  22 October linking a second repeater across the internet, with a packet
  capture before and after the codeplug changed. QSP now logs `this repeater
  marks its calls RT/RT disabled` once per link, and the Overview names the
  repeater in amber with the setting to change.
- **The P25 site guide covers a second site across the internet**: a port
  forward limited by Allowed routers, with no VPN, the timing measured, calls
  between two repeaters both ways, the Cisco 1841 that did it, which images
  refused STUN, and that the first Allowed routers entry locks out every
  router not on the list.
- **The Weather page finds your county and zone codes by name.** It sent
  operators to alerts.weather.gov to look them up, and NWS retired that site
  in December 2025, with nothing official in its place that lists a state's
  codes. Under **Find your codes**, choose a state: QSP asks the NWS API it
  already reads alerts from for every county and forecast zone there, lists
  them by name, and Add puts one in the box. A box lets the list be narrowed
  by name. A state's list is kept for a day. The links to the retired site
  are gone; what is in effect now is at weather.gov/alerts. New endpoint
  `POST /api/weather/area` (session only, as the code check is).
- **The console's pages are now checked in a real browser.** Nothing in the
  gates ran the console's JavaScript; the Go tests read it as text.
  `scripts/console-check/run.py` opens a page in Chromium against a stand-in
  for the server and checks what it sends and shows. The Bridges page is the
  first, with nine checks. `scripts/check.sh` runs it when Python's
  playwright is installed and says so when it is not.
- **An administrator can change their own password.** Administration,
  under Administrators, has "Change my password": the current password and
  the new one twice. Until now the only way to a new password was Reset,
  which makes one up. The current password is asked for because a console
  left open would otherwise be an account given away, and a wrong one is
  counted against your address exactly as a failed sign-in is. The new one
  needs at least 12 characters. You stay signed in where you changed it and
  are signed out everywhere else.
- **Servers are on the map.** The Overview's map drew the stations registered
  with a server and nothing else. It now draws the server itself, from the
  latitude and longitude in the Identity panel on the Network page, and the
  servers it is linked to: a server you dialled now says where it is, which
  it did not before, and a server that dialled you was already drawn but as
  though it were a hotspot. A server's pin is a square where a station's is
  round, and its label says "server" or "this server". The line above the map
  counts them. **Nothing new to set**: a server with no position is drawn
  nowhere, on its own map or anybody else's. The map is public and the panel
  now says so; a position for the town is enough. **Both ends of a link need
  0.1.323 for the server you dialled to appear**; an older server ignores
  what it is told and says nothing back, and the link is unaffected.
- **The full backup can be made and restored from the console.** QSP has had
  an encrypted backup that carries the settings, every stored credential and
  the password files since ADR-0065, and no page offered it: the
  Administration page had only the backup with no passwords in it, so the one
  that rebuilds a server could be used only by writing the requests by hand.
  **Backup and restore** on the Administration page now has both. Making one
  asks for a passphrase twice, because a backup locked with a typing mistake
  cannot be opened, and shows the warning that the passphrase is yours to
  keep. Restoring one takes the file and its passphrase, shows what it would
  do before anything changes, and afterwards lists the credentials and
  password files that came back, any that could not be written, and any
  still missing. The page says plainly which backup is safe to send to
  somebody and which is not. No change to the server.
- **Calls to a Motorola P25 repeater are held a moment and sent evenly.**
  QSP wrote each piece of voice to a repeater the instant it arrived, so
  audio that reached QSP late went to the transmitter late. The start of each
  call now waits 60 milliseconds, and the rest follows at the rate it is
  spoken, so audio up to that late still goes out on time. Every call to a
  repeater is delayed by the same amount. **Hold before transmitting**, on
  the Network panel, sets it from 0 to 200; 0 is how QSP behaved before.
  Nothing is dropped and nothing is hurried: the serial line has no room to
  send voice faster than it is spoken. The log line "a call was sent to the
  repeater" gives the longest gap in what arrived and how many times the
  repeater was left with nothing to send. **It evens out what reaches QSP,
  not what happens between QSP and the router**, which comes after it and
  depends on the repeater. **Not yet heard on air.** Saving a hold on the
  page adds `hold_ms` to the configuration, which a version before 0.1.315
  will not start with; clear the box and save before going back.
- The handover and the new-session brief are brought up to 2026-10-04: what
  runs where, how to go back, and what is still open for Motorola P25
  repeaters. No change to what QSP does.
- **A radio with a Talker Alias no longer loses audio through a Motorola
  repeater.** An over longer than about a second arrived as three calls: the
  first second with no end, a call from a station that does not exist
  ("5002016 to TG 4929869", which is the letters of the alias read as radio
  IDs), and the rest as a new call. Every destination was still held by the
  first, so about a second and a half of each over was refused, on every
  key-up, on every linked server, on Zello and on other repeaters. The repeater
  changes the stream ID and the IDs in its own frame headers for the
  superframe that carries the alias, and QSP took a new stream ID to mean a
  new call. **A call now begins where the repeater marks a beginning** — its
  header frames — and ends on its terminator or after a pause; everything
  between is one call, from the radio that opened it. Captured from an XPR8300
  (`testdata/ipsc/ipsc-talker-alias.pcap`); not yet seen from an SLR5700. The
  alias itself still crosses to radios on hotspots inside the voice, as before.
- A test of the Motorola repeater link waited for a transmission to begin and
  then asserted its frames had been counted, so it failed when it looked in
  between. It waits for what it asserts. No change to what QSP does.
- **P25 calls are in Last heard, and in the record.** Calls through Motorola
  repeaters and through P25 hotspots appear on the Overview beside DMR calls,
  live while in progress: the radio, the talkgroup, and where the call came
  in — "via Quantar, site 1" or a hotspot's callsign. They are kept in the
  database for as long as the call record is kept (the **Keep for** setting
  on the Network page), survive a restart, and are on the Record page. A call that lost its turn to another
  station is marked **not carried**. **A network running one mode sees no
  difference**: the mode is named on a row only when the server runs both DMR
  and P25, and the Slot column is hidden when no call has a timeslot, which
  P25 does not. ADR-0059, decided.
- **A server running P25 without DMR shows its traffic.** The Overview said
  only "the DMR listener is not enabled", with the P25 gateways, repeaters and
  calls nowhere on it.
- A hotspot's call is logged when it ends: frames, how many were sent to
  repeaters, how many were not carried.
- **Upgrading adds a database table, and that changes rollback.** The previous
  version will not start against the upgraded database. Copy the database
  aside before upgrading; to go back, restore it along with the old binary.
- **Calls from P25 hotspots and gateways go to Motorola repeaters.** A
  gateway's call is sent to every linked repeater to transmit, audio
  untouched, and ended there even if the gateway stops without saying so.
  With 0.1.307 that is both directions. **Unproven until a repeater transmits
  one**: QSP has only ever listened on this link. **Send a call header to
  repeaters**, on the Network panel and off by default, is for a repeater that
  will not transmit without one; the header it sends names talkgroup 1.
- **A Motorola repeater's calls are carried out.** Each call a linked repeater
  hears goes to every linked P25 gateway and hotspot, and to every other
  linked repeater, with the audio bytes untouched. **A gateway's call is not
  yet sent to a repeater.** One call at a time is carried between gateways and
  repeaters: a station that keys while another is talking is counted on the
  Overview and not carried. Repeater to repeater has not been run: there is
  one repeater to test with.
- **Several repeaters, and a count of them.** One router can now link more
  than one repeater, one per serial port; before, a second tunnel from the
  same router closed the first. The Overview says "N of M Motorola repeaters
  linked" ahead of the line for each.
- The Overview's note about DMR voice frames sits under the DMR row and says
  DMR. Below the P25 lines it read as contradicting them.
- **Motorola P25 repeaters: the link is up, and its calls are read.** With
  0.1.305 the Quantar accepted QSP's link request, introduced itself, and the
  link stayed open. QSP now reads each transmission — start, header, voice
  and end — and the Overview's P25 row counts the voice frames and names the
  repeater, whether its link is open, and the last radio and talkgroup heard.
  Each call is logged when it ends, with its length. The health page gains
  **p25-repeaters**. At that version calls were not relayed and were not in
  Last heard; both came later, in the entries above this one.
- **Renamed from Quantar to Motorola P25 repeaters.** The interface is V.24,
  which a GTR 8000 has too; only a Quantar has been tried. The Network panel,
  the log and the documents say so, and the setting is `p25_repeaters`. A
  configuration saved as `quantar` by 0.1.303 to 0.1.305 still loads and is
  written back under the new name. **A backup file taken by those three
  versions with the link turned on is the exception**: edit `quantar` to
  `p25_repeaters` in it before restoring.
- **The Quantar's link is opened from both ends.** The station ignored
  0.1.304's introduction: its own request had been accepted and QSP had made
  none in return, so the link was open one way. QSP now asks until the
  station accepts, and introduces itself only then. Each step is logged once.
  **Present as** on the Network panel (`quantar.present_as`) changes what QSP
  says it is, a repeater or a console, without a new build.
- **QSP opens a Quantar's link.** Accepted, the station introduced itself and
  waited; unanswered, it started again every 1.55 seconds. QSP now answers
  the introduction with its own, as a repeater at another site (`quantar.site`,
  2 unless set, and a field on the Network panel), and sends the keepalive the
  station expects every two seconds. The log says when the link is up and when
  it drops. Voice is still recorded and not carried.
- **QSP answers a Motorola Quantar** (ADR-0060 phase 2). A Quantar's V.24 card
  connects to a Cisco router's serial port and the router carries its frames
  over TCP. The station asks to open its link twice a second until something
  accepts; QSP now accepts, and records what the station sends next. **It does
  not carry the station's calls yet** — that is written from the record. Off
  by default; the **Network** page has a **Motorola Quantar** panel, and
  `quantar` in the configuration. Built from the first capture of the
  station, `testdata/quantar/stun-link-request.bin`.

### Documentation

- The handover is brought up to 2026-10-07: 0.1.320 is deployed on both
  servers and published, what the operator has confirmed on the running
  servers, what nobody has tried yet, and how to go back. No change to what
  QSP does.
- **A guide to linking a Motorola P25 repeater**, `docs/P25-REPEATER-SITE.md`:
  the parts, the checks to make at the station before touching a cable, the
  codeplug and switch settings, the adapter and its jumper, the router's
  configuration, three tests that prove the wiring, the Network page, a table
  of faults, and what is and is not known about a site across the internet.
  Every instruction says whether it was proven on the Quantar here, comes from
  a published build, or is not known. **One person has built a site from it,
  the one who wrote it down.** The GTR 8000 section says what is the same and
  what has to come from its own manual; none has been tried. It recommends an
  older router that needs no licence over the one used here. No change to what
  QSP does.
- **The README shows the Overview.** The picture is of the real console with
  invented stations: `scripts/overview-screenshot/run.sh` starts a server on
  the machine, logs four demonstration hotspots in (callsigns K9MLS and
  N0CALL, radio IDs beginning 999, which no country is allocated), has them
  talk, and photographs the page as a visitor who is not signed in sees it.
  No member's callsign, radio ID or address is published, and the picture
  can be made again whenever the page changes.
- The README's list of what QSP does names weather alerts.
- `build/`, where `docs/ZELLO.md` has the connector compiled, is ignored by
  git and skipped by `TestTheRepositoryPublishesNoAddress`. A binary left
  there holds version strings that read as addresses and failed the check
  on the machine that had just built it.

### Security

- **A full restore writes password files only inside the server's own
  directory.** A backup says where each of its password files goes, and the
  list of places allowed came from the configuration inside the same backup,
  so a backup made for the purpose could write a file anywhere the service
  can: it only had to name the place twice. They are now written only inside
  the directory that holds the configuration file, `/var/lib/qsp` on both
  installs, which nothing in the console or in a backup can change. A file
  the backup places elsewhere is named before the restore is confirmed and is
  not written (2026-10-07 hunt, C1).
- **A full backup reads password files only from there too.** A
  password-file setting is a path anybody signed in can save; pointed at any
  other file and followed by a full backup, it carried that file's first
  64 KiB away. The member password directory is checked before it is listed
  and every file in it before it is read, links followed (C2). **If your
  password files are somewhere else, the next full backup is refused and
  names the file**: move it into the directory and change the setting. Logins
  are not affected, only the backup.
- **Removing a link deletes only its own passphrase file.** It deleted
  whatever its passphrase setting named (C3).
- **A link cannot write its passphrase over another password.** A link named
  for the shared password file wrote its passphrase over the password every
  hotspot logs in with. The name must be a plain file name, and one the
  server is not already using (C5).
- **The restore on the Administration page** is sent once however often the
  button is pressed, shows a refusal that is not JSON as what it was, and
  does not keep the passphrase in the page when it fails (H4).
- **A stranger can no longer stop a hotspot logging in.** A hotspot's login
  is two packets. A login request naming the same ID, sent from any other
  address in between, replaced the challenge the hotspot was about to
  answer; repeated every few seconds it kept that hotspot off for as long as
  somebody cared to, and hotspot IDs are on the public peer list. Two logins
  for one ID are now kept side by side, each address finishes its own, and a
  wrong password from one no longer wipes the other (2026-10-07 hunt, A4).
- **A flood of forged login requests no longer pushes real ones out.**
  Logins waiting on their challenge shared the peer limit of 200 and the
  oldest went when it was full, so a few thousand forged requests a second
  evicted a real hotspot's between its two packets. They are counted apart
  now, with room for 4,096, and the peer limit is on stations that have
  logged in. Counting them no longer means going through the whole registry
  for every packet (A4).
- **The hotspot login limit no longer switches off when its table is full.**
  4,096 forged failures filled it, and after that a real guesser at a new
  address was never counted. A failure that proves its address always gets a
  place, taken first from the forged kind (A5).
- **Only so many P25 gateways are registered at once**: 250 by default,
  "Most gateways at once" on the Network page (`p25.max_gateways`). With no
  gateways named there was no limit, and every voice frame goes to every
  registered address (A3).
- **Only so many repeater tunnels are open at once**: 64. With no routers
  named there was no limit (A9).
- **A new password signs the account out.** Resetting a password left every
  session opened with the old one working until it expired, so a reset did
  not put out whoever had the old password. A reset now ends that account's
  sessions, and changing your own ends all but the one you did it from. An
  administrator resetting their own from the list stays signed in where they
  are reading the new one.
- **Guessing at a console password could go on without limit.** Four wrong
  passwords for a real account and then one for a name nobody holds, repeated,
  was never refused: the address was locked out with nothing written on the
  account, and the next guess at the real name took the missing mark for
  `qsp unlock` and was forgiven. An address is now forgiven early only when
  the mark it is waiting on was written and has since been cleared from the
  host. Found in the 2026-10-07 hunt (A1).
- **The first-run setup page asks for its token from everybody**, the machine
  QSP runs on included. A request from that machine was let off it, and
  behind nginx or Caddy on the same host every request is from that machine;
  `behind_proxy` closed this only once somebody had set it, and it is off by
  default. On a fresh install behind a proxy, whoever found the page first
  could make themselves the administrator (A2). **If you set up a new server
  you will now be asked for the token even at its own keyboard**: it is in the
  log, as `setup_token`.
- **Hotspots being refused are shown to a signed-in operator only.** The list
  on `/api/peers` gave anybody each refused hotspot's address, the ID it
  claimed and whether it was still trying (A6).
- **Refused sign-ins can no longer fill the audit trail.** Every attempt wrote
  a row holding the name as typed, up to 8 KiB, including every attempt from
  an address already being refused. A name is recorded up to 64 characters,
  an address being refused is recorded once for that refusal, and refused
  sign-ins from everybody together are recorded up to 20 a minute with one
  row counting the rest (A7).
- **Saving the configuration no longer publishes who saved it.** The
  administrator's username was on the event stream, which is read without
  signing in. It is still in the log and the audit trail (A8).
- **Bug hunt, sixth patch: the console.**
  - **Anybody could lock an administrator out of the console**, five wrong
    passwords at a time, and a locked account answered differently from an
    unknown name. Failed logins are now counted against the address they
    come from; a throttled address is refused whatever name it tries, and
    the right password from anywhere else signs in. ADR-0026 amended.
  - **The audit trail's source address could be forged behind a proxy**: it
    took the first `X-Forwarded-For` entry, which the client writes. It takes
    the last, which the proxy wrote.
  - **Account changes were audited under the wrong name**: the account
    changed, not the administrator who changed it. Radio ID lookup and
    session-lifetime settings were not audited at all.
  - **The event stream had no limit on connections**, and
    `server.write_timeout` was validated and never applied. Streams are
    capped, with room kept for signed-in sessions; the timeout applies to
    ordinary responses and per write on a stream.

- **Bug hunt, fourth patch: bans and what a stranger can read.**
  - **First-run setup behind a reverse proxy needed no token.** The loopback
    exemption read the connection's address, which behind nginx or Caddy on
    the same host is 127.0.0.1 for everybody. With `behind_proxy` set the
    token is now always required. Servers already set up were never exposed.
  - **The event stream gave members' IP addresses to anybody.** `/api/peers`
    hides them from visitors who are not signed in; connect and disconnect
    events on `/api/events` carried them, with history. They no longer do.
  - **Banning a connected repeater did nothing until it logged in again.** It
    is removed when the ban is saved, and the console is told.
  - **A banned radio was carried when it arrived over a link.** The subscriber
    ban now applies on that path as on the other two.

  **Open, and needing a decision rather than a patch:** a station logged in
  with the shared password can announce itself as a linked QSP server and is
  then offered private calls for radios this server has not located. Closing
  it means linked servers proving who they are, which changes how links are
  set up.

  Tests: in `internal/peers` (`relogin_test.go`, `ipsc_test.go`) and
  `internal/server/setup_test.go`.

- **Bug hunt, 2026-10-03, first patch: what anybody on the internet could do
  with one packet.** Five independent reviews of the code; each finding here
  was reproduced before it was fixed.
  - **One malformed IPSC voice frame stopped the server.** `Payload` checked
    for 42 body bytes and sliced to 47. IPSC has no login, so the frame could
    come from anyone who could reach the port. Fixed, with a test over every
    accessor at every length; and the IPSC listener now contains a panic to
    the datagram that caused it, logs it as a bug, and goes on serving.
  - **One login request took a working hotspot off the air.** `handleLogin`
    replaced a registered peer with a half-open one before any password was
    checked, though its own comment said otherwise; a stranger repeating it
    every 25 seconds kept that hotspot off for good. The challenge is now kept
    beside the registration, which goes on passing traffic until a login from
    somebody with the password completes. A hotspot that restarts or changes
    address logs in again exactly as before.
  - **Login requests could fill the peer limit.** A half-open login now gives
    way to a new one; only stations that logged in count toward a full server.
  - **Forged failures could lock a member's address out.** A digest nobody
    asked for, or one from an address that was not challenged, needs no reply
    from QSP to send, so its source can be forged; it is still shown but no
    longer counts toward the lockout. The table of failing addresses is
    bounded, and the IDs they claimed are forgotten with them.
  - **The IPSC listener stopped for good on one read error**, and the P25
    listener spun on a persistent one. Both carry on, with a pause.
  - `tms.Parse` refused nothing about a total length shorter than its header
    and would have panicked; nothing calls it on received bytes today.

  Tests: `internal/peers/relogin_test.go`,
  `internal/protocol/ipsc/short_test.go`, and one in `internal/tms`. Each
  fails under the deliberate break noted in it.

### Fixed

- **COLLISIONS says what it counted, and stops being amber for ever.** On
  2026-10-27 the Overview showed 748 collisions in amber with nothing beside
  them. They were three key-overs the day before: somebody keying up while
  Zello was carrying TG 2. The number rose and stayed amber for as long as
  the server ran, so a network working normally looked like it had a fault.
  The counter now behaves as IGNORED does. When it rises, it turns amber with
  a line beneath naming what happened, such as **2 key-overs, last at
  4:36 PM: K9MLS (3121380) keyed up while transcoder "zello" was carrying
  TG 2**. After ten seconds the line fades and the number turns grey. The
  count itself is always shown. One key-over is one line, however many
  frames it refused, and a key-over from another day carries its date. A
  peer the console knows is named by its callsign. Signed out, the number
  is grey and the lines are not sent.
- **A refusal no longer blames "peer 0".** Audio out of a transcoder has no
  peer, and the routing core named the holder of a timeslot by its peer
  field, so Zello holding one was logged as "already carrying TG 2 from
  peer 0". Refusals now name the holder as an operator knows it: a peer by
  its ID, a link by its name, a transcoder by its name, or "this server".
- **A test caught 0.1.347's capabilities page promising AllStar a phase.**
  Explaining the removal, `docs/CAPABILITIES.md` quoted the old "planned for
  roadmap phase 5" in a sentence that also named EchoLink, and the check
  that no document promises EchoLink failed on it. The sentence no longer
  quotes the promise, and the check now covers AllStar as well as EchoLink.
- **"Sent to it" counts calls from other repeaters.** A Motorola repeater's
  Overview row counted only frames from P25 gateways, so two repeaters
  carrying each other's calls both said "0 sent to it" while they were
  plainly being sent them. It now counts what each repeater is sent of
  another repeater's call as well.
- **A restore says which server made the backup and what it removes.** On
  18 October production's full backup was restored onto the test server; the
  confirmation spoke about identity in general and named nothing, and the
  test server's two links were gone at the next restart. Both restores now
  compare the file with the server they are reading it on and say, at the top
  of the confirmation, "This backup was made by QSP Server Prod, not by this
  server (QSP Test Server)", or that QSP cannot tell when either has no
  identifier. Below that they list by name the links, bridges and stations
  allowed to connect that the restore removes or adds. A backup of this
  server's own no longer carries the warning about two servers claiming one
  identity, and the History entry a restore makes names the other server.
- **Restarts from the console are in the audit trail.** The restart button
  wrote its event with an action that was never declared, so every restart
  was refused by the audit trail and logged "cannot record a restart in the
  audit trail" instead. It is recorded as `service.restart.requested`, and a
  test now refuses an audit event written with a literal action anywhere in
  the server or the program, where the earlier test only looked at helper
  calls.
- **CI pins Go to its patch release, 1.27.1.** Go 1.27.2 was released
  between v0.1.338 and v0.1.340 and writes package data in a format the
  pinned staticcheck (2026.2.1, the newest) cannot read, so v0.1.340's run
  failed at staticcheck with no QSP code at fault, and its image was not
  published. Nothing in QSP changed.
- **A request for a page that is not there is logged at info, with where it
  came from.** On 0.1.338's first day on production, 148 of 157 warnings were
  scanners asking the console for `/.env`, `/.git/HEAD` and the like, each
  answered 404; they buried the nine worth reading. Every request line now
  carries the caller's address as `from`.
- **Zello ending a session after a day is logged as that**, at info, with how
  long it lasted. It was a warning reading "not connected to Zello" with the
  state "connected" and no reason.
- **No more advisory about a seven-digit hotspot ID.** A hotspot with no
  suffix registers with its owner's plain seven-digit ID, which is ordinary,
  and the warning was printed at every start of every server that had one.
  An eight-digit entry, which is probably a nine-digit ID missing a digit,
  is still flagged.
- **A password hash weaker than today's is replaced at sign-in**, as
  SECURITY.md has always said it is. Nothing called the check, so an account
  made under older parameters kept them. The other sessions and any lockout
  are left as they were (2026-10-07 hunt, section I).
- **`qsp adduser` and `qsp unlock` wait for a busy database** as the server
  does. They left out `database.busy_timeout`, so run while the server was
  writing they failed with "database is locked".
- **`QSP_CONTACT` works.** The container's first run was meant to take an
  email address from it and turn on callsign lookups; it read the address
  from the wrong place, never turned the lookup on, and no install passed
  it. `docker-compose.yml` passes it now and `.env.example` explains it.
- **The end of a P25 call is written to the record off the packet loop.**
  It was written on the loop that reads every gateway's datagrams, with two
  seconds to finish, so a busy database held up all P25 audio for as long.
  A call the record cannot keep up with is reported and not kept.
- **Four messages name the console control rather than the setting in the
  file**: Forwarding, a Motorola repeater being refused, a link that needs
  this server's callsign, and the Zello logon socket.
- The repeater link's record file is closed under the lock that writes it.
- **Documentation.** `docs/CONFIGURATION.md` said everything could be done
  from the console; it now lists the settings only the file sets, and a test
  holds the list to the program. `docs/P25-GATEWAY.md` named a P25 page that
  is part of Network settings, and searched the log in a way that only
  matched JSON. The README said carrying P25 repeater calls to gateways was
  still being built, and `./qsp -check` checked the built-in defaults rather
  than your file.
- **A page the server refused says so.** A page asked for its data, the
  server said no, and the page read the refusal as the data: the call record
  said nobody had transmitted, the history that nothing had ever been saved,
  the links page that there were no links, and the settings pages showed
  "That did not save" for a page nobody had saved. Eight pages now load
  through one loader, `get.js`, and a refusal shows "This page could not be
  loaded" with the server's reason (2026-10-07 hunt, F4).
- **The Overview no longer takes your place away every ten seconds.** The
  map went back to the whole network each time it refreshed, so a town you
  had zoomed in on was gone before you could read it; it now keeps a view
  you have moved, and follows the stations only while you have not. The
  tables went back to their first column and lost keyboard focus at each
  refresh; they now keep both, and are not redrawn at all when nothing in
  them changed (F3).
- **Two saves at once no longer undo one another.** Each read the
  configuration, made its change and wrote, and nothing held the three
  together, so the second written was made from what it had read, without
  the first's change. Every page's save now holds the others off from its
  read to its write (2026-10-07 hunt, H5).
- **The Access page's save is no longer refused for a repeater named
  meanwhile.** It sent repeater names as `{}` on a server that had none, the
  file held none at all, and the two were read as different, so a name added
  on the Network page made the Access page's save a conflict about a setting
  it had not touched. No map and an empty one are now the same, and names
  are merged repeater by repeater (H1).
- **A save no longer gives a server an empty access block it did not
  have.** It permitted the same as none and silenced the startup warning
  that a listener reachable from beyond this host has no access block (H2).
- **The Zello connector says it is dropping audio once a spell**, not once
  for every frame lost: 93 frames had been 93 warnings (H3).
- **A member that claims to be a link is no longer told this server's
  identifier.** The package ID that marks a QSP link is whatever a station
  sends. This server's identity now goes only to a station that logged in
  with a password of its own, which every link offered from the console
  has (C6).
- **The Overview no longer shows every refused login as "ignored until" a
  time.** An address that was not locked out was sent as locked until the
  first of January in year one (F1).
- Two reads that could race a save: the hook that applies a save, attached
  after the console was already serving, and whether talkgroup attachment is
  on, read without the lock it is written under (I).
- **A save says so when it needs a restart, for every setting.** The list of
  settings that need one was written by hand, and a setting nobody had
  written was reported as in force the moment it was saved. Ten were: the P25
  gateway port, callsign and limit, Forwarding, everything on the Zello
  page, the transcoders, the unlink talkgroup, how long calls are kept, the
  directory of per-station passwords, the callsign lookup. Every setting is
  now in one of two lists, applied on save or read at startup, and a test
  fails when one is added to the configuration and to neither. A restart is
  named by the setting itself, `p25.callsign` and not `p25` (2026-10-07
  hunt, section G).
- **The P25 allow list applies when it is saved.** A callsign taken off the
  Network page was still admitted until a restart. It is now refused at its
  next poll and dropped within a second, with whatever call it had (G1).
- **How long a login lasts applies to the next login.** It was saved, shown
  as in force, and given to nobody. Logins already made keep the end they
  were given (G4).
- **The Overview says Forwarding is on only when it is.** Ticking the box
  turned the Overview's line on at once, and nothing was relayed until a
  restart. The health line now says "turned on and has not started" or
  "turned off and is still running" for the time in between (G2).
- **A server with no DMR listener applies what it is saved.** One running
  Motorola repeaters or P25 gateways and no hotspots applied nothing: a
  repeater added from the console was not answered until a restart (G7).
- **A server renamed or moved tells its links.** The name, callsign and
  position a server gives one that links to it were fixed at startup. A link
  this server dials is still told at its next restart, and the save now says
  so, only when there is such a link (G8).
- **The health lines count bridges and schedule windows as they are now**,
  not as they were at startup, and no longer say stations hear each other on
  a server with the DMR listener off (G9).
- **A save that was written and could not be applied is a save, on every
  page.** One page said so. Eleven others answered that nothing was saved
  and recorded a failure, and two then deleted the password file the saved
  configuration named, leaving a link a restart would bring up with no
  password (G10).
- **Saving the callsign lookup says when it takes effect.** Its answer
  compared the saved configuration with itself, so it never named a
  restart, and the page said callsigns would fill in as radios were heard
  (G5).
- **The first link a server offers names the restart it needs.** It creates
  the directory of per-station passwords, which the running server was built
  without, so the far end was refused with the password it had just been
  given (G6).
- **The Administration page's refresh no longer undoes what you are
  editing.** The page refreshes every ten seconds, and it held off only while
  a box had the cursor in it. Choose "off" for the callsign lookup, or type a
  new login length, move to the next box, and the old value was back within
  ten seconds; Save then saved what the server already had and said "Saved".
  A box you have changed is now left alone until it is saved, and a box you
  have not touched still follows the server (2026-10-07 hunt, E2).
- **The Links page's refresh waits for whatever you are in the middle of.**
  The list was rebuilt every five seconds, which (E3):
  - took the confirmation off Remove and Stop accepting between their two
    clicks, so the second click asked the question again;
  - put the old address back in a box you had typed in and then clicked away
    from, so Save saved the old one;
  - refilled the boxes of the invitation form each time they were cleared.
- **Administration's "Not passing" listed every subsystem**, healthy ones
  included. It compared with a word the server never uses (F2).
- The Restart button keeps saying "Restarting" once pressed; five seconds
  later it used to go back to "Restart QSP" while still busy. The far-end
  address box on Links has a name a screen reader can say (F5).
- **The Access and Zello pages save only what you changed**, as the Network
  page has since 0.1.330 (2026-10-07 hunt, E5, E6, E8).
  - *Access.* All four lists were written on every save, so a server with no
    access settings at all was given four empty ones by a save that edited
    nothing. A list is now written only when its text or its mode was
    changed.
  - *Access, Motorola repeaters.* A line that did not begin with a radio ID
    (a callsign typed first, or an ID with a letter O in it) was skipped,
    and that repeater left the allow list with the answer "saved". The save
    is refused, the line is named, and nothing is dropped.
  - *Zello.* Saving the page untouched on a server that had never had Zello
    made a vocoder channel and a bridge. On one that had it, any save
    dropped `connector_health`, which is where the connector reports its
    health. The settings, the channel and the bridge are each written only
    when one of their own boxes was edited, and what the page does not show
    is kept.
  - *Zello.* A level typed as `3,5` was saved as 3, and a repeater ID with a
    letter in it left the list of repeaters that carry Zello. Both are
    refused now, naming the box.
  - Both pages have the save bar: Save stays at the foot of the window with
    its answer beside it.
  - A server error while loading either page is shown as an error, not as
    empty lists or an empty setup with a working Save button.
- **The Network settings page saves only what you changed.** Every setting
  on the page was written from its box on every save, and a box cannot
  always show what is stored, so changing one thing changed others nobody
  had touched (2026-10-07 hunt, E4):
  - a timeout or retention the dropdown does not offer was shown as the
    dropdown's first choice and saved as that. It is now shown as what it
    is, and kept;
  - on a server that had never had a parrot, any save wrote one with two
    defaults and asked for a restart;
  - port numbers were filled in for things nobody had turned on. They are
    supplied as something is turned on, and at no other time.

  A save with nothing edited now changes nothing, on a full configuration
  and on a fresh install.
- **The Network page refuses what it cannot read, and says which box.** A
  latitude typed as `41,88` was saved as 0, a repeater ID with a stray
  letter was dropped from the allow list, and a talkgroup with a name and no
  number vanished, each answered "Saved". Nothing is sent now; the box is
  marked, brought into view, and the bar beside Save says what is wrong with
  it (E5).
- **The Network page has the save bar** the Bridges page got in 0.1.329:
  Save stays at the foot of the window and its answer is beside it. On a
  page five screens long, a refusal used to be drawn at the top (E8).
- Wording: "Only the 1 router listed are accepted" is now "Only the router
  listed is accepted", and the same for gateways.
- **The Bridges page no longer strips the link or Zello side from a bridge.**
  Saving the page rebuilt every bridge from the three things it shows (peer,
  talkgroup, slot), so an endpoint that is a link to another network, or the
  Zello channel, came back as "any peer": a bridge to another network was
  saved as a bridge to nowhere. With the link running the save was refused
  for a reason nothing on the page could mend; with it paused the bridge was
  quietly rewritten. The page now sends back everything it does not edit as
  it found it, and a save with nothing changed changes nothing (2026-10-07
  hunt, E1). **If you saved the Bridges page while a link or Zello was
  paused, open it and check those bridges still show their link.**
  - A link or the Zello channel is shown by name ("Link to brandmeister")
    where the Peer box would be. Its talkgroup and slot can be changed here;
    it is removed on the page that made it.
  - Renaming a bridge takes its schedule windows with it. They stayed on the
    old name, so the net's window opened nothing and the renamed bridge was
    on all week (E7).
  - Save stays at the foot of the window, and says beside the button whether
    there are changes not saved, that a save worked, or that it did not. A
    refusal's reason is scrolled into view. Before, the answer was drawn at
    the head of the page and a refused save looked like a saved one (E8).
    Leaving the page with changes unsaved asks first.
  - A server error while loading is shown as an error, not as an empty page
    with a working Save button.
- **Calls through Motorola P25 repeaters: one at a time, and each ended
  once.** Seven faults from the 2026-10-07 hunt (D1 to D8), most of them one
  cause: each repeater kept its own note of "I am being carried" and "I have
  been sent a start", and nothing tied a note to the call it was about.
  - *Two calls at once.* A repeater that faded for a little over a second
    came back still marked as carried, alongside whoever had begun talking
    meanwhile, and listeners were sent both a frame at a time. A call that
    has lost its turn is no longer carried, and the log says so.
  - *An end in the middle of somebody else's call.* When the faded call was
    given up on, its end went to every repeater and to the gateways, who
    were by then listening to the next one. An end now goes only to a
    listener still on that call; a listener moved to a new call is sent the
    old one's end as it moves.
  - *A gateway's call given up on* could do the same to a repeater's call
    that began just after.
  - *A call with no start.* A repeater whose link dropped during a call
    stayed marked as part-way through it, and the next call reached it with
    no start marker. A link that drops is owed nothing and starts afresh.
  - *A transmission wrongly dropped.* The timer that closes a quiet
    transmission could close the one that began at that moment.
  - *The hold sent a burst.* After a tunnel stalled, everything queued
    behind it left at once, which is what the hold said it never does. A
    record sent late now moves the schedule with it, across the end of a
    call as well.
  - *Stopping could wait half a minute* behind a tunnel accepted at the
    moment QSP was told to stop.
  - *"Sent to it"* counted frames queued for a repeater. It counts frames
    written.
- **A P25 gateway whose address changes during a call** no longer leaves a
  row "in progress" in Last heard until a restart (D7).
- **Two faults that could stop the whole server are closed.** Both were a
  table written from two places at once with no lock, which on a machine with
  more than one core Go ends with a fatal error, not something QSP can catch
  and carry on from. It is the fault fixed in 0.1.286, found again in the
  next two tables along (2026-10-07 hunt, B1 and B2).
  - *On-demand bridges.* A hotspot and a Motorola repeater keying a talkgroup
    that opens a bridge on demand each recorded it, from their own listener.
    Needed `dmr.triggers` configured and a Motorola repeater in use.
  - *The parrot for Motorola repeaters.* The listener's read loop and its
    half-second timer both wrote the table of recordings in progress. Needed
    the parrot on and a Motorola repeater keying it.

  The triggers and the parrot recorder now each hold their own lock, and the
  listener holds one over its note of which bridges are open, which the same
  two listeners and a saved configuration all replace.
- **A registry that is down is no longer asked every two seconds.** When a
  lookup of a radio ID failed, nothing was remembered, so the next
  transmission from that radio queued it again: for as long as RadioID.net
  was unreachable and somebody was talking, QSP asked about them every two
  seconds. An ID with no answer is now left for five minutes after it is
  asked about. The wait is per radio, so one failure does not hold up
  another's name, and an ID whose lookup is still on its way is no longer
  asked about twice.
- **A new or reset console password is one a person can type.** Adding an
  administrator or resetting a password handed over 43 characters of
  mixed-case random text, which was made for a link between two servers and
  not for a login form. It is now sixteen characters in four groups, as
  `k7mq-x2bd-9fhp-t4wz`, from letters and digits that are not mistaken for
  one another, so it can be read out over the phone. It is still far beyond
  guessing. Passwords already issued are not changed.
- **Saving a page no longer undoes what changed somewhere else.** The Access,
  Bridges, Network, Weather and Zello pages each load the whole configuration
  and saved the whole of it back, so a page opened before another change put
  that change back: a save in another tab, another administrator's, or the
  server's own, as when a link was accepted. A link agreed from the console
  could vanish when a Network page that had been open was saved. A page now
  says what it was given, and **only the settings changed on that page are
  saved**; everything else keeps what it is now. When the same setting was
  changed in both places nothing is saved and the page names the setting. A
  list (bridges, allowed routers) counts as one setting. Restoring a version
  on the History page still replaces everything, which is what it is for,
  and so does a script that posts a configuration without the new `base`
  field. The log says when a save kept changes made elsewhere.
- **A callsign that changes is noticed.** QSP asked the registry who a radio
  ID belonged to once and kept the answer for ever, in the database too, so
  an upgraded callsign, a corrected name or an ID that changed hands went on
  showing as it first was. A known registration is now asked about again once
  it is 30 days old, the next time that radio is heard; the name in hand is
  shown meanwhile. If the registry cannot be reached the old name stays and
  that ID is left for an hour. If the registry says the ID is no longer
  registered, the name is removed. The log says "a radio ID's registration
  changed" with the old callsign and the new. No setting and no change to the
  database.
- **The Zello connector no longer loses the end of an over, or plays old
  audio.** Two faults in the queue between QSP and Zello, both in
  `qsp-zello`. When the connection to Zello stalled for five seconds the
  queue filled and refused whatever came next: the newest audio, and the
  release that ends the over, so the Zello channel was held about two seconds
  longer and the log blamed QSP ("audio from QSP stopped without a release").
  A full queue now gives up its oldest audio and never a keyup or a release.
  And audio QSP sent while the connector was logging on to Zello waited in
  the queue and was played, up to five seconds late, the moment the session
  opened; it is discarded, as audio during an outage already was. The
  connector's health report gains `usrp_dropped_queue_full`, and the log says
  once when it starts happening. **Needs the connector rebuilt and installed,
  not only QSP.** Neither fault was ever reported on air.
- **The database tests outside `cmd/qsp` run.** The tests of the credential
  store, the P25 call store, the console's credential pages and the password
  reset all skipped on every machine, because only `cmd/qsp` registers the
  SQLite driver and each package's tests are a program of their own. A skip
  prints "ok", so they read as passing. They get the driver from
  `internal/database/dbtest` now, which only tests may import, and
  `scripts/check.sh` and CI set `QSP_REQUIRE_SQLITE=1` so that a database
  test which cannot run fails. No change to what QSP does.
- **Resetting a password from the console works.** Every reset failed with
  "NOT NULL constraint failed: users.locked_until" and left the old password
  in place: the reset cleared the lockout by writing NULL to a column that
  does not accept it. It has failed since resets were added; the test for it
  ran against a stand-in with no schema. It now writes the empty value the
  schema uses for "not locked", a check reads every statement for a NULL
  written to a column that refuses one, and a reset is run against a real
  database wherever a SQLite driver is built in. Removing an account and
  creating it again was the way round it. No change to the database or the
  configuration.
- **The rest of an over was lost when a hotspot picked a radio up again
  mid-transmission** (K9MLS, from production's log). After an instant's
  dropout a hotspot restarts the transmission as a new stream with no voice
  header. Routing refused it as a collision with the call it was part of,
  for two seconds; and one hotspot rebuilt the caller and talkgroup from the
  radio's Talker Alias, so the rest of an over on TG 2 arrived as radio
  5002016 calling talkgroup 4929869 — "LS" and "K9M" — and went to nobody.
  Thirteen times in a week. A voice frame on a new stream with no header, on
  a timeslot where that peer's own call has not ended and was heard within
  the stream timeout, is now carried as that call. A frame that follows a
  header is a new call however soon it comes, a banned radio is refused
  before this is considered, a peer sending more than one call at once on
  the timeslot is left alone, and so is a linked QSP server. Each rejoining is logged with what it arrived
  as.
- **A hotspot's Talker Alias datagrams were counted as ignored traffic.**
  QSP had no handler for the `DMRA` tag a Pi-Star sends when a radio has
  Talker Alias on, so the overview warned about the operator's own hotspot.
  They are accepted from a registered peer at its own address, and not
  relayed: neither MMDVMHost nor DMRGateway reads one from a master, and the
  alias already travels inside the voice frames.

  Tests: `internal/peers/continuation_test.go` (the 12:47:57 sequence
  replayed) and `TestTalkerAliasRoundTrips`.

- **Bug hunt, sixth patch: backup and restore, Zello, weather, and the
  rest of the long-uptime list.**
  - **Link pages edited the running configuration in place.** The copy a
    handler was given shared its lists with the live one, so an address was
    changed before it was validated, a restart it needed was never reported,
    and a failed save left the edit live. Every copy handed out is now a
    full one (`Config.Clone`).
  - **The full backup did not carry link and peer password files**, though a
    restore said links would work at once. Format 2 carries them; ADR-0065
    amended. Both restores keep this machine's console address and database.
  - **A configuration that could be saved could be too large to restore.**
  - **Going back to an old version could be refused**, or take the server's
    identifier away. Unknown fields in a save are refused by name.
  - **Zello: "USRP audio stopped without a release".** Three causes, all
    real: a release was the frame dropped when a clump of audio filled the
    queue; a closed audio channel was played as a packet with no key-up; and
    the connector's own fallback fired no sooner than QSP's timeout.
  - **Weather: alerts with no set end read their expiry as their end**, and
    every daily reissue was sent again as an extension. Checked against the
    live feed; they now read "until further notice". ADR-0068 amended.
  - **Call history retention of zero kept everything**; it now removes what
    is there, as documented.
  - A timed-out Motorola repeater left per-repeater state behind; shutdown
    closed sockets a transcoder was still flushing through; a link's timers
    ran on the wall clock and misbehaved when it was stepped.

- **Bug hunt, fifth patch: things that break after days, or at the next
  restart.**
  - **A link's far end is looked up more than once.** Both link transports
    resolved the name at start and never again. A neighbour on dynamic DNS
    whose address changed was dialled at the old one until QSP restarted;
    and a name that did not resolve at boot stopped QSP starting, one absent
    neighbour taking every local repeater with it. A link that is down now
    looks its far end up again each minute and dials the new address, an
    OpenBridge link (which has no handshake to say it is down) looks every
    minute, and a name that does not resolve is a warning and a retry rather
    than a failed start. A malformed address still stops the start.
  - **SQLite's busy timeout and foreign keys were set on one connection of
    the pool's four**, and that one was recycled after an hour. After that,
    two writes that overlapped failed at once and a call record or audit
    event was lost. They are now applied to every connection as it is made.
  - **A configuration could be saved that the server would not start with**:
    a schedule timezone like "CST", a window under a minute or over twelve
    hours, a weekday listed twice, a trigger hang time over thirty minutes,
    a bridge endpoint listed twice, or a listen port that is not a port.
    Validation now applies the limits the scheduler, the router and the
    socket do, and a test holds them together.
  - **A save that was written but could not be applied live was reported as
    "could not be saved"**, with no version number and a failure in the
    audit trail. It is reported as the save it was, and the page says it is
    waiting for a restart and why.

  Tests: `internal/upstream/resolve_test.go`,
  `internal/database/pragmas_test.go`, `internal/config/startable_test.go`,
  and one in `internal/server/config_test.go`.

- **Bug hunt, third patch: routing.** Reproduced first, as before.
  - **A text reached a link as its first burst and nothing else.** A text is
    a run of data bursts with a stream ID each. Peers have been exempt from
    contention with themselves since texts first worked; links and
    transcoders were not, so of seventeen bursts the hotspots got seventeen
    and a QSP link, an OpenBridge link and a transcoder got one each.
    Announcements and texts over a link this server dialled were unreadable
    at the far end. (A server that dialled in is a peer and was unaffected,
    which is why private texts between the two servers worked on air.)
  - **A talkgroup allow list refused every private call and private text.**
    A private call's target is a radio ID, and it was tested as a talkgroup.
    Private calls are no longer subject to `dmr.access.talkgroups`.
  - **A replay replaced by a newer one forgot the newer one.** The player
    then reported nothing playing to that peer, so a key-up could not stop
    the replay and a text could be sent over it.

  **Looked at and left alone:** a bridge between two talkgroups on "any
  peer" delivers the bridged talkgroup to the other hotspots, not the one
  keyed. The review called it a bug; the existing tests and the on-air
  capture test pin it as the design (a bridge translates, and a timeslot
  carries one copy). Changing it is a decision, not a fix.

  Tests: `internal/routing/text_links_test.go`,
  `internal/parrot/player_test.go`.

- **Bug hunt, second patch: weather alerts that were held or sent wrongly.**
  All found by review of 0.1.294 and reproduced first.
  - **A watch upgraded to a warning was not sent.** NWS issues the warning as
    an update to the watch, and every update was a reissue. An update whose
    alert type differs from what stations were last told is now sent.
  - **A warning extended a little at a time was never sent again.** Each
    extension was compared with the reissue before it; nine minutes at a time
    a warning crept from 10:30 to noon unmentioned. It is compared with the
    last end that went on the air.
  - **A warning issued in QSP's first minute was held as old** when the first
    poll failed, which it does when the network is not up yet. The restart
    baseline is now alerts issued before QSP started, and nothing else.
  - **An alert NWS withdrew while it waited on the pacing limit went out
    late.** It is taken off the queue.
  - **A save during a send sent the alert twice.**
  - Changing alert types or areas between a restart and the first poll no
    longer repeats everything in effect.
  - The page: an alert that expired waiting shows Held, not Waiting; alerts
    no longer show Waiting after Put alerts on the air is switched off; the
    restart reason no longer claims an alert "went out before the restart".
  - `"*Warning"` typed without its space is read as the class; county and
    zone codes in lower case in a configuration file are accepted.

  **Not changed, and why:** an alert with no end time from NWS is written
  with its expiry time as its end. A reviewer believes river flood warnings
  arrive that way and so read too short; that needs a look at the live feed
  before the text is changed on a guess.

  Tests: `internal/weather/open_test.go`.

- **Weather alerts went unsent through two days of flooding** (K9MLS, on
  production). Nothing was broken and nothing was sent, which is the same
  thing to a station. Three rules, each defensible alone, added up to silence:
  the page started with five exact alert names, so a Flood Watch was "not a
  type you chose"; switching alerts on started a silent baseline, so the
  weather that made the operator switch them on was never sent; and every
  update was held, so a warning extended by two hours was never mentioned
  again. **Open first, then narrow**, as everywhere else in QSP:
  - **Alert types are classes by default.** A new page starts with **Every
    warning** and **Every watch** (`"* Warning"`, `"* Watch"`), and
    **Everything else as well** (`"*"`) is one tick. Exact names still work and
    can be mixed with classes. A saved list that is exactly the old five
    defaults is widened when it is read; any other list was chosen and is
    kept.
  - **What an operator asks for goes out now.** Switching alerts on, putting
    them on the air, adding a county or ticking another kind sends whatever of
    that is in effect, within a minute, without repeating what already went
    out. Only a restart of QSP is silent, so an upgrade never repeats what was
    sent before it.
  - **A warning made longer is sent again**, reading its new end. A reissue
    with the same end (within ten minutes) is still held.
  - An alert still waiting to go out is no longer lost when the settings are
    saved.

  Tests: `internal/weather/open_test.go` (classes; each kind of switching on
  against a restart; the 2026-10-01 flash flood warning replayed, extension
  sent and reissues held) and the widening in `internal/config`. Each fails
  under the deliberate breaks noted in it.

### Added

- **Weather alerts go on the air, and stay on this server.** The Weather page
  gains **Put alerts on the air**: with it on, each new alert that passes
  every check goes out as a group text on the chosen talkgroup and timeslot,
  from the chosen ID. Without it the page previews, as before.

  **Weather is local** (K9MLS). An alert reaches this server's own hotspots
  and Motorola repeaters and nothing else: never a linked QSP server, whichever
  side dialled, never a bridged network such as BrandMeister, never a
  transcoder. A server in Iowa linked to one in Texas gets Iowa's alerts from
  its own Weather page. It goes through a new routing entry point,
  `RouteLocalFromServer`, that removes every way off the server before
  anything is reserved; announcements from the console still go everywhere.

  **Send test** puts `QSP WEATHER TEST: this is only a test` on the air the
  way an alert goes, and is audited as `weather.test`.

  **Pacing for a busy storm**: at least fifteen seconds between alerts, at
  most six in ten minutes, warnings first. An alert that cannot go yet — a
  call on the timeslot, another text going out, the limit reached — waits and
  is retried every few seconds, with the reason on the page, and is dropped
  only if it expires. The page shows each alert as Sent (with the time),
  Waiting (with why), Would send, or Held.

  Tests: `internal/routing/local_test.go` (an announcement reaches the linked
  server, the link and the bridge; an alert reaches only the two local
  hotspots), `internal/peers/local_text_test.go` (over a real socket: the
  hotspot and the Motorola side get it, the linked server does not),
  `internal/weather/transmit_test.go` (sent once, never in Preview or from the
  baseline, delayed by a busy slot, paced in an outbreak, not sent once
  expired, the reason shown with no DMR listener, and Send test), and the
  endpoint's audit. Each fails under the deliberate breaks noted in it.

### Added

- **Weather alerts, in preview: a Weather page** (ADR-0068, amended). Off by
  default and set up entirely in the browser. An operator gives their NWS
  county and zone codes — the same ones SkywarnPlus uses, with a link to
  alerts.weather.gov to find them — and **Check codes** asks the National
  Weather Service about each, showing its name, so a typo is visible rather
  than quiet weather. Alert types are ticked by name, with the severe warnings
  and watches ticked to start; a talkgroup, timeslot and sender ID say where
  alerts go; NWS's required contact email defaults to the radio ID lookup one.
  Changes take effect on save.

  On, QSP reads active alerts for the area once a minute and runs each through
  ADR-0068's filter chain: real alerts only, never NWS tests or exercises;
  cancellations ignored; the chosen area and types only — a county code also
  catches alerts NWS issues by zone for that county, through the SAME codes
  every alert lists, and the page warns when only zone codes are given, since
  those miss county-issued warnings; not expired; each
  alert decided once, and an update to one already sent not sent again. **The
  first read after switching on, after a restart, or after changing the area
  sends nothing**, so yesterday's watch never goes on the air. Each alert is
  written the way a radio shows it — `TORNADO WARNING Denton until 7:45PM CDT`,
  in the area's own time zone, always within one text.

  **This version transmits nothing.** "What QSP sees" on the page lists every
  alert with what was decided and why, and each alert that would go out is
  logged. Transmitting, a test button and a rate cap are the next step, after
  real alerts have been watched on production.

  New endpoints `/api/weather` and `/api/weather/zones` (session only; the
  second a POST so the contact email stays out of URLs), in SECURITY.md with
  the new outbound request to api.weather.gov. Tests in `internal/weather`,
  `internal/config/weather_test.go`, `internal/server/weather_test.go` and
  `cmd/qsp/weather_test.go`, each with the deliberate breaks that make it fail;
  the page was also driven in a headless browser against a stubbed API. An
  independent review before delivery found a save landing mid-poll could skip
  the new area's baseline, and a malformed code could silence every good one;
  both are fixed and have tests.

### Fixed

- **Links in running text were unreadable** — the browser's default blue on
  the console's navy. Links in notes, hints and notices now use the console's
  primary colour, underlined.

### Documentation

- `docs/P25-GATEWAY.md`: the one-line `/etc/hosts` fix for a Pi-Star on the
  same LAN once a talkgroup's published host entry points at the public
  address, as happened to 10297 on 2026-09-29.

### Documentation

- **Private calls and texts across linked servers are confirmed on air**
  (2026-09-29, 0.1.290 on production and the test server): private voice both
  ways between the R7 on a Pi-Star and 3132911 on the Motorola repeater behind
  the test server, and a private text to each radio. ADR-0069 is marked
  confirmed, and the handover's version table and rollback notes are current.

### Changed

- **Upgrading a Docker install is one command, and the guide says so.**
  "Upgrading" in `deploy/docker/README.md` told people to edit the image tag
  by hand. An install made with `git clone` never needed to, because every
  release updates the tag in the repository. It now leads with the one
  command (`git pull`, then pull and restart, then print the running
  version) and covers the rest:
  - settings in `.env` and the data volume are untouched;
  - what to do if `git pull` refuses;
  - "manifest unknown" while a release is still being built;
  - the Zello form of the command;
  - a checkout built locally, which needs `--build` instead.

  The README points to it, and a test keeps the command naming files that
  exist and the container the compose file starts.
- **The Join page and DVSwitch guide say "send your DMR ID first" only where
  it is true.** A server whose **Who may connect** list admits only the IDs
  it names, as a Docker install does from `QSP_ALLOWED_PEERS`, now shows
  members a notice to send their ID before they start. An open server says
  nothing about it. The join API reports only whether the list is
  allow-only, never the IDs on it.
- **The subscriber list is a ban list only. QSP never restricts which radios
  may transmit** (decided by K9MLS, 0448). An allow-only subscriber list means
  every visitor, every new radio and every member's second radio is refused,
  silently to them — which is how 3132911 was refused on the test server.
  `dmr.access.subscribers` must now be `"deny"`: every radio may transmit
  except the ones listed.

  - **An existing allow-only list is opened when QSP loads it**, so a server
    keeps starting after the upgrade and every radio may transmit. The startup
    log says so (`access list advisory ... dmr.access.subscribers was an
    allow-only list naming N radio(s)`), and the next console save writes the
    open list to the file. Backups taken before this restore the same way. A
    ban list is untouched.
  - **Saving one is refused**, from the console or with `-check`, naming the
    field and saying to use `"deny"`.
  - **The console shows "Banned radios"**: one list, no "Allow only" choice.
  - Registration and talkgroup lists keep both modes. Who may log in is still
    the operator's to restrict.

  ADR-0020 is amended. Tests in `internal/config/subscribers_ban_test.go`
  cover loading the test server's exact list, a ban list surviving, the
  advisory, refusal on save and a backup restore; each fails under the
  deliberate breaks listed in the file.

### Fixed

- **A container install let only its login IDs transmit.** The first run
  wrote `QSP_ALLOWED_PEERS` — the hotspots and repeaters that may log in —
  into the subscriber list as well, so the only radios allowed to transmit
  were those same IDs. It passed every test while the operator's radio and
  hotspot were both 3132910. The first radio with an ID of its own, 3132911 on
  the test server's Motorola repeater, was refused on every key-up and every
  text (`subscriber not permitted`), so private calls to the R7 could only
  ever work one way. The starter configuration now writes subscribers as an
  empty deny list, carrying every radio, as it already did for talkgroups;
  registration is unchanged.

  The same coupling is why a nine-digit hotspot ID (seven digits and a
  suffix, like production's 312704501) made a container's first run refuse to
  start: a 32-bit registration ID was also being checked against the 24-bit
  subscriber field. ADR-0048 recorded that as the ID being wrong; it is
  amended. A nine-digit hotspot ID now registers.

  **An existing install is not changed**, because after the first run the
  configuration is the operator's. The Docker README gains "Installed before
  0.1.289: check who may transmit" — one change under Access → Subscribers —
  and a troubleshooting line for `subscriber not permitted`. Tests:
  `TestTheStartingPolicyAdmitsStationsAndCarriesRadios` (through the lists QSP
  evaluates) and `TestANineDigitHotspotIDIsAdmitted`; both fail with the old
  policy restored. `TestARefusedFirstRunLeavesNothingBehind` now uses an ID
  past 32 bits, because 313291001 is valid.

### Fixed

- **A private call or private text between radios on two linked servers went
  nowhere.** The R7 (3132910) on a Pi-Star on production called 3132911, on
  the Motorola repeater behind the linked test server. Production's capture
  showed the call arrive from the Pi-Star and never leave. Private calls were
  routed by asking which of this server's own peers the radio was behind, and
  for a radio on another server the answer is none. A group call crossed the
  same link only because repeat offers every group call to every QSP link;
  nothing made that offer for a private call. And a server that dialled *in*
  was, to routing, just another hotspot.

  A private call to a radio this server has not heard is now offered to every
  linked QSP server: each dialled QSP link, and each ready peer that registered
  with a QSP link package ID (the test the identity reply already uses, now
  `Master.LinkedServerPeers`). Voice and every data burst of a text take the
  same path, with timeslot and target unchanged. The call is never sent back
  to the server or link it came from, OpenBridge is not offered it, and a radio
  heard here is still delivered only here. If no linked server carries it, the
  local Motorola repeaters are still offered it, as before. See **ADR-0069**.

  Two related corrections. **A private call is no longer subject to talkgroup
  attachment**: nothing attaches to a radio ID, so with subscription enabled
  every private call to a located radio was refused, and kept off the Motorola
  side too. **A linked-server peer is sent every preamble**: the hotspot gate
  exists for MMDVMHost, and another QSP server gates for its own hotspots.

  Both servers need it. Tests: `internal/routing/private_link_test.go`
  (dialled and inbound servers, echo, a busy link, attachment, voice and data),
  `internal/peers/private_link_test.go` (a private text and call over a real
  socket; the server gets all sixteen preambles and a hotspot gets nothing),
  and `internal/peers/linked_servers_test.go`.

### Fixed

- **Private calls to hotspot radios stopped working, and 0443 was why.** The
  preamble gate held every preamble for a hotspot until a data header came,
  and released one. But a preamble also wakes radios for control
  signalling: each request of a private call, a radio check or a call alert
  is a preamble with its data-content bit clear, followed by the CSBK itself,
  and no data header ever follows. 0443 held those preambles and dropped them,
  so the called radio was never woken. Reported the day after 0443 deployed,
  with a new radio on its own ID.

  The gate now holds **only a preamble that announces data** — octet 2 bit 7,
  exactly the condition MMDVMHost multiplies on
  (`(csbko == PRECCSBK) && csbk.getDataContent()`, `DMRCSBK.cpp`) — and every
  other frame reaches the hotspot at once, as before 0443. Texts keep the
  one-preamble behaviour that made them display. `dmrfec.CSBK` gains
  `DataFollows` to read the bit.

  `TestThePreambleGateChangesOnlyWhatMMDVMHostMultiplies` replays every data
  burst of both IPSC text captures — group texts, private texts, and a private
  exchange of call alerts, radio checks and answers — through the gate. Under
  0443's rule the hotspot received 25 of the 90 frames it should and 30 of
  68; now it receives all of them, with one preamble before each header.


### Fixed

- **A Motorola repeater and a hotspot transmitting together could end the
  process.** `calls.Tracker` was documented as owned by the goroutine that
  reads the socket, and stopped being so when Motorola repeaters arrived: the
  IPSC listener records a repeater's transmissions from its own goroutine, and
  links and the transcoder do the same, while the serve loop records hotspots'
  and expires calls. Go treats concurrent map writes as fatal, not
  recoverable. The tracker is now locked, and the listener publishes its call
  snapshot under a lock of its own so an older one cannot land over a newer.
  Found by the race detector while 0440's tests were being written; the
  production journal showed no `concurrent map writes` since 2026-09-16.
  `TestARepeaterAndAHotspotCanBeRecordedAtOnce` reproduces it over a real
  socket and fails under `-race` without the lock.

### Added

- **A text sent to the talkgroup appears in Last heard** under its sender's
  ID, like a Zello call does. It could not be recorded until the tracker was
  locked.

### Documentation

- **The R7 displayed a composed text through the Pi-Star** with 0.1.285 on
  production, 2026-09-28: one preamble, a header and six blocks in MMDVMHost's
  log. The handover records it, and that production is on 0.1.285.


### Fixed

- **No text reached a radio on a hotspot, because QSP sent the hotspot
  sixteen preambles and MMDVMHost made each of them fifteen.** MMDVMHost
  expects one preamble from the network and builds its own wake-up train from
  it: every network preamble becomes fifteen on the air, counting down from
  its blocks-to-follow plus fourteen (`DMRSlot.cpp`, `NO_PREAMBLE_CSBK = 15`).
  A text arrives at QSP with sixteen — a radio's own, a Motorola repeater's
  and QSP's composed ones alike — and QSP passed all sixteen on, so the
  hotspot transmitted 240 preambles, about fourteen seconds of them, with the
  countdown jumping back up sixteen times. The radio gave up on a message
  that arrived long after its count. On 2026-09-28 not one text displayed on
  the operator's R7 through the Pi-Star, while the same composed text
  displayed through a Motorola repeater, which transmits preambles as it
  receives them. The September capture that recorded hotspot delivery
  working shows QSP sending headers and blocks and no preambles at all.

  Hotspots are now sent **one preamble per text: the last, immediately before
  the header**, whose count is the header and blocks still to come. The gate
  sits where frames leave for a hotspot, so it covers every origin — another
  hotspot, a repeater, a link, parrot and the text sender — and keeps a state
  per hotspot and timeslot. A preamble no header follows within three seconds
  is dropped, and any other CSBK, voice and everything else pass untouched.
  The Motorola side keeps all sixteen.

  **This corrects a conclusion reached earlier the same day** — that the loss
  was in the radio or the hotspot rather than in anything QSP wrote. Every
  frame QSP sent was well formed, and MMDVMHost logged every one; what was
  wrong was how many, and it took reading MMDVMHost's source rather than its
  log to see it.


### Changed

- **A text from the console goes to everybody on the talkgroup.** It was
  limited to one hotspot, which followed ADR-0067's phasing and not what an
  administrator sending to Group Call 2 means. Each frame now enters routing
  through a new `routing.RouteFromServer` — a fourth origin beside peer, link
  and transcoder, the way Zello audio enters through `RouteFromTranscoder` —
  and so reaches every hotspot attached to the talkgroup, every talkgroup and
  linked network the bridges carry it to, and every Motorola repeater through
  the Homebrew-to-IPSC conversion a hotspot's texts already take. The same
  access lists and bridges govern it as govern a member keying up. **One
  hotspot remains an option**, labelled for testing, and is the only choice
  on an instance that does not forward. `routing.ServerOrigin`, the ID a
  composed text routes from, is refused at login like zero is. Journal line
  `text routed` says, once per text, how many hotspots and links routing sent
  it to and why if none. It is not put in Last heard yet: the call tracker is
  not safe to write from here, which is open item 0.


### Added

- **An administrator can send a text from the console.** The Administration
  page gains a **Send a text** panel — hotspot ID, talkgroup, timeslot,
  sender ID and message, up to 69 characters — shown only when the DMR
  listener is running. It posts to `POST /api/admin/text`, which needs a
  session, validates before anything is composed, maps each refusal to a
  status that says why (404 for an unknown hotspot, 409 for a busy one or a
  busy timeslot), warns when the sender ID was recently heard transmitting
  because a radio may ignore a message from itself, and audits every attempt
  as `text.sent` with the text. This is ADR-0067 phase 2's trigger; its
  instrument is a radio's display. SECURITY.md records why it is an
  administrator's action and what it trusts.
- **`tms.MaxText`**, 69 UTF-16 units: fifteen Rate 1/2 blocks less every
  header, with a test that 69 compose and 70 do not. It is the encoder's
  limit; phase 4 measures what a radio displays.

### Documentation

- **The handover opens on what to deploy**: 0.1.283, for the Golay fix and the
  send form, and on a data race in the call tracker that can end the process,
  recorded as the first open item with a request to design before fixing.


### Added

- **QSP can compose a group text and send it to one hotspot.**
  `tms.Frames` builds the whole transmission a hotspot sends — sixteen
  preamble CSBKs each in a stream of its own, counting down the bursts to
  come, then a data header and Rate 1/2 blocks sharing one stream, with the
  sequence running across all of it — and reproduces all twenty-two frames of
  the operator's captured "K9MLS" burst for burst, colour code and slot type
  included. `peers.Listener.SendText` plays it out at the radio's rate through
  a playback of its own, written with the hotspot's announced colour code,
  and **refuses rather than queues**: while any call is active on the
  timeslot, while the peer is hearing a parrot or another text, before the
  listener has started, or for a peer that is not registered. A private text
  is refused too: it is a confirmed packet whose acknowledgement needs
  ADR-0067 phase 3. Nothing calls `SendText` yet; 0441 adds the trigger.

### Changed

- **`parrot.Player` takes a log label and can say whether a peer is busy.**
  A composed text is paced by the same player, and logging it as "parrot
  replayed" would send whoever reads the journal to the wrong feature. Parrot
  still logs as it did.


### Fixed

- **Every data header and Rate 1/2 block QSP relayed to a hotspot carried two
  wrong slot-type bits.** The sixth row of the Golay (20,8) generator table
  was two bits off. That row belongs to data-type bit `0x04`, which data
  headers (6) and Rate 1/2 blocks (7) set and voice headers, terminators and
  CSBKs do not — and those three were all the slot-type test rebuilt.
  MMDVMHost corrects up to three errors and regenerates the field before it
  transmits, so relayed texts still reached the air and the fault stayed
  invisible. The table had a minimum distance of six, which a Golay (20,8)
  code cannot have; corrected it has eight, and it reproduces all 318 data
  bursts a hotspot sent in two captures, where before it failed every header
  and every Rate 1/2 block. The 26 frames QSP itself sent in
  `hbp-text-rate34.pcap` carry the old parity, which the fixture now records.
  Found by the phase 2 differential: a composed text matched the hotspot's
  sixteen preambles bit for bit and missed its header and blocks by the same
  two bits each. **This one changes what production puts on the wire.**

### Added

- **Preambles can be built, and their CRC is solved.** `dmrfec.BuildPreamble`
  and `dmrfec.ParsePreamble` lay out and read the twelve octets every captured
  preamble carries — opcode 61, feature 0, `0x80` for data to follow with
  `0x40` for a talkgroup, a count of the bursts still to come, destination,
  source — and `dmrfec.CSBKCRC` is **CRC-CCITT, init zero, mask `0x5A5A`**.
  It reproduces all sixteen preambles of the hotspot's group text, all 224 of
  its private ones, and all seventeen distinct preambles a Motorola repeater
  relayed; each rebuilt group preamble codes back to the captured burst bit
  for bit. The CSBK CRC had been listed as unsolved after 128 combinations.
  This is the first of three patches for ADR-0067 phase 2: a composed text has
  to open the way a radio's does.

### Documentation

- **ETSI was right about both CRC-16 masks.** The standard's CRC-CCITT is
  inverted before masking, so its data-header mask `0xCCCC` is `0x3333` on the
  wire and its CSBK mask `0xA5A5` is `0x5A5A`. `dataheader.go` recorded
  `0x3333` as the wire disagreeing with the standard; the note now says why it
  does not, and keeps the original reasoning beside it.
- **The handover's version table** names 0.1.279 on GitHub, tagged and
  published, confirmed by an anonymous pull on 2026-09-28.

### Added

- **The packet CRC is solved, and ADR-0067 phase 1 is complete to the last
  octet.** CRC-32, polynomial `0x04C11DB7`, not reflected, init and mask zero,
  over the datagram and its pad **with the octets taken in swapped pairs**, and
  carried least-significant first. `dmrfec.PacketCRC` computes it,
  `dmrfec.JoinPacket` now writes it rather than carrying the captured value
  across, and `dmrfec.VerifyPacket` checks it — for Rate 1/2 it is the only
  integrity check the format has. `ErrPacketCRCUnverified` is gone.
  Found by solving for the polynomial as the GCD of D(x)·x³² + R(x) over
  same-length pairs from the group calibration capture, rather than testing a
  list of candidates; the polynomial and region were in the first search's
  list all along, and the octet order was in neither search. Checked against
  ten private Rate 3/4 transmissions it was not found from, which reproduce to
  the octet, and against the one corrupt burst in the outbound capture, which
  it refuses. `scripts/crc-solve.py` repeats the search from the fixture.
  Nothing outside tests calls any of it; nothing to deploy.

### Changed

- **`dmrfec.JoinPacket` no longer takes a CRC, and `dmrfec.SplitPacket` reads
  the carried CRC little-endian**, so the value it returns is the value
  `PacketCRC` computes. Only tests called either.

### Documentation

- **ADR-0067's proof that the trailer is linear is withdrawn.** Its three
  same-length pairs came from three messages — "Aaa ", "Aaab", "Baaa" — so the
  third pair's target equals the first two XORed for any function whatever.
  The conclusion was right; the evidence for it is now the solve. The
  withdrawal is written into the ADR beside the claim rather than replacing it.
- **The relayed message in `ipsc-text-rate34-out.pcap` had never been
  asserted.** Its repeated last block arrives under different stream keys from
  its header, and the one copy sharing the header's stream is the corrupt one,
  so the stream reader saw it as incomplete and skipped it. The round-trip
  test's floor of six was met by the inbound capture alone. The new CRC tests
  assemble it by serial instead, and it verifies.
- **The withdrawn TTN4010 claim survived in one paragraph of `HANDOVER.md`.**
  The rewrite in the entry below retracted "not fitted" in the open item, then
  restated it as current fact eight lines later, beneath the table of what is
  proven, together with the TTL-against-RS-232 mechanism that went with it.
  That paragraph now says what the AUX LED says: the card is fitted and its V.24
  section has never run. The older changelog entry keeps its wording, because a
  dated entry corrected by a newer one is the record working as intended; a
  handover is read as the present.
- **`HANDOVER.md` rewritten for a fresh session**, opening on the two live
  threads rather than on history: the Quantar link waiting on one inbound card
  with the AUX LED as its first check, and the text service with phase 1
  complete and phase 2 blocked four octets short on the packet CRC. It states
  plainly that **nothing needs deploying** — production runs 0.1.269 and is
  correct, and everything since is documents, decision records and two packages
  nothing calls yet. It also collects the three readings that cost a day between
  them: `up/up` under STUN meaning nothing, `show stun` saying `closed` while
  thousands of packets flow, and a station announcing `ACCESS DISABLED` on a
  screen nobody had opened. Three more working conventions go in beside them —
  never background `sudo`, a quoted excerpt is not a command block, and a revert
  is a destructive edit.

### Fixed

- **A claim about the radio was wrong and is withdrawn.** 0434 recorded that the
  operator typed AAAA, the radio sent "Aaaa", and therefore "text entry on a
  radio is not literal" — which would have had the command grammar of ADR-0068
  designed around a behaviour that does not exist. He typed "Aaaa": the first
  letter capitalised because that is how he typed it, the rest left lowercase
  for speed. **The radio transmitted exactly what it was given.** The leading
  space on " Aaaa" is now recorded as observed and unexplained rather than
  attributed to the radio. Corrected in ADR-0067, the changelog entry and the
  fixture's own comment, because a wrong fact about hardware is worse in a test
  comment than in prose — that is where the next person will trust it.

### Added

- **A group text is a different format, and QSP would have refused every one.**
  A capture taken to feed the packet-CRC search found it: a group message goes
  out as **Rate 1/2 unconfirmed blocks** — twelve octets of plain user data, no
  serial number, no CRC-9 — addressed to **225.0.0.\<talkgroup\>** rather than
  Motorola's radio-IP prefix, with the TMS header's third octet reading `0xa0`
  where a private message reads `0xe0`, a time to live of 1 rather than 64, and
  a data header whose ninth octet is zero because an unconfirmed packet has no
  acknowledgement to sequence. `internal/tms` as shipped in 0433 failed on the
  address prefix and again on the call-type octet, and nothing noticed because
  no fixture held a group message. Both formats now round-trip octet for octet.
- **`internal/dmrfec` gains Rate 1/2 segmentation**, and `PadOctets`,
  `BlocksFor` and `JoinPacket` take a block size rather than assuming sixteen.
  The pad derivation now agrees with the data header **seven times out of
  seven** — three Rate 3/4 headers padding 4, 14 and 4, and four Rate 1/2 ones
  padding 8, 10, 4 and 2.
- **`testdata/ipsc/ipsc-text-group-cal.pcap`**: six group messages of three
  distinct lengths, sent one character apart on purpose. They decode to
  " Aaaa", "A", "Aa", "Aaa ", "Aaab" and "Baaa", exactly as typed and exactly
  as transmitted.
- **The packet CRC is provably a CRC.** The same-length pairs exist because for
  equal lengths a CRC's initial value and output mask cancel:
  `crc(A) ⊕ crc(B) = R(A ⊕ B)`. The third pair's target equalled the first two
  XORed exactly, so the trailer is GF(2)-linear in the message — not a keyed
  hash, not an additive checksum, nothing that carries. With two of the five
  unknowns eliminated rather than guessed, twelve polynomials against both
  reflections, both stored byte orders and fourteen regions match none of the
  pairs. Still unsolved, and now unsolved with its shape known; CRC RevEng on
  the six samples is the next step.

### Added

- **QSP can compose a text message.** ADR-0067 phase 1: `internal/tms` builds
  and reads the IPv4/UDP datagram a Motorola text message is, and
  `internal/dmrfec` gained the Rate 3/4 block segmentation and the confirmed
  data header to carry it. **Every complete transmission in
  `testdata/ipsc/ipsc-text-rate34.pcap` reassembles, parses, rebuilds and cuts
  back into blocks that are identical octet for octet** — control pairs, serial
  numbers and CRC-9s included. The first of them decodes to "I can't talk right
  now...", which is how you know the offsets are right.
- **Measured on the way**: the TMS header is six octets whose first two are the
  length of the rest, holding for payloads of 68, 26 and 36; octets 2, 3 and 5
  read `e0 00 .. 04` in all three and octet 4 varies and is carried; the body is
  UTF-16 **little-endian** prefixed with CRLF; the addresses are Motorola's
  radio-IP, `0x0c` then the 24-bit radio ID; and both checksums are ordinary, so
  they are computed rather than carried.
- **The data header's CRC-16 mask is 0x3333, and ETSI clause B.3.9 says
  0xCCCC.** One hundred and twenty-eight combinations were searched and exactly
  one reproduces all three captured headers: CCITT, initial value zero, no
  reflection, masked 0x3333. Same shape as the CRC-9 note in `rate34.go` — the
  standard's arrangement matched nothing and the wire settled it. A test exists
  whose stated way to break it is to trust the standard.
- **Octet 1 of the data header is a pad count beside a service access point**,
  derived rather than read: its low nibble equalled blocks×16 − payload − 4 in
  all three headers, giving 4, 14 and 4. That the payload is an IPv4 datagram
  and the header independently says SAP 4, IP based packet data, is the kind of
  agreement this project treats as a measurement.

### Fixed

- **A capture nearly became a fixture that was noise.** The outbound text
  capture's only multi-block confirmed message has four blocks per its header
  and one fails its own CRC-9. Because a block's serial number lives under that
  CRC, the bad burst reads as another serial and replaces a good block — and the
  transmission then reassembles into a datagram that parses, checksums and all,
  to the text "Hkgmgd1mg". An earlier analysis that did not check CRC-9 reported
  it as a real message. The reader now drops any burst failing its own CRC and
  takes the data header as the authority on how many blocks a transmission has,
  and a test records that the outbound capture yields no complete message at
  all. Two mistakes cancelling out, as §8s describes.

### Known unsolved

- **The four-octet packet CRC that ends a confirmed data packet.** Six
  polynomials against both initial values, both bit reflections, both output
  masks and both stored byte orders, over eight candidate regions — three
  thousand and seventy-two combinations, no match on any of the three
  transmissions. `dmrfec.PacketCRC` returns an error rather than a plausible
  number, because §7 forbids a stub that claims success and a guessed value
  there is a message a radio silently refuses. **It carries, so ADR-0067 phase 1
  is complete and phase 2 is blocked**: the encoder is right about ninety-two
  octets of ninety-six.
- The preamble CSBK's CRC-16, on 128 combinations. Not needed for phase 1.

### Documentation

- **ADR-0067 and ADR-0068: the text messaging service, and the capability it
  turns out to need first.** The operator asked for a talkgroup that answers with
  the time and local temperature, weather alerts to subscribers, and bulletins
  from net controllers — one dispatcher, not three features. Looking for where to
  put it found that **nothing in the tree composes a text message from a
  string**: `ipscbridge.ConvertText` translates a message somebody else wrote,
  and parrot's text test is about not *swallowing* one. Text has worked on air
  since ADR-0045 and all of it is relay. So origination is a new capability and
  it gates the rest, which is ADR-0067 — built in phases against the forty-two
  real blocks already in `testdata/`, then a hotspot display, then a Motorola
  repeater group and private, then the usable length measured rather than
  assumed. There is no acknowledgement to trust: a sender's radio reports success
  from one RF hop away and a master is not part of that, so **a radio's display
  is the only instrument.**
- **ADR-0068 settles the service and the weather feed against measured data.**
  NWS `api.weather.gov`, keyless, with the base URL as a field so an operator
  outside the United States can substitute their own. Measured from KDTO and
  TXZ103 on 2026-09-27: **every numeric field carries its own WMO unit** — wind
  in `km_h-1`, direction in `degree_(angle)` — so conversion is keyed on
  `unitCode` and never on field name. **There is no observation cadence**: two
  consecutive reads were twelve minutes apart, so freshness comes from
  `timestamp` and nothing assumes a schedule. The alert filter chain is ordered
  with **`status == "Actual"` first**, because CAP defines `Test` and NWS emits
  it, and without that check a required monthly test becomes a tornado warning on
  somebody's radio. Also recorded: the restart must seed active alert ids as
  already-sent without transmitting, `Update` and `Cancel` are not new alerts,
  an outbreak is a rate-limit problem with a visible configurable cap, and
  replies go privately to the asker rather than to the talkgroup. **The
  development container cannot reach `api.weather.gov`** — 403 at the egress
  proxy, measured — so fixtures are the only way to test this here.
- **The station's V.24 interface has never been alive, and the AUX LED said so
  all along.** Identified 2026-09-27 by KD9EJA off one indicator, after two days
  of measuring silence from the far end. A replacement card is inbound.
  **This corrects the previous entry**, which said the TTN4010 was *not fitted* —
  reasoned from a missing object in a photograph, when both front-panel RJ-45
  jacks belong to that card and its presence was never in doubt. Right location,
  wrong mechanism, and the reasoning is left visible in
  `docs/P25-PLANNING.md` rather than quietly replaced: the measurements were
  sound throughout and the interpretation of them was not. The AUX LED is now
  the first check on this path.
- **`Station is Currently ACCESS DISABLED`** was printed at the foot of every RSS
  Alignment screen through six rounds of counter tests at the router. An
  access-disabled Quantar is out of service. The RSS **Service** screens — Status
  Report, Status Panel, Version — are now documented as the first place to look
  when the radio appears silent, which is §8a's rule in its original form: when
  several changes in a row produce nothing visible, that is evidence about the
  feedback path, not a reason for a cleverer fix.
- **Two working conventions in §7, both learned by getting them wrong.**
  A backgrounded `sudo` command does not eat a line — it silently never runs:
  `sudo tcpdump ... &` reported a job number, then sat suspended on `SIGTTIN` at
  the password prompt for two hours, so an empty capture directory read as "the
  capture caught nothing" rather than "the capture never existed". And a quoted
  configuration excerpt is not a command block: one was handed over as evidence
  in a fenced block shaped exactly like a paste block, and was pasted. Nothing
  was harmed only because the router was not in configuration mode.
- **The Quantar link needs one part, and everything else is proven.** A full
  bring-up on 2026-09-26 eliminated the router configuration (line-for-line
  against the published build), the serial path, cable, hood and 9600 clock (an
  HDLC loopback returning 552 bytes with zero errors), the codeplug (all five
  ASTRO settings read back from the station) and the DIP switches. Nothing ever
  reached the router, **with zero framing errors**, which is two ends that
  cannot hear each other rather than one that is mis-set. The wireline board is
  a `TRN7477D11` with **no TTN4010 fitted**, and the TTN4010 is a level
  converter from the TTL present on that board — so the RJ-45 is TTL against the
  Cisco's RS-232. `RT/RT Configuration` was found disabled and corrected on the
  way; it changed nothing by itself but had never been verified.
- **A loopback with HDLC keepalives is the best instrument this project has for
  a synchronous serial link, and it costs one jumper wire.** STUN generates no
  traffic, so `encapsulation hdlc` with a keepalive is borrowed to make the
  router talk to itself: `line protocol is up (looped)` with clean counters
  proves the router, the clock, the cable and the hood in a single command, with
  the radio disconnected. It replaces the meter-and-continuity checkpoint, and
  it is what the old step 3 was reaching for — that step called for a loopback
  plug where the Quantar should be while also claiming the Quantar's keepalives
  returned over the IP route, two different rigs in one instruction.
- **`up/up` under STUN means nothing**, because STUN runs no keepalives: the
  interface read up through an entire afternoon of a completely dead link. Under
  HDLC it only comes up if frames actually return. Recorded next to the test
  that depends on it.
- **The wireline LED is a phase 2 instrument, not a phase 1 one.** It goes
  steady on keepalives *received*, so against a record-only capture script it
  can never go steady however good the wiring is. It was named as a phase 1
  checkpoint and that was wrong.
- **`debug stun packet` printing nothing is evidence the router is idle by
  design**, not a broken debug — with `debug serial interface` logging in the
  same session. Likewise `show stun` reading `closed`: Cisco's own guide shows a
  `closed` circuit alongside 5,729 received packets, so the word carries no
  information and the counters carry all of it.
- **The published RJ-45 to DB-25 adapter pinout** is now in the document rather
  than referenced, with the note that it grounds on DB-25 pin 1 where RS-232
  references signals to pin 7 — worth a continuity check on any hand-built hood.
- **The OEM and W9CR DIP settings are for different boards**, which the document
  said and a summary of it did not. Quoting "1 and 4" at a Motorola wireline
  board on 2026-09-26 changed nothing and was reverted. Also recorded: **S102
  exists and no public source documents it**; the Motorola manuals
  68P81088E90-E and 6881095E05-D are where switch-level answers live.

### Added

- **`scripts/stun-capture.py`, the instrument for ADR-0060 phase 1.** It accepts
  the router's serial tunnel on TCP 1994, writes each connection's stream to a
  `.bin` byte for byte, and writes frame arrival times and sizes to a `.log`
  beside it, because a keepalive's period is a fact about the far end and is
  invisible in a hex dump. **It records and does not answer.** Phase 2 cannot be
  written yet: STUN basic wraps each frame in a header this project has never
  seen, so a reply would be a guess about framing nobody here holds, and a
  listener that echoed bytes back would be indistinguishable from one that had
  learned something. Run it, prove it: 45 bytes across three writes came back
  byte-identical, the timing log matched the sender's 250 ms spacing, the client
  received nothing in reply, and the listener survived an abrupt reset and served
  a second connection.

### Documentation

- **The router half of the Quantar link is finished, and the radio half is the
  open question.** Five facts, each with the instrument that produced it: the
  HWIC-2A/S carries STUN with the line protocol up; a DCE RS-232 cable is
  attached rather than the male-DB-25 DTE trap, which `show controllers` settles
  by reading the cable's own identification; the clock is 9600 at the hardware;
  the hood and its pin 6-to-20 jumper work, proven by `DTR=up`; and **nothing is
  arriving from the Quantar** — zero packets *and* zero errors after
  `clear counters`, which is a silent wire rather than a mis-framed one.
- **`clock rate 125000` was wrong and was live on the card for five days.** The
  clocking section of docs/P25-PLANNING.md said 9600 twice while the saved
  configuration said 125000 — two statements individually defensible and
  together a lie. At 125 kbps the link would never have synchronised and no log
  would have said why. Corrected to 9600, with the note that `BW` is not the
  instrument for it: `show interfaces` reports `BW 128 Kbit/sec` regardless,
  because bandwidth is a static routing default, and it did not change when the
  rate did. `show controllers` is the instrument, and it is what found the fault.
- **Reaching the router from Fedora fails at two walls, not one.** The document
  named only the `ssh-rsa` host key; key exchange fails first, since every
  method the router offers is SHA-1, and
  `-o KexAlgorithms=+diffie-hellman-group14-sha1` clears it. Only then does the
  host key fail, and `-o HostKeyAlgorithms=+ssh-rsa` does **not** clear that one:
  the crypto policy bans SHA-1 signatures below ssh's configuration layer, so
  ssh prunes `ssh-rsa` and the appended option is filtered out. The hop from the
  test server stands. A per-process `OPENSSL_CONF` override is recorded as
  untested rather than as a limitation, per §7.
- **Bring-up steps 2 and 3 are rewritten.** Step 2's checkpoint becomes the
  `DTR=up` electrical test, which proves the jumper in place with no multimeter
  — **and proves the hood only**, since the loop is inside the DB-25 shell and
  reads `up` with nothing on the RJ-45 end. Step 3 described a loopback rig that
  did not hold together: it called for a loopback plug where the Quantar should
  be while also claiming the Quantar's keepalives returned over the IP route, and
  named an LED on the Quantar as its checkpoint. It is replaced by the
  `clear counters` differential, which separates a silent radio from a mis-framed
  one — three outcomes with three different causes — where the LED cannot.
- **The Quantar router is configured, and needs no new card.** The operator's
  2921 has an HWIC-2A/S, not the HWIC-1T docs/P25-PLANNING.md called for, and it
  carries STUN: `encapsulation stun` was accepted and IOS set the 2104-byte MTU
  the published builds use. The planning document records the configuration as
  saved, that `stun peer-name` is the router's own address — the first
  configuration got that wrong — that `stun route` and `no shutdown` wait for a
  Quantar on the cable, the clock fixed to CDT and synchronised, the secrets
  moved to scrypt, and that Fedora cannot SSH to it without weakening its crypto
  policy, so the test server is the hop. The parts still needed drop to the V.24
  daughtercard and a CAB-SS-232FC.
- **HANDOVER.md opened mid-thought, before its own title.** A 0419 edit meant to
  replace the pre-public section inserted a second one above the document's
  heading and left the first in place, and the open list had two items numbered
  3. It is rewritten: the repository is public and why, versions as of
  2026-09-21, what is proven on hardware — including the replug recovery and
  Zello across two containers — and an open list with the finished items moved
  out of it.

### Changed

- **A Zello stall is filled with silence rather than left for a repeater to
  fill by repeating audio.** Pacing (0.1.268) removed the echo on every call,
  and a capture of paced output showed what remained: Zello itself stalling,
  once for 526 ms. A repeater covers a gap by repeating its last audio —
  MMDVMHost's insertSilence, despite its name, copies the last audio block —
  which for a gap of nine bursts is a stutter. The pacer now fills each slot
  that passes with nothing arrived, while a transmission is open, with the
  vocoder frame DMR equipment sends for silence: 0x1F003533F19C1, produced
  identically by a Motorola XPR8300 over IP Site Connect and an MMDVM hotspot
  over Homebrew, and the most common frame in testdata/hbp. A burst that
  arrives within 20 ms of its slot still goes as itself, because a capture of
  paced output showed QSP's own jitter at up to 8 ms, and replacing that with
  silence would push real audio a slot later for nothing. Burst assembly moved
  from encode time to release time so a fill can take a position without
  leaving every later burst at the wrong one; with no stall the output is
  byte-identical to 0.1.268's, compared frame by frame across plain, aliased
  and mid-burst-ending transmissions. Sequence numbers are assigned at release
  too, so they follow the order frames leave. `late_to_dmr` now counts filled
  slots.

### Fixed

- **Zello audio no longer echoes on Motorola repeaters.** QSP sent each burst
  of Zello audio as soon as it was encoded, and Zello delivers in clumps. A
  capture of production's traffic to a Motorola repeater on 2026-09-21 showed
  bursts leaving 44 to 51 ms apart, then stalls of 113 to 219 ms; the IPSC
  captures in testdata show real repeaters and a real master keeping 57 to 65
  ms, 60.0 on average, with no gap over 100. A repeater playing out at 60 ms
  runs dry in a stall and repeats audio to fill it -- MMDVMHost logs exactly
  that, "returning the last received frame" -- and the operator heard an echo.
  The capture also showed QSP sending no frame twice, so the content was
  never the fault. Bursts now go out through an ordered queue released on the
  channel's own goroutine: no two voice bursts closer than 60 ms, a 120 ms
  head-start after the header, and a burst that arrives after its slot sent on
  arrival rather than followed by a catch-up clump. The head-start is sized
  from the same capture: replaying its arrival times against a 60 ms clock
  needed 0 and 2 ms, because Zello runs fast enough overall that its lead
  covers the stalls, so 120 ms is margin for a stall before any lead exists.
  Replayed through the pacer, both captured calls leave at exactly 60 ms with
  none late. The queue belongs to the channel rather than the call, so a
  transmission that ends with audio still queued drains fully, terminator
  last; on shutdown everything goes at once, so no repeater is left keyed.
  Health reports `late_to_dmr`, the bursts that still missed their slot.

### Fixed

- **QSP no longer tells a Motorola repeater two different things in one
  superframe.** On the IPSC path the encoder copied each burst's embedded
  fragment through and attached a Link Control rebuilt from the call, so a
  superframe carrying a Talker Alias went out with alias fragments beside a
  voice Link Control. Two sources: a radio's own alias arriving through a
  hotspot, which MMDVMHost forwards, and from 0.1.264 the alias QSP puts on
  Zello calls. Every captured Motorola superframe does the opposite — 288 of
  290 in testdata/ipsc reassemble to exactly the Link Control attached beside
  them, the other two being one superframe seen twice that decodes as nothing —
  and none carries an alias. The fragments now come from the same Link Control
  as the attached copy. Ordinary voice is unchanged: encoding the three
  plain-voice captures, 3,795 messages, with the old and new encoder gives
  identical bytes, and the two alias captures change in exactly the four
  fragment bursts of each alias superframe. The burst's position is taken from
  the Homebrew frame's DataType, which across 724 superframes of real MMDVMHost
  traffic reassembles a valid Link Control every time; the EMB alone cannot tell
  the two middle bursts apart. Motorola repeaters therefore get no alias, which
  none has been seen to relay; hotspots still get it.

### Added

- **Last heard names a Zello call by the configured alias**, rather than the
  gateway's bare number. QSP put that ID on the call, so it can name it without
  anybody's database, which is the rule it already follows for a hotspot's own
  ID. Only with an alias set, only while the transcoder is enabled, and from the
  configuration the process started with, so an alias saved and not yet
  restarted is not shown until it is on the air. A hotspot registering with the
  gateway's ID is shown instead, because it is transmitting as that ID and the
  two sharing one is a misconfiguration worth seeing.

### Added

- **The Talker Alias is set on the Zello page.** 0.1.264 made the alias
  transmit, but the only way to set it was editing the configuration file,
  which is unversioned, unvalidated until restart, and exactly what the console
  exists to spare an operator. It is now "Name radios show" in section 2, beside
  the gateway's DMR ID, since both answer what a radio sees when Zello talks.
  It saves through the same versioned, validated path as the rest of the page,
  so a non-ASCII or over-long alias is refused with the reason. The field says
  plainly that it is always this text and never a Zello user's name.
  A console test ties every transcoder key the page writes to a JSON tag on
  `config.Transcoder`, read by reflection: a renamed tag would otherwise leave
  the page writing a key the decoder ignores, reporting "saved", and a radio
  showing a bare ID with nothing to say why.

### Added

- **The session lifetime is on the Administration page**, and no longer a
  file-only setting. It is a report before it is a field, which is the
  condition ADR-0055 puts on the page editing anything: the block states which
  lifetime is in force, whether that is the operator's choice or the built-in
  twelve hours — a distinction the file hides, since a configuration that says
  nothing and one that says 12h read identically — how many sessions are
  active, and when the reader's own session ends, which is the question an
  operator part-way through a restore has. It sits under Administrators rather
  than in a panel of its own, because a session is the live half of "who can
  get into this console". **A change does not log anybody out**, including the
  person making it; the new value applies at the next login, and the page says
  so. The bounds are the configuration validator's own, exported so the page
  and `-check` cannot disagree, and the endpoint saves through the same path
  rather than checking again. `auth` gained a session count, taken from the
  rows rather than tracked in memory, where it would be wrong after a restart.

### Fixed

- **The configuration stub in the server tests now validates, as the real
  manager does.** It accepted anything, so a handler could have shipped a value
  `-check` refuses with its test passing. Found while writing the endpoint
  above, which relies on Save for its bounds.

### Added

- **Talker Alias on transmissions built from Zello audio.** The `alias` setting
  existed, was length-checked, and was never transmitted, which is worse than
  not having it: an operator could set it and hear nothing about why radios
  showed a bare ID. Now the configured string is encoded once at startup and
  rides the embedded signalling, the Link Control in the first superframe and
  one alias PDU per superframe after it, cycling so a radio that joined late or
  lost a burst gets both. ASCII up to 31 characters, in the 7-bit format, the
  only one that reaches 31; `-check` now refuses non-ASCII rather than letting
  startup fail, because the multi-byte formats are eight bits per character and
  §7.2.19 states their length in bytes while table 7.26 states it in
  characters. Off unless configured, and configuration is the only source
  (ADR-0064 §3): a Zello display name is chosen by its user, so an alias taken
  from one would let a Zello user appear on a licensed operator's repeater as
  them. A short transmission carries part of the cycle and no alias, which is
  inherent — a superframe is 360 ms.

### Fixed

- **docs/ZELLO.md told an operator to confirm a vocoder recovery by grepping
  for `vocoder ready`**, which a recovery does not print. A replug on
  production on 2026-09-20 reopened the vocoder and carried audio within
  seconds while QSP logged nothing: that line is printed when a channel opens
  the chip, not when a supervisor reconnects one. The troubleshooting section
  now points at the health check, which names the chip and counts frames.

### Added

- **`scripts/scrub-history.py`, which rewrites history and derives what to
  replace rather than storing it.** A file listing club members' names and home
  addresses would be the same disclosure in another place, and it would be
  committed here. So the tool learns the names and towns from the 2026-09-16
  scrub commit's own before-and-after pairs, keeping only strings absent from
  HEAD — a word still in the tree was never sensitive, which is what separates
  a name from a reworded sentence, and the real scan found three such words.
  Two gaps the deliberate breaks found: nothing covered the capture filtering,
  so the tool could have shipped ignoring captures entirely — the leak that
  started this work — and `go test` served a cached pass after the script
  changed, because a script run through exec is not an input it can see. There
  is a row for a synthetic leaky capture now, and the test reads both scripts so
  the cache tracks them.
  Addresses come from scanning every object, captures included, for anything
  public, mapped into 198.51.100.x by the same rule 0420 enforces on the tree;
  a last octet is kept for readability, and a collision falls back to a counter,
  because two addresses here shared one and merging them would have made
  history say two hosts were one. Leaky captures are filtered by
  scripts/filter-capture.py, the same code that cleaned the tree, each
  historical blob on its own. It reports and changes nothing by default,
  verifies after applying, and refuses to continue if a filtered capture still
  carries an identity. Four table-driven tests build a repository with a
  planted name and address and run it end to end, including that verification
  fails on a history nobody cleaned.

### Fixed

- **No public IP address is published anywhere, and a test refuses one.** The
  2026-09-16 scrub replaced the addresses somebody had noticed; another
  operator's home address was still in ten files, four of them Go tests, because
  a test written from a real capture keeps whatever address was on the wire. It
  is now `203.0.113.60`. So are a P25 reflector, a DMR master and a resolver in
  a console example, replaced with documentation ranges even though they are
  public infrastructure: judging each address on its merits is how the first one
  survived. The test reads every file including captures, since an address in a
  capture is ASCII on the wire, and allows private, loopback, link-local,
  multicast and the documentation ranges. ETSI clause numbers are listed
  explicitly, because 5.1.2.2 and a host look identical to a regular
  expression. CONTRIBUTING.md records the rule and the capture filter.

### Fixed

- **The three P25 captures carried the operator's household, and now carry only
  radio.** Taken with no capture filter, they held mDNS naming five devices and
  twelve service types — AirPlay, HomeKit, SmartThings, SSH, a printer —
  Syncthing local discovery with a device ID and the operator's public address,
  Plex discovery, and SSDP with router UUIDs. In p25-register.pcap, 1,448 of
  1,876 packets were not radio. The 2026-09-16 scrub could not have found any
  of it: `git grep` skips binary files, and a string scan would have caught the
  addresses and left the device inventory. `scripts/filter-capture.py` keeps
  only the radio ports, copying each kept packet's record header and payload
  untouched, so the evidence `internal/p25link` cites still holds — the poll
  counts were compared before and after and are identical, 96 out and 96 back
  in p25-register, and every p25link test passes on the filtered files. Two
  tests now read every capture in testdata: one fails on a packet that is not
  on a radio port, the other on an mDNS name, a device ID, a UPnP UUID or a
  relay URL inside one. The other 23 captures were already clean.

### Changed

- **EchoLink is no longer in the health report.** It had a check reporting
  `unavailable` with "planned for roadmap phase 6", and there is no plan to
  build it. Reporting a subsystem nobody intends to write is not honesty about
  a gap; it advertises work that will not happen, and it put a promise on the
  index page the project was not making. AllStar keeps its check, since it is
  still a later phase. The rule that a subsystem leaves `unbuiltSubsystems`
  only when it is built now has one recorded exception, said where the list is
  so its absence cannot be read as a shipped feature. BLUEPRINT.md keeps the
  protocol notes and the community-policy question. README, CAPABILITIES.md,
  PROJECT_MEMORY and the package comment in main.go no longer claim QSP reports
  on EchoLink; the console test that allowed a page to name a planned subsystem
  now forbids naming EchoLink at all, and a test asserts no such check is
  registered from anywhere.

### Documentation

- **How to connect a P25 gateway, and the two traps that are not QSP's.**
  docs/P25-GATEWAY.md: the QSP side from the console, that a callsign in a poll
  is a claim the protocol cannot verify, that an empty allow list answers every
  gateway, and how to confirm a link from a capture and the log. The traps cost
  an hour on 2026-09-19: P25Gateway reads two host files and the first wins, so
  an entry in Pi-Star's P25HostsLocal.txt cannot override one in the downloaded
  P25Hosts.txt; and a published hostname pointing at a public address is
  unreachable from a gateway on the same LAN without hairpin NAT. Also that an
  edit needs a restart and a relink, because a live link keeps the address it
  resolved. CAPABILITIES.md now describes P25 as it is — a flat reflector that
  registers gateways and relays voice to all of them without routing on the
  talkgroup — and records that one gateway has linked on a LAN, on production,
  2026-09-19. A test ties the guide's poll interval, miss count, success log
  line and health summary to p25link, and fails if the P25 configuration ever
  gains a credential while the guide still says a callsign is all there is.

### Fixed

- **A vocoder dongle that is replugged, or moved to another port, recovers on
  its own.** AMBEserver does not notice its dongle leaving: it keeps running,
  keeps 2460 bound, accepts QSP's datagrams and answers none of them, while
  systemctl still reports it active. QSP reports failing and warns on every
  call, and nothing recovers until somebody restarts AMBEserver by hand.
  Production ran three days that way after the dongle came back on a different
  ttyUSB, with Zello silent both ways, 21 minutes of CPU burnt and 34 kB queued
  on the socket. A new udev rule asks the new ambeserver-replug.service to
  restart AMBEserver whenever an FTDI serial adapter appears. The rule only
  signals: systemctl in a udev RUN+= is discouraged upstream and can hang a
  udev worker until it is killed. The unit's guard is an is-enabled check
  rather than try-restart, because try-restart does nothing to a failed unit
  and an absent dongle trips AMBEserver's start limit, which is exactly the
  case a later replug has to recover; a machine that disabled AMBEserver on
  purpose is left alone. QSP itself needs nothing — it reopens a vocoder that
  stopped answering within seconds — so the fix restarts AMBEserver and not
  QSP. docs/ZELLO.md gains the symptom, the two commands that identify it, and
  how it differs from a wedged chip.

### Added

- **Zello on the Docker install, as an add-on.** `docker-compose.zello.yml`
  runs the connector beside QSP's container without changing the main compose
  file, and `ghcr.io/k9mls/qsp-zello` is published beside `ghcr.io/k9mls/qsp`
  on a release tag, after the tests, for amd64 and arm64. The two containers
  share `/run/qsp` through a volume for the logon socket, share the host's
  network for USRP and AMBEserver, and run as the same UID, which the socket's
  peer check requires. The connector's file is mounted read-only on its own;
  QSP's data volume, with its database and key, stays out of that container.
  The image links libopus statically and is `scratch`, like QSP's, and
  cross-compiles with Debian's multiarch compiler rather than emulating arm64.
  AMBEserver stays on the host with the dongle. A missing `qsp-zello.json` is a
  Compose error rather than a directory created in its place. Not yet carried
  on air from the container install; the arm64 connector image has not run on
  a Pi.

### Documentation

- **The README is written for an operator arriving cold.** It says what QSP
  does, what you need — including the port forward and CGNAT, which defeat more
  installs than anything else — and four steps from `git clone` to a hotspot
  logged in. The status report that opened it moved below those steps, kept
  honest about what has not been exercised. The by-hand configuration reference
  moved to docs/CONFIGURATION.md unchanged. **The README told a Docker operator
  the console was on 127.0.0.1:8080**, which is the source build's default; the
  Docker install's first run listens on every interface. A test now reads the
  ports, both console addresses and the `.env` variable names from the code and
  checks each is stated in the section it belongs to.
- **A handover for the end of 2026-09-16.** HANDOVER.md records the versions
  each place runs, as confirmed rather than assumed — GitHub at 0.1.254,
  production on QSP 0.1.253, the test server on 0.1.254 running unprivileged —
  what was proven on hardware that day, what is not yet confirmed (the image
  job's first CI run, the arm64 image on a Pi), and the open list in the order
  set for going public: confirm the image published, a README for an operator
  arriving cold, Zello on the Docker install, and the history rewrite.
  PROJECT_MEMORY §8s gains the evening's five lessons.

### Added

- **The QSP image is published** to `ghcr.io/k9mls/qsp`, tagged with the version
  and `latest`, for amd64 and arm64, so the Docker instructions work for
  somebody who has never built QSP. CI builds it on a release tag only after
  every test has passed, and refuses when the tag does not match `VERSION`. The
  Dockerfile cross-compiles for each target on the build machine's own
  platform rather than emulating ARM. Each image carries max-level provenance
  and an SBOM. Only the publishing job may write packages, and the Docker
  actions are pinned to full commit SHAs. There is no 32-bit ARM image: Docker
  Engine 28 was the last to package 32-bit Raspberry Pi OS.

### Changed

- **The container runs as UID 65532, not root.** The Dockerfile ran as root on
  the reasoning that a fresh volume is root-owned; Docker copies a directory's
  ownership into a fresh named volume, so the image now ships `/var/lib/qsp`
  and `/run/qsp` owned by that user and stays `scratch`, with no entrypoint
  script. **An existing volume keeps root ownership: an install from 0.1.253 or
  earlier needs one `chown` before upgrading**, in deploy/docker/README.md.

### Fixed

- **0410 failed a test on a full build.** The health lines for the DMR listener
  were reworded to name the Network page's switch, and a test still required
  the configuration key `dmr.enabled`. It went unseen because that test also
  fails in a build with no SQLite driver, and only failing test names were
  compared. The test now requires the switch and its page, as the routing test
  does.

### Fixed

- **A new install's hotspots logged in and heard nothing.** With forwarding off
  QSP builds no routing at all, so not even two stations on the same talkgroup
  hear each other — and the configuration a first boot writes left it off,
  while the Docker README's troubleshooting called that "a working master" and
  said same-talkgroup repeating was on. **A first boot now turns forwarding on**
  (decided by K9MLS). It is safe to default: bridges, links and Zello relay
  nothing until configured, so forwarding alone carries only between stations
  on the same talkgroup. An install whose configuration predates this may still
  have it off.

### Added

- **"Hotspots and repeaters" on the Network page**: switches for accepting
  hotspots and repeaters and for forwarding, the two most basic settings of a
  DMR server, which until now only a hand-edited `qsp.json` could change.
  Turning either off is confirmed, a warning shows while stations can log in
  but forwarding is off, and turning the server on fills in the standard listen
  address. It follows the rule that a feature is never withheld silently.

### Changed

- **Health lines speak to an operator, not a developer.** "set dmr.enabled" and
  "set dmr.forwarding" become the switch to use in Network settings; AllStar
  and EchoLink no longer cite package paths and decision-record numbers; Zello's
  line matches the others. The dashboard's fallback message and its "Forwarding
  is off" panel point at the switch, the Zello page loses a decision-record
  number, and the Motorola panel loses a line saying it "was editable only by
  hand until now".
- **The Docker README's defaults table and troubleshooting** now match the
  code: forwarding on, Motorola repeaters and P25 turned on under Network
  settings, bridges, links and Zello absent until set up.

### Fixed

- **Health said Zello "arrives in phase 6" while Zello was on the air.** The
  line was a placeholder from before Zello was built, left in QSP's list of
  unbuilt subsystems five patches after it shipped — beneath two healthy lines
  showing it carry calls both ways. The list's own test says an entry leaves it
  in the patch that builds the thing; this one did not. The `zello` line now
  reads `qsp-zello`'s health and says what an operator needs: connected to
  which channel since when, or what to do — start the connector, store
  credentials, check channel membership, check the internet connection. With
  Zello off it says so and where to turn it on. The connector's health address
  is `zello.connector_health`, default `127.0.0.1:18090`, and must be loopback:
  QSP fetches from it, so it fails closed.

### Added

- **The Zello page, ZELLO.md and the README say a vocoder dongle is needed**,
  before anything else: an AMBE dongle bought separately, tested with the
  DVstick 30, others that AMBEserver supports untested, one conversation at a
  time.

### Documentation

- **A third rule that breaks ties, set by K9MLS: features fail open, security
  fails closed** (PROJECT_MEMORY §0 and §6c). A feature the operator turned on
  is never silently withheld; only logins, credentials and who may ask for them
  refuse by default. It follows the rule that withheld Zello audio from every
  Motorola repeater.
- **PROJECT_MEMORY's "Still missing" table** no longer lists IPSC, the vocoder
  or Zello as missing; the documentation accuracy test caught the Zello row once
  Zello counted as built.
- **A console test had been passing by accident.** It fails a page whose
  navigation names a planned subsystem, matching the label anywhere, so the real
  Zello link on every page counted — and it passed only because Zello was also
  wrongly listed as unbuilt. Zello leaves its list of planned names.

### Changed

- **A tripped start limit says what happened, and offers the way out.** On
  2026-09-16 AMBEserver was restarted too many times in five minutes, systemd
  refused to start it again, and "failed" was all there was to read — while
  Zello was off the air. The dongle panel reads systemd's `Result`; when it is
  `start-limit-hit` the panel says nothing is broken and shows **Reset and
  start**, which clears the failure and starts the service (`reset-failed`,
  added to the polkit rule, then `start`). Every button now pauses fifteen
  seconds after a press, so the page itself cannot trip the limit. An ordinary
  failure is not described as a tripped limit.

- **The setup checklist says since when it has been counting.** Its counters
  start with QSP, so right after a restart a working vocoder and a working
  transcoder both read "needs attention", which twice looked like a regression
  the same evening. The vocoder line now says it is reachable and counts since
  it opened; the audio line says since QSP started, and that a direction not
  yet heard from after a restart is expected, not a fault.

### Added

- **The level in each direction is set on the Zello page.** "Level toward
  Zello" and "Level toward the radios", in decibels from −20 to +20, default 0,
  which changes nothing. DMR audio measured about 13 dB quieter on Zello than
  Zello audio arrives. The gain is linear up to 80 % of full scale and limited
  smoothly above it, on a rational curve that approaches full scale without
  reaching it — so a boost never wraps a loud sample into a crack and never
  squares off a peak. The first curve tried was tanh, which a test caught
  flattening overdriven syllables to a run of full-scale samples: hard clipping
  under another name. Tests check the level reached, exact scaling below the
  knee, no wrap and no flat runs at +20 dB, and that the channel applies each
  gain in its own direction.

### Added

- **The vocoder dongle on the Zello page.** A panel shows whether
  `ambeserver.service` is running and since when, which USB-serial adapters are
  present, and each FTDI adapter's latency timer — flagged when it is above the
  1 ms that keeps audio to Zello from turning choppy. Start, Restart and Stop
  buttons act on that one unit through `systemctl`, confirmed before acting
  and recorded in the audit trail whatever the outcome, including an attempt
  systemd refuses. QSP stays unprivileged: `deploy/polkit/50-qsp-ambeserver.rules`
  grants the `qsp` user exactly those three verbs on exactly that unit, and
  without it the buttons say so. The unit name is fixed in code and never taken
  from a request. On an install with no systemd the panel says the service is
  managed outside QSP.

### Fixed

- **Credential, backup and peer-credential actions were never audited.** The
  console's handlers passed their audit actions as string literals —
  `secret.set`, `secret.removed`, `peer.credential.issued`,
  `peer.credential.revoked`, `config.exported`, `config.restored`,
  `config.full_export`, `config.full_restored` — none of them declared, so
  every one was refused by the audit trail with a warning in the log. Every
  credential stored or removed (the Zello key and password among them), every
  backup taken or restored, and every peer credential issued or revoked since
  those handlers were written left no audit record, though SECURITY.md said
  they did. It is the peering defect recorded in the audit package, a second
  time, in code the first fix's type change could not catch: an untyped string
  literal converts to an Action silently. All eight are declared, all nine call
  sites use the constants, and a test reads the server package's source and
  fails on a literal or a conversion passed to an audit helper.

## [0.1.246] — 2026-09-16

**The first release since 0.1.9, covering everything between.** In short:
linking over Homebrew, IPSC (Motorola repeaters), OpenBridge and peer QSP
servers, with talkgroup bridges, schedules and access control; P25 gateways as
a reflector; a console to run all of it, with configuration history, backups
and an encrypted credential store; and — new at the end — **Zello**, linked
through an AMBE vocoder dongle, carrying calls both ways on a live network.
Every entry below is from that span, newest first.

### Added

- **`deploy/systemd/ambeserver.service` and
  `deploy/udev/99-ambe-dongle-latency.rules`**, the two files production runs
  the vocoder dongle with. The unit keeps AMBEserver in the foreground under
  systemd, discards its per-packet dump, admits only local traffic and runs as
  a dynamic user; the dongle's path is set once with `systemctl edit`. The
  rule sets FTDI adapters' latency timer to 1 ms. `docs/ZELLO.md` says how to
  install both and why neither is optional.

### Documentation

- **Other operators' personal details are out of the working tree.** First
  names are replaced by callsigns, towns by their state, and members' home
  public addresses by reserved documentation addresses — in documents, test
  data and the two HBP captures that carried them in their packet headers,
  rewritten with checksums recalculated and payloads byte-identical. The
  handover records that history still holds the originals and must be
  rewritten before the repository is made public.

### Fixed

- **An AMBEserver restarted underneath QSP garbled every call until QSP was
  restarted.** The vocoder supervisor opened a channel once and never checked
  it again, and the rate was set only in that first handshake. On 2026-09-16
  an AMBEserver was stopped and started while QSP ran: the new one never
  received the DMR rate, and every call decoded at the chip's default rate
  into garbled audio, with no error anywhere. Two changes, each closing half
  of it. **Every call sets the rate again before its init**, in the
  handshake's order, so a chip that restarted between calls is corrected at
  the next call. **A failed exchange marks the client broken**: it is no
  longer handed to a call, and the supervisor closes it and reopens the
  channel with the whole handshake within two seconds. A test stops a fake
  AMBEserver mid-session, brings it back on the same address, and requires
  the reset and the DMR rate to reach it.

### Changed

- **Zello audio reaches Motorola repeaters whose owners agreed.** It was
  withheld from every IPSC repeater, because the only path to them offered a
  frame to all of them with no per-repeater check, so honouring the opt-in
  meant nobody got it — and a Motorola repeater whose owner had agreed never
  keyed up for a Zello reply. It now goes to each Motorola repeater the Zello
  page's permission covers: every connected one when "every repeater has
  agreed", or the listed IDs. An ID that is a Homebrew peer is reached through
  routing as before.

  **One transmission per repeater timeslot.** QSP keeps one encoder per
  Motorola repeater, so a transmission sent to one does not start while that
  repeater's slot is carrying another; a terminator frees the slot at once, a
  lost one after a second. Refused frames are logged once per repeater.

### Fixed

- **A link stopped for good when its far end blinked.** Both the outbound
  Homebrew link and the OpenBridge link returned from their read loop on any
  failed read. On 2026-09-16 the BCARA server stopped listening for a moment, a
  keepalive bounced as "connection refused", and the test server's link to
  BCARA ended silently — no retry, no state change — until the process was
  restarted. A failed read is now an outage: logged once, retried each second,
  and ended by the link's own timeout and login; only QSP closing the socket
  stops the loop. The Links page and health say "the far end is not answering;
  retrying" while that is true. A test closes the fake far end, keeps it away
  past several retries and brings it back on the same port; with the old
  `return` the link never logs in again.

- **"cannot send a frame upstream" was logged every 60 ms** of every
  transmission while a link was down, and buried the one line that said why it
  was down. It is logged once per link and reason; the failure count still
  counts every frame.

- **A far end that is gone logged a failed keepalive on every other tick.**
  To a port with nothing listening, UDP writes alternate between leaving and
  bouncing, so an outage now ends when the far end is heard from, not when a
  write succeeds.

### Documentation

- **Production's vocoder findings are recorded in the handover**: the FTDI
  latency timer at its 16 ms default made each decode take 26.8 ms against the
  20 ms real time allows, which is what made DMR audio on Zello choppy; set to
  1 ms it is 11.9 ms. AMBEserver now runs as a locked-down systemd unit
  admitting only local traffic. Neither is in the repository yet.

### Fixed

- **Nothing a Zello user said reached the radios.** On the first real
  connection every packet from the Zello app failed with "buffer too small":
  the Opus decoder was sized for one 60 ms frame, the packets QSP makes, and
  the app sends packets carrying more. A radio keyed up, played nothing and
  unkeyed. The decoder now takes the longest legal Opus packet, 120 ms. A test
  builds a legal two-frame packet and pushes it through the real bridge; with
  the old buffer QSP receives exactly what the radio did — a keyup and a
  release.

  **Concealment stays one frame.** For a lost packet the size handed to libopus
  is how much audio to invent, so growing the buffer alone turned every dropped
  packet into 120 ms of made-up sound; the existing concealment test caught it.

### Added

- **`qsp-zello` logs each incoming Zello stream's codec header** — sample rate,
  frames per packet, frame length — once per stream.

### Documentation

- **The first Zello connection is recorded**: the logon worked first time with
  `azp: dev`, real DMR audio decoded through the dongle and reached Zello, and
  the decoder defect above was the one thing standing in the other direction.

### Added

- **A Zello page in the console** (Administration → Zello), written for
  somebody who has just installed QSP. It lists what must be done outside QSP
  first, keeps a checklist read from the health report — serving logons,
  credentials stored, vocoder reachable, audio both ways — and walks the setup
  in order: the account, the vocoder, what Zello carries, the connector.

  **Credentials are stored write-only** through the existing credential API,
  which until now no page called: the page shows whether each is stored and
  when it changed, clears a box the moment its value is stored, and marks the
  password field so a browser does not fill in the console's own password. A
  private key that cannot sign is refused as it is entered, with the parser's
  reason.

  **The repeaters that hear Zello are written one endpoint each.** Routing
  withholds transcoded audio from an every-peer endpoint unless every peer has
  agreed, so a bridge written that way with a list would have carried nothing.

  **The channel moved into QSP** and travels with the logon; `qsp-zello.json`
  now holds only where to reach QSP, and the page generates it. `zello.enabled`
  switches the whole thing, and off keeps every value — a paused bridge may now
  name a paused transcoder, where before switching off meant deleting the
  bridge and the talkgroup with it.

  Driven in jsdom as a new user — an incomplete save refused step by step, a
  password stored and cleared, a save, a pause — and both saved configurations
  accepted by the real `qsp -check`.

- **`qsp-zello`, the Zello connector** (`cmd/qsp-zello`, behind the `zello`
  build tag). It carries audio between one Zello channel and a QSP transcoder
  over USRP, reconnects with backoff, and serves a loopback `/healthz` whose
  state names the action a failure needs. Zello refusing a logon is retried
  every five minutes rather than every few seconds, because bad credentials do
  not fix themselves and hammering a service that said no is how an account is
  suspended.

- **QSP hands the connector a logon, never a key** (ADR-0066). With
  `zello.logon_socket` and `zello.issuer` set, QSP serves a Unix socket, mode
  0600, answering only its own uid by the kernel's peer credentials. It reads
  `zello-private-key`, `zello-username` and `zello-password` from the
  credential store, signs a token, and hands out the token and the other two.
  The names are fixed in code, so the socket cannot be asked for anything else.
  A `zello-logon` health check says which credentials are missing without
  decrypting any.

  Option A — the connector opening the credential store itself — was
  recommended and withdrawn: the key file decrypts every credential, and the
  connector is the one process holding an internet connection and a C codec.

### Fixed

- **A Zello over ended with a ghost keyup.** The session delivers audio and the
  stop event on separate channels, and `select` chooses between ready channels
  at random; taking the stop first played the last packet as a new
  transmission — a 60 ms keyup and a two-second hang. Queued audio is drained
  before a stop is acted on. The test runs the case fifty times and fails on
  the first without the fix.

- **`qsp.service` forbade Unix sockets** (`RestrictAddressFamilies=AF_INET
  AF_INET6`), so QSP would have failed to start with `zello.logon_socket` set,
  on an error naming neither the sandbox nor the setting.

- **The crash-loop limit in `qsp.service` was never in effect.**
  `StartLimitIntervalSec` sat under `[Service]`, where `systemd-analyze verify`
  reports it unknown and systemd ignores it. It is under `[Unit]` now.

- **Nothing compiled the `zello` build tag.** CI and `check.sh` built every
  package but `internal/opus`, `internal/zellobridge` and the connector. Both
  now vet and race-test them; `check.sh` skips only when libopus headers are
  absent, and says so.

- **Audio from USRP becomes a DMR transmission.** A transcoder channel encodes
  each 20 ms frame through the chip and builds a whole transmission under the
  transcoder's `radio_id`: a voice LC header, superframes of six bursts with
  the sync pattern, EMB and embedded Link Control, and a terminator. It goes
  through `routing.Core.RouteFromTranscoder`, its first caller, so
  `permit_peers` decides which repeaters hear it. The talkgroup and timeslot
  are the transcoder's endpoint in its bridge.

  **Proved in the real binary** against a fake AMBEserver that answers with the
  chip's recorded frame: a logged-in hotspot received header, three voice
  bursts and a terminator from the gateway ID on one stream. That recorded
  frame needs no FEC correction, which is the first evidence that the chip's
  encoder output is already in DMR's layout.

  **What it gets right because each is audible:** the last partial burst is
  padded with encoded silence rather than dropped; a transmission whose USRP
  release never arrives still gets a terminator; a fresh stream ID per
  transmission; one chip carries one direction at a time, so a Zello keyup
  over a DMR call is refused and so is the reverse.

  **`encoded_needing_fec`** on the channel's health counts encoded frames that
  need any FEC correction. `dmrfec.Decode` reports failure only when both
  Golay blocks are beyond repair, so counting failures alone would have read
  zero whatever the chip produced — the test's own guard found that.

  **Transcoded audio is not offered to Motorola repeaters.** Every other
  ingress offers frames to every IPSC repeater with no per-repeater check,
  and ADR-0062 requires that an owner opt in first.

  **There is no colour code setting.** A colour code belongs to each
  receiving repeater; the production hotspots run different ones and hear
  each other through QSP, and Motorola repeaters are stamped per repeater by
  ADR-0042.

  Both transcoder health checks report healthy once audio has crossed in both
  directions, and until then name the direction that has not.

- **A bridge naming a transcoder now carries DMR audio out as USRP.**
  `internal/vocoderlink` takes each routed call, acquires the chip, pulls the
  three vocoder frames out of every voice burst, decodes each to 20 ms of 8 kHz
  PCM and sends USRP keyup, audio and release to the program on the far side.
  It runs a goroutine and a bounded queue per channel, because the listener
  that hands it frames reads every peer's socket and a chip answers one packet
  at a time.

  **What it gets right because each is an audible or operational defect:**
  late entry keys up without a header; a text message is never decoded and
  never keys the far side; a transmission whose terminator was lost is closed
  when the next one starts, or after the routing core's stream timeout; the
  release is sent before the chip is freed; shutdown unkeys a call in
  progress; and a chip at a rate that does not carry DMR's 72-bit frames is
  refused before a frame is sent rather than discovered as bad audio.

- **The USRP socket in `internal/audio`.** It exchanges datagrams with one
  configured peer and discards and counts everything else, because USRP has
  no authentication and the peer address is the only check there is. The
  listen address may be a wildcard, for the container install.

- **`dmr.transcoders[].usrp_listen` and `usrp_peer`**, required on an enabled
  transcoder, literal IPs only. A wildcard peer, a peer equal to the listen
  address and a peer equal to the AMBEserver address are refused, and the
  listen address joins `-check` and the collision rule.

  **Deploy the binary before any configuration naming them.** QSP refuses
  unknown fields, so an older binary — including the rollback — refuses the
  document.

  **Audio arriving from USRP is counted and discarded.** Encoding it back to
  DMR is the next patch, and both health checks stay degraded until then.

### Fixed

- **A transcoder target reached every ready peer.** The routing core's
  delivery loop had branches for links and peers and none for a transcoder,
  whose endpoint carries `AnyPeer` by construction — so a bridge from one
  repeater's talkgroup to a chip delivered that talkgroup to repeaters nobody
  had bridged, and echoed the call back to the repeater that sent it.
  `routing.Result.Transcoders` now carries these deliveries, contended per
  chip as ADR-0063 decided. Neither server configures a transcoder, so it was
  latent rather than live; a test fails on the old core naming the bystander
  peer.

- **An IPSC peer was logged as `radio_id` while every other subsystem calls a
  peer `peer_id`** — the mirror of the fault corrected in `internal/peers` on
  the same day. `Peer.RadioID` in that listener is a repeater's own identifier,
  and it went out under a key that everywhere else means the radio that keyed
  up. One concept, two names, depending on which listener answered.

  **The root cause was raw string keys.** `internal/logging` says subsystems
  must use the helper constructors, and this file wrote literals — which is
  exactly how a key drifts. It now goes through `logging.PeerID` and
  `logging.SourceRadio`.

  `radio_id` stays in `internal/callsigns` and the join endpoint, where it
  really is a radio being looked up.

  **Nothing gated it on either side.** The `internal/peers` fix passed every
  test in the tree before its own test was written, and so did this one. Both
  are covered now, and this one is driven through the real listener rather than
  asserted against the source.

### Documentation

- **The Go toolchain installs in seconds, not an hour.** `NEW-SESSION.md` and
  `PROJECT_MEMORY.md` §7 said no allowed domain carried a Go binary and
  prescribed a four-step source bootstrap. GitHub's `actions/go-versions`
  publishes release tarballs on a domain the container can reach, and one
  `curl` found it. The handover also stops restating the repository's version,
  which went stale in the commit that wrote it.

- **`HANDOVER.md` rewritten for a fresh session.** It had accumulated **three
  separate sections titled "The dongle, proven"** from successive layered
  edits, and still opened by naming versions neither server had run since
  before the deploy.

  The Zello state is now one statement — everything is built, nothing has
  spoken to Zello — with what is proved on hardware, what is proved without it,
  what is left to build, and what is needed from the operator each in one
  place. The deploy procedure is recorded as it is actually done, including the
  copy-aside step that was learned by not doing it, and the ETSI WAF trap
  beside the AMBE manual's.


### Documentation

- **Both servers are on 0.1.233, and the handover said 0.1.193.** Production
  and the test server were deployed on 2026-09-15 from 0.1.193 and 0.1.191 — a
  forty-version jump, taken because the gap itself had become the risk. Both
  applied migration 6 and created a credential store; all four peers returned
  within twenty seconds on production and the test server's upstream logged
  back in. No configuration file changed.

  A handover that names the wrong version on a running server is the kind of
  stale document the next session acts on, so it now records what is actually
  deployed — along with three things that deploy left behind: where the
  rollback binary is and how it was built, that the schema is at 6 where
  0.1.193 expects 5 **and what happens then is not known**, and where the
  credential key lives on each machine along with what losing it costs.

- **Corrected a remark that was wrong.** `-X main.version` in the Dockerfile
  was described in passing as vestigial. It is not: `main.version` is a
  deliberate override hook that `buildVersion()` prefers, falling back to the
  `internal/buildinfo` constant — which is why a build without the flag still
  reports the right number. The advice to drop it from the deploy process would
  have removed a release pipeline's only way to override the version.


### Changed

- **The drop advisory dissolves after ten seconds instead of staying until a
  restart**, at the operator's request — and **the amber IGNORED counter loses
  its colour in the same moment.**

  That second half is not decoration. The note exists because a permanently
  amber IGNORED "looked like a fault and was not" and had nothing to explain
  it; the note is the counter's explanation. **Dismissing the explanation while
  leaving the counter amber would restore exactly that problem** — an
  unexplained amber number, which is where this started. So recent trouble is
  amber with a reason beside it, older trouble is a quiet number, and the count
  itself is never hidden.

  It returns whenever something else is turned away, because a second event is
  news even if the first was read.

  **Reduced motion removes the animation and not the behaviour.** Somebody who
  asked for less movement still wants the note to go; they do not want it to
  slide, so it disappears at once. `animation: none` alone would have left it
  on screen for ever on exactly the machines that asked for less — and the
  removal uses a timer rather than `animationend`, because an animation that
  never runs never ends.

  The note is removed from the document rather than hidden, so a panel
  re-rendered while the fade is running does not find a stale note to animate
  again. It collapses its own height as it goes, because fading to transparent
  and keeping the space would leave the panel holding a gap for a line nobody
  can read.

### Fixed

- **A gate that matched one spelling of its own intent.** The drop summary's
  test required the literal `if (ignored > 0)` and broke the moment the
  condition gained a second term, while the property it protects was
  untouched. A gate that fails on a rewrite it should not care about is a gate
  somebody edits out. It now checks that the condition is *derived* from the
  counter, which is stronger than the string it replaced.

- **And a test window that found the wrong block.** The reduced-motion check
  indexed the stylesheet from the front and landed on the table's guard, where
  there is no note to remove — so it would have passed or failed for reasons
  nothing to do with the dissolve.


### Added

- **The logon token signer.** Zello's `auth_token` is a JWT signed RS256 with
  the private key from the developer portal, and `internal/zello` now makes
  one: header `{"typ":"JWT","alg":"RS256"}`, claims `iss`, `exp`, `azp`. All
  standard library — `crypto/rsa`, `crypto/x509`, `encoding/pem`.

  **QSP mints its own rather than storing one.** A portal token expires about a
  month out, and storing that is a credential that silently stops working on a
  date nothing records — the failure being a connector that has worked for
  weeks refusing to log on. The private key is the stored credential and the
  token is made per connection, so a reconnection after an outage is never
  blocked by an expiry that passed while the link was down.

  **The test verifies the signature rather than comparing a golden token.** A
  stored string would pass for any consistent mistake; a verification with the
  public key proves the thing Zello actually does, and the same signature is
  required not to verify against an unrelated key.

  **Every key in the tests is generated by the test.** No operator key material
  is in this repository, and a test needing one could not run on anybody else's
  machine.

  Refused at startup rather than at the first reconnection: no issuer, no key,
  a key that is not PEM, an elliptic key where RS256 needs RSA, the public half
  pasted by mistake, and anything under 2048 bits — with that last message
  saying it is more likely a test key than a choice.

  **And a PEM header of four dashes is named as such.** A copy that lost one is
  unreadable everywhere while looking entirely normal; the operator's own first
  paste had exactly this, so the error says so rather than reporting only that
  the key is unreadable.

  `azp` is `dev` in a developer token and **whether a production gateway needs
  something else is not documented.** Configurable, with `dev` as the default,
  because guessing would produce a logon refused for a reason that reads like
  bad credentials.


### Added

- **`internal/zellobridge`: the part that was missing.** Every piece of the
  Zello path was proved on its own — the rate conversion and packetisation, the
  codec against libopus, the wire protocol, the session — and **nothing put
  them in order.** This does, behind the `zello` build tag because it reaches
  the cgo codec.

  Toward Zello: three USRP frames of 8 kHz PCM resampled to 16 kHz, one 60 ms
  Opus packet, sent on a stream. Toward the radio: one packet decoded,
  resampled down, three 20 ms frames.

  **Six behaviours, each of which would be an audible defect.** The stream
  opens on the keyup rather than the first frame, since every packet is
  identified by stream ID and opening later would spend a frame's 20 ms on a
  round trip. The last partial block is flushed before the stream closes,
  because a transmission is rarely a multiple of three and dropping the
  remainder clips the last word of every call. The stream closes even when that
  tail cannot be sent, because one left open holds the channel until the server
  times it out. The radio is keyed before the first frame, since the far side
  opens a channel on the keyup. A new stream ID ends the previous transmission,
  detected from the packets rather than only from `on_stream_start` — a bridge
  that missed that event would feed one caller's audio into another's open
  transmission. And a stop naming another stream is ignored, because acting on
  it cuts a call in progress.

  A failed keyup leaves the bridge not transmitting, so frames are refused at
  the keyup rather than failing one at a time on a stream that does not exist.
  All six are covered by breaks that fail.

  **What is still unproved is Zello itself.** The assembly is tested against
  fakes and the codec against libopus; no part of this has spoken to the
  service.


### Fixed

- **Three minutes of PBKDF2 in every gate run, which I put there two patches
  ago.** `internal/config` took 30 seconds plain and **180 under the race
  detector**, because every full-backup test paid 600 000 iterations to check
  things that have nothing to do with key derivation — that a header round
  trips, that a tampered byte is refused, that two files share no salt.

  The count is a parameter internally now. The tests use a weak one and **the
  real constant is asserted exactly once**, in the test that requires the file
  to declare 600 000 — so the security property is still gated and the format
  tests are free. The count travels in the header and is read back from it, so
  a cheap backup still opens: this is a test cost, not a compatibility switch,
  and no caller outside the package can choose one.

  30 seconds became 3.6, and 180 became 40. On a chain that runs on every
  patch, that is the difference between a gate somebody runs and a gate
  somebody skips.

- **And a guard with no test, found by breaking it.** Making the count a
  parameter means zero can reach the key derivation, and a key derived in no
  iterations is a key derived from the passphrase alone. It was refused and
  nothing checked that it was.


### Added

- **The Zello session: the last piece of the connector.** Logon, waiting for
  the channel, opening a stream, sending audio, closing it. Tested against a
  server this package writes from the specification — so what is proved is that
  the session does what the specification says, **not that Zello does.** The
  first real connection is the test that matters and it needs an account.

  **Three rules the specification sets and this enforces.** A session does not
  come up until `on_channel_status` reports the channel online, because a
  stream started sooner is refused with `channel is not ready` and an operator
  reading that would go looking at their channel rather than at timing. A
  stream is closed before the socket, because one left open holds the channel
  against everybody else until the server times it out. And bad credentials are
  reported as fatal rather than retried, because retrying `not authorized`
  forever hammers the service with a password that will never work.

  One stream at a time, since the API identifies packets only by stream ID and
  two open streams would leave two identifiers and one caller. Audio is dropped
  rather than blocking the reader when a consumer falls behind — blocking there
  stops pings being answered, which drops the connection thirty seconds later
  for a reason that looks nothing like a slow consumer. And an unreadable
  binary message is skipped: the specification has an image type, and a session
  that died on somebody sending a photograph would be a session that died on a
  photograph.

### Fixed

- **`Close` could block forever, and the test hung rather than failed.** The
  courtesy close frame had no write deadline, so a peer that had stopped
  reading left the write with nowhere to go. **A shutdown path that blocks
  forever is a daemon that will not stop** — worse than a close frame nobody
  receives. Bounded at two seconds now, with the failure ignored because the
  socket is being torn down either way.

- **A guard with no test.** Removing the check that refuses a second stream
  while one is open passed the entire suite — nothing opened two. It is tested
  now, including that closing one lets another begin, so the guard is a guard
  rather than a one-stream-per-session limit.

- **Two test problems worth naming, because both wasted a cycle.** The fake
  server used `net.Pipe`, which is unbuffered, so every session's closing frame
  waited out its deadline and added two seconds per test — sixteen across the
  file. It uses a loopback socket now, which has kernel buffers like the
  connection this code will really run over. And two tests replied to a command
  without waiting for the goroutine that sent it, so the cleanup closed the
  socket underneath and the reported failure was "use of closed network
  connection" rather than whatever was actually wrong.


### Added

- **A WebSocket client, RFC 6455, hand-written on the standard library.** The
  Zello session needs one and **this project cannot add a dependency**:
  `go.mod` and `go.sum` are never committed, so a library would be a build that
  works on one machine. The protocol needed is small — a handshake, masked
  client frames, and answering pings — and writing it is less risk than a build
  nobody else can reproduce.

  **Every expectation in the tests is built from the specification, not from
  this client's encoder.** Server frames are assembled by hand from §5.2's
  field layout, and the handshake is checked against RFC 6455 §1.3's own worked
  example: the key `dGhlIHNhbXBsZSBub25jZQ==` must produce the accept
  `s3pPLMBiTxaQ9kYGzzhZRbK+xOo=`. A test that framed its expectations by
  calling the code under test would pass for any consistent mistake.

  **The two things that break a WebSocket client in the field** are both
  handled and both tested. Client frames are always masked with a fresh key,
  because §5.1 has a server close the connection on an unmasked one — a client
  that forgets is not mostly working, it is dropped at the first frame and
  looks like a network fault. And pings are answered from inside `ReadMessage`,
  carrying the ping's own payload as §5.5.3 requires, because Zello terminates
  a connection whose pong is later than 30 seconds and a caller that had to
  remember would eventually forget.

  Refused rather than guessed at: a masked server frame, a reserved bit meaning
  an extension nobody negotiated, an announced frame larger than the limit —
  checked **before allocating**, since the length field is 63 bits wide — and a
  plain `ws://` URL, which would send the password in the clear on a
  misconfiguration.

### Fixed

- **The client sent two close frames, and the test hung rather than failed.**
  On receiving a close, `ReadMessage` echoed one and then called `Close`, which
  sent another. RFC 6455 §5.5.1 permits one per direction, and against a peer
  that has stopped reading the second write blocks forever — which is how it
  was found: a timeout, not an assertion.

  A close frame now goes out at most once per connection, and the test drains
  exactly one echo and requires nothing to follow it.

  Worth recording how the break suite reported the two worst faults: removing
  the frame-length limit fails by **exhausting memory**, and sending two close
  frames fails by **deadlocking**. Neither is a clean test failure — they are
  the production symptoms those checks exist to prevent, reproduced on a bench
  where they cost nothing.

- **Two tests that read a frame with one `Read`.** `net.Pipe` delivers one
  `Write` per `Read` and this client writes a header and a payload separately,
  so a single read returned only the header and the test reported a short
  frame. They read both parts now.


### Added

- **The encrypted full backup wired to endpoints.**
  `POST /api/admin/full-backup` writes one and `POST /api/admin/full-restore`
  reads one, beside the shareable export's existing pair. ADR-0065.

  POSTs rather than GETs: each call produces a file carrying every secret on
  the server, which is not a safe repeatable read, and the passphrase travels
  in the body rather than a query string that every proxy logs.

  **A credential that cannot be decrypted fails the whole backup** rather than
  being omitted — a file silently missing one produces a restore where three
  links work and one does not, for a reason nothing in the file records, and
  the operator cannot know it was incomplete when they made it.

  **Credentials are written before the configuration.** If the configuration
  landed first and a credential write then failed, the server would be running
  a configuration whose links have no passwords: silent, and looking correct.
  The other order leaves credentials for links that do not exist yet, which is
  inert. There is a test that fails a credential write and requires the
  configuration to be untouched.

### Fixed

- **The restore skipped the confirmation, and the test could not see it.** The
  handler was modelled on the shareable restore and left out its confirmation
  step and its identity warning — which ADR-0065 explicitly requires it to
  carry, because a backup holds a server identifier and two servers claiming
  one identity is a failure neither reports.

  Worse, **breaking the confirmation passed**: the only test of that path
  stopped at the no-store check and never reached it. So the check that stops a
  restore replacing every setting on a server unasked was untested.

  The fix was a design change the package already uses everywhere else — the
  credential store is now a `CredentialStore` interface, like `ConfigManager`
  and `Auth`, so a handler that replaces a whole configuration can be tested
  without a database. Three breaks now fail: skipping the confirmation,
  dropping the identity warning, and saving the configuration before the
  credentials.

### Documentation

- **`SECURITY.md` covers the full-backup endpoints**, including the thing that
  matters most about having two: mailing the wrong one publishes every password
  on the server, so the extensions differ and an import of one through the
  other's endpoint says which it found.


### Added

- **Credential endpoints, so a secret can be entered in the console without
  going into the configuration document.** `GET /api/secrets` lists,
  `PUT /api/secrets/{name}` stores, `DELETE` removes. ADR-0065 settles that all
  configuration is entered in the console **including secrets**, and that a
  secret still lives outside the configuration — not in tension, because the
  first is about where an operator types and the second about where the value
  is kept.

  **Less was missing than expected.** `POST /api/config` already validates,
  records a version, writes and applies a whole configuration, so
  `dmr.transcoders` was reachable from the console all along. The genuine gap
  was narrow: there was no way to enter a credential, because a password in
  configuration would appear in every snapshot, every diff and every version
  the console shows, in plain text, with an author's name on it.

  **There is no endpoint that returns a credential**, and the test asserts that
  from the route table rather than from a reading of the handlers — so adding
  one has to break a test. The listing type has no field for a value either,
  which is the guarantee rather than a convention: a handler cannot be changed
  to include one without changing the type. Nothing decrypts, so a listing
  cannot leak a value even if the page rendering it is wrong.

  The name travels in the path and the value in the body, because a query
  string is logged by every proxy in the way and kept in a browser's history.
  An instance with no database **says so** rather than accepting a credential
  and discarding it — which would leave an operator believing a link was
  configured. And the audit trail records the name and never the value, since a
  trail outlives every session and is exported.

### Fixed

- **A test that confused a field name for a value.** It searched the marshalled
  credential record for "password" and failed on the perfectly correct record
  for a secret *named* `dmr.password` — the value had never been there. It
  checks the object's field names now, and requires the set to be exactly the
  three a listing may carry.

### Documentation

- **`SECURITY.md` covers the new endpoints**, which the documentation gate
  required before the tests would pass — the accuracy check caught the half
  that would otherwise have been forgotten.


### Added

- **The encrypted full backup, ADR-0065's second format.** Configuration and
  the secrets, AES-256-GCM with the key derived from a passphrase by
  PBKDF2-HMAC-SHA256 at OWASP's recommended 600 000 iterations — a number with
  a source rather than one that felt large. Per-file salt, so the same server
  backed up twice under one passphrase yields two unrelated files.

  **Argon2id would be better and is not in the standard library.** It is
  memory-hard and resists a GPU attack far better than PBKDF2 for the same
  elapsed time; it lives in `golang.org/x/crypto`, and this project's
  dependency rule is the standard library. So the honest position is PBKDF2
  with a high count, and a note in the code saying what would be preferable if
  that rule changes.

  **The cleartext header is authenticated**, which is what stops an attacker
  rewriting the iteration count down to 1 and handing the file back for a
  cheaper attack. There is a test for exactly that rewrite.

  **A wrong passphrase and an altered file fail identically** under GCM, and
  the error says so rather than claiming to know which — a guess presented as
  a diagnosis is worse than an honest "it could be either".

  The two formats must not be confusable, because **mailing the wrong one
  publishes every password on the server**: different magic, and an import of
  the shareable export says it found a different format rather than only
  complaining. A newer format is refused entirely, for ADR-0054's reason.

### Fixed

- **A full backup would have told an operator that credentials it carries are
  missing.** `NewBackup` fills `Missing` with every secret the *shareable*
  export cannot hold — the right answer for that file, embedded in one that
  does hold them. An import would have said "the peer password was not
  restored" over a file containing it, sending somebody to re-enter a
  credential that already worked.

  Narrowing the list was the obvious fix and is wrong: the shareable export
  identifies a secret by the path it lived at and the store keys them by the
  name configuration uses, so correlating them means guessing — and **a list
  that is wrong about a credential is worse than no list.** It is cleared, and
  `SecretNames` is the positive statement that replaces it: what came back,
  which a restore can say truthfully. A secret the store never held surfaces
  where it already does, in configuration validation on the restored server.


### Added

- **`internal/secrets`: where a console-entered credential lives.** ADR-0012
  keeps secrets out of the configuration document and ADR-0065 keeps that rule
  while moving where an operator types one — the console, not a text editor. So
  a credential needs somewhere that is not `configuration_versions`, which
  stores the full JSON for every save: a secret written there would appear in
  every snapshot, every diff and every version the console shows, in plain
  text, with an author's name on it.

  Stored AES-256-GCM under a key in a separate file, created on first use so
  there is no setup step to forget. **What that buys, stated with its limit:**
  a copy of the database without the key file yields nothing — and a SQLite
  file gets handed around in ways a configuration file does not, sent for
  diagnosis or caught in a storage snapshot. It does **not** protect a
  compromised host, because anyone who can read the database can usually read
  the key beside it. Defence in depth against copies, not a claim about an
  attacker with a shell.

  **Losing the key loses every secret**, exactly as ADR-0065 says losing a
  backup passphrase loses a backup, and recovery is rotation rather than
  decryption. A key file readable by another account is refused rather than
  used, because that makes the encryption pointless while leaving everything
  looking encrypted; a truncated one is refused with the consequence stated
  rather than padded.

  **The secret's name is the additional authenticated data**, so a row cannot
  be moved between names: copying the Zello credential into the peer-password
  row fails to decrypt rather than quietly offering the wrong secret to a link.
  A second write replaces rather than accumulating, because a table of every
  password a server has ever held is a liability. A listing names secrets and
  their dates and **never decrypts**, so it cannot leak a value even if the
  page rendering it is wrong.

### Fixed

- **Two holes in the tests for the riskiest code in this patch, both found by
  breaking it.**

  The first test of the name binding built **its own cipher** and checked that
  GCM authenticates its additional data — which is true of GCM and says nothing
  about whether this package passes the name in. Removing the name from both
  `Seal` and `Open` passed everything: the two sides agreed on nothing, every
  round trip succeeded, and the binding was gone.

  And **nothing caught a fixed nonce**. Deleting the random read left twelve
  zero bytes for every secret, and every test still passed because round trips
  work fine. Under GCM that is not a weakness but a break: two plaintexts under
  one nonce leak their exclusive-or and permit forgery.

  The encryption is now a pair of functions the tests drive directly rather
  than a path they reconstruct, so both breaks fail — along with a nonce from a
  counter, which repeats whenever the counter restarts on a restored database
  or a second process.

### Notes

- **The SQL half of `internal/secrets` is not verified in the development
  container**, which has no SQLite driver — the same reason seven `cmd/qsp`
  tests cannot run there. Those tests skip rather than fail, and run on a
  machine with a driver. The cryptography needs no driver and is exercised in
  full.


### Documentation

- **ADR-0065: a full backup, encrypted, alongside the shareable export** —
  reopening ADR-0054 explicitly rather than quietly widening it, because that
  record was accepted with reasoning and a reversal without a record is one
  somebody reinstates later from the argument still written down.

  **The operator's argument answers the strongest objection there.** ADR-0054
  rejected an encrypted export because every copy of the file becomes a
  credential; the reply is that credential rotation is the standard response to
  exposure, is available for every secret QSP holds, and is cheaper than
  reconstructing a server from memory. The record weighed the exposure and did
  not weigh the rotation.

  **Two of its points survive and shape the decision.** The passphrase problem
  is real: an encrypted backup is exactly as recoverable as its key, and a full
  backup nobody can decrypt is worse than a partial one because of what the
  operator believes about it — so QSP states, when it creates the file and not
  in a manual, that the passphrase is theirs to keep and that losing it makes
  the file useless. And the shareable export **cannot be replaced**, because
  being safe to email to somebody helping with a broken server is the reason it
  exists. So this is a second kind, with different words on the button, not a
  widened one.

  **One objection turned out weaker than expected.** Restoring a peer password
  onto a clone of a dead machine affects the far end rather than only the
  operator — but ADR-0054 already requires an import to confirm it is a
  replacement and that the original is not running, because two servers holding
  one identifier is a collision class this project has met repeatedly. That
  confirmation covers the credentials too.

  **And all configuration is entered in the console, including secrets**, per
  the operator's preference and ADR-0055. That is a change of entry point, not
  of storage: a secret typed into a page still lives outside the versioned
  document, because `configuration_versions` holds the full JSON for every save
  and a secret written there would appear in every snapshot, diff and console
  view in plain text with an author's name on it.

  ADR-0054 now carries a note saying what was reopened and what stands.


### Added

- **`internal/zello`: the Channels API wire protocol**, from the Zello Channel
  API specification v1.0 rather than from recollection. Commands, responses,
  events and binary audio packets — pure Go, no network and no cgo, so every
  line is testable without an account. The WebSocket session is a separate
  thing and is not built.

  **Three values would have been wrong from memory**, and each is asserted
  directly: `packet_id` is filled with zeroes when streaming to the server
  (a counter is the plausible wrong answer and would have appeared to work),
  `channels` on logon is an array rather than a name, and `frames_per_packet`
  is 1 or 2 only.

  **The codec header's sample rate is little-endian** while every other
  multi-byte field is network byte order. Getting that backwards declares
  32 kHz where 16 was meant, so the tests assert the raw bytes `80 3e 01 3c`
  against Zello's own published `gD4BPA==` — the best available check, because
  they published the answer.

  **Errors are classified rather than matched at call sites.** Credentials are
  not retryable and most other conditions are: retrying `not authorized`
  forever hammers the service with a password that will never work, and giving
  up on `server closed connection` stays down after a blip the specification
  says to reconnect from. `Fatal` is the narrower set a health check can report
  as a configuration that cannot work.

  **And two things recorded for whoever writes the session**: the protocol is
  TLS-only, and the server pings every 30 seconds and terminates the connection
  if a Pong is later than 30 — a library that does not answer automatically
  gives a link dropping every half minute, which looks like a network fault.

  An incoming stream declares its own codec header, which need not be QSP's, so
  it is decoded rather than assumed: 16 kHz assumed against 8 received plays
  somebody's audio at half speed and sounds like a radio fault.


### Added

- **`internal/opus`: libopus, behind a `zello` build tag.** The tag is
  load-bearing rather than tidy — a cgo package in the tree without one breaks
  `CGO_ENABLED=0 go build ./...`, and with it `gofmt`, `go vet`, `staticcheck`
  and `go test ./...` for the whole repository. A server running plain DMR would
  stop compiling because of a connector it does not run. The default build is
  checked to not see it.

  **Measured the same way the pure-Go encoder was condemned.** ADR-0062's
  revisit rejected a candidate because libopus decoded its output at peak 32761
  against an input of 6149; this package is held to that test rather than
  trusted for being written in C. Speech-shaped audio round-trips at 0.5 to 2.0
  of its level, the stream lands near the requested bitrate, and the last frame
  must not be pinned at full scale.

  **A lost packet is concealed, not failed.** Passing nil returns a concealed
  frame, because on a voice channel 60 ms of concealment is far less noticeable
  than a hole — and a hole is what a caller gets if it treats a loss as an
  error and sends nothing.

  **The bitrate is read back.** A control returning `OPUS_OK` has been accepted,
  not necessarily applied as asked: libopus clamps to what the mode can carry,
  and a silently clamped rate is a stream costing more or sounding worse than
  the configuration says. Left unset entirely, the encoder in the earlier
  investigation chose 69 kbit/s for 8 kHz mono.

### Fixed

- **A claim this package made and could not support.** The comment said the
  VoIP application hint is what selects SILK over CELT, and a test was written
  specifically to check it — **changing the hint to audio passed both.**

  The real reason is better: RFC 6716 §2 gives CELT frame sizes of 2.5 to 20 ms
  and SILK 10 to 60 ms, so **a 60 ms frame can only be SILK** and the hint
  cannot override arithmetic. Zello's fixed packet length forces the speech
  model whatever anybody asks for. The test now drives both hints and requires
  them to agree, and fails if the frame size is changed to one where CELT is
  possible.

  It also sharpens ADR-0062's rejection of the CELT-only pure-Go encoders: one
  cannot produce a 60 ms frame at all, so it could never serve Zello whatever
  its quality. That is a stronger argument than the quality measurement it was
  rejected on.


### Added

- **The rate conversion and the repacketiser for the Zello boundary**, both in
  `internal/audio` and both pure Go with no cgo anywhere in them. These are the
  parts of the path a bench can judge, so they are built and measured before
  anything that needs an account.

  **Zello's codec is fixed at 16 kHz mono with 60 ms frames**, which the tests
  verify by decoding `gD4BPA==` from ADR-0062 rather than trusting the prose:
  four bytes giving 16000 little-endian, one frame per packet, and 0x3c = 60 ms.
  DMR is 8 kHz and 20 ms, so **three radio frames make one Zello packet** and
  nothing crosses unchanged.

  **The conversion filters, and the tests measure where the energy went rather
  than what the level is.** Halving a rate by dropping samples folds everything
  above 4 kHz into the voice band — a 6 kHz tone arrives at 2 kHz, in the
  middle of speech, and nothing downstream can separate it from signal again. A
  level check cannot see that, because folding preserves the level exactly. So
  the tests use a Goertzel measurement and assert frequencies: the voice band
  survives within a quarter of its level, the interpolation image at 7 kHz
  stays under 5% of the wanted tone, and a 6 kHz tone does not appear at 2 kHz.

  **Filter state is kept between frames**, and the test proves a run of five
  frames gives the same samples as one call of five frames' worth. A filter
  restarted each frame produces a transient fifty times a second, which is
  heard as a buzz at the frame rate rather than as distortion.

  **The last partial block is padded and sent, not dropped.** A transmission is
  rarely a multiple of three frames, and dropping the remainder clips the last
  word of every single call — audible on every transmission and hard to
  attribute to a buffer. Mid-transmission, a remainder is carried forward
  instead, because padding there inserts silence into the middle of somebody's
  sentence.

  **And the 60 ms of latency is asserted rather than discovered.** Two frames
  are held while the third arrives. It is unavoidable at a fixed packet size
  and it dominates the path — the filter's own delay is under two milliseconds
  — so there is a test whose job is to record it as a known cost.

### Fixed

- **A test case that could not fail, caught by breaking the code under it.**
  The mid-transmission padding rule was checked with two thirds of a packet —
  640 samples, which downsample to exactly two frames — so there was no
  remainder, and an unpacker that padded mid-transmission passed. It now uses
  500 samples, which leave 90 over, and asserts the pending count exactly.

  Seventeen.


### Documentation

- **ADR-0062's Opus premise expired within a day, and the decision survived
  the test.** The record justified keeping Opus outside QSP on the grounds that
  every Go binding is cgo, and invited a revisit "if a pure-Go Opus encoder
  good enough for voice appears". Several pure-Go implementations now exist, so
  the revisit was carried out by running them.

  **The decoder is real**: `selawe/go-opus-codec` has no dependencies, builds
  with `CGO_ENABLED=0`, passes all twelve RFC 8251 vectors, and decoded a
  libopus file at peak 6417 and mean 2217 against an original of 6005 and 2237.

  **The encoder is not.** Driven at 8 kHz mono VoIP it produced packets its own
  decoder rendered as −32768 on every sample; repeated at 48 kHz through its
  own tool and handed to **libopus**, an input of peak 6149 and mean 2240 came
  back as peak 32761 and mean 23132. The reference implementation decodes those
  packets as full-scale noise, so it is neither an API misuse nor a
  sample-rate problem. The other candidates are decoder-only or CELT-only,
  which is the music mode rather than the speech one.

  **So Opus stays outside for a better reason than the one written down**: not
  that no pure-Go binding exists, but that no pure-Go encoder yet produces
  packets a standard decoder can use — and the Zello direction needs encoding.
  The decoder half could be pure Go today, and splitting one codec across two
  processes to save cgo in one direction is worse than keeping it whole.

  A decision resting on an expired reason is one somebody reopens wrongly. This
  one now rests on a measurement, and the measurement is four commands anybody
  can repeat.


### Added

- **`internal/audio`: QSP speaks USRP.** The boundary ADR-0062 leaves open —
  8 kHz 16-bit PCM and push-to-talk over UDP, in both directions — as
  AllStarLink's `chan_usrp` protocol rather than an interface of QSP's own.

  **Because the operator already runs Zello on analog sites**, and whatever
  carries that sits on the far side of plain PCM. An interface something
  already speaks may mean no new program has to be written at all; declining to
  invent a private one where a well-understood one exists is the same instinct
  that made ADR-0061 choose a socket over a serial device.

  Asserted against DVSwitch's USRP_Audio reference, which builds a datagram as
  `"USRP"` and seven big-endian 32-bit fields and reads audio from offset 32.
  **The two byte orders in one datagram are the thing that will trip
  somebody**: the header is big-endian and the PCM is little-endian, and there
  is a test whose only job is to make that deliberate rather than discovered.

  Voice only, and the omissions are deliberate rather than pending. USRP
  carries metadata, text and DTMF types, and none is implemented because the
  only citation this package has is the header layout and the voice type — a
  type number guessed from a name would be a packet somebody's software
  silently discards.

### Documentation

- **PROJECT_MEMORY §8's rejection of USRP is superseded, and its lesson is why.**
  The entry records a recommendation to speak USRP being rejected on 2026-09-09
  under "a recommendation that requires what it just ruled out is wrong": QSP
  was to contain no vocoder and touch no audio, so PCM could not exist anywhere
  in it.

  The prescribed check — read the recommendation against the constraint it was
  written under — is what reached the opposite answer this time. The constraint
  moved: ADR-0061 and ADR-0062 put the decoding on a chip QSP does not own,
  reached over a socket, and §8r records real audio coming back through it.
  **QSP still contains no vocoder**; it holds PCM a chip produced. The old
  constraint was "no PCM" and USRP needs PCM; the new one is "no vocoder" and
  USRP needs only PCM.

  A rejected recommendation is worth re-reading when a constraint moves, rather
  than staying rejected because it once was.


### Fixed

- **A radio ID logged as `peer_id`, found by an operator reading two lines
  about one transmission.** The journal said, for a single stream:

      call started           subsystem=network peer_id=3132910 stream_id=1317457390
      relaying transmission  subsystem=network peer_id=3132913 to=3127045/TG2/TS2

  **Both were labelled `peer_id` and neither was wrong about its value.** The
  first is the radio that keyed up; the second is the peer the frame arrived
  from. On this network those numbers are four apart, which is the worst case
  for noticing.

  `logging.PeerID`'s own documentation invited it — "a DMR/P25 radio or peer
  ID" — so one label carried two identifiers. It was used correctly at fifteen
  sites and incorrectly at six, and **every test passed**, because nothing
  asserted which identifier a line was about.

  `logging.SourceRadio` now names the radio that keyed up, under the key
  `source` that `internal/ipsclink` already uses rather than a fourth name for
  the same thing. A log field's name is a claim, the same way a counter's is.

  **Still inconsistent, and named rather than changed in passing:**
  `internal/ipsclink` calls the *peer* `radio_id`, so an IPSC peer and a
  Homebrew peer are logged under different keys. Changing that alters a field
  the operator greps, so it is a separate decision.


### Added

- **A MOTOTRBO's own Talker Alias**, `testdata/hbp/hbp-talker-alias.pcap`, and
  0370 stops being a reading of tables. The radio sent `"K9MLS R7"` in UTF-8 as
  two PDUs, and `TalkerAliasPDUs` builds both **byte for byte**: the FLCOs, the
  format code, the five-bit length, the field widths and the block numbering
  all confirmed by hardware.

  **The reserved bit is the value that mattered.** Table 7.4's note reserves
  the most significant bit of the 49-bit data field for the 8-bit formats and
  starts the first character at octet 3. No worked example prints it, so it was
  written on the strength of a footnote with nothing but this project's own
  decoder agreeing. The radio sets it to zero and starts `K` at octet 3.

  The radio also chose UTF-8, which is the format we build — so refusing
  UTF-16BE costs nothing against this hardware, and it stays refused because
  §5.4.3's boundaries for it do not reconstruct.

- **Two findings only real traffic could give.** The capture holds 23 embedded
  LC groups in 140 bursts, of which **one is an alias header and one an alias
  block** — so a radio sends the alias rarely and interleaves it among voice
  LC groups. **Reassembly must collect by FLCO across a whole transmission,
  never by adjacency**, which is a defect that cannot appear against
  self-generated fixtures where the PDUs are built in a row. The first attempt
  at decoding this capture found nothing for exactly that reason.

### Documentation

- **IPSC cannot carry a Talker Alias, and the reason is structural.** Three
  captures of the same radio through the XPR8300 held none: an IPSC voice
  packet carries the Link Control spelled out as fields rather than the
  embedded signalling it travelled in, which is the same reason IPSC omits the
  EMB. The repeater terminates the air interface and re-originates it, so the
  colour code goes and so does anything else in the embedded LC.

  **So QSP can generate an alias toward Homebrew peers and can never receive
  one from Motorola.** That is what ADR-0064 needs for a Zello user, but it
  makes an alias a one-way street across the IPSC boundary.

- **A false positive worth recording.** Searching the IPSC captures for a byte
  whose low six bits were 4 to 7 gave four hits in perfect equal counts —
  exactly the shape of a header and three blocks. They were frame sequence
  numbers, each followed by that counter times 480. A pattern matching in equal
  counts is not evidence of structure.


### Added

- **A capture that settled two open questions at once**,
  `testdata/hbp/hbp-emb-colourcode-4.pcap` — seven transmissions from two
  peers at two different colour codes, taken on the production server.

  **The EMB's colour-code axis is now observed rather than predicted.** The
  generator was recovered by searching all 256 degree-eight candidates under a
  fifteen-bit-plus-parity model, with exactly one surviving every captured EMB
  — but every capture held colour code 11, so nothing had ever moved those four
  bits. Repeater 3132913 transmits at **colour code 4**, and `EMBFor`
  reproduced all four of its EMBs — `411e`, `436d`, `45fb`, `4788` — on the
  first attempt. Four unseen values predicted correctly.

  **And annex B is a recording rather than a reading.** 0371 built the embedded
  Link Control carriage from TS 102 361-1 and said plainly that nothing had
  compared it against a radio. The capture holds 68 complete groups from both
  peers, and every one decodes with its checksum verifying. Both directions
  match byte for byte: `LinkControlFor(2, 3132910, false)` gives the same nine
  octets the radio built, `EncodeEmbeddedLC` gives the same four fragments it
  transmitted, and decoding its fragments gives the nine octets back. FLCO
  `0x00`, talkgroup 2, source 3132910 — which is what the DMRD headers in the
  same file say, so the two layers agree about who was talking.

  **Reading EMBs off a capture needs burst A skipped.** Two values in the file
  are not EMBs: `75f7` is burst A's sync pattern and appears exactly one burst
  in six, and `df5d` is the voice LC header and terminator, twice per
  transmission. The first pass reported three colour codes per transmission
  because of it, and the sixth-of-all-bursts arithmetic is what gave it away. A
  fixture recording one of those as an observation would have poisoned the
  generator this capture confirms.

### Fixed

- **`EMB-CAPTURE-REQUEST.md` claimed `EMBFor` served only colour code 11 and
  refused the rest.** It never did — it serves all sixteen from the recovered
  generator and refuses only values above 15. The refusal described in that
  document was considered and not taken, because a bridge serving one colour
  code would be useless. The document now says what the code does.


### Fixed

- **One peak for a whole run hid where the audio was.** A 150-frame run of the
  capture reported peak 32 and looked like a failure, while the full 828-frame
  run of the same file reported 7191. Both were correct: the operator had keyed
  up and not started speaking, and the first three seconds are room noise.

  **With DTX disabled a quiet room is not silence frames.** The encoder sends a
  different frame every 20 ms describing the hiss — 143 of the first 150 frames
  were distinct and valid, and only 7 were the silence frame, which is exactly
  the 7 the decoder reported as comfort noise. Nothing was wrong anywhere; the
  summary was just averaging a transmission into a single number.

  `-capture` now prints a peak per second, so speech starting is visible rather
  than averaged away.


### Added

- **The embedded Link Control carriage, so a Talker Alias can reach the
  air.** `EncodeEmbeddedLC` turns a nine-octet Link Control into the four
  32-bit fragments that ride the middle of bursts B to E of a voice
  superframe, and `EmbeddedLCMiddles` goes straight to the four values
  `AssembleBurst` wants with the EMB and LCSS filled in.

  From TS 102 361-1 V1.4.5 annex B — a different part of the standard from the
  alias itself, which is part 2: the alias says what the bits mean and this
  says how they survive the air. An eight-by-sixteen matrix carrying 77
  information bits under Hamming (16,11,4) row codes and even column parity,
  interleaved by columns. The checksum is the sum of the nine octets modulo 31,
  so it never reaches 31 — worth knowing rather than discovering from a decoder
  that rejects one frame in thirty-one.

  **Figure B.3 prints its own answer for the interleave, and that is the check
  that matters.** It lists burst 1 as beginning LC(71), LC(60), LC(49), LC(39),
  LC(29), LC(19), LC(9), PC(15) and ending LC(16), LC(6), PC(12), and the
  column reading reproduces every position.

  **No error correction, deliberately.** The parity could locate and fix a
  single bit, but QSP reads these from its own output and from captures rather
  than off the air, and a corrector nothing exercises is one nobody can trust.
  What is guaranteed instead: a corrupted fragment never yields a *different*
  Link Control — the original, or a refusal, and nothing between.

### Fixed

- **The Hamming parity was computed over ten columns where the standard gives
  eleven, and every other test passed.** The checksum bit sits in column 10 of
  rows 3 to 7, inside the code's reach per figure B.3 — but this package does
  not correct errors, so a decode reads the checksum straight out of that
  column and never consults the parity. The round trip was blind to it, and a
  receiver that *does* correct would have computed a different syndrome on
  every frame. Found by breaking it; the matrix is now verified the way a
  receiver would verify it, row by row.

- **A test that called correct behaviour a defect.** It required every
  single-bit flip of a fragment to be refused, and four of the thirty-two bits
  in each burst are column parity, carrying no Link Control at all — flipping
  one leaves the LC unchanged and the checksum correct. Nothing was corrected
  and nothing was wrong. The property is now stated as what it should always
  have been: never return a Link Control that differs from the one encoded.

  The bit accounting in it was wrong twice, which is itself the structural
  check: 77 information bits and 51 parity — five Hamming bits on each of seven
  rows plus sixteen column bits — adding to the 128 of an eight-by-sixteen
  matrix. The first version expected 16, having counted the columns and
  forgotten the rows.


### Added

- **Talker Alias PDUs, built from the standard rather than from
  recollection.** `TalkerAliasPDUs` in `internal/dmrfec` produces the Link Control
  PDUs for an alias: one header and up to three blocks, nine bytes each. From
  ETSI TS 102 361-2 V2.3.1 — §5.4.3 the service, tables 7.4 and 7.5 the
  layouts, 7.25 and 7.26 the format and length elements, 5.4 the four FLCOs.
  The field widths close on 72 bits, which is the first check that the tables
  were read right, and the character boundaries derive to §5.4.3's own
  numbers — 7, 15, 23, 31 and 6, 13, 20, 27 — by a second route.

  **Nothing carries them yet, and that is said rather than hidden.** The
  embedded Link Control spreading a 9-byte LC across four bursts of a voice
  superframe is a BPTC(16,7) with a five-bit checksum, specified in
  TS 102 361-1, which is not in the tree. Half a feature that says so beats
  half a feature that looks finished.

  **Two contradictions in the standard, both refused rather than guessed.**
  UTF-16BE, because §5.4.3's boundaries for it run 3, 6, 10, 13 where a 56-bit
  block holds three and a half characters and the other formats increment
  evenly. And non-ASCII in an 8-bit format, because §7.2.19's prose calls the
  length bytes while its own table 7.26 calls it characters — the same class
  of self-contradiction the AMBE manual had in four places.

  **It has never been compared against a radio.** A capture of a MOTOTRBO with
  Inband Caller Alias enabled is what turns a careful reading into a
  recording, and that test comes before anything transmits one.

### Fixed

- **A line of dead arithmetic, found by breaking it.** The header's character
  count subtracted the reserved most significant bit, and 49 bits hold six
  8-bit characters whether it is subtracted or not — integer division discards
  the remainder either way, so the break was a no-op and tested nothing. What
  is load-bearing is *writing* the bit, which moves the first character to
  octet 3 as table 7.4's note requires; that is now what the tests gate.


### Fixed

- **The withheld list was produced and nothing consumed it.** 0366 added
  `Decision.Withheld`, cited COLLISIONS as the reason a refusal must name its
  destination, and then left the refusal invisible outside the routing package.
  A repeater whose owner had not opted in looked identical to a repeater nobody
  bridged, which is the question an operator would have been unable to answer —
  and Constitution §18 forbids dropping traffic silently.

  Each withheld destination now produces a `Drop` naming the peer, the
  transcoder, why the rule exists, and the setting to change. The listener's
  existing rate limit writes it once per destination and reason rather than
  once per frame.

- **And a policy refusal is not a collision.** `Drop.NotACollision` exists
  because COLLISIONS counts frames refused by contention, while the transcoder
  permission refuses on *every* frame of *every* transcoded transmission to a
  peer that has not opted in — fifty a second, routinely, by design. Counting
  those would peg the counter and turn Traffic amber for a configuration
  working exactly as written. A counter's name is a claim.

  The drop is still a judgement, so the frame reaches nobody by any path: the
  operator said that repeater does not receive transcoded audio, and leaking it
  to the Motorola side would be that decision ignored.

  **The talkgroup-access drops look like the same class and are deliberately
  left alone**, because reclassifying them would change a number the operator
  has been reading. Named as worth settling rather than changed in passing.

### Added

- **`RouteFromTranscoder`, because nothing could route from a vocoder at
  all.** `Route` takes a peer and `RouteFromUpstream` takes a link, so the
  mapping ADR-0063 added had no entry point in that direction — the named half
  was built and the called half was not, which is the pattern this project
  keeps catching.

  A third entry point rather than a flag, for the same reason there are two:
  each origin carries a rule that must not be possible to forget, and a
  transcoder's is the one with somebody else's licence behind it.


### Added

- **ADR-0064: a Zello user borrows the gateway's identity and identifies by
  voice.** ADR-0062's fourth item, and the decision came out smaller than the
  question looked.

  Radios embed the source ID in every burst — voice LC header, terminator,
  embedded LC — so a frame without one is not a DMR frame. A Zello user has no
  radio, so QSP supplies one: `dmr.transcoders[].radio_id`, the gateway's own,
  refused at startup when an enabled channel has none. **QSP never mints
  IDs**; a block of synthetic per-user IDs would collide with a real radio on
  a linked network and attribute a stranger's transmission to somebody's
  callsign, which is ADR-0059's reasoning with more force because the identity
  would be asserted on RF rather than in a database.

  **`dmr.transcoders[].alias` is administrator-set and never derived from the
  Zello username.** An earlier draft had it carry the username; Zello display
  names are chosen by the user, so that would let somebody rename themselves
  to a licensed operator's callsign and appear on that operator's repeater as
  them. Bounded at 31 characters, which is what Motorola's Inband Caller Alias
  sends, because a longer string is truncated on the air where nobody can see
  it.

  **Two earlier drafts were rejected on the operator's argument and both were
  over-engineering.** One required a callsign mapping before any audio reached
  RF — enforcing in software an obligation the operator's voice already
  discharges, exactly as on analog and on EchoLink. The other kept an
  allow-list in QSP beside the Zello channel's, which is two gates deciding one
  question and the second code path ADR-0052 warns about.

  **And the record says where the responsibility sits.** The licensing
  judgement rests with whoever moderates the channel: Zello has no field for a
  callsign or a licence, unlike EchoLink, which validates one before issuing an
  account. Nothing in QSP can tell a licensed Zello user from an unlicensed
  one, and §97.115 is where that matters. Written down so a future operator
  does not assume the software checked something it could not.


### Added

- **The transform the delivery path will call: frames in, PCM, frames back.**
  `TranscodeRun` takes a run of DMR vocoder frames — the 72 bits QSP already
  carries, which is the form the dongle accepted 828 times out of 828 — decodes
  them, and optionally re-encodes the result.

  **It is deliberately not the delivery path, and the reason is honesty about
  what exists.** Nothing today can consume the PCM a decode produces: Opus
  stays outside QSP because every Go binding is cgo, and the Zello API and its
  channel policy do not exist. Wiring the routing core to hand frames to
  something that threw the audio away would be a sink that claims work, which
  is the same fault as a stub that claims success. So the part that can be
  finished and proved is finished, and the Zello side consumes the middle when
  it lands.

  **A run rather than a frame, because a frame at a time would be wrong
  twice.** The encoder and decoder each carry state, so the first frame out of
  a reset one encodes approximately nothing — three bench runs went into
  learning that. And the chip answers one packet at a time, so alternating
  encode and decode would pay a round trip twice per frame of audio. The
  signature makes both facts visible.

  **The decoder's verdict is carried out with the audio.** Comfort noise is
  counted and is not an error — Table 16's case (a) is the decoder answering a
  *received* silence frame, and 40 of 828 on the bench was somebody drawing
  breath. What matters is a run that is *mostly* comfort noise, or any
  rejection at all, or a run of tone descriptors where speech was expected.
  None of those is visible in the samples.

- **`ambe-probe -loopback`**, which sends a capture's real audio through the
  chip and back: the whole path a radio would hear, and the only way to hear it
  before Opus exists.

### Fixed

- **A test that could not distinguish redundancy from a guard.** The run's
  channel check is redundant because `Decode` refuses too, so removing it left
  the same error coming back wrapped and the assertion passing. The property
  that is not redundant — **no packet reaches the vocoder from a caller that
  does not hold the channel** — is now what is checked, and it fails when both
  guards go. The redundant guard stays: it states the precondition at the
  boundary a caller reads rather than leaving it to be inferred from a function
  it happens to call.

  Sixteen.


### Added

- **The per-repeater permission: transcoded audio reaches a repeater only if
  its owner opted in.** ADR-0062's licensing consequence, built before anything
  delivers — a Zello user is not necessarily licensed and their audio reaches
  RF, so an unlicensed transmission on a licensed operator's repeater is that
  operator's problem and not something a default may arrange for them.

  `dmr.transcoders[].permit_peers` names the repeater IDs. **It denies when
  empty**, which makes it the only list in this configuration that is closed
  rather than open — every access list is the other way round, because an
  access list governs a network the operator already runs while this one
  governs whether somebody else's licence is put at risk.

  **Zero is not a wildcard, and configuration refuses it rather than ignoring
  it.** `AnyPeer` is 0 in the routing package and matches everything, so
  carrying that convention here would mean a stray zero silently permitted
  every repeater on the network. Permitting everybody is
  `permit_all_peers`, a boolean of its own, so it is a sentence somebody wrote
  on purpose. Listing both is refused, because the document would say two
  things and do one.

  **An endpoint naming every peer is withheld unless every peer is
  permitted.** Resolving "this talkgroup wherever it appears" needs the set of
  registered peers, which the routing package does not have and should not,
  so the unresolvable case takes the safe reading.

  **A refused destination is reported rather than simply absent.**
  `Decision.Withheld` carries it and the reason names it, because a repeater
  that has not opted in looks exactly like a repeater nobody bridged — and
  those two need different answers from an operator. That is the requirement
  the COLLISIONS counter failed.

  The rule governs only what leaves the vocoder. A radio transmitting to a
  talkgroup bridged to a chip is a licensed operator putting their own audio
  in, which needs nobody's permission.


### Added

- **Something acts on the mapping: QSP opens its vocoder channels.**
  A supervisor in `internal/ambe` holds one client per enabled `dmr.transcoders`
  entry, brings each chip to a known state, and registers a health check per
  channel.

  **A supervisor rather than a startup step, because a dongle is a thing that
  gets unplugged.** The operator's is passed through a hypervisor, AMBEserver
  has no unit and is started by hand, and the documented recovery path for a
  wedged chip is removing its power for ten seconds. A server that refused to
  start without one would be a server that refused to start — so a channel
  that cannot be opened is retried every thirty seconds and reported, not
  fatal. The retry is slow and logged once rather than per attempt, for the
  same reason the IPSC warnings needed a rate limit.

  **A reachable vocoder reports degraded, not healthy, and that is the point.**
  ADR-0063 put the mapping in the routing table and nothing delivers frames to
  it yet, so a green line would be the stub that claims success — and the
  specific way an afternoon goes missing is every check reporting fine while no
  audio crosses. The summary says "ready and carrying nothing" and the fix says
  why.

  **An unreachable one reports failing with the two things that have actually
  gone wrong on this bench**: AMBEserver not running, with `-x` named as its
  debug flag since `-v` only prints a version, and a wedged chip needing its
  power pulled.

### Fixed

- **Three stale reasons in the unbuilt-subsystem list.** AllStar, Zello and
  EchoLink each said they needed an external transcoder to hand audio to,
  because QSP does not decode audio. ADR-0062 revised that months later and the
  entries never caught up: QSP now speaks the AMBE-3000 packet format to an
  AMBEserver itself, and real DMR audio has been decoded to speech on the
  operator's bench. What is missing for each is the connector, not the codec
  path — and for Zello specifically, Opus, the API and a channel policy, with
  Opus staying outside because every Go binding is cgo.

  The vocoder itself is still outside, and the reason is unchanged: AMBEserver
  owns the serial port, and that keeps the operator's hardware available to the
  operator.


### Added

- **Talkgroup to channel mapping: a transcoder is a routing destination**
  ([ADR-0063](docs/adr/ADR-0063-a-transcoder-is-a-routing-destination.md)).
  ADR-0062's third item. `routing.Endpoint` gains a `Transcoder` field beside
  `Peer` and `Upstream`, so a mapping is a bridge joining a talkgroup on a
  timeslot to a chip — which is what a talkgroup-to-channel mapping *is*.

  **Three mechanisms came for free.** A transcoded link that should run only
  during a net is a bridge whose `Enabled` flips, which is how schedules and
  PTT triggers already work. Contention already refuses a busy destination,
  names what holds it and counts the drop. And `Decision.Reason` already
  answers "why did this call go nowhere". A subscription list hanging off the
  transcoder would have reimplemented all three, and created the second code
  path ADR-0052 warns about.

  **But it is a third kind, not a variety of the other two, and the reason is
  contention.** ADR-0022 reserves a peer by `(peer, timeslot)` because a DMR
  timeslot can physically carry one call, and keeps the talkgroup for an
  upstream because an OpenBridge link is an IP socket carrying several. One
  AMBE-3000 is one channel, so a transcoder is the physical-constraint case:
  its key drops the talkgroup exactly as a peer's does, **and the timeslot
  too**, because a vocoder has no timeslots. Reusing `Upstream` would have
  given it an IP socket's key and delivered two talkgroups to one chip — the
  bug ADR-0022 was written after, in a new place.

- **`dmr.transcoders`: name, address and rate index**, so the mapping is
  reachable from a configuration a person can write rather than existing only
  in the routing model.

  **Both halves of a mismatch are refused.** A bridge naming a transcoder that
  is absent or disabled, and **a transcoder that is enabled and that no bridge
  routes anything to**. The second matters as much as the first: a link
  nothing routed to cost this project an afternoon, during which the socket
  opened, the far end authenticated, the health report said no traffic had
  arrived, and the advice sent an operator to check somebody else's address.

  **The rate index is refused outside Table 115 rather than clamped.** The chip
  accepts an out-of-range index and then produces frames of a width nothing
  expects, so the failure presents as bad audio rather than as a configuration
  error. Unset means 33, the rate interoperable with DMR — and it has to be
  set at all, because the operator's board boots with every RATE pin low.

### Not in this patch, deliberately

- **Nothing acts on the mapping yet.** Opening the client at startup and
  feeding it frames is next, and until then the health report must say a
  configured transcoder is not carrying rather than letting it look like a
  working one.
- **The per-repeater permission** is a rule about what leaves the vocoder for
  the network, so it belongs with the delivery path. Until it exists nothing
  delivers transcoded audio to a repeater, which is the safe order.
- **Identity** — ADR-0062's fourth item — has an open question in it: what a
  Zello username is in a system keyed on DMR radio IDs. Its own record.


### Added

- **A voice came out of the dongle.** 828 vocoder frames of real DMR audio off
  the operator's XPR8300, decoded at rate index 33 and listened to: **0 of 828
  rejected**, zero tone frames, peak 7191, and forty comfort-noise frames that
  are silence in the transmission rather than errors. ADR-0061's boundary
  working on real audio, and the Zello direction end to end.

  **The frame-form question is closed.** ETSI's on-air 72 bits — the 49
  parameter bits with ETSI's 23 correction bits behind them, which is why rate
  index 33 exists. The other candidate was built and never needed.

  **And the extraction lands on known ground.** The capture's first parameter
  frame is 0x1F003533F19C1, the value `internal/dmrfec` documents as silence
  from Homebrew captures off an MMDVM hotspot. A Motorola repeater over IPSC
  and a hotspot over Homebrew produce the identical 49 bits, and this is a
  third independent path to it — so four of the accepted frames are now
  asserted, because that is the number that moves first if the packing slips.

### Documentation

- **PROJECT_MEMORY §8r**, and the generalisation worth keeping: **a synthetic
  signal cannot test a model fitted to human speech.** Four runs, three of
  which looked like failures and each of which answered a different question —
  one frame proved a cold encoder, fifty proved the tone path, a cleared bit
  proved the voice path, and only real voice could answer what the chip does
  with a voice. Where a system models something specific, the test input has to
  be that thing.


### Added

- **`-capture`: real audio from the operator's own repeater, decoded through
  the dongle and written as a WAV.** `testdata/ipsc/ipsc-master-voice.pcap` is
  a Motorola master sending real voice off an XPR8300, and its frames carry the
  49-bit vocoder parameters this chip codes at rate index 33 — the rate
  Table 115 gives as interoperable with DMR. **828 vocoder frames, 16.5 seconds
  of audio**, needing no new capture and no new hardware.

  **This is the Zello direction end to end**: DMR frames in, PCM out. It is
  also the only thing that can answer the question the synthetic signals could
  not. A sine proved the round trip and then proved the tone path; turning tone
  detection off gave the voice path at about a third of the input amplitude,
  which is what a speech model does with something that is not speech. How the
  chip handles a *voice* cannot be reached that way at all.

  **The open question is what occupies the 23 bits behind the parameters**, so
  `-frame-form` offers both candidates and the dongle decides: `onair` adds
  ETSI's error correction, `params` sends 23 zeros and lets the chip object.
  The run counts `DATA_INVALID` and comfort-noise frames and names the other
  form when more than half come back rejected — so a failure suggests the next
  experiment rather than leaving it to be remembered.

  **And it writes a WAV, because the operator has ears and this project has no
  metric for voice quality.** Every other question about this chip was settled
  by a differential or a byte count. "Does it sound like a person" is settled
  by listening.

### Changed

- **The precondition setter is shared between the round trip and the capture
  decoder**, since the round trip already learned once what happens when a code
  path can skip it.

### Fixed

- **A frame count checked as a floor rather than a number.** Reading the IP
  header from the wrong offset makes most payloads fail to parse as IPSC and be
  skipped — but enough survive to clear a loose threshold, and the run reaches
  the dongle with the wrong bytes while the test says nothing. The count is now
  exact at 828. Proved by reading Ethernet's header as sixteen bytes and
  watching it fail.

  Two of the five deliberate breaks in this patch were invalid on the first
  attempt: one changed a link type this capture does not use, and one did not
  compile. Neither tested anything, and both read as passes.


### Added

- **`-signal sweep` and `-tone-detect`, because the sine proved the wrong
  thing.** The fifty-frame run at the DMR rate worked — 72-bit frames, peaks
  of 8548 to 8611 against an input of 8000 — and frame 1 came back bit for bit
  identical to the frame captured hours earlier from the same input, so the
  chip is deterministic from a reset.

  **Frames 2 to 50 were byte-identical and the decoder called every one a tone
  frame.** `TD_ENABLE` is initialised to 1 at reset whatever the pins say
  (Table 13), so the encoder recognised a steady 1 kHz sine as a tone and
  emitted a descriptor. Speech at 3600 bps changes every 20 ms; a descriptor
  does not. The tone path is proved and the voice path is not.

  Two separations, one variable each: a sweep from 300 Hz to 3 kHz changes the
  input and no setting, and clearing tone detection changes one bit — 0x1000 to
  0x0000 on this board — and no input. The round trip now counts identical
  consecutive frames and says which to try.

- **`ECMode`: the encoder control word from Table 13**, with the reset state
  this board actually has, so the differential moves exactly one bit and can be
  shown to.

### Fixed

- **A phase-continuity check that could not fail.** The signal generator has to
  carry phase across frames or every boundary is a click the coder spends bits
  on — and at 1 kHz a 20 ms frame is exactly twenty cycles, so a generator that
  restarts each frame produces identical bytes and the check passed with the
  phase deliberately broken. Every multiple of 50 Hz has the same property. It
  is now checked at 1025 Hz, twenty and a half cycles, where a continuous frame
  cannot repeat.

  Fifteen, and found the same way as the rest.


### Added

- **The audio round trip works.** Fifty consecutive frames encoded and decoded
  back in order: peaks of 683, 7293, 8080 and then 7944 to 8796 against an
  input of 8000. **Warm-up is two frames**, which is the whole explanation of
  the near-silent single-frame result — an AMBE encoder carries state and one
  isolated frame out of a freshly reset one encodes approximately nothing.

- **Table 115's rate table, as `TotalRates` and `FrameBitsForRate`.** A frame
  is 20 ms, so its bit count is the total rate divided by fifty, and every rate
  in the table divides exactly — 2450 bps is 49 bits, 2250 is 45.

### Fixed

- **The round trip skipped the precondition the same program prints.** The
  `-roundtrip` path returned before the block that sends `PKT_RATET` and
  `PKT_SPCHFMT`, so a fifty-frame run went out at 2400 bps — 48-bit frames,
  Table 115 index 0, the board's boot rate with every RATE pin low — and every
  reply came back with no decoder flags. Four lines earlier the same output had
  said that setting the rate is a precondition for audio and not a refinement.

  **A precondition a code path can skip is not a precondition**, so it now
  lives with the thing that needs it: the round trip sends both packets itself
  and verifies each is accepted.

  **And the acknowledgement could never have caught it.** `09 00` says a field
  arrived. The width of the frame that comes back is the only evidence of the
  rate in effect, which is why that is now derived from Table 115 and checked
  on every frame rather than read by eye off a column of hex.


### Fixed

- **A flaky test, and the flake was in the test double.** The concurrency
  check closed its in-flight window *after* writing the reply, so the sequence
  reply-out, client-receives, client-sends-next left the flag still set from an
  exchange already answered. It passed on a single core and failed twice in
  fourteen exchanges on the operator's machine. The window now closes before
  the write; the break it exists to catch still fails 20 runs out of 20, and
  the full suite passes 30 runs out of 30.

  §7 says verification code deserves more suspicion than the code it checks,
  and this was a check measuring the wrong interval.

### Added

- **`ambe-probe -roundtrip N`: encode a run of frames and decode the run
  back.** One frame says nothing about audio, which the bench proved by
  answering the question we had actually asked.

  **The decoder's flags settled it.** With `PKT_SPCHFMT` requesting DCMODE_OUT,
  the near-silent reply came back carrying `02 00 02` — `VOICE_ACTIVE` set,
  `DATA_INVALID` and `TONE_FRAME` clear. That is the chip reporting a valid
  voice frame faithfully decoded, which eliminates comfort noise, frame
  repeats, FEC errors and tone detection in one reading. Nothing was broken:
  an AMBE encoder carries state, the frame was the first out of a freshly reset
  one, and it is a valid encoding of silence. Decoded ten times running it gave
  peaks of 3, 1, then zero.

  So the method was wrong rather than the code, and the right method is the one
  QSP will use anyway — fifty frames a second, continuously. The run is printed
  one line per frame, because a hundred hex dumps of 329 bytes is not a result
  anybody reads.


### Added

- **The decode direction is proved on the wire, and the audio is not.**
  `ambe-probe -decode 954be6500310b00777` sent the dongle's own channel frame
  back on 2026-09-14 and a 326-byte output speech packet came out: 160
  samples, correctly framed, `61 01 42 02 00 a0`. So the framing works in both
  directions. **Its peak sample was 3**, where that frame had encoded a 1 kHz
  tone at amplitude 8000 — comfort noise, or nothing.

  Four things look identical in near-silent samples: comfort noise, a frame
  repeat, a tone frame decoded out of context, and a decoder that has not
  ramped up. **So the chip is asked instead of argued with.** `PKT_SPCHFMT`
  (field 0x16) makes every output speech packet carry the decoder's own
  DCMODE_OUT word, and Table 16 gives three of those four directly:
  `VOICE_ACTIVE` clear means comfort noise, `DATA_INVALID` set means a frame
  repeat or errors, `TONE_FRAME` set means a tone. `Decode` now returns that
  verdict alongside the samples, and the probe prints it.

- **`ambe-probe -repeat`**, because an AMBE decoder carries state and the first
  frame after an init is commonly ramped or muted. One frame cannot tell a
  silent decoder from a cold one; ten in a row can.

- **A length gate over the observed capture**, so every record in it stays a
  whole datagram. A truncated packet added for illustration would fail that
  rather than sit waiting for something to misread it.

### Fixed

- **Three more tests that could not fail, all found by breaking the code.** The
  decoder-flag test wrote `byte(DataInvalid)` into its own fixture and then
  asserted `DataInvalid`, so moving the constant to the wrong bit left it
  passing — the bit positions are now literals from Table 16. Nothing pinned
  the `PKT_SPCHFMT` data, so asking for no flags at all passed. And the
  unrecognised-field refusal was tested with a packet where stepping over the
  field by one byte fell off the end, so the broken parser refused it for a
  different reason; the packet is now built by hand so that a one-byte skip
  would land on what looks like a complete SPEECHD field and return 160
  samples nobody sent.

  Twelve, thirteen and fourteen. Every one of them found the same way, and
  none of them by reading the test.


### Added

- **A vocoder client in `internal/ambe`: QSP speaks to an AMBEserver.** This is the piece
  ADR-0062 says QSP builds — a UDP client to an AMBEserver, holding one
  AMBE-3000F. It brings the chip to a known state at startup, encodes a 20 ms
  frame of PCM to a DMR channel frame, decodes the other way, and holds exactly
  one call at a time.

  **The startup sequence is five exchanges, all of them observed.** Reset
  answered by PKT_READY; the product and version queries, which are the
  manual's own recommendation for proving a link (§6.6.1); PKT_GETCFG; and the
  rate index, because on this board every RATE pin reads low and the chip does
  not boot at the DMR rate.

  **Parity is a refusal, not a warning.** Parity is enabled by default and a
  chip with it enabled silently discards every packet lacking a parity field,
  which this client does not send — so the failure would look exactly like a
  dead dongle. Open says so instead, and names what it would look like.

  **One chip is one channel, per BLUEPRINT §7.** A second call is refused and
  told what holds the channel: the reason, the radio and the talkgroup, with
  the time it started. A count alone cannot answer an operator's question,
  which is what COLLISIONS taught this project. Acquire also sends a PKT_INIT,
  because §4.4 says to clear vocoder state between unrelated streams and one
  chip serving consecutive transmissions from different radios is exactly that.

- **`ambe-probe -decode`**, for the one direction still unproved. A channel
  frame in should produce a speech packet out. Sending back the frame this
  dongle produced makes a success a round trip rather than a guess about
  somebody else's bits, and the probe reports the sample count and peak.

### Fixed

- **A test that could not fail, found by breaking the code it tested.** The
  first version of `TestConcurrentEncodesDoNotInterleaveOnTheWire` ran eight
  goroutines that all sent the same tone and all expected the same frame, so a
  reply delivered to the wrong caller was invisible — removing the client's
  mutex entirely left it passing, and the race detector found nothing because
  the contention is over a socket rather than over memory.

  **The test double was the other half of the problem.** Its read loop was
  serial, so a second request waited in the socket buffer until the first reply
  had gone out and the in-flight window was never observed. It now answers each
  datagram on its own goroutine and counts anything arriving while another
  exchange is in flight, which is what an unserialised client actually does
  wrong. Both breaks now fail, and the race detector catches the second one.

  That is the eleventh recorded instance of this shape, and the third found in
  two sessions by trying the break rather than assuming it.


### Added

- **`testdata/ambe/observed-exchanges.hex`: the first AMBE exchange this
  project owns.** Six packets and six replies from a DVstick 30 on the
  operator's bench, 2026-09-14 — reset, product identifier, version,
  configuration read, rate set, and a 20 ms speech frame. Every request is
  rebuilt from `internal/ambe` and compared byte for byte; every reply is
  decoded.

  **A speech packet in produced a channel packet out**, `61 00 0b 01 01 48`
  and nine bytes: 72 bits in 20 ms, which is 3600 bps, which is DMR. That is
  ADR-0061's boundary with an exchange behind it instead of a reading, and it
  closes by observation the packet-type question that 0351 swapped on a
  hypothesis and 0352 swapped back from a contents page.

- **Reply decoders for the four shapes that were captured**, and nothing else.
  An acknowledgement, a null-terminated text reply, a configuration read, and a
  channel frame. There is deliberately no general response parser: Table 32's
  response-length column says "none" for fields the chip acknowledges with a
  status byte, so a parser built on it would be built on a contradiction. A
  reply matching no decoder is reported as undecoded rather than guessed at.

- **The probe decodes the whole configuration on every run.** Mode, companding,
  parity and the boot rate control word. CFG1 reads `0x00` on this board, so
  every RATE pin is low and it does not boot at the DMR rate — the probe now
  says plainly that setting the rate is a precondition for audio rather than a
  refinement. A field being acknowledged is not a setting having taken effect;
  what proved the rate was the size of the frame that came back.

### Fixed

- **A refused port no longer prints as a refused packet.** Two bench runs went
  into this. Six packets were fired at a host with nothing listening on 2460 —
  including a 327-byte audio frame — and each was reported as "the packet was
  refused or misread", when no datagram had left the sending host's stack.
  `ECONNREFUSED` on a connected UDP socket is an ICMP port-unreachable and says
  nothing about AMBE. The probe now stops at the first refusal and names the
  cause, which is the same correction as a health status naming its subject.

- **Replies are decoded rather than sieved for printable characters.** The old
  output read `a0AMBE3000F` and `a11V121.E100...`: the start byte as `a`, the
  field identifier `0x30` as `0`, and the version reply's length byte `0x31` as
  a stray `1` inside its own text. Framing bytes read as payload is the same
  class of error as a byte read by eye.

### Documentation

- **PROJECT_MEMORY §8q**, the evening the dongle answered. The audio path, the
  three assumptions that became measurements, stock AMBEserver driving a DVMEGA
  against the research, `-v` versus `-x` costing two starts, and three
  deliberate breaks that produced compile errors and so tested nothing — the
  break needs the same scepticism as the code.

- **The handover records how to start AMBEserver for a bench session**, and why
  there is no unit for it: it binds `0.0.0.0:2460`, has no bind-address flag,
  and `ufw` is inactive on that host.


### Added

- **`internal/ambe`: the AMBE-3000F field table, and a builder that refuses a
  malformed packet.** Every control, speech and channel field with its data
  length, from the AMBE-3000F users manual version 3.7, cross-checked entry by
  entry against its own format table. `testdata/ambe/manual-examples.hex` holds
  the manufacturer's four worked example packets from §6.11, and the builder is
  proved against all four byte for byte.

  **The gate is on the call site, not on a constant.** The check written after
  the dongle was wedged on 2026-09-14 asserted that the field constants held
  the right values. They did — the call site passed the wrong one, every
  constant stayed correct, and the gate passed. Building a packet now goes
  through a function that consults the table, so a field whose data length
  disagrees with the manual cannot reach a socket.

  **Two holes were found by breaking the table rather than by reading it.**
  Setting `PKT_RATEP` back to eleven data bytes left every test passing, because
  nothing pinned the twelve; and giving `PKT_CHANNEL0` a data byte in the
  control table left every test passing, because nothing built a control packet
  containing it. Both now fail, the first against Table 45's own printed rate
  words. That is the tenth and eleventh recorded instance in this project of a
  test that could not fail.

- **`PKT_GETCFG` in `cmd/ambe-probe`, run on every invocation.** It takes no
  arguments and changes nothing, and **CFG2 bit 4 is `PARITY_ENABLE`**
  (Table 74), so the probe now reads the parity state off the hardware instead
  of inferring it from three replies that carried no parity field.

### Changed

- **`cmd/ambe-probe` sets the rate with `PKT_RATET` and no longer touches
  `PKT_RATEP`.** Rate index 33 is 3600/2450/1150, which Table 115's note gives
  as the rate interoperable with DMR and APCO P25 half rate — so the `21` in the
  packet that wedged the chip was the right rate all along and only the field
  was wrong. The one-byte index also keeps `PKT_RATEP`'s disputed length off the
  path entirely.

- **The `-speech-type` flag is gone.** It existed to test the theory that a
  swapped packet type explained the chip's silence. The manual closed that
  question: speech is `0x02` and channel is `0x01`, which is what the code had
  before the theory.

- **The source-text gate on `main.go` is gone.** It searched the file for one
  spelling of one call, so it would have passed on any rewording and failed on a
  harmless one. The builder replaces it.

### Fixed

- **`PKT_RATEP` takes twelve data bytes, not eleven**, corrected in
  `PROJECT_MEMORY.md` §8p, `HANDOVER.md` and `docs/ZELLO.md`. Table 44 gives the
  field as six rate control words and Table 45 prints all six. The eleven came
  from a byte string that circulates with other software and is one byte short
  of six words; a primary source beats a transcript.

- **The handover pointed at the AMBE-3000R manual and the wrong page range.**
  The board is an AMBE3000F and the manuals differ where this work touches it.
  The F manual also cannot be fetched into the development container — three
  attempts across two documents and three hosts truncated at the same point,
  and the token limit made no difference — so it has to be downloaded and
  attached, which is now written down.


### Documentation

- **Handover rewritten for 2026-09-14**, and PROJECT_MEMORY §8p added: the
  vocoder, the router, and a device wedged. Four entries for §8a's catalogue,
  two of them the same defect in one day — a gate that proves a constant while
  the call site can still be wrong.


### Decided

- **[ADR-0062](docs/adr/ADR-0062-as-much-as-possible-in-qsp.md): as much as
  possible is built into QSP.** A thing leaves QSP only when keeping it would
  break a property QSP has decided to hold — not because a package already
  exists that does it, and not because assembling is faster than building.

  **The operator's rule, adopted as the record's.** The documented way to
  bridge DMR to Zello is four processes; installing it alongside QSP was
  proposed and refused. Two of those four were pure overhead: MMDVM_Bridge
  exists to turn a DMR network connection into AMBE frames and QSP *is* the DMR
  network, and Analog_Bridge is plumbing around a socket QSP can open itself.

  **Two things stay outside, and each reason was checked rather than assumed.**
  The vocoder, per ADR-0034. And Opus — because Zello's API says the codec
  **must be `opus`** with no PCM option, and the Go reference client
  `jcmurray/monitor` states its cost: a wrapper around the OPUS libraries,
  which must be installed on the machine. That is cgo, and cgo costs
  `CGO_ENABLED=0`, cross-compilation to ARM without a C toolchain, and an
  install with no development headers. Three properties for one optional
  feature is the wrong trade.

  If a pure-Go Opus encoder good enough for voice appears, that half should be
  revisited. Nothing else about it is load-bearing.

### Documentation

- **`docs/ZELLO.md` now opens with the recovery path**, because it was learned
  last: if the dongle stops answering, unplug it physically for ten seconds. A
  software reset cannot clear a chip left mid-field, and neither can detaching
  and re-attaching the USB device in ESXi — the device node comes back new and
  the chip is still lost.

  The four-process chain stays in the document, marked superseded, because it
  is what the published builds do and remains the thing to compare against.

### Fixed

- **Patch 0351 was wrong and is reverted.** The AMBE-3000F manual: §6.7 *Input
  Speech Packet Format (Packet Type 0x02)*, §6.9 *Input Channel Packet Format
  (Packet Type 0x01)*. **Speech is 0x02 and channel is 0x01**, which is what
  the probe had originally. 0351 swapped them on the theory that a wrong type
  explained the chip's silence, and shipped the guess as a correction.

- **And the wrong rate field is what wedged the operator's dongle.** The probe
  sent `61 00 02 00 0a 21`: field `0x0a` with one argument byte. `0x0a` is
  `PKT_RATEP`, the eleven-byte rate word; a working session elsewhere shows it
  as `61 00 0c 00 0a 01 30 07 63 40 00 00 00 00 00 48`. A one-byte index is
  `PKT_RATET`, `0x09`.

  So the chip was told eleven bytes were coming, given one, and consumed the
  first ten bytes of the next packet as the remainder. It sat mid-field from
  then on, and AMBEserver reported exactly that on every subsequent start:
  `Couldn't find start byte in serial data`.

  **Recovery was a physical unplug.** A software reset could not clear it, and
  neither could detaching and re-attaching the USB device in ESXi. That is now
  the first thing recorded about this device, because it is the thing worth
  knowing before the first experiment rather than after.

### Testing

- **A control field must carry the number of bytes it promises**, which is the
  class of bug that costs a device rather than a test run — and is checkable
  with no hardware at all.

- **And the call site is checked, not only the constant.** The first version of
  that gate proved `fieldRateIndex` is `0x09` and nothing more: changing the
  call site to the eleven-byte field, with the constants left correct, passed
  every test. Same shape as a configuration field the server never reads —
  right value, wrong caller — and caught by trying the break rather than
  assuming it.

  Found in the same session: a break that produced a *compile* error read as a
  pass, because the grep pattern watching for failures matched `--- FAIL` and
  indented output but not `FAIL ... [build failed]`.

### The method, honestly

Two wrong readings of the same bytes in one evening, one of them shipped as a
correction, and a piece of the operator's hardware left unusable until it was
physically unplugged. The probe was built to learn the protocol from the device
rather than from prose, which was right — but **the recovery path for a device
that can be wedged by a malformed packet has to be known before the first
experiment, not discovered after it.**

Nothing beyond the three confirmed control exchanges goes near the dongle again
until the field tables come from the DVSI manual rather than a reconstruction.

### Fixed

- **The speech and channel packet types were the wrong way round.** The probe's
  first run on the operator's bench sent a 1 kHz tone as type `0x02`.
  AMBEserver forwarded 322 bytes to the chip and the chip said nothing: the
  type byte said *here is compressed audio, decode it*, so 320 bytes of a sine
  wave were read as AMBE and discarded.

  **Speech is `0x01`, channel is `0x02`.** And the type is now a flag, because
  it is the field that was wrong: a reading of a register map is a hypothesis
  and the dongle decides, so trying the other value should cost a flag rather
  than a rebuild and a deploy.

### Learned from the bench, 2026-09-14

- **The mode packet works.** `61 00 02 00 0a 21` was answered by
  `61 00 02 00 0a 00` — rate index 33 accepted, status zero. That is the first
  exchange beyond the three already known, and it settles the framing: the
  start byte, the length convention, the type and the acknowledgement are all
  confirmed by a device rather than inferred.

- **And it is what narrowed the failure.** With the mode packet acknowledged in
  the same run, the silence that followed could not be the socket, the length,
  the sample count or the audio — 8 samples per cycle is exactly 1 kHz at
  8 kHz. One field was left, and the probe exists to make that kind of
  elimination possible.

### Added

- **`cmd/ambe-probe`, an instrument for the transcoder link.** It talks to an
  AMBEserver over UDP and prints every byte in both directions, so the
  AMBE-3000 framing is learned from a dongle on a bench rather than assumed
  from prose. Same shape as `cmd/ipsc-probe`, and for the same reason: **the
  dongle is the oracle.**

  **The operator chose to build the path into QSP rather than assemble one.**
  The alternative was four processes — MMDVM_Bridge logging into QSP over the
  protocol QSP already speaks, Analog_Bridge, AMBEserver, a Zello bridge — and
  his objection was that a club installing QSP should not then install
  somebody else's chain. Two of those four are pure overhead: MMDVM_Bridge
  exists to turn a DMR network connection into AMBE frames, and QSP *is* the
  DMR network.

  **AMBEserver stays**, and that is not a compromise. ADR-0034 and ADR-0061:
  QSP ships no vocoder and speaks to one it does not own. One process may hold
  a serial port, and a socket is what keeps the operator's dongle available to
  the operator.

  **Opus is the open question.** Zello's Channels API carries it, every Go
  binding is cgo, and QSP is a `CGO_ENABLED=0` static binary that
  cross-compiles to ARM. Whether the last hop can be QSP's depends on what that
  API will accept, which is research not yet done — and it is the fact that
  decides the architecture, so no ADR is written until it is known.

### Testing

- **The framing is gated against the exchange that actually happened.** An
  AMBE3000F answered `61 00 01 00 30` with
  `61 00 0b 00 30 41 4d 42 45 33 30 30 30 46 00` on the operator's server on
  2026-09-14.

  **The first draft of the probe emitted `61 00 02 00 33`**, because the length
  was written to include the type byte. It does not: `00 01` for one payload
  byte outgoing, `00 0b` for eleven incoming, type outside the count both ways.
  Caught by printing the bytes and comparing them with the record — which is
  the entire point of the program — and now a test, because **a dongle refusing
  a malformed packet looks exactly like a dead dongle.**

### Recorded from the bench, 2026-09-14

- **The stick is an AMBE3000F, not the R variant** every published example
  shows, at version `V121.E100.XXXX.C110.G514.R014.A0030608.C0020208` rather
  than the `V120 ... R009` the R part reports. DVSwitch publishes separate
  images per variant; following a guide would have cost a day.
- **FTDI FT230X, `0403:6015`, serial DT04S20J**, bound by `ftdi_sio` with no
  configuration, through ESXi passthrough, first attempt. The review claiming
  the device is Windows-only is wrong.
- **460800 baud**, correct first time. AMBEserver's own default is 230400.
- **AMBEserver binds `0.0.0.0:2460` and has no bind-address flag.** An
  unauthenticated vocoder on every interface, including a public one, on a
  server with no host firewall. Worth knowing before it becomes a service.

### Added

- **`server.session_lifetime`.** How long a console login lasts, defaulting to
  the twelve hours it has always been, so a configuration that says nothing
  behaves exactly as before.

  **The operator was right and the first diagnosis was wrong.** He said he was
  being logged out on leaving the browser; the reply was that the cookie sets
  `Expires`, sessions live in the database, and something else must be at
  fault. The database settled it: one session row, expiring
  `2026-09-14T12:30:44Z`, exactly twelve hours after a login at 00:30. Twelve
  hours is a good default that happens to span a night — log in one evening,
  return the next morning, expired. A single session row also disproved the
  leading hypothesis, that the browser was silently re-authenticating.

  **And it had never been reachable.** All three places that built an auth
  policy constructed `auth.Policy{}`, so `DefaultSessionLifetime` was the only
  value QSP could have. A number that exists only as a constant is one no
  operator can own.

  Bounded at a minute and a week, and not for symmetry: this console can add
  administrators, change access lists and restart the server. An operator who
  wants longer than a week wants no login at all and should have to say so.

### Testing

- Four gates. The default is twelve hours; 24h is accepted, which is what was
  asked for; **zero means the default rather than immediate expiry**, because
  every `qsp.json` in the field predates this field and unmarshals to zero; and
  absurd values are refused with an error that says which end.

- **A fifth covers the join, which is the half that is easy to leave out.** The
  field, its default and its validation can all be right while the running
  server still builds `auth.Policy{}` and ignores them — which is precisely
  what it did. A setting an operator can write and the server does not read is
  worse than no setting, because the file claims it is configured. Confirmed
  red against the old construction.

### Not done, deliberately

- **No console control yet.** The Network page configures the radio listeners,
  so a session setting belongs on Administration, which means a new surface.
  §8a is explicit that a console surface begun at the end of a long session is
  how the defects of 2026-09-09 happened, and three shipped this week. It is
  the next thing, not this patch — and until then this is a file-only setting,
  which the rule about health messages sending an operator to `qsp.json`
  applies to just as much.

### Fixed

- **The other three flooding warnings in the IPSC listener.** Patch 0347 fixed
  the allow-list refusal and walked past `unrecognised datagram` — **the line
  directly above it, in the same function, flooding harder**: about fifty
  warnings in six seconds from radio 999998 on 2026-09-03, all
  `leading byte 0x81`.

  Two more can do the same. `nothing to relay: the frame could not be read`
  fires per frame per repeater, so an unreadable transmission writes seventeen
  lines a second for as long as somebody talks. `could not send to an IPSC
  peer` fires per frame per peer, so a repeater that has gone away fails every
  frame of every transmission.

  All four now go through one helper. Each key carries the fact rather than the
  event: sender and message type for a refusal, sender and error for an
  unparsed datagram, repeater and frame shape for an unreadable frame, address
  and error for a failed send. **Fixing one site and leaving its neighbour is
  §8a's shape**, so this is a helper rather than four special cases.

### Testing

- **A gate that stops this being fixed one line at a time.** It reads the
  source and requires a rate limit around every warning a peer can provoke at
  the frame rate. Per-call warnings — a lost terminator, an over-long
  transmission — are deliberately outside it, because one line per transmission
  is the right amount.

  **Its first version could not fail.** It searched for the message text
  anywhere in the file and the first hit was prose rather than the `log.Warn`,
  so removing a guard left it green. Caught by deliberately breaking the
  `unrecognised datagram` site and watching nothing happen — the ninth recorded
  instance of a test that cannot fail, and the second in two days found only
  because the break was tried rather than assumed.

  It now matches the log call itself, and both breaking experiments go red.

- **`noteRefusal` became `refusalKey`.** The wrapper meant the refusal site did
  not call `shouldSay` by name, so the source-reading gate reported it as
  unguarded. Teaching the check a second name is how a check starts collecting
  exceptions; removing the indirection was the smaller change.

### Fixed

- **A refused IPSC peer wrote a warning for every datagram.** A repeater not on
  the allow list keeps polling, and each poll was a line: production carried
  thousands of identical `ignoring peer not on the allow list` warnings from
  one sender, every ten seconds, for hours across 2–3 September, alternating
  `0x90` and `0xf0`.

  **Found while looking for something else.** An operator asked what five
  turned-away datagrams on the *Homebrew* listener were, and finding the two
  lines that answered it meant reading past the flood.

  One line per sender and message type per ten seconds now, matching
  `routingDropWindow` in `internal/peers`. Keyed on both, because a repeater
  refused for its keepalive and for its voice is making two different
  statements. Bounded at 64 like `maxRoutingDrops`, since the key comes off the
  wire.

  **Nothing an operator reads on the console changes**: `ignored` still counts
  every datagram and `LastRefused` still names the most recent sender. It was
  the journal that was misrepresenting how much was happening.

  `internal/peers` learned this for routing drops and the P25 listener counts
  refusals rather than logging each one. This listener had neither — §8a's
  recurring shape, in the logging direction.

### Testing

- Four gates, two of them watched failing first: a refused peer is logged once
  per window; a different sender or message type is its own fact; the window
  expires, because a refusal logged once and never again would look fixed; and
  the map is bounded, because its key comes off the wire.

### Not defects, recorded so they are not chased twice

- **`203.0.113.172` is KB9TYC, not a scanner.** The five turned-away datagrams
  at 04:48 UTC on 2026-09-14 were that hotspot recovering from a NAT rebind:
  `configured peer is logging in from a new address`, two authentication
  failures with `no challenge was outstanding`, then a clean login from a third
  port twenty seconds later. Self-healing. The first reading of this — an
  internet scanner — was a guess presented as a conclusion, and the journal had
  the answer.

  Two of the five datagrams are accounted for by those log lines and three are
  not. Probably frames from the stale port between the rebind and the
  reconnect; not established, and left unestablished rather than guessed at
  twice.

- **The console on production binds to `192.168.1.247:8080`**, not `0.0.0.0` or
  `127.0.0.1`, so `curl localhost:8080` correctly refuses. `ss -lntp` shows no
  owning process without `sudo`, which is what made it look like nothing was
  listening at all.

### Open, with evidence attached

- **`ipsc: no capture contains this message type: leading byte 0x81`** — about
  fifty datagrams of 52 to 66 bytes from radio 999998 on 2026-09-03 at 22:23:59
  through 22:24:05, immediately after it registered. Sized like voice or
  control rather than a keepalive. A gap in the protocol knowledge with a
  timestamp and a sender attached, and worth a capture the next time it
  happens.

### Documentation

- **The router question is settled, on hardware the operator already owns.** A
  CISCO2921/K9 on 15.4(3)M3 `universalk9` runs STUN: `stun peer-name` was
  accepted at the console on 2026-09-13, which on IOS means the feature exists.

  The data licence was the blocker and it is **self-activating**. `show license
  feature` listed `datak9` with `RightToUse yes`, so one command, an EULA
  prompt, `write memory` and a reload took `data` from `None None None` to
  `datak9 EvalRightToUse datak9`.

  **The shopping list drops to three items**: the V.24 daughtercard, an
  **HWIC-1T** — legacy WICs do not fit an ISR G2 — and a **CAB-SS-232FC**.
  `show inventory` shows slots 0/2 and 0/3 free.

  **And a correction, recorded rather than quietly fixed.** This document said
  the data licence "gates STUN on ISR G2" and offered a surplus 1841 as the
  fallback, citing a 2901 that rejected every `stun` command. The citation was
  true and the conclusion was wrong. The difference between "buy a different
  router" and "type one command" is exactly what this project is supposed to
  check before asserting — and the check was three commands at a console that
  had been sitting in the plan since the day before.

  **Sixty days, from 2026-09-13.** `EvalRightToUse` is a timer rather than a
  grant: the EULA states payment is due beyond the evaluation period and that
  knowing when it ends is the user's responsibility. Around 12 November 2026.
  If the link becomes permanent, a surplus 1841 with 12.4 `adventerprisek9` has
  the feature in the image with no licence and no clock.

  Two smaller findings from the same session: the `VWIC3-2MFT-T1/E1` in slot
  0/0 cannot do this job — RJ-48 trunks, not V.24 synchronous RS-232 — but the
  `EHWIC-4ESG` four-port switch gives the router its own LAN segment for the
  tunnel. And **set the clock**: that unit logged `*Jan 2 00:00:03` until
  corrected, and a router capture that cannot be lined up with a QSP log by
  timestamp defeats the whole method.

### Documentation

- **The DVstick 30 in detail, from working installations rather than the
  datasheet**, because every failure worth knowing about lives in the gap
  between the two. Added to `docs/ZELLO.md` the day before the hardware
  arrives.

  **It is an FTDI FT230X**, so `ftdi_sio` and `/dev/ttyUSB0` — but the config
  should name the `/dev/serial/by-id/` path instead, which carries the device's
  serial number and does not renumber. On an ESXi guest, where the device is
  attached after boot and again after every reboot, `ttyUSB0` is a guess.

  **Baud is 460800 and AMBEServer defaults to 230400.** Early ThumbDVs really
  are 230400, which is why the default is what it is and why half the guides
  online say the other number.

  **Stock AMBEServer may not drive a DVMEGA board at all.** Forks exist for
  exactly this: they send `RESETSOFTCFG` instead of `RESET` to override the
  chip's hardware configuration, because these boards are not in the correct
  mode at boot. If the stock build opens the port and then does nothing useful,
  that is the reason — not the cabling, not ESXi, and not a config value.

  **And if the AMBE chip reboots, AMBEServer must be restarted.** On ESXi that
  is every detach, re-attach and guest reboot. Without handling it the service
  is up and deaf: running, logging nothing wrong, passing no audio — the
  failure shape this project distrusts most.

  **AMBE3000R and AMBE3000F are different** and the chip says which on its
  first response, so read the line rather than assuming.

  A five-rung bring-up ladder with one variable each, using `AMBEtest3.py` for
  the dongle and `ambesocktest.py` for the server — and a note to stop
  AMBEServer before the direct test, since only one process can hold the port.

### Decided

- **[ADR-0061](docs/adr/ADR-0061-qsp-speaks-to-a-transcoder.md): QSP speaks
  AMBE_AUDIO to a transcoder it does not own, and that is the end of its
  involvement in the audio.** It never opens the dongle, never links a vocoder,
  and never sees PCM or Opus.

  **Written because it looks like the arrangement ADR-0060 rejected two days
  earlier**, and the next person to read both will otherwise think the project
  contradicted itself. ADR-0060 collapsed the Quantar chain because one of its
  links spoke a protocol QSP already implemented and the rest existed only to
  reach it. Here the links are a vocoder and a codec, and collapsing them means
  shipping one — which ADR-0034 forbids.

  QSP owns the link, the capacity, the policy and the identity. It does not own
  the codec, the dongle, the Zello account, the Opus stream or the WebSocket.

### Documentation

- **`docs/ZELLO.md`, written the day before the hardware arrives** so it meets a
  plan rather than a question. The chain, what each process does, the dongle's
  specifics, and the part that is a licensing question rather than a wiring one.

  **Both QSP servers are virtual machines.** `lsusb` on 192.168.1.247 shows a
  VMware virtual USB hub and mouse and nothing else, and the test server is on
  `ens192`. So the stick cannot simply be plugged into a QSP server: it goes
  into the VMware host, which must pass it through to the guest — a layer above
  the Docker USB passthrough BLUEPRINT already names as a silent-failure
  source. Two passthroughs, each of which fails by the device quietly not being
  there. Baseline recorded: no `/dev/ttyUSB*` or `/dev/ttyACM*` beforehand.

  **A config key that is accepted and ignored.** A DVSwitch issue records the
  shipped `.ini` using `address` and `baud` where the program wanted `server`
  and `port`; it logged `Unknown section/name in .ini file` and carried on.
  Read the log on first start rather than trusting the file.

  **And the licensing point, which is the real design constraint.**
  BrandMeister bridges one talkgroup to one Zello channel and requires
  moderated channels — SELECT or SELECT+ — explicitly because of radio
  regulations. A Zello user is not necessarily a licensed operator and their
  audio reaches RF, which makes BLUEPRINT §7's per-repeater refusal of
  transcoded audio the mechanism by which a repeater owner consents. Off by
  default, always.

  Recorded as not known: the AMBE_AUDIO frame on the wire. Ports and directions
  are documented, the bytes are not, and under ADR-0029 that is a capture job —
  available the moment Analog_Bridge runs, on a LAN, with a known-good
  reference beside it.

- **The DVstick 30 has no part in the Quantar work.** It is an AMBE-3000 and
  does not do P25 full rate; PROJECT_MEMORY §8i recorded that when the operator
  was looking at a DVSI USB-3003-P25, noting it would otherwise have been
  discovered months later. Now stated where the Zello work will look for it.

### Documentation

- **The Quantar build, researched properly and written down.**
  `docs/P25-PLANNING.md`'s hardware section was four lines naming a serial card
  that does not fit the operator's router. It is now the chain, the parts with
  what is held and what is needed, the codeplug settings, the Cisco
  configuration, and a bring-up order with a checkpoint at each step.

  **The two things that stop it working, neither obvious.** The Cisco serial
  interface as DCE needs DTR on pin 20 asserted and the Motorola RJ-45 has too
  few pins to carry one, so pin 6 jumpers to pin 20 *inside the DB-25 hood* —
  ZL4JY built a batch of adapters before finding this. And the Quantar must
  take clock from the Cisco, which is `External Transmit Clock: ENABLED` in the
  codeplug plus `clockrate 9600` on the router, with S101 switch 1 on for an
  OEM TTN4010 or DIP 1 and 4 for the W9CR board.

  Also recorded: the adapter table refers to the top V.24 port but it is the
  bottom one with a real TTN4010; STUN needs the Enterprise feature set because
  that is where the old IBM SNA support lives and SDLC is what HDLC descends
  from; and a loopback at the far end tests a single Quantar against itself,
  with the wireline LED going steady as the instrument.

- **What QSP replaces, from the DVSwitch group's own wiki.** Quantar_Bridge
  emulates the far end of the Cisco STUN connection **and a connected V.24
  device** — two roles, not one. QSP has to behave like the far end, answering
  keepalives and holding control state, not merely parse frames. That is what
  makes the wireline LED go steady, and it is why ADR-0060's phase 2 is a real
  milestone.

  Four processes and six ports become one listener.

- **A defect that has outlived three projects, now a requirement.** A group
  thread reports that a transmitted header always starts the call with TG 10200
  whatever talkgroup the call is on, in the network-to-RF direction. Raised in
  2018, still reproducing in December 2020 against Quantar_Bridge 1.6.0,
  MMDVM_Bridge 1.6.2 and both P25Gateway builds. So: **a header QSP sends
  towards RF carries the talkgroup the call is actually on**, and it is the
  four-layer problem exactly as ADR-0060 describes it.

- **`DVSwitch/Quantar_Bridge` holds no source**, checked by listing the
  repository rather than reading it: a README, a logrotate config, a systemd
  unit, three compiled binaries and an `.ini`. So ADR-0029 has nothing to
  forbid here — the `.ini` is an interface description in the same category as
  a port number, and it is where `quantarPort = 1994` comes from. The framing
  has no public source and no published standard, so QSP learns it from
  captures taken here, as it did for IPSC.

- **One thing deliberately left unknown.** Whether `RT/RT Configuration:
  ENABLED` is correct when the far end is QSP rather than a second Quantar. The
  codeplug settings recorded are from the back-to-back case; the DVSwitch
  group's 64-message "Quantar setup" thread is the likely source and groups.io
  returns 402 to anything past its topic list.

### Documentation

- **`docs/P25-NETWORK.md`: what it takes for P25 to be as capable as the DMR
  side.** Written because the assessment was reached in conversation and would
  otherwise have been lost. It is an assessment and a plan; the decisions stay
  in ADR-0057 and ADR-0060.

  **The headline is a defect, found while writing it.** `voice` in
  `internal/p25link/serve.go` builds its target list as every gateway except
  the sender: **the talkgroup is read and then not used for routing.** So QSP
  today is a single flat reflector — every registered gateway hears every
  transmission, whatever talkgroup it is on. Adequate for one server and two
  hotspots, wrong on any real network, and expensive: fifty gateways means
  forty-nine writes per frame, about 2,450 packets a second for one person
  talking, most of them to gateways on other talkgroups.

  **A link cannot carry P25, and this was checked rather than assumed.**
  `upstream.Link.Send` takes an `hbp.Data` and calls `openbridge.Encode`, and
  an OpenBridge datagram is a fixed 53-byte DMR frame plus a 20-byte signature
  — 73 bytes, no type field, no room for one, and `Encode` forces
  `hbp.Timeslot1` because OpenBridge has one slot. Carrying P25 between servers
  needs a QSP-native link format or a second socket, which is a federation
  decision rather than an implementation detail.

  **One unsolved problem and one permanent limitation, both stated plainly.**
  P25 has no stream identifier — the transmission boundary is a terminator, not
  a value repeated in every frame — so identifying a specific transmission for
  deduplication or for a link has no known answer yet. And a P25 gateway does
  not authenticate: a callsign in a poll is a claim, which is a property of the
  protocol rather than of QSP, so no better code removes it.

  Also recorded: contention is undefined for P25 and two simultaneous keyups on
  one talkgroup currently interleave to every listener; P25 runs at roughly
  three times the datagram rate of a DMR timeslot; and running DMR and P25
  concurrently already works, proven on the test server on 2026-09-12, while
  running them *interoperably* needs a transcoder and stays outside the binary.

  The staged order of work puts talkgroup routing first because it needs no
  hardware and reveals what P25 actually needs before anything in the core is
  generalised.

- **A wrong ADR citation caught before it shipped.** The draft credited the
  no-vocoder decision to ADR-0041, which is *ipsc-transmit-from-inference*. It
  is ADR-0034, plus `docs/CAPABILITIES.md` for the mechanism. Found by checking
  every ADR link in the new file against the filesystem rather than by reading
  it back — the same habit that caught a stale filename in ADR-0059.

### Decided

- **[ADR-0060](docs/adr/ADR-0060-qsp-terminates-the-serial-tunnel.md): QSP is a
  Motorola P25 repeater's master directly.** It terminates the serial tunnel,
  reads the Motorola framing and carries the audio. No bridge host, no relay
  chain, nothing between the router and QSP.

  **This answers the question ADR-0057 left open — which process opens the V.24
  serial port — with "none of them."** A Quantar's V.24 link is carried over IP
  by a Cisco router using STUN, Cisco's serial tunnel, which exists because it
  was built for IBM SDLC and HDLC descends from it; `basic` mode carries
  everything from one side to the other on TCP 1994. The router does the
  physical layer in hardware and presents a TCP stream, so a STUN listener is
  the same shape as every other listener QSP has. The objection recorded
  against QSP owning the repeater interface — a serial dependency in a binary
  whose selling point is having none — does not apply to this path at all.

  **And the bridge host was only ever an instrument.** `stun route all tcp`
  accepts any address, so pointing it at a QSP host and catching the bytes with
  `tcpdump` and a socket produces the fixture with no second machine and none
  of the four processes, two of which this project cannot instrument. The
  operator's objection was sharper than the architecture note: relying on
  another machine to run software that speaks a protocol QSP already speaks, to
  reach a repeater QSP is meant to be master of, is the wrong shape.

  Four phases, each with its own instrument, in the order the evidence arrives
  — the order the P25 reflector and the IPSC listener were both built in.
  Phase 2 is the P25 milestone a second time on a different transport: the
  wireline card's LED goes steady when QSP answers the keepalive, and *the poll
  is the registration* again.

  **No code before phase 1 produces bytes.** The Motorola framing above HDLC
  has no published specification, so this is ADR-0029 exactly. Scale, stated
  rather than discovered: comparable to the IPSC listener or the P25 reflector,
  several sessions rather than one.

### Documentation

- **`docs/P25-PLANNING.md` rewritten around the decision.** The DVSwitch chain
  is demoted from first step to fallback — it keeps a repeater on the air
  during the build and is a known-good far end if phase 3 needs one, and if
  phases 1 and 2 go cleanly it is never stood up. The ordered plan now buys the
  V.24 daughtercard first, because it is the only item on the hardware list
  that survives every route including the one that replaces all of this.

- **The physical build, researched properly.** The cable KD9EJA photographed is
  the standard rig: V.24 board, an eight-conductor lead, an RJ-45 to DB-25
  adapter, and a Cisco DCE serial cable. Two things that stop it working and
  are not obvious — the Cisco DCE needs DTR asserted and the Motorola RJ-45 has
  no pin for it, so pin 6 jumpers to pin 20 inside the DB-25 hood; and the
  V.24 card must be set for external clocking with the Cisco supplying it.

### Fixed

- **The Traffic panel was ~296px to show eight numbers, six of them zero**, at
  the top of the page an operator reads first. Rebuilt from three rendered
  options the operator compared side by side, and the one chosen takes it to
  about half that.

  The mode name is now the first cell of its own row rather than a band above
  it — two bands were ~44px of pure chrome, and they separated the two rows, so
  comparing DMR with P25 meant scanning across a divider. The rows are now
  adjacent, which is the only reason to show both.

  `.metric` vertical padding drops from 16px to 8px. The old value was set when
  this panel had one row of four; with two rows it put ~77px into each. 8px is
  inside the dense-dashboard range rather than at the top of it.

  **And the grid declares an explicit column count.** It was `auto-fit`, so
  four metrics gave four columns and three gave three wider ones, and the rows
  did not line up whatever the padding was.

- **The gateway note was 12px above its text and ~25px below it.** The reset in
  `console.css` sets `box-sizing` and nothing else, so a `<p class="inline-note">`
  carried the browser default `margin: 1em 0` — about 13px at `--text-sm` — on
  top of its padding, and `.panel` has `overflow: hidden`, so the bottom margin
  could not collapse out. A further 13px was pushing the divider away from the
  metrics. Three numbers, none of them chosen. Found from a screenshot.

  **Every other `<p>` this console writes has the same unreset margin.** Fixed
  for the note rather than in the reset, because a reset is a wide blast radius
  on pages nobody is looking at; the general case is recorded in §8a.

- **`.metrics` was left defined and used by nothing** once the rows replaced
  it. Removed rather than inherited — "declared and read by nothing" in
  stylesheet form.

### Testing

- **A sixth check on the console: a class used on a `<p>` must declare its own
  margin.** Declaration, not value — `margin: 0` and `margin: var(--space-2) 0`
  both pass, because either is a decision. What fails is saying nothing and
  taking a number from the user agent.

  **Its first two drafts were both wrong, and both in ways §8a already names.**
  The check was `strings.Contains(rule, "margin")` against the raw rule, and
  the comment *inside* `.inline-note` contains the words "margin: 1em 0" — so
  it passed on the fixed code and would have passed on the broken code too.
  Seventh instance of a test that cannot fail, caught by breaking the CSS and
  watching it stay green for the wrong reason. And its class list was a guess
  that named `.hint`, which is a `<button>` in `access.js`; the list is now
  derived from the markup, so it covers what the scripts actually put on a
  paragraph.

  It also reuses `traffic_test.go`'s `stripComments` rather than shipping a
  second one, which the compiler insisted on before the author noticed.

### Fixed

- **The P25 block did not match the DMR block it sat under.** Found by the
  operator looking at the page, in the patch that had shipped an hour earlier.

  `.metrics` is `repeat(auto-fit, minmax(120px, 1fr))`, so four metrics give
  four columns and three give three wider ones — not a style difference but a
  different number of columns at a different width, and a row that cannot be
  read across the row above it. Both groups now carry four in the same order:
  datagrams in, voice frames, refused or collisions, unparsed or ignored. How
  much arrived, how much was audio, how much was turned away, how much was not
  understood.

  **POLLS is gone as a headline.** A five-second keepalive is plumbing; "polled
  3s ago" on the gateway line is the form of it an operator can act on, and the
  total is in `/healthz`.

  **And the DMR group is labelled too.** Naming only P25 made the row above it
  read as a total for the server, which is the misreading the separate objects
  in the payload exist to prevent.

- **A gateway working perfectly was drawn in the warning colour.**
  `.inline-note` alone is `var(--color-degraded)`; `.inline-note--neutral`
  exists for information and had been used on the label instead of the line.
  Every other amber thing on that page means something is wrong.

- **`.link__save` was never styled**, so the Save button on a link row sat
  where the flow left it while the Remove button beside it pushed right with
  `margin-left: auto`. Written to the same pattern as its sibling and never
  given the rule. **Found by the first run of the new class gate**, in a file
  this patch had no other reason to open.

### Testing

- **A fifth check on the console's JavaScript: a class it writes must exist in
  a stylesheet.** `class="panel-subhead"` shipped on 2026-09-12 and rendered as
  unstyled body text in a panel of uppercase mono labels. `gofmt`, `vet`,
  `staticcheck`, every Go test and all four existing script checks passed,
  because a class name is a string to every one of them.

  Confirmed red against that exact class before being trusted.

  **Literal attributes only**, and that limit is the gate rather than a
  weakness: the first draft matched across concatenations, so
  `class="pill pill--' + kind + '"` reported nonexistent classes named `'`,
  `+`, `?` and `cls`. A check that cries wolf on its first run is one an author
  switches off. A class assembled from a variable is not checked and cannot be
  by name.

- **The design skills were not read before the first version of this UI**, and
  the guidance that mattered was the plainest line in them: cohesion and
  consistency are how people learn their way around an interface. The second
  version came from reading `console.css` and matching what was already there.

### Decided

- **[ADR-0059](docs/adr/ADR-0059-p25-in-last-heard.md), Proposed: a P25
  transmission reaches Last heard through a tracker of its own.** P25 met a
  real gateway on 2026-09-12 and none of it appeared in Last heard, which
  ADR-0033 makes the record of who has been on the network.

  It cannot simply be observed into the shared tracker. `calls.Key` is a
  repeater ID, a stream ID and a timeslot, and a P25 call has none of the three
  — there is no login, the transmission boundary is a terminator rather than an
  identifier, and P25 is FDMA. And the IPSC adapter contributes nothing to call
  views **on purpose**: doing so once put every Motorola transmission in Last
  heard twice, a fraction of a second apart, with frame counts of 8 against 10.

  The recommendation is a second tracker whose views are appended, which does
  not breach that rule — the rule forbids two records of one event, and a P25
  call is in no tracker at all. The mode-agnostic key is named as the refactor
  this defers. Recorded rather than built, so the next session starts with the
  decision made instead of making it while writing.

### Documentation

- **`sudo -v` retired from the standing brief**, at the operator's request. The
  password prompt can still eat a pasted line, and the mitigation is the
  version check rather than a prophylactic paste: it caught the failure all
  four times it happened and costs nothing, while `sudo -v` made every deploy
  two pastes against a standing preference for one block.

- **The handover rewritten for 2026-09-12**, and `origin/main` corrected — it
  was recorded as `ad1acc8` and had reached `4000442`, so the note about the
  history rewrite was pointing at a hash two days stale.

- **§8a: six claims written from a picture instead of from the tree**, in one
  day — a non-existent endpoint, a serial card that does not fit the operator's
  router, a command block headed for no particular machine and run on the wrong
  one, a console page described in detail that does not exist, a CSS class not
  in the stylesheet, and an anomaly that was a sloppy test rather than a
  mystery.

  §8o already diagnosed this shape for the misdirected commands of 2026-09-08:
  written from the handover's picture of the estate rather than from the estate.
  Four of these six are the same failure with the tree in place of the estate,
  and the tree was one grep away each time.

### Fixed

- **The P25 health report counted the keepalive as received audio.** An
  operator asked what "837 frame(s) received" meant on a reflector with one
  hotspot linked. `poll()` and `voice()` are separate functions with separate
  parse paths and both ended in `Received++`, so a five-second registration
  poll was a frame: twelve a minute per gateway, rising for as long as the link
  stayed up with nobody on the air.

  **Measured before it was fixed**, which is the part worth keeping. 12 in 60
  seconds with the radio untouched, and twenty consecutive datagrams captured
  at one length and a 5.006-second interval — so the poll interval is now
  confirmed a third time, on a live link into QSP rather than on a capture.
  `Polls` and `Frames` are separate fields, and the summary says *voice
  frames*.

  Second counter of that shape found in one day, four hours after COLLISIONS.
  Both were found by an operator asking what a number meant, and neither by
  anything in the suite.

- **A gateway's talkgroup and source radio were computed and shown nowhere.**
  `Gateway.Talkgroup` and `Gateway.SourceID` are written on every voice frame
  and `Gateways()` had exactly one caller in the tree: the health check. There
  is no P25 page — patch 0333's "console panel" was the settings block on
  Network — so the decode that took two captures and a deliberate talkgroup
  ordering to establish was being performed on live traffic and discarded.

  The traffic panel now carries a P25 block: voice frames, polls, refusals, and
  a line per gateway with its talkgroup, the last radio heard through it, its
  frame count and how long since it polled. Absent rather than empty when P25
  is off, matching the IPSC treatment. Addresses are withheld from an
  unauthenticated view, where the drop reasons already were.

  **This is the fifth instance in a week of building the half that is named and
  forgetting the half that is called**, and the first one found by an operator
  having to `curl /healthz` to learn whether his own radio had been heard.

### Proven on a running system

- **P25 against a real gateway.** The Pi-Star's P25Gateway registered to the
  test server at 11:52 UTC on 2026-09-12 and a keyup on the operator's APX put
  roughly 573 voice frames through it — about eleven seconds of audio. The
  largest untested P25 claim on the handover list, closed with no hardware, no
  purchase and no code.
- **Zero unparsed datagrams**, against a listener built from three captures.
  The health check carries a comment saying some are expected because three
  captures are not the whole protocol; a live gateway sent 837 datagrams and
  the frame layer read every one. Better than the code predicted, and a
  stronger claim than the capture tests make, because the captures and the
  decoder shared a source and this did not.
- **Voice matched to a gateway by source address.** P25Gateway sends voice from
  the same socket it polls from, so `refused` stayed at zero. This was raised
  as the most likely failure mode and was not one.

### Deferred, with a reason

- **P25 does not reach Last heard.** `internal/p25link` has no reference to the
  call tracker, the routing core or `observe`, so a radio heard through a
  gateway is not a station on the network as far as ADR-0033 is concerned —
  the same gap that once made a talker on the far end of a link invisible while
  their audio was being relayed.

  Not fixed here because it is a design question rather than an omission: the
  tracker keys on a repeater ID, a stream ID and a timeslot, and a P25 call has
  none of those. Forcing one shape into the other at the end of a long session
  is how the console defects of 2026-09-09 happened. It wants a record first.

### Decided

- **The P25 side is a full network** ([ADR-0057](docs/adr/ADR-0057-p25-is-a-full-network.md),
  accepted by the operator). A Motorola P25 repeater is a peer of a QSP server
  in the same sense a Motorola DMR repeater already is, speaking an interface
  that is QSP's own. QSP is not a client of somebody else's P25 network.

  **The research that preceded this recommended the opposite and was wrong**,
  in a way worth recording rather than quietly correcting. It found a route
  that works today with no QSP code — Quantar_Bridge into P25Gateway, whose far
  end is the same software QSP's three captures came from — and then argued
  against QSP owning the repeater interface at all. Two questions had been
  collapsed into one: whether QSP carries Motorola P25 repeaters, and which
  process opens the V.24 serial port. An argument about the second was written
  as an answer to the first. The scope question is now settled and the serial
  question is still open, deliberately, to be answered from a capture.

  The DVSwitch chain stays in the plan as **scaffolding with a stated removal
  date**: it proves audio crosses before QSP's own repeater code exists, and it
  comes out when the native interface carries a call. A scaffold with no removal
  date becomes the building.

- **[ADR-0058](docs/adr/ADR-0058-the-p25-fixed-station-interface-is-specified.md),
  Proposed**: TIA-102.BAHA-A is a published standard and falls on ADR-0040's
  side of the line, the Motorola framing above HDLC on a V.24 link does not,
  and a third-party capture is a hypothesis rather than a fact. The planning
  document has carried this recommendation since 2026-09-06 and said it should
  be an ADR before any P25 code is written; ADR-0057 depends on it, so it is
  now one. It needs a yes.

### Documentation

- **`docs/P25-PLANNING.md` rewritten against what is now true.** The reflector
  half is built rather than researched; the architectural fork is half decided
  and says which half; the plan is reordered so that pointing the Pi-Star's
  gateway at QSP comes before any hardware, and standing up the Quantar behind
  the same gateway changes exactly one variable from it.

- **The GTR 8000, which the document had never mentioned.** Its V.24 port uses
  the same pin-outs as a Quantar, so one rig serves both and it adds nothing to
  the protocol question. Its IP interface is *not* DFSI — it carries voice to a
  CCGW or GCM 8000 Comparator, and the clearest evidence that this is
  proprietary is that a product exists to convert it into DFSI. It is also
  CSS-configured with per-option licensing. Both repeaters are in scope; the
  Quantar comes first because the GTR 8000 is the same protocol behind a worse
  door.

### Testing

- **Four gates, and three of them were watched failing first.** A link
  carrying one transmission counts no collisions; a destination that judged the
  frame still counts one, so excluding the loop rule cannot silence the
  counter; a completed transmission reaches the journal with its frame count
  and duration; and a data burst ending is not an info line.

  The second is the one that never went red, deliberately — it guards against
  over-fixing rather than reconstructing a defect.

- **A gate that fired on comment length stopped being a gate.**
  `TestARefusalIsLoggedWhereAnOperatorWillSeeIt` read the next 1,400
  characters of `listener.go` after the drop loop, so a paragraph added inside
  that loop pushed `l.log.Info` past the cut-off and failed the test for prose
  rather than behaviour. Its window is now the loop itself. Confirmed still
  red against the defect it exists for — the refusal moved back to debug —
  because a gate relaxed to make an author's change pass is the one thing
  worse than no gate.

### Documentation

- **Handover and standing brief brought up to 0334.** Start here is Pete's
  server, which is live and waiting, then the Quantars — with an instruction to
  read `docs/P25-PLANNING.md` before proposing anything, because a Quantar links
  over V.24/HDLC and the distinction from P25-over-IP has already confused one
  conversation.

- **§8a: a capture cannot answer a question nothing varied in.** The first P25
  capture could not locate the talkgroup, because all seven transmissions were
  one radio on one talkgroup. The second was asked for in a specific order —
  talkgroup A, then B, **then back to A** — and that return is what made it a
  finding rather than a coincidence: without it a byte drifting with time looks
  exactly like a talkgroup.

  So before asking for a capture, write down which bytes are expected to change
  and arrange for them to. A capture of one steady state is worth less than a
  short capture of two states and a return, at the same cost.

  Its corollary, met the same day: **the evidence may already be in hand.** The
  poll echo was treated as one reflector's habit when the talkgroup capture had
  already shown three reflectors doing it — 78 polls, 78 identical replies, in a
  file that had been read for something else.

- Newly proven: P25 frames byte for byte, the talkgroup and source decoded and
  confirmed against the radio, and the poll interval measured on two hops with
  the echo seen on three hosts. Newly not proven: P25 against a real gateway,
  and anything about a malformed P25 frame — three captures show a correct
  implementation sending correct frames.

### Fixed

- **COLLISIONS counted the link working.** An operator asked what 20 collisions
  on the test server were, keyed up twice on the far end of its link, and the
  number went to 88 — 34 frames apiece, at the frame rate, for as long as
  anybody talked.

  `repeat` offers a group call to every QSP link including the one it arrived
  on (ADR-0051), the loop rule refuses that one, and every refusal was counted
  and rendered amber on Traffic. So the counter rose on a server whose link was
  working perfectly, which is worse than no counter: the first real collision
  arrives as a number that was already climbing, and Pete's server would have
  gone amber on its first day for doing the right thing.

  **`routing.Drop.NotAJudgement` had already classified these correctly** —
  declared, commented at length, set on exactly the right drops, and read by
  one of the two places that needed it. `core.go` consults it to decide whether
  the Motorola side still gets the frame; the counter did not. §8a's recurring
  shape, found by an operator asking what a number meant.

  The refusal is still logged. The line is how an operator sees a link is
  carrying at all, and it is what diagnosed this; it was the counting that was
  wrong, not the saying.

- **A transmission on the network side started and never ended.** `"call
  ended"` existed in `internal/ipsclink/listener.go` and nowhere else in the
  repository, so the Motorola side reported both halves of a transmission and
  the Homebrew side reported only the first — on every server, since the
  tracker was written. `observe` computed the end, published it to the console
  over SSE and wrote it to the call history, and said nothing to the journal.

  **That breaks the diagnostic this project relies on most**, in the direction
  that matters. §8a: log the same fact at two layers and read the gap. A whole
  timeslot of lost audio was found by exactly that comparison — but a missing
  end line meant nothing, so it could not mean something. Two keyups arriving
  over a link on 2026-09-12 produced a `call started` apiece and nothing after
  it, and an exchange went on whether the audio was reaching the repeater at
  all.

  Voice is info and a data burst is debug, because info for every burst is the
  seventeen-lines-per-text defect that dropped `call started` to debug for a
  data run. There is **no branch for a lost stream**: `Tracker.Update` returns
  a finished call only for a terminator, the sweep closes the rest, and
  `expireCalls` has logged those since the text work.

- **`Traffic.Collisions` said it counted contention.** It counts contention,
  the access lists, an unattached peer, deduplication, and a bridge naming an
  upstream with no links configured. The comment described one of them. The
  name is still wider than the word suggests; splitting contention out is a
  separate decision and wants a number that is actually wrong first.

- **Two health messages told an operator to edit `qsp.json` for something they
  can click.** The IPSC and P25 disabled lines said *set ipsc.enabled* and *set
  p25.enabled*, and both were written when editing the file was the only way —
  then stayed put after Network settings grew a control for each. The P25 one
  was written in the same session as the toggle.

  **A health report sending an operator to a configuration field is the console
  admitting it cannot do the thing**, which is the failure that produced the
  restart button, the Stop accepting button and the setup wizard. Both now name
  the page.

  The P25 line also carried a sentence about not being a Motorola Quantar link.
  That was written because the operator asked exactly the right question about
  which P25 was being built, and the answer went in the wrong place: a health
  line says what state a subsystem is in and what would change it, and **what a
  subsystem is not** is documentation. It lives in the panel's hint, where
  somebody is already reading about P25.

### Added

- **A gate for the general form**, because this shipped twice. Nothing may tell
  an operator to set a field the console owns, and *which fields those are* is
  taken from the program rather than a list: any top-level section with an
  `Enabled` field that has a control on the page. A new subsystem is covered the
  day it arrives.

  Scoped deliberately. Other messages name configuration paths and some are
  right — a setting with no control is still edited by hand — so widening it
  would turn a check into a list of exceptions. Comments are skipped, because
  only what QSP says to an operator counts.

### Fixed

- **P25 could be configured and not switched on.** 0331 shipped the block, the
  listener, the health check and the validator, and no page had a control — the
  operator went looking in Network settings and it was not there.

  **The fifth instance of one failure this week**: build the half that is named
  and forget the half that is called. The others were the version on the
  endpoint nothing reads, the sidebar's own list of unbuilt subsystems, a setup
  wizard nothing linked to, and four documents giving a replaced instruction.
  Every one was found by the operator using the thing.

  Network settings has a P25 panel now — enable, listen address, callsign, and
  an allow list of gateway callsigns, one per line. The panel says plainly that
  this is **P25 over IP and not a Quantar link**, and that P25 traffic does not
  reach DMR and will not, because passing IMBE through AMBE+2 would decode and
  re-encode the audio.

  The allow-list state line uses the same wording as the IPSC panel, including
  the case that catches people: **empty answers every gateway that knows the
  address.**

### Added

- **A gate that would have caught it five times.** It enumerates what the
  program can be asked — any top-level configuration section with an `Enabled`
  field is something an operator switches — and requires the console both to
  offer a control and to write the value back, because a control that cannot
  save is decoration.

  It carries one exemption with its reason recorded: the DMR listener, because a
  page that can switch off the core listener is a way to lock yourself out and
  recover by editing JSON — the failure the console exists to end, arrived at
  from the other side. An exemption list is how a gate stops being a gate, so
  anything added has to be argued for in the same place.

### Added

- **P25 over IP is wired in, and QSP is now a P25 reflector.** A `p25` block
  configures it — listen address, callsign, and an allow list of gateway
  callsigns — validated the same way IPSC is, and the listener binds at startup
  so a port already in use is an error where an operator is watching rather than
  a warning in a log.

  **It is off unless `p25.enabled`**, and the disabled message says what it is
  *not*: a P25 operator reading "P25 is off" would reasonably expect enabling it
  to link a Quantar, and it will not. A Quantar links over a V.24 daughtercard
  running HDLC, which is a different transport entirely.

- A health check reporting registered gateways, frames received, refusals with
  the most recent callsign named, and unrecognised datagrams. **No gateways is
  healthy, not degraded** — a reflector nobody has linked to is one waiting, and
  an operator who has just enabled it should not be sent looking for a fault.

### Fixed

- **`Start` served inline, which would have hung the daemon.** Listeners are
  started in sequence, so a `Start` that did not return would have stopped the
  links, the console and the scheduler from ever starting — and the symptom
  would have been a daemon that appears to come up and then does nothing, with
  no error anywhere. Caught by reading how the IPSC listener returns rather than
  by any test; there is a test now, and it calls `Start` the way the daemon does
  rather than on a goroutine, because a goroutine would have hidden it.

- **Three documents claimed P25 was unbuilt**, and the gate written yesterday
  named all three: PROJECT_MEMORY's subsystem table, `internal/protocol/doc.go`,
  and the README. That is the same staleness class §8a records four instances of
  — a decision changes, one place is updated, the rest go on saying what used to
  be true — and this is the first time a check caught it in the same patch
  rather than an operator catching it days later.

  The health report's unbuilt list lost P25 in the same patch that built it, for
  the same reason.

### Added

- **There is no P25 registration: the poll is the registration.** A third
  capture — `testdata/p25/p25-register.pcap`, taken with the systemd timer
  disabled so the service could not be restarted underneath it — shows a gateway
  announcing itself with an eleven-byte poll and the far end returning the
  **identical datagram**. Ninety-six out, ninety-six back, every 5.01 seconds,
  no login of any kind.

  That is the finding that would have been most expensive to guess at. The
  obvious assumption is that a login exists, and a state machine built for one
  that does not would have been wrong in the direction no test catches: correct
  against itself, and failing against a real gateway in a way that looks like a
  network problem.

- **`internal/p25link`: a P25 listener.** It answers a poll with the bytes it
  received — a gateway that pads its callsign differently gets its own padding
  back, because QSP does not rewrite what it carries — registers the gateway,
  and **relays voice verbatim to every other registered gateway**. ADR-0034
  arriving at a socket: what goes out is what came in.

  **The timeout is measured rather than assumed.** Three missed polls, fifteen
  seconds: one dropped datagram on a UDP path says nothing.

  Three refusals, each with a break behind it. **A refused gateway is not
  answered at all** — one that got a reply would believe it had registered and
  sit there sending voice nobody carries, which looks like a QSP fault from its
  end. **A frame is never echoed to its sender**, which would be a loop. And
  **voice from a gateway that has not polled is not carried**, because QSP does
  not know who it is and relaying it would put audio from an unidentified source
  onto somebody's repeater.

  The allow list ignores case, because 0301 shipped that defect one layer up: a
  link whose name was not lowercase could not be sent to, and refusing a station
  for its shift key would be the same mistake in a new place.

  Tested against a real UDP socket with real frames from the capture — a fake
  connection would test the handler and leave the part that has never worked
  untested. Race detector clean.

### Added

- **The P25 talkgroup and source radio are located, which unblocks routing.** A
  second capture — `testdata/p25/p25-talkgroups.pcap`, 5173 packets, none
  dropped — holds **fourteen transmissions across four talkgroups** and three
  reflector hosts, because in a P25 gateway a talkgroup is a reflector.

  | Frame 0x65, bytes 1–3 | Talkgroup |
  |---|---|
  | `0x00039D` | 925 |
  | `0x00270F` | 9999 |
  | `0x002A88` | 10888 |
  | `0x007BB8` | 31672 |

  **Talkgroup 9999 is returned to after 10888 had been used**, and that control
  is what the whole finding rests on: without it a byte drifting with time would
  look exactly like a talkgroup. The operator confirmed all four against the
  radio's own programming, so this is a confirmed decode rather than an observed
  difference.

  **Frame 0x66, bytes 1–3 is `0x2FCDEE` in every one of the fourteen** — 3132910,
  the transmitting radio. A 24-bit field holding the operator's own identifier
  exactly is not a coincidence.

  The first capture could not answer either question: every transmission was one
  radio on one talkgroup, and a field that never changes cannot be told apart
  from framing that never changes.

  Each field is read **only from the frame that carries it**. A caller asking
  every frame for the talkgroup would otherwise get whatever those bytes happen
  to be in a voice frame — which is audio, and would route a call at random. The
  sixteen-bit identifier is returned separately from the byte above it, which
  was zero throughout, so a capture showing it non-zero is a visible surprise
  rather than a talkgroup sixty-five thousand too large.

  Three breaks confirmed the decode: reading the talkgroup from the wrong frame,
  folding the high byte into it, and reading the source from the wrong frame.
  The fuzz target now calls both accessors on every accepted frame, because they
  index into the payload and a length `Parse` allows that they cannot survive
  would be a crash reachable from the network.

- **Recorded as a guess rather than a finding**: frames 0x67, 0x68 and 0x69 each
  hold three constant bytes that are neither the radio ID nor any talkgroup.
  Reed–Solomon over the Link Control is the obvious explanation and nothing
  depends on it, because QSP carries those bytes untouched either way.

### Fixed

- **A parrot recording was bounded by the clock and not by volume**, found by
  pass three of the code review. Frames were appended until thirty wall-clock
  seconds passed — but frames arrive over UDP and nothing obliges a peer to
  send them at sixty a second, so a looping hotspot can send tens of thousands
  inside those thirty seconds, and the active map holds one recording per peer.

  **Not a way in from outside**: reaching the parrot needs a registered peer
  that knows the password and transmits on the parrot talkgroup. It is a
  member's equipment misbehaving, which is the ordinary case rather than the
  adversarial one — and a bound that only holds for well-behaved senders is not
  a bound.

  Recordings are now bounded by frame count as well, derived from `MaxDuration`
  rather than configured separately, so the two cannot disagree. Three times the
  nominal count, because a frame arriving a little early is ordinary and being
  truncated for it is not.

  The test holds the clock still, so only the count can end the recording — if
  the bound is absent it does not fail slowly, it allocates until the runner
  dies. A second test sends at **twice** the rate: a first version sent at
  exactly the nominal interval, where a headroom of three and a headroom of one
  fall on the same frame and the test could not tell them apart.

### Documentation

- **The IPSC access panel was not unproven after all.** The handover recorded it
  as never loaded in a browser; it renders whenever `ipsc.enabled`, which
  production has been running for weeks, so it has been on the Access page the
  whole time. Reviewed in pass three and sound: the field names match the API,
  the JSON string-keyed name map is handled correctly, and the save path guards
  a disabled IPSC block.

  Worth recording as a lesson about the not-proven list itself: an item can stop
  being true without anybody touching it, and this one sat there for weeks
  making a sound page look like a risk.

- **The scheduler reviewed and sound.** It embeds the IANA timezone database,
  which is the trap a `scratch` container sets — without it every
  `LoadLocation` would fail on the deployment target and nowhere else. It also
  states what it does about a daylight-saving change inside a window rather than
  leaving it to be discovered.

### Added

- **Code review, pass two: the protocol boundaries.** Two of them were
  unfuzzed. `hbp`, `ipsc`, `peers`, `routing` and `access` all had a fuzz
  target; `openbridge` and `p25` did not — and `p25` was the parser written an
  hour earlier, so the newest code on the most hostile boundary had the least
  scrutiny.

  **The fuzzer found a real bug within seconds of the target existing.** A P25
  keepalive padded with NUL rather than space came back space-padded, because
  the trim accepted both and the render wrote one. Harmless in itself, and it
  breaks the rule the whole package rests on: **QSP does not rewrite bytes it
  carries.** A parser that quietly normalises is one that will eventually
  normalise something that matters. A parsed poll now renders exactly as it
  arrived, padding and all, and `NewPoll` builds one for QSP to send.

  Both P25 targets survive over a million executions. The openbridge targets
  assert what an attacker attacks: that a verified frame is exactly the bytes
  the signature covered, that signing and verifying agree about what is
  covered, and that **no input verifies under the wrong passphrase** — the last
  asserted separately, because a test that could not report a forgery would be
  a test that hid one.

  Pass one was what a stranger hits first and found the README. Pass three —
  the unloved code, the IPSC panel never loaded in a browser, the parrot, the
  scheduler — has not started.

### Added

- **A P25 voice capture, and the frame layer built from it.** Seven
  transmissions between MMDVMHost and P25Gateway with a reflector linked, every
  frame type appearing exactly 30 or 32 times — nothing dropped, which is what
  makes the frame lengths exact rather than typical. Committed as
  `testdata/p25/p25-voice.pcap`; the previous fixture held polling only, and
  `CAPTURE-REQUEST.md` had been waiting for this since August.

  **Voice arrives in logical data units of nine frames**: `0x62`–`0x6A` is LDU1,
  `0x6B`–`0x73` is LDU2, alternating until `0x80` ends the transmission. The
  keepalive is `0xF0` and a callsign padded to ten characters.

  `internal/protocol/p25` identifies a frame, checks its length exactly, and
  **carries the payload verbatim**. That is ADR-0034 having a consequence rather
  than a preference: a P25 call crosses QSP without a vocoder, so QSP has no
  reason to understand the inside of a voice frame — and every byte it would
  rebuild is a byte it could get wrong. The IPSC work found real defects in
  exactly that territory.

  All 565 frames on the inbound path round-trip byte for byte. The payload is
  copied rather than aliased, because a frame handed on while the listener
  reuses its buffer would change underneath whoever relays it and look like a
  radio fault. A type the capture never showed is refused rather than forwarded
  blind. Three breaks confirmed it: aliasing the buffer, one wrong length in the
  table, and inventing a frame type.

  **The type table is asserted in both directions** — every type the capture
  holds is known, and every type known appeared in the capture, so nothing here
  was invented.

### Fixed

- **The honest state of P25 is now recorded rather than implied.** The package
  said implementation was blocked on a capture; it now says the frame layer is
  proven and **routing is not possible yet**, because the talkgroup cannot be
  located: frames `0x66` to `0x69` each carry three bytes that were identical
  across all seven transmissions, and one radio on one talkgroup makes a
  constant field indistinguishable from constant framing.

  `CAPTURE-REQUEST.md` is rewritten around that single question — two
  talkgroups, and two radios if there is a second to hand — plus the
  registration handshake, which this capture missed because it began with the
  gateway already running.

### Documentation

- **Handover and standing brief brought up to 0325.** Start here is: use the
  console before anything else — every defect that reached an operator this week
  was found that way and none by a test.

  Three things are recorded as built and never once used: a backup download and
  a restore, a second administrator, and the restart button.

- **§8a: build the half that is named, forget the half that is called.** The
  entry §8a already had was about *fixing* — find every place a value is
  produced before changing one. The authoring version is worse, because nothing
  is broken to draw attention: the feature simply does not exist and every check
  passes. It happened four times on 2026-09-09 — the version on the wrong
  endpoint, the sidebar's own list, a wizard nothing linked to, and four
  documents giving a replaced instruction.

  So: when adding anything a caller consumes, **open the caller** — not the
  interface, not the handler, the code or page or document that must change for
  the new thing to be reachable. And when a decision changes, **grep for the old
  instruction rather than the new one**, because the search that finds what is
  now wrong is not the one anybody's fingers reach for.

- Newly recorded as proven: the setup wizard from a clean install, with no token
  field on loopback — the exemption confirmed by something other than a test.
  Newly not proven: the setup token itself, which has never been exercised by a
  person, and a second administrator.

### Fixed

- **Four documents went on telling operators to make the first account from a
  shell**, after ADR-0056 moved it into the browser. Each is the first thing
  somebody reads in its own context, and one of them is printed by a fresh
  install before anything else happens:

  - the **bootstrap message**, which a first run prints and which ended with the
    `adduser` command — the very instruction the setup wizard replaced;
  - the **container README**, whose "Create your administrator account" section
    was a shell command;
  - **SECURITY.md**, still stating that the only way an account is created is on
    the host;
  - and the **sign-in page**, corrected in 0322 but only because it was the one
    I happened to be looking at.

  All four now describe the wizard and the token, and say where to find it. The
  container README explains that a restart prints a new one, so a missed token
  costs a `docker compose restart`. `qsp adduser` survives everywhere as the
  recovery procedure for having lost every administrator, in a collapsed section
  rather than as the headline.

### Added

- **A gate against that class of staleness**, which is four instances this week
  of the same thing: a decision changes, one place is updated, and the rest go on
  saying what used to be true. It fails on the phrases that mean "your first
  account comes from a shell", each of which was really in the tree today, and
  exempts the changelog and the decision records, which are history and must be
  allowed to say what was once true.

### Fixed

- **The setup wizard was unreachable.** ADR-0056 says every path redirects to it
  until an administrator exists, and 0322 did not build the redirect — the page
  existed and nothing sent anybody there, so it was reachable only by typing the
  URL. An operator installing QSP landed on Overview with no way to learn what
  they were missing.

  **Found by installing it**, which is the only way it could have been found:
  every gate passed, the endpoint answered correctly, and the page rendered
  perfectly for anybody who already knew where it was. It is the same shape as
  the version going to the endpoint nothing reads — the half that is named built
  and the half that is called forgotten, now three times this week.

  Pages redirect; the API does not, because an XHR answered with a redirect to
  HTML is a confusing failure rather than a helpful one. The wizard and the
  stylesheets, scripts and icon it needs are exempt, or an operator gets a
  redirect loop and no idea why.

  Both halves were broken to prove the test: the redirect removed, which is what
  shipped, and the exemption removed, which loops.

### Added

- **A setup page, so the first thing an operator does is not in a terminal**
  (ADR-0056). A server with no administrator serves `/setup` and refuses it —
  404, not a message — once one exists, so somebody probing cannot tell a
  configured QSP from anything else.

  Gated by a one-time token, generated at startup, logged once, held in memory
  and never written to disk. **No token from loopback**: a request from the
  machine itself is from somebody who could read the journal anyway. So an
  ordinary single-machine install needs no terminal at all, and a server across
  a network needs one line pasted from `docker logs`.

  The sign-in page no longer tells an operator to run a command; it sends them
  to the setup page. `qsp adduser` survives as the recovery procedure for having
  lost every administrator, documented rather than displayed.

- **An Administrators block on This Server**: who exists, when they were added,
  when they last signed in, and whether they are locked out. Add, reset, remove.
  **QSP chooses the password and shows it once**, so nobody types a weak one for
  somebody else and no administrator learns another's. The last administrator
  has no Remove button at all — the server refuses it with a 409, and a button
  that always fails teaches an operator to distrust the page.

- Three audit actions: an administrator created, a password reset, an account
  removed. The password is not among them.

### Fixed

- **Caught by yesterday's gate before it shipped**: the Administrators block
  called `armed` as though it were global, and it is defined in `links.js`. The
  script would have thrown at load and taken the administration page's chrome
  with it — the exact failure that gate exists for, found by a test rather than
  by an operator.

- A test that failed on the prose describing it: the check that a refused setup
  token says nothing useful searched the whole source file and matched the
  comment explaining the rule. Scoped to the message itself.

  Each of the three security properties was then broken to prove the tests:
  trusting `X-Forwarded-For` for the loopback exemption, comparing the token
  with `==`, and treating a failed account lookup as an empty database. All
  three turn a different test red.

### Added

- **ADR-0056: the first administrator is made in a browser, with a token** —
  amending ADR-0026, which decided the opposite and gave good reasons that are
  answered rather than ignored.

  0026 rejected a browser setup page because a server reachable from the
  internet with an empty database belongs to whoever loads it first, and
  rejected a token in the journal because a log is copied into support requests.
  **Two things changed.** The console became the product: a project whose
  premise is that an operator should never need a terminal cannot require one
  for the first thing an operator does. And the objection is about *durable*
  secrets — a peer password stays valid for years, while a setup token is valid
  only while no administrator exists, which on a working server is minutes.

  So: a setup page served when no account exists and refused afterwards, gated
  by a one-time token logged once and held in memory, **with no token needed
  from loopback** — a request from the machine itself is from somebody who could
  read the token anyway, so skipping it recognises a check already passed rather
  than weakening one. `qsp adduser` survives as the documented recovery
  procedure for having lost every administrator.

- **The account management the record needs**: listing, password reset, and
  removal, with the three rules it requires. **The last administrator cannot be
  removed**, because a console able to lock an operator out of their own server
  is worse than one that refuses. **Removing an account ends its sessions** in
  one transaction, or "removed" means "removed in about a fortnight". **A reset
  clears the lockout**, because an operator resetting a password for somebody
  locked out has answered the question the lockout was asking.

- **A safeguard that could not fail, found by trying to break it.**
  `ResetPassword` called `ValidatePassword` explicitly, and removing that call
  changed no behaviour: `Hash` applies the policy itself. The line was deleted
  and the test now also asserts that the policy does reject the password it
  tries, so the assertion cannot pass vacuously.

  Three break attempts before that were themselves wrong — a compile error read
  as a pass, an edit that silently matched nothing, and an edit that removed the
  check from `CreateAccount` rather than from the function under test. All three
  are the same failure the §8a entries already name, met while checking a
  security boundary.

### Documentation

- **The README described a project three weeks out of date, and four of its
  claims were the opposite of true.** It is the first thing a stranger reads,
  and this is the first review pass before the repository is shown to anybody.

  **"No access control yet. Every connected peer receives every talkgroup any
  peer transmits on."** Access control shipped in ADR-0020 — four lists, checked
  at registration and again per destination — and a listener reachable from
  beyond the host now refuses to start without an access block. Two sections
  later the README documented the block it had just said did not exist. A club
  evaluating QSP for a public instance would have read paragraph one and left.

  **"Every endpoint is read-only. QSP exposes nothing that changes state until
  authorisation is designed."** There are fourteen write endpoints and an
  authentication package. This was the most misleading sentence in the file.

  **"No link has yet run against a real far end."** QSP-to-QSP linking has run
  on air in both directions for days, and a link can be offered, accepted,
  refused and readdressed from the console.

  **"What has never happened is two physical hotspots connected to one
  instance."** Production carries a hotspot, a Motorola repeater over IPSC, and
  peers in two other states.

  **"This build has no SQL driver registered."** `cmd/qsp` imports it; a normal
  build persists.

- **IPSC was not mentioned anywhere in the README**, and it is arguably the most
  compelling thing QSP has for a club with real repeaters. Nor was the console,
  which is the point of the project. Both are now in the status block.

- **The only documented install was `go build`**, which a non-developer cannot
  follow — while ADR-0048 exists precisely so they can, and the container path
  is how the author's own test server runs. Docker is now the first install and
  building from source the second. The Go requirement said 1.22; `go.mod`
  requires 1.27, so somebody on 1.22 got a toolchain error rather than an
  answer.

  Every path and flag the rewrite names was checked to exist first, since a
  README naming a file it has not got is the defect being fixed.

### Documentation

- **The history was rewritten and force-pushed**, removing a product name from
  every commit, message and path. 325 commits, verified three ways in a clone
  before anything touched GitHub: no occurrence in any blob, any commit message,
  or any tree path. Both servers and the working repository are on the new
  history; nothing else has a copy.

  **The handover now says so at the top**, because every commit hash recorded in
  it and in this changelog predates the rewrite and no longer resolves. They are
  a record of what happened rather than something to look up.

- **§8a: a rule written into a test does not reach the shell.** A gate was
  written that morning to keep the name out of the repository, carefully word
  bounded on both sides because an earlier draft had matched `func bridgeState`
  and because it must never see the IPSC bridge package. An hour later, three
  consecutive ad-hoc searches verifying the rewrite made exactly that mistake
  and reported a clean rewrite as dirty — on an operation that cannot be undone.

  A test encodes a rule; a command typed afterwards does not inherit it. When a
  check exists for something, reuse its expression rather than writing a fresh
  one from memory.

- Both of those checks then fired on the first draft of the section describing
  them — one on the search pattern quoted literally, one on a path written with
  an ellipsis. Neither was weakened; the paragraph describes the pattern instead
  of spelling it.

- Verified rather than added: the handover already records that the test server
  cannot authenticate to GitHub and is always updated by bundle.

### Changed

- **The repository names no competitor.** Every mention is gone — from the
  README, both blueprints, the standing brief, PROJECT_MEMORY, eleven decision
  records and this changelog's own history. **No Go source ever mentioned it**;
  the apparent hits were the `ipscbridge` package name, which is untouched, as
  is the `Bridge` configuration type.

  **The reasoning those mentions carried was kept and reworded, not deleted.**
  ADR-0031 explains why a fingerprint uses fields that already exist: a frame
  must stay parseable by whatever relays it at the far end of somebody else's
  network. That constraint is the whole justification for the rule, and it
  survives without a vendor named. So does *QSP's routing model is the
  commercial one, not BrandMeister's*, which is the single sentence explaining
  why `enabled`, `schedule` and `triggers` exist.

  A blind find-and-replace to "Bridge" was considered and refused: `Bridge` is
  already a configuration type, a package and a console page in this project, so
  it would have put confusing sentences into eleven records to avoid a name.

- **The parity document is now `docs/CAPABILITIES.md`**, and correcting it
  mattered more than renaming it. It called IPSC missing, private calls
  untested, outbound peer mode unbuilt and a vocoder planned — every one of
  those wrong now. Its vocabulary section existed only to map one product's
  nouns onto QSP's, so it went with the name.

### Added

- **A gate against the name returning.** It reads every source and documentation
  file in the repository and fails on the product name in any spelling. Word
  bounded on both sides, because an earlier version matched `func bridgeState` —
  the *c* of `func`, a space, then `bridge` — and must never see `ipscbridge`,
  where the *c* is preceded by an *s*. Both breaks were checked: the name back
  in the README, and back in a Go comment.

### Added

- **Two more checks on the console's JavaScript**, both reconstructing defects
  that shipped this week rather than defects imagined for the occasion.

  **An element a script reaches for must exist on the pages that load it.**
  `getElementById` returns null and the script carries on, so the feature
  silently does nothing — which is exactly how the version arrived: the markup
  was renamed from `brand-version` to `nav-version` while `nav.js` still asked
  for the old id, and the sidebar stayed empty through a correct build and a
  correct deploy. Restoring that rename turns it red on eight pages.

  **An endpoint a script calls must be one the server registers.** Every route
  is enumerable and every fetch is a literal, so the two can be compared. A path
  built by concatenation is matched only as far as the fixed part of a route
  that has a wildcard; everywhere else the comparison is exact — **the first
  version compared prefixes in both directions and accepted
  `/api/admin/callsign` against the registered `/api/admin/callsigns`**, which
  is the precise failure it exists to catch. A one-letter typo and a renamed
  route now both turn it red.

  Both needed teaching about ids a script creates rather than finds — the
  sign-out button and the IPSC access fields are written into markup by the
  scripts that then look them up. A check that could not see those would be one
  nobody could keep green.

  That is three checks on about 1,500 lines that had none until yesterday. The
  gate chain is Go and reads no JavaScript, and every console defect this week
  reached an operator's screen.

### Documentation

- **Corrected: QSP speaks AMBE_AUDIO to a transcoder, not USRP.** The Zello
  research recorded in 0310 concluded correctly that QSP must never contain a
  vocoder, and then recommended a protocol that requires one — **USRP carries 8
  kHz PCM**, so anything speaking it has already decoded the audio.

  Analog_Bridge has two sides: `[AMBE_AUDIO]` carries TLV frames to and from an
  `xx_Bridge` — MMDVM, Quantar, HB or IPSC — and `[USRP]` carries PCM to AllStar
  or another Analog_Bridge. QSP's side is the first; USRP is the far side and
  QSP never touches it. The answer was one stanza further into a document the
  research had already read.

  **The dongle is needed either way** and none of the hardware advice changes:
  it is the only part of the chain that cannot be replaced by software this
  project can legally ship.

  And nothing needs building to try the chain. One of those bridges is HB —
  homebrew — and QSP is a homebrew master, so MMDVM_Bridge registers with it
  exactly as a hotspot does. What QSP needs meanwhile is a DMR ID in the
  registration list and a password, both from the console.

  §8a gains the check that would have caught it: **read a recommendation against
  the constraint it was written under.** If the constraint is "this program never
  does X" and the recommendation requires X, the recommendation is wrong however
  well it is argued — and this one was argued at length in both directions,
  which is what made it convincing.

### Documentation

- **Handover and standing brief brought up to 0315.** The head names both
  servers at 0.1.156 with a warning to check, because four deploys today did not
  take; `origin/main` is behind by everything from 0303 and wants pushing.

- **Start here is now: look at the console before anything else.** Three defects
  shipped on 2026-09-09 through a clean gate chain and a correct deploy, and all
  three were found by an operator looking at a page. That is the strongest
  available evidence about where to spend the first ten minutes of a session.

- The Zello decision is recorded where the next session will find it: QSP speaks
  USRP and never contains a vocoder, an external transcoder with an AMBE dongle
  does the codec work, and the chain may be testable through MMDVM_Bridge and
  Analog_Bridge before any QSP code exists.

- Three deferred-by-decision items are written down as deferred rather than
  left to read as forgotten: private calls across a link, a radio's callsign
  crossing one, and defaulting the callsign lookup on — the last of which
  requires relaxing a validation rule, which is why it was not done.

- **Newly recorded as not proven**: a restore, a backup download, and the
  console's JavaScript beyond the one check written today.

### Fixed

- **The console chrome was broken by 0313: no administration group on any
  page.** A sequence of edits to `nav.js` deleted `render` while leaving
  `render()` called at the top of the file, so the script threw a
  ReferenceError at load and stopped. Everything it does — revealing the
  administration section, showing who is signed in, the version — went with it,
  and the page looked like a permissions problem.

  `gofmt`, `go vet`, `staticcheck` and every Go test passed, because none of
  them reads JavaScript. The console has 434 lines of it in one file and about
  1,500 across the directory, and until now nothing checked any of it.

  `nav.js` is rebuilt from the last known-good copy with the version change
  reapplied, rather than repaired in place — the file had been through four
  pattern-matching edits in a row and repairing it would have been a fifth.

### Added

- **A gate for console scripts that call functions they do not define.** It
  looks for identifiers called like functions, ignores anything reached through
  a dot, named by the language or the browser, or arriving as a parameter, and
  asks whether the file defines the rest. Deleting `render` again turns it red,
  which was checked.

  Not a parser, and it does not need to be: it stops the one failure that takes
  a whole page's chrome down silently, in a language the rest of the gate chain
  cannot see at all.

### Changed

- **The version reads "Version 0.1.155" at the foot of the navigation**, where
  the "Not yet built" section used to be. The first attempt put it under the
  brand at the top, which is not where the operator looked and not where the
  space had opened up.

  Plain text rather than a link: it is a fact about the server, not somewhere to
  go, and a link at the foot of a sidebar reads as one more destination.
  Labelled, because a bare number there is a number.

  **Shown to everybody, signed in or not.** Withholding it from an anonymous
  visitor was the safer default and was the operator's call to overrule: the
  version is read constantly and a console that answers only after a sign-in
  answers a moment too late. The cost — somebody probing learns the exact build
  — is a judgement about who can reach this console rather than about the field,
  and it is written down where the decision lives rather than argued each time.

  A styling bug went with it: `display: inline-block` on the old element
  overrode the `hidden` attribute, so a signed-out console would have rendered
  an empty link rather than nothing. Text has no such rule.

### Fixed

- **The version was returned by the endpoint nothing reads.** 0310 put it on the
  login response, which the console chrome asks once, instead of on the session
  response, which it asks on every page load. So the sidebar stayed empty
  through a correct build, a correct deploy and a correct version check — three
  things that were all true and none of which was looking at the one that was
  not.

  **This is §8a's "fix the half that is called, not the half that is named",
  recorded the same morning and repeated within hours.** The rule was followed
  when reading somebody else's code and forgotten when writing new code, which
  is worth knowing about the rule: it was written as a debugging habit and it is
  needed as an authoring one.

  The lesson it adds: **asserting a field is set is not the same as asserting
  the caller receives it.** The test drives `/api/session` — the request the
  console actually makes — signed out and signed in, and putting the value back
  on the login response turns it red.

### Fixed

- **The vocoder pool was still in the sidebar after being removed everywhere
  else.** 0310 took it out of the health report and out of the unbuilt-subsystem
  list, deleted its package, and did not touch the console's markup — where a
  hand-written "Not yet built" section listed it. The operator deployed, hard
  reset the browser, checked the version, and still saw it.

  **The list existed in two places**, one enumerable by the program and one
  typed by hand, and only one was edited. That is the shape §8a already records,
  and the reason this defect survived a correct deploy and a correct version
  check is that neither of them was looking at the disagreement.

  The section is gone — it held only the vocoder, so P25 and the connectors were
  never in the sidebar at all — along with the phase-badge styles nothing else
  used. And a gate now cross-checks the console's markup against
  `unbuiltSubsystems`: the navigation may name a planned subsystem only while
  this build still calls it unbuilt. Putting the entry back turns it red.

### Removed

- **The vocoder pool is gone, and it was never going to be built.** QSP does not
  decode audio: it copies vocoder payloads and never inspects them, which is why
  DMR to DMR over homebrew, OpenBridge or IPSC needs no codec at all — and a
  large part of why it is fast and legally uncomplicated.

  Crossing codecs is what needs one, and in this hobby that means a hardware
  AMBE dongle behind a transcoder, not a package in this repository. So the pool
  belonged to the connectors that need it rather than to QSP: AllStar, Zello and
  EchoLink now each say in the health report that they need an external
  transcoder with an AMBE dongle, and the empty vocoder package is deleted. Its
  own doc comment said it existed so the boundary would be reviewed before code
  was written — the review happened, and the answer was no.

  Researched rather than assumed. Zello's Channel API is a small WebSocket
  protocol carrying Opus; the established path from a radio network is USRP,
  which is UDP carrying 8 kHz signed 16-bit PCM and needs no codec. So the
  connector QSP will eventually write is **USRP**, and `asl-zello-bridge` or
  DVSwitch does the Opus half. Cheap AMBE-3000 dongles cover DMR and P25 Phase
  2; P25 Phase 1 uses IMBE and needs DVSI's own far more expensive unit, which
  is a decision that can wait because P25-to-P25 relaying needs no transcoding
  at all.

### Added

- **The version is in the sidebar of every page.** It lived in a startup log
  line and, since 0305, on the administration page — so "what is actually
  running here", asked after every deploy, meant a terminal or a click. An
  operator read it out of `journalctl` for two days.

  It rides on the session request the console chrome already makes, so there is
  no second fetch and one source for the value, and it is shown only to somebody
  signed in — for the same reason the administration group is hidden from an
  anonymous visitor. It links to `/server`, because noticing the version is
  usually the moment somebody wants the page that explains the rest.

### Documentation

- **OpenBridge is recorded as narrowed to foreign networks**, which it already
  was in practice. ADR-0051 and ADR-0052 narrowed it, the console can no longer
  create a QSP-to-QSP OpenBridge link, and 0308 retired the direction lists. The
  record still said *Proposed* while three later records amended it. Nothing was
  refactored: the item was already done, and inventing work to match the size of
  the heading would have been the wrong answer.

- **An unreachable state removed from the administration page.** It reported a
  callsign lookup that was on and could not run, and `config.Validate` refuses
  that combination — so no server can hold it, the branch rendered nothing, and
  the test covering it asserted against a struct built by hand. A state
  prevented by validation does not also need reporting. Seventh test that could
  not fail; the replacement drives the validator, which is what makes the claim
  true.

- **§8a: check what a deletion would break before deciding it is small.**
  Removing two fields nothing read would have stopped every server holding a
  configuration that mentioned them, at the next restart rather than at the
  change. The check was one grep and one look at `Load`. The question is what
  happens to a document already written that contains the field, and the answer
  is in how it is parsed rather than in how it is used — "nothing reads it"
  answers the wrong question.

- Handover and standing brief brought up to 0309. Start here is Pete's server,
  which nothing now blocks; the two answers he owes are whether he can get UDP
  62031 reachable without CGNAT, and which DMR ID this server should present.
  He listens and this server dials, which makes him the offering side and
  exercises the accept form from the direction it has never run.

- Corrected from 0308's commit message: **production never held the retired
  fields** — only the test server did. The claim that both servers held them was
  wrong, and the risk was real on one machine rather than two.

### Removed

- **`Export` and `Import` are gone, and retiring a configuration field is now
  possible at all.** Deleting either from the Go struct would have made every
  configuration already written unparseable — `Load` refuses unknown fields,
  deliberately, and both were declared without `omitempty` so every save wrote
  them. Both of this project's servers held them. **The failure would have
  arrived at a restart, long after the change that caused it.**

  So `Load` now strips fields QSP has deliberately removed, listed by path in
  `retired.go`. They are dropped rather than migrated: these decided nothing, so
  there is no new home for a value that never had one, and the next save writes
  the document without them. **It is not a way to tolerate a typo** — anything
  not on the list is still refused, which is the whole point of the rule it
  preserves — and retirement is by path rather than by name, so a field called
  `export` somewhere else is not silently dropped.

  Neither list ever routed a frame. No code read them to move traffic; a bridge
  naming the link carried it, and always had. Three tests that carefully checked
  talkgroup numbers and timeslots inside them went with the fields: a whole
  family of assertions about a setting that decided none of the behaviour it
  described.

  The shipped examples no longer contain them either. They load without, but an
  example teaching a field that does not exist is worse than no example.

- **The mechanism silently did nothing on its first run**, which is the failure
  it exists to prevent, one layer up. `dmr.upstreams[].export` splits on dots
  into three segments with the brackets attached to `upstreams`, and the first
  version looked for a bare `[]` segment that never appeared — so nothing was
  stripped and the shipped examples stopped loading. Caught by the example
  fixtures rather than by reading it.

### Added

- **Backup and restore, ADR-0054 built.** A server's configuration existed in
  one place — the box it runs on — and a failed disk took the links, the access
  lists, the bridges and the identifier with it. The first thing anybody says
  helping a stranger is *send me your configuration*, and there was no way to.

  **The export carries no secret**, which is what makes it safe to email, keep
  with other files, or send to somebody helping. So it **lists the credentials
  it cannot carry**, by the thing that needs each one and with the fix beside
  it, and the file answers that on its own without being imported. A naively
  restored server comes up with every link configured, every link unable to log
  in, and a page reporting them as configured and not open — which reads as a
  network fault and is not one.

  **An import is asked twice.** The first answer says what it would do: the date
  the backup was taken, the credentials it cannot bring back, and what taking
  its identifier means. **Replacement or clone is the operator's answer, not
  QSP's assumption** — two servers claiming one identity is a collision that
  fails silently, and QSP cannot see the other machine, so it asks rather than
  pretending to check.

  An export from a newer QSP is refused outright with both versions named.
  Importing three-quarters of a configuration is worse than importing none: the
  missing quarter is invisible and the operator believes they restored a server.

  The console's own listening address is deliberately not restored. It belongs
  to the machine rather than to the configuration being carried, and a restored
  server that cannot bind is discovered when the console stops answering.

- **`Export` and `Import` were not removed, and the reason is worth recording.**
  `config.Load` refuses unknown fields — deliberately, so a typo cannot leave a
  default silently in place — and both fields are declared without `omitempty`,
  so every save writes them. Deleting the struct fields would make every
  existing configuration unparseable and stop both of this project's servers on
  their next restart. Retiring a configuration field needs a mechanism that does
  not exist yet, in the one code path every server's ability to start depends
  on. It gets its own patch, after this one, and it is safer with a backup
  format in place.

- Two tests that were not testing what they claimed, both caught by breaking
  them: the checklist's stable order was asserted nowhere, so reversing the list
  passed; and the administration page's "one editable setting" rule counted
  every input on the page and fired on the restore box, which is a field an
  operator types into to perform an act rather than a setting the server stores.
  Both are now scoped to the block the rule is about.

### Fixed

- **The restart control is always on the administration page**, not only when
  something is waiting. The Links page rule — a restart appears beside the
  message asking for one, because a button next to a status row is a slip away
  from being pressed — was applied to a page where it does not hold. This page
  is where the acts belonging to the whole server live, and where an operator
  comes looking for a restart whether or not a setting is pending; hiding it
  sends them to find a terminal, which is the failure the page exists to end.

  The operator asked for exactly this when the page was specified, and a rule
  carried over from another context overrode it. **The rule was right where it
  was written and wrong where it was applied**, which is the shape §8a already
  records.

  Asserted per branch rather than once: a version offering the control on two of
  `renderAgreement`'s three paths would pass a single check and still send
  somebody to a terminal from the third.

### Added

- **An administration page, ADR-0055 built.** `/server` in the console, one
  endpoint behind it, and four of the record's five blocks — backup and restore
  lands when ADR-0054 is built.

  **Identity**: display name, callsign, version, uptime, and the truncated
  server identifier. The version was read out of `journalctl` all of the
  previous evening because there was nowhere on a page to look; the identifier
  appeared in one log line that scrolled away.

  **Agreement** is the block that earns the page: does the running process match
  its saved configuration, and what differs. `configManager` now remembers the
  configuration it started with, so the answer is *everything the running server
  is not yet doing* rather than what the last save happened to change. Before
  this it was a sentence beside whichever link was saved last, and nothing
  anywhere added them up — it cost three round trips in one evening.

  **Services** reads the health report rather than recomputing it. Health stays
  the machine-readable subsystem check and this page is the operator-facing view
  of the same facts; two sources would be two things that drift.

  **Callsign lookup** is the one setting the page edits, under the rule that a
  page may edit a setting when it is the page that reports the problem. Enabling
  it without a contact address is refused rather than saved: the registry asks
  automated clients to identify themselves, so a lookup with no contact never
  runs, and a stored setting that says on and does nothing is the shape §7
  forbids.

  Uptime is shown with the start time beside it — a server restarted four
  minutes ago is correct and reads as a fault without it. The restart button
  appears only where the page has just said a restart is waiting, and arms on
  the first click.

  **A test counts the page's inputs.** Crude on purpose: every field added here
  has to be argued for against the record, and a test that only checked the
  callsign fields existed would not notice a fifth arriving beside them.

- Two console gates caught this as it was written, both correctly: the
  no-vendoring script allowlist, which is what ADR-0025's no-dependency
  guarantee rests on, and the rule that every class a page uses must be defined
  by a stylesheet that page loads. The one new class went into `console.css`
  rather than a new sheet.

### Documentation

- **Handover, standing brief and §8a brought up to 0303.** The head names both
  servers on 0.1.144, `origin/main` at `afd6233`, and the first copy of this
  work off the two machines. Start here is the administration page, then the
  callsign lookup default, then removing `Export` and `Import`, then backup and
  restore.

- **§8a: fix the half that is called, not the half that is named.** A QSP link
  was offered the OpenBridge port; the fix went on the fallback used when the
  request arrives with an empty address, which the console never sends because
  it prefills the box from a different function. The corrected code was
  unreachable and the patch's own tests passed. **The hazard had been written
  into the handover's loose threads four patches earlier** — writing it down was
  not enough, because the second place the value lived was never looked for. So:
  grep for the *value* before changing any of the places that produce it, since
  a grep for the function you are about to edit finds only the one you already
  know about.

  Its other half from the same night: a link whose name was not lowercase could
  not be sent to, because one map served two questions — "is this a QSP link",
  which must ignore case, and "what name is this addressed by", which must not.
  **Ask what each reader needs before storing one form of anything.**

- Recorded as proven: a link agreed entirely from a console and carrying audio
  both ways; two servers generating distinct identifiers that survive a restart;
  production coming back from a clean exit after the `Restart=always` drop-in.
  Recorded as not proven: the identity packet against an older QSP, a restart
  from the console, and a callsign crossing a link.

- **A radio's callsign does not cross a link**, recorded as a loose thread. The
  server that hears a radio directly knows its callsign because the station said
  so at login — the strongest claim available — and discards it at the link,
  leaving the far end to guess from a downloaded database. `QSPI` is where it
  would travel. Not done, because whether an asserted callsign should beat a
  fresh database is a real question.

### Documentation

- **ADR-0055: an administration page answers questions, and is not a settings
  dump.** Several defects found on 2026-09-08 existed because nothing could show
  them: a server's identifier appears in one log line that scrolls away, the
  callsign lookup was off on one server and on on the other with nothing saying
  so, the two machines had different restart policies the console knew nothing
  about, and the version was read out of `journalctl` all evening because there
  was nowhere on the page to look.

  The cause is not any one omission — this project has built capability faster
  than visibility into capability, and both buttons added that session came from
  an operator noticing a gap rather than from the design anticipating it.

  Five blocks: **this server** (name, callsign, truncated identifier, version,
  uptime), **agreement** (does the running server match its configuration, and
  what differs — the state that bit three times in one evening and is reported
  only in passing), **services**, **backup and restore**, which has no home
  anywhere else, and the **callsign lookup** toggle.

  **The rule that keeps it from becoming a settings dump**: a page may edit a
  setting when it is the page that reports the problem — and, binding harder,
  if it is not reporting a problem with a setting it does not get to edit it.
  "It is administration, so it belongs on the administration page" is not a
  justification.

  The `ui-ux-pro-max` design system was consulted and its landing-page pattern
  rejected: oversized type and `clamp(3rem, 10vw, 12rem)` headlines describe a
  marketing page for an operations product, not an operations page. Its
  typography recommendation is already what the console uses. What it does bind
  is recorded: 4.5:1 contrast, visible focus rings, 44×44px touch targets,
  confirmation before disruptive actions, loading then success or failure,
  labels rather than placeholders, and no emoji as icons.

  Nothing is built. The record exists to be argued with first.

### Added

- **The accept form suggests a link name from the invitation.** An operator
  typed "QSP Test Server" into that box — a reasonable thing to type, and also
  the name of their own server, so a link to somebody else's ended up named
  after theirs. The console cannot rename a link, so the only way back was
  hand-editing JSON on the server; and the capitals broke audio outright,
  because the routing core addressed the lowercased form while the upstream
  registry held the configured one.

  The page now reads the pasted invitation and fills the box with the far end's
  display name reduced to lower case, digits and hyphens — safe as a file name
  and as a routing target. **Only into an empty box**: a suggestion that
  overwrites what somebody typed is not a suggestion. The note says it becomes a
  file name and cannot be changed later without editing the configuration.

  Chosen over adding a rename: stopping a bad name being created is less code
  than making one repairable, and the operator sees the right answer at the
  moment they would otherwise invent one.

### Fixed

- **A link whose name was not already lowercase could not be sent to.** The
  routing core stored QSP link names lowercased and built repeat targets from
  that key, while the upstream registry looks a link up by the name in the
  configuration. So `route` addressed `qsp test server`, the registry held
  `QSP Test Server`, and every frame was refused:

  ```
  cannot send a frame upstream upstream="qsp test server"
  error="upstream: no link named \"QSP Test Server\" is configured"
  ```

  **Audio crossed one way and not the other, and the link reported itself
  healthy throughout.** The direction that works never looks a name up — a frame
  arriving from a link is delivered to peers — so only transmitting *into* the
  link failed. Every link before this happened to be named in lowercase, which
  is why it took until a link the accept form named after a network to surface.

  The map now keys on the lowercased name and stores the configured one: the key
  answers "is this a QSP link", which must ignore case because the loop rule
  compares against a name from elsewhere, and the value is what a target is
  built from, which must match the configuration exactly. Two questions were
  being asked of one value and they disagreed.

  Found on 2026-09-09 by keying a Motorola repeater into a link that carried in
  the other direction. No test would have caught it: both names were valid, the
  configuration was correct, and the link's own status was green.

- Verified rather than assumed while fixing it: two links whose names differ
  only by case were already refused by `config.Validate`, which compares them
  case-insensitively. Nothing to add there.

### Added

- **The Links page can restart QSP.** It told an operator to in four places and
  could not do it: an upstream is built once at startup, so a link written
  through the accept form carries nothing until the process comes back, and the
  answer was to find a terminal and know whether that machine is systemd or
  Docker Compose. The page knows neither, and an operator on a phone has
  neither. Same rule as the Stop accepting button — an instruction a page gives
  is one it should be able to carry out.

  **It does not restart QSP, and says so.** QSP exits and whatever supervises it
  starts it again; it cannot see its own supervisor from inside, so the note
  says what happens and names the case where the machine has nothing set to
  start it and the server stays down. Exiting uses the ordinary signal path, so
  the audit record, the shutdown timeout and every subsystem's close run exactly
  as they do for `systemctl restart` — a restart that unwound differently from a
  stop would be a second shutdown path to keep true.

  Two clicks, like Remove and Stop accepting, because it drops every hotspot and
  link. Shown **only** where the page has just said a restart is needed, and the
  flag is recomputed on every render so a button never outlives its reason. The
  response leaves before the process does: exiting inside the handler closes the
  connection first, and an operator who believes a restart failed presses the
  button again.

- A sixth test that could not fail, caught before it shipped: the note test
  built its own copy of the message and asserted about the copy. It reads the
  constant the handler sends, and changing that message to promise the server
  comes back turns it red.

### Fixed

- **The wrong port shipped again, because the fix was on the half nothing
  calls.** 0292 gave a QSP offer its own address default and put it on the
  *fallback* used when the request arrives with an empty address — which the
  console never sends, because it prefills the box from `/api/links`, and that
  prefill still came from the OpenBridge helper with 62045 hardcoded. The
  corrected function was unreachable. A link offered from a server running the
  fix was still written `qsp.hopto.me:62045`.

  The page now gets two suggestions and picks by the kind of link being offered,
  replacing its own earlier suggestion when the kind changes and leaving alone
  anything the operator typed. **The handover named this exact hazard as a loose
  thread** — two functions naming the same idea differently — four patches
  before it produced the same defect a second time.

- **The offer form never said which end ends up dialling.** An operator read
  "offer a peering" as "set up the link from here", which is the natural reading
  and the opposite of what it does: offering a QSP link means this server
  listens and the other one dials, and the link itself is written on their
  server when they accept. Nothing appeared here after offering, because nothing
  was meant to. It cost a restart and a round trip. The form now says so, and
  says how to make this server dial instead.

- A console assertion was line-scoped and an expression spanned two lines, so
  the test passed against code that had the defect. Scoped to the function
  instead, which is the unit the rule is about.

### Added

- **A server generates its own identifier, and announces it (ADR-0053).** 128
  bits from `crypto/rand` at first run, hex, stored in `server.identifier`,
  never changed — unique without a coordinator, which is the one property no
  issued number has and what ADR-0052 rule 2 requires of a network with no
  headquarters.

  **It is opaque and exactly one function knows its shape.** `ValidIdentifier`
  checks length and hex and nothing else: no prefix, no version digit, no
  meaning. Everything else compares it for equality. That is what keeps the
  likely next generation — a public-key fingerprint, since a random number
  proves nothing about who generated it — a generation change rather than a
  redesign.

  It rides in the `QSPI` identity packet as `server_id`, so a link learns who
  the far end is rather than only what it calls itself. Empty from a server
  older than this, which is a neighbour that cannot yet say rather than an
  error.

  **Generated at startup, not only at first run.** The bootstrap writes a
  configuration only where none exists, which is never true of a server already
  running — so an identifier added to the defaults would never have reached
  either of this project's own servers. A malformed one is refused loudly and
  never replaced: replacing it would silently make a server a stranger to every
  neighbour that already knows it. An instance that cannot write its
  configuration warns and runs without one rather than refusing to start.

- **A forward-compatibility test caught its own premise expiring.** The test
  that proves an identity packet ignores fields this build does not know used
  `server_id` as its unknown field — and `server_id` stopped being unknown the
  moment ADR-0053 was built, so the test failed. It now uses a key fingerprint,
  which is the next field this packet is expected to grow. Exactly the shape
  §8a records: a claim that was true when written and stopped being so.

### Added

- **A server now says what it is to a server that dials it.** ADR-0052 rule 3
  required it and registration only carried it one way: the dialling side
  announces a callsign, a network and a software string in its configuration and
  receives four bytes and an ID back. So the listening server knew its neighbour
  and the dialling server knew an address — the same asymmetry ADR-0051 called
  invisible, one layer up.

  A new message, tag `QSPI`, sent after the `RPTACK` rather than instead of it.
  **It is QSP's own and not HBP**: every other tag in that package was observed
  in a capture and implemented from what was seen, and this one is an extension.

  Three things make sending it safe. It goes only to a peer whose package ID
  marks it a QSP link, so a hotspot never receives one. An older QSP that does
  not know the tag reports an unparseable datagram as a note and keeps the link,
  because `Link.Receive` treats a parse failure as something to mention rather
  than something to fail over. And the payload is JSON with **unknown fields
  ignored** — the opposite of the rule for an invitation token, and for the
  reason that a token is read once by a human pasting it while this is read on
  every link by software that may be older than the server sending it. ADR-0053
  puts a server identifier in this packet next.

  An outbound link's row now shows the far end's display name and version where
  it showed an address. Everything in it is a claim: announced, unverified, and
  deciding nothing about what this server carries.

- **A test that could not fail, caught before it shipped, for the fifth time.**
  The first version of the hotspot-versus-link test defined its own predicate
  and then asserted about the predicate. It now drives a real handshake through
  the master and reads the responses: answering every peer, or sending the
  identity ahead of the ACK, each turn a different test red.

### Documentation

- **ADR-0054: a backup restores a server, not its secrets.** A server's
  configuration exists in one place — the box it runs on — and a failed disk
  takes the links, the access lists, the bridges and the identifier with it.
  Tolerable while every server belongs to the operator who built it; not once
  somebody else is running one, because the first thing anybody says helping a
  stranger is *send me your configuration*, and there is no way to.

  **The obvious design is wrong, which is why it is written down before somebody
  builds it.** Export the configuration, import it on the new box, and you get
  back every link and no credential at all: ADR-0012 deliberately keeps secrets
  in files beside the configuration rather than inside it, so that a document
  which is versioned, diffed, shown in a console and copied about never holds a
  password. Three fields point at secrets rather than containing them. A naively
  restored server comes up with every link configured, every link unable to log
  in, and a page reporting them as configured and not open — which looks exactly
  like a network fault and is not one.

  So the export carries configuration and the identifier and no secrets, and
  **names the credentials it cannot carry**, by the thing that needs each one.
  An import reports each link as awaiting a credential rather than as broken,
  with the action beside it: for a QSP link that action already exists and is
  two clicks, because the offering side reissues a password and an access-list
  entry in one act.

  The identifier travels, because ADR-0053 requires it — without it a restored
  server is a stranger to every neighbour. **But an import is a replacement, not
  a clone**, and it says so and asks the operator to confirm the original is not
  still running, because QSP cannot see the other machine and will not imply a
  check it did not make. Two servers holding one identifier is the collision
  class this project has met repeatedly, and every instance failed silently.

  An older export migrates. A newer one is refused outright with both versions
  named, because importing three-quarters of a configuration is worse than
  importing none: the missing quarter is invisible and the operator believes
  they have restored a server.

  An encrypted export carrying secrets is rejected — it makes every copy of the
  backup a credential and needs a passphrase stored on the machine that just
  died. Nothing is built; the record exists to be argued with first.

### Documentation

- **ADR-0053: a server has three names, and they do different jobs.** Answers
  the question ADR-0052 left open, and it was stuck because it was the wrong
  question. "Is a DMR ID good enough as an identity?" assumes one number should
  do every naming job a server has, and a DMR ID is a *login*: a station
  presents it at registration, the far end looks up a password for it, and a
  hotspot's ID does the same thing in the same packets.

  A credential wants to be per link, revocable and freely reissued. A name wants
  to be one per server, permanent, and never reissued to anybody else. So:

  - an **identifier** generated at first run, 128 opaque bits, never changed,
    never parsed, and shown only where identity is the actual question;
  - a **display name** the operator chooses and may change — `KD9EJA-01` after
    the packet and APRS convention, or `qsp-server-tx` — which both consoles
    head a link with, and which no code may parse;
  - the **DMR ID**, unchanged, as the per-link login 0288 already built.

  Three facts from running the thing settled it: `config.Validate` refuses two
  links sharing a `repeater_id`, so ten neighbours means ten IDs from a pool
  sized for people; a DMR ID is issued to an operator and a server outlives the
  person who registered it; and `3132912` answers no question an administrator
  actually asks when they look at a page.

  **The part that cannot be fixed later** is that the identifier is opaque from
  the first day, because the next generation of it is probably a public-key
  fingerprint — ADR-0052 rule 4 already records that anything a neighbour
  announces can be false, and a random number proves nothing about who generated
  it. Opaque now makes that a generation change; anything that parses it makes
  it a redesign.

  Callsigns are rejected as the identifier and kept as the display name, because
  they are reassigned: a silent key's call is reissued and vanity calls change
  hands. A registry of any kind is rejected, including one QSP runs, because it
  would make QSP something to be admitted to.

  Nothing is built yet. The record exists to be argued with before code.

### Fixed

- **An inbound link's counters were a dash because nothing counted them.** A
  link this server dialled runs through an upstream transport, which counts what
  it sends and receives; a link that dialled *in* is a peer registration, and
  the peer table knew only that it was connected and when it was last heard.
  0284 made the page print a dash rather than a zero, which was honest — but a
  dash is a placeholder, and the two ends of one link could not be compared at
  all.

  The master now counts per peer: received after the access checks, so it means
  traffic this server took rather than datagrams that arrived; sent on a write
  that succeeded, because a frame that failed to send is not one the far end
  got; and refused on every refused frame rather than once per transmission,
  since a link refusing four hundred and a link refusing one are different
  situations. The page chooses between a number and a dash by asking whether
  anything counted, not by which direction the link was dialled — that was a
  proxy for the same question and stopped being one.

- **`LAST HEARD` measured two different things under one heading.** Production
  read `0s ago` and the test server `44s ago` for the same link at the same
  moment: one was timing keepalives, which never grow old on a live
  registration, and the other traffic. Both true, and the pair reads as one end
  having gone deaf. A peer now records when a frame was last accepted from it,
  distinct from the keepalive clock.

- **A link was headed with the wrong server's name.** ADR-0052 rule 2 says both
  consoles show a link with the same name, and the page satisfied it literally
  and got it wrong: the heading was the local label, which is whatever the
  *dialling* administrator called their own configuration block — so the
  listening server displayed a link to somebody else under its own name. The
  heading is the far end's announced display name; the local label follows it,
  quieter, so the operator who typed it can still find it.

- **A link's far-end address can be changed from the console.** One wrong
  character used to mean removing the link and agreeing a fresh peering, with a
  new password and a new access-list entry on the other operator's server. It
  happened tonight over four characters of port number. Only the address: a
  link's name is a file path, its DMR ID is what the far end's access list
  allows, and its password was agreed with somebody else, so changing those is a
  new peering rather than a correction. The three addresses that produce a link
  reporting itself healthy while carrying nothing are refused, and the poll is
  suspended while the box is being edited — a page that redraws every five
  seconds cannot otherwise hold a text field.

### Documentation

- **Handover, standing brief and §8a brought up to the end of 2026-09-08.** The
  head names what is deployed where — production 0.1.133, the test server
  0.1.132, 0292 nowhere — and the third-server plan is replaced by what was
  decided instead: AD0MI installing QSP on a cloud server, which tests relaying,
  deduplication and a link across the internet at once, between servers owned by
  two operators rather than three owned by one.

- **§8a gains the shape both of tonight's defects had.** A design is true of a
  premise, and premises change. 0284 removed a button because there was nothing
  on this side to delete, and 0288 made that false forty minutes later;
  `defaultLinkAddress` hardcoded the OpenBridge port, which was right for its
  only caller until the link path became a second one. Neither is the usual
  "declared and read by nothing" — both were read, and both were correct when
  written. The question to ask beside it: **what was this true of, and is that
  still the case?** A comment explaining an absence names its own premise, which
  is what makes it checkable.

- **`cat VERSION` after `git am`, before building.** A patch file never reached
  Fedora tonight: `git am` said so, and the gates then passed, the build
  succeeded and the deploy shipped the previous build, because every check after
  the failure was answering about the wrong tree. One line says whether the tree
  about to be compiled is the one intended.

- The identifier argument is recorded as concrete rather than as a principle: a
  server needs one DMR ID per link it dials, so a mesh of ten neighbours burns
  ten IDs from a pool issued to people. `config.Validate` refuses two links
  sharing one even when they point at different far ends, which is blunt rather
  than wrong and should be left alone.

### Fixed

- **The offer form proposed an address no QSP link can reach.** `defaultLinkAddress`
  hardcodes 62045 — the port an OpenBridge peering is sent to by prior
  agreement — and the link path reused it, so the offer suggested it, the accept
  form wrote it, and the link sat reporting *awaiting restart* over an address
  nothing dials. A link registers on the peer listener, so the port now comes
  from `dmr.listen_address` rather than being named a second time.

  Found by offering a link between two live servers and reading the far end off
  the page afterwards. No test would have caught it: both ends were valid
  host:port and the configuration was correct in every way except being
  unreachable.

- **And the address box now warns about the hairpin.** The same offer suggested
  a public hostname to an operator whose far end was on the same LAN, which is
  the third instance of this fault in the project: a public name leaves the LAN
  for the router's own address and does not come back, so frames are sent and
  never arrive with no rejection anywhere, because nothing received them. §7
  records it for the Pi-Star and the handover records it for the first link
  between these two servers. The form is what suggested the name both times, so
  the note goes where the box is.

### Added

- **A link that dialled in can be refused, and until now it could not.** 0284
  took the Remove button off inbound links, reasoning that an inbound link is in
  nobody's configuration here — this server received a registration, not a
  document — so there was nothing on this side to delete.

  **That stopped being true two patches later.** 0288 made the offering side
  allocate a DMR ID in the registration list and a password against that ID.
  Both are written by this console, and the rule is that anything a page creates
  it must be able to remove. The reasoning was sound when it was written and was
  not revisited when the thing that made it sound changed — two statements
  individually true, together a lie, which §8a says is the shape of almost every
  defect here.

  The sharper version is ADR-0052 rule 1: a server decides what it accepts and
  nobody decides for it. The only way to stop accepting a link was to ask the
  other operator to remove their end, or to edit JSON on the server. **A
  federation in which a server cannot refuse a neighbour is not one.**

  `DELETE /api/links/inbound/{id}` revokes the password issued to that ID alone
  and makes the registration list refuse it. **It is not called Remove**,
  because there is no link here to delete: the far end's configuration is
  untouched and it will keep dialling. The button says Stop accepting, arms on
  the first click like the outbound one, and the result reports what was
  actually withdrawn — including the two cases that look like success and are
  not. A link authenticating with the shared peer password has nothing of its
  own to revoke and the shared password still admits it; an ID permitted by a
  range rather than by an entry is reported instead of having the range split,
  for the same reason the offer path refuses to split one.

  Refusing the only station a permit list names is refused outright: it would
  take the whole network off the air to stop one link.

  Three judgements were checked by breaking them — splitting the range,
  emptying the permit list, and reporting a revoke that did not happen — each
  turning a different test red. The first attempt at the range break was a
  compile error rather than a red test, which §7 says must not be read as a
  pass, so it was redone with a change that builds.

- **The links page offers and accepts a QSP link.** The last piece: until now
  none of this was reachable from a browser, and the only way to write a working
  link was to hand-edit JSON on the server.

  **The offer form asks what is at the other end before it asks anything else.**
  It used to ask for a talkgroup, a timeslot, an address and a network ID on
  every peering, because it only knew how to write an OpenBridge one. A QSP link
  has none of those — the slot crosses unchanged so there is no endpoint to
  match, this side dials so there is nothing to bind, and everything crosses so
  there is no list. Three faults on 2026-09-08 came from that one mechanism.
  Offering a QSP link asks for the far end's DMR ID instead, and says afterwards
  that this server now lets that ID register and has written a password for it
  alone — because an operator whose access list grows an entry is entitled to
  know which act did it.

  **The accept form reads the kind off the token.** An operator holding an
  invitation cannot say which sort it is without reading base64, so the page
  does not ask: a `QSP-PEER-2.` token hides the talkgroup, listen address,
  public address and network ID, and the confirmation says what will actually be
  written — one link, a password file, no bridge and no timeslot.

  **And it says what happens next**, which was the complaint about this flow:
  a completed QSP link reports that there is nothing to send back, and why —
  the other end allowed this server when it made the invitation.

  The two console tests are scoped to the individual field rather than searching
  the whole document, because an assertion that searches a file finds its string
  in some other field and passes; that has happened three times in this project.
  Showing the timeslot on every kind, or the listen address on a QSP link, each
  turn one of them red.

- **Accepting a QSP link writes one upstream and no bridge.** `/api/links/accept`
  branches on the token's kind, so there is still one box an operator pastes
  into — asking which sort of token they hold would be asking them to read
  base64 — and the two kinds write entirely different configuration.

  The OpenBridge path creates a bridge because a link with nothing routing to it
  opens, authenticates and carries silence. That is true there and false here: a
  linked QSP server is a peer, so repeat reaches it directly. A bridge joins
  endpoints, an endpoint carries a timeslot, and that is how the accept form
  came to ask an operator a question the protocol had already answered.

  So a link accept writes a name, an address, a DMR ID, a password file and a
  callsign. No bridge, no listen address, no network ID, no talkgroup lists, no
  timeslot. **And no reciprocal**: the offering side wrote the password and the
  access-list entry when it made the invitation, so accepting one ends the
  exchange rather than starting a second leg.

  The password is never optional here, which removes the empty-box dead end that
  stopped the first OpenBridge peering: the offering side is a different machine,
  so there is no outstanding offer on this one to look the secret up from.

- **A test that could not fail, caught before it shipped.** The first version of
  the no-bridge test built its own `config.Upstream` and asserted that the
  struct it had just written had no bridge in it. It passed, and it was
  worthless — the fourth time this project has written one. The configuration a
  link accept writes is now built by `linkConfig`, which the handler and the
  test both call: adding a bridge to it, or carrying a network ID over, each
  turn the test red.

- **The offering side of a QSP link, `POST /api/links/offer-link`.** A link is a
  peer registration, so the listening side is the one with something to
  allocate: a DMR ID in its registration list, and a password against that ID.
  It writes both or neither.

  **That is the whole point of the endpoint.** A password issued without a list
  entry is refused with MSTNAK, which carries no reason, so the dialling end can
  say only *check the password and the repeater ID*. A list entry without a
  password is refused with *no password is configured for repeater ID*, which
  reads like the far end's mistake. Charlie hit the first of those tonight and
  the answer was in the other machine's journal.

  **It pays back the shared-password debt rather than deferring it.** ADR-0035
  exists so a member can be removed without changing everybody's password, and
  the first QSP link gave that up by authenticating with the shared hotspot
  password. An offer now settles `dmr.peer_passwords` — beside the shared
  password file, directory 0700, file 0600 — so a link removed later takes its
  own credential with it. Requiring the operator to set that directory by hand
  first would have left the shared password as the path of least resistance.

  **A denied ID is refused, not fixed.** Adding to a permit list is what the
  operator asked for. Removing an ID from a deny list means splitting a range —
  `3132900-3132999` — in a live access list, and an edit of that shape took a
  club's network down for an hour earlier in this project. The refusal names the
  ID and leaves the decision with the operator.

  Three collisions are refused up front, all of which fail silently on the far
  end: the server's own IPSC master ID, another link's ID, and a locally
  configured peer's ID.

- **A defect found by writing the test, not by reading the code.** `DMR.Access`
  is a pointer and is nil until somebody configures a list — the default, and
  the state in which every list permits everything. The first version of this
  handler dereferenced it, so offering a link would have panicked on exactly
  the servers that had never restricted anything.

  Each of the three irreversible acts was then checked by breaking it: appending
  to a deny list, falling back to the shared password directory, and writing the
  password 0644 each turn a different test red.

- **An invitation format for a QSP-to-QSP link**, `internal/peering/link.go`.
  The first piece of the accept form, which today writes an OpenBridge link
  with a bridge and a timeslot box — the configuration ADR-0051 exists to
  prevent — for every peering agreed through the console.

  **The exchange collapses from two round trips to one token.** OpenBridge is
  symmetric and has no connection, so both ends must be configured and neither
  can invent the other's address: hence the reciprocal, `Invitation.Reply`, and
  the held-passphrase store. A QSP link is a peer registration. One side dials,
  one listens, and only the dialling side is configured at all, so there is
  nothing to send back.

  **The offer therefore travels the other way.** The listening side offers,
  because it is the side with something to allocate: a DMR ID in its
  registration list and a password against that ID. Charlie failed to register
  with the test server tonight for exactly that reason — 3132914 was not in the
  list — and the dialling end could say only *check the password and the
  repeater ID*, because MSTNAK carries no cause. Allocating the ID in the same
  act that writes the list entry is what stops the two disagreeing.

  `LinkInvitation` carries a display name, a callsign, an address, the DMR ID
  the far end should present, a password fingerprint and an issue time. No
  `Export`, `Import`, `NetworkID`, timeslot or `Reply`: everything crosses and
  each server's own access lists decide what it keeps, the slot crosses
  unchanged, and one leg cannot loop.

- **A second token prefix, `QSP-PEER-2.`, rather than a field in the first.**
  `Decode` rejects unknown fields deliberately, so a new field in `Invitation`
  would make every deployed QSP report a link invitation as malformed JSON. A
  distinct prefix gets the behaviour the existing comment already claims: an
  older QSP says *this was written by a newer QSP*. `KindOf` tells the console
  which form to show, so an operator is never asked to identify a token by
  reading base64, and each decoder refuses the other's format by name rather
  than as a parse error.

  Each assertion was checked by breaking the code and watching it fail:
  removing the fingerprint check, letting `DecodeLink` accept an OpenBridge
  token, and dropping the repeater-ID rule each turn a different test red.

### Documentation

- **The deploy check named in four documents has never worked, and the one that
  does was already written down.** `qsp --version` executes the binary on disk,
  which `install` has already replaced, so it answers identically before and
  after a restart; in the container it reads `development`. On production the
  check is the `starting` log line, emitted by the process that is running —
  read with `tail`, because `journalctl` prints oldest first and `grep -m3`
  answered with the previous day's version. In the container it is a string the
  build introduced, confirmed unique by `git log -S`.

- **An md5 of `/proc/PID/exe` against the file it names is withdrawn.** It was
  introduced this session to replace `qsp --version` and was wrong on its first
  reading: `cmp` says identical, `stat -L` gives one inode, and the process had
  been running the new build for four minutes before the first measurement. It
  was wrong reproducibly — the same digest twice across two PIDs — and wrong in
  the direction of the failure being looked for. Recorded unexplained with a
  one-variable capture recipe rather than a mechanism.

  §8a gains the general form: **when a measurement surprises you, ask how old
  the instrument is.** Three theories were offered about the estate before the
  newest thing in the room was doubted, and §7's rule against a third guess was
  quoted immediately before the third guess.

- **`NEW-SESSION.md` no longer carries a patch number.** It has been wrong every
  time it was read — 0194 for seventy-seven patches, 0272 against a tree at
  0284, then 0285 one patch after that correction shipped. A standing brief is
  edited when its subject changes and a patch number has no subject. §7 requires
  a claim to be derived where a derivation exists, and `git log --oneline -1`
  is one.

- **The brief also said network-to-repeater does not work**, and pointed at
  `sendToIPSC` and at §8m. All three were fixed hours before the file was last
  edited, and it is the first thing a new session reads.

- **The handover's stale section, which is the defect the handover was rewritten
  to remove.** A block describing both bridge directions as never run on air,
  ending with an instruction to check for version 0.1.113, survived the rewrite
  and sat two sections above a list recording the same work as proven.

- **ADR-0052 rules 2 and 3 amended, both from looking at the console.** Rule 2
  said both consoles show a link with the same name, and production satisfied it
  by heading the link `production` — the local label the test server chose for
  its own configuration block, displayed on the server that name refers to.
  There are three names, not two: a local label, an announced display name and
  an identifier. Both consoles head a link with the far end's display name.

  Rule 3 said a server says what it is, and only the server that dials does:
  identity rides on registration and registration goes one way, so the listening
  end knows its neighbour and the dialling end knows an address. That is the
  asymmetry 0051 called invisible, one layer up and pointing the other way.

- **Handover rewritten for a fresh session, and the standing brief's patch
  number corrected.** A handover appended to across a day grows a stale head:
  this morning's opened with a version five patches behind the tree and a
  diagnosis that turned out to be wrong, and both were read as current. The
  head now states what is deployed where, and the sections describing work
  already finished are removed rather than left to be read as pending.

  `NEW-SESSION.md` said to number patches from 0272 and the tree is at 0284. It
  said 0194 this morning, which is the same drift, and the line already carries
  a note to check `git log` rather than trust it.

### Fixed

Five defects read off production's live `/api/peers` and Links page, none of
which any test would have found.

- **A truncated commit is worse than none.** `SoftwareID` is 40 bytes and
  `"QSP " + buildVersion()` is 44, so a linked server announced
  `QSP 0.1.125 (v0.1.94-0.20260908175846-39` — a hash cut mid-word that looks
  like a commit and matches nothing. Anybody checking which build a linked
  server ran would have read it as an identifier. It now sends the release and
  a seven-character hash, which fit.

- **A link showed `Sent 0 / Received 0` while carrying.** The peer table knows
  an inbound link is connected and when it was last heard; it does not count
  frames each way the way an outbound link's transport does. Not measured is
  not zero, and the page now prints a dash. This was claimed as already handled
  when the entry was added — the Go side leaves the fields unset and the page
  drew them anyway.

- **Remove was offered on a link this server cannot remove.** An inbound link
  is in nobody's configuration here, so there is nothing on this side to
  delete, and the button invited a click that would either do nothing or match
  something else by name. Removing it is the far end's to do.

- **A server has no colour code, and `0` is a real one.** The hotspots announce
  01, 11 and 04; a QSP server has no radio and sent 0, which the console
  displayed as though somebody had chosen it. Same shape as `ipsc.colour_code`,
  where 0 being legal meant an unconfigured value validated and built every
  burst wrong.

- **The position advice assumed a hotspot.** A linked server in a rack
  correctly announced no position and was told to set the latitude and
  longitude *on the hotspot*. The advice names where the station is configured
  now, and the test that pinned the word "hotspot" was asserting the same
  assumption.

### Added

- **A QSP link announces its name and its network to the far end** (ADR-0052,
  rule 3, first half). The far end of a link that dialled in has no name of its
  own for it — it receives a registration, not a configuration — so without the
  name travelling, the two administrators of one link call it different things.

  `SoftwareID` already said "QSP" and the version. `PackageID` now carries the
  link's name behind a `QSP-LINK:` prefix: 40 bytes on the wire,
  conventionally a build identifier that QSP has no separate use for, so this
  needs no new field and no protocol change. Another implementation's build
  string is not read as a name, which matters because MMDVMHost fills that field
  with one and a hotspot must not appear on the Links page as a linked network.

  `Description` carries the network's name rather than the station's, because
  the thing that dialled in is a network: an administrator reading "BCARA"
  learns something true, and reading a repeater description does not.

- **The Links page shows links that dialled in**, so an administrator sees
  their whole network from either end. Production and the test server were
  carrying audio in both directions while production's page read *No links are
  configured*: the test server dials in, arriving as a peer registration rather
  than as configuration, and nothing in the document describes it. Same
  handshake, same port, same peer table as a hotspot.

  A QSP server is recognised by what it announced — SoftwareID and the link name
  in PackageID — and a hotspot stays a peer, which is what it is. An inbound
  link shows the name the far end's administrator gave it, so **the same link
  has one name at both ends**, along with its network and the ID it registered
  with.

  **Frame counts are deliberately blank on an inbound link.** The peer table
  knows it is connected and when it was last heard; it does not count frames
  each way the way an outbound link's transport does. A zero would say the link
  has carried nothing, which is the lie this page exists to stop telling.

### Decided

- **ADR-0052: QSP is a federated network.** Each server is sovereign — it
  decides what it carries, who it links to and what it accepts — and servers
  cooperate through a shared protocol rather than anyone's central
  configuration. No headquarters, no registry a club must join, no server more
  authoritative than another's. That is what makes QSP an alternative to a
  commercial server rather than another thing to be admitted to.

  It corrects three decisions taken the same day, and the error in each is the
  same: **the sender was made responsible for what the receiver gets.**
  Everything crossing every link is federated at two servers and centralist at a
  thousand. Locally-chosen link names collide at the third hop. And a link
  being one server logging into another left the listening end unable to tell a
  linked network from a hotspot, so half of a linked pair looked unlinked to its
  own administrator — which 0051 called invisible in use and an operator found
  within four minutes of clicking through the console.

  Four rules: a server decides what it accepts and nobody decides for it;
  identity is unique without a coordinator and travels with the server; a server
  says what it is when it registers; and what a server knows about the wider
  network is its own partial view rather than a map anybody holds.

  **Two servers stay exactly as simple as they are today.** Every mechanism is
  inert until a network is large enough to need it, which is a requirement
  rather than an accident: a club of two must not pay for a federation of a
  thousand.

  **What a server's identifier should be is left open**, deliberately. It is the
  one choice here that cannot be changed once servers are running, because it is
  what everybody calls everybody else, and a DMR ID is issued to an operator
  while a server outlives the person who registered it.

  No code. The record comes first because it reframes decisions already made,
  and a frame discovered later is a frame half-applied.

- **ADR-0051 amended.** Its claim that the dialling asymmetry is invisible in
  use was false, and is marked so where it was made rather than only corrected
  elsewhere.

### Added

- **`protocol: "qsp"` links two QSP servers as peers** (ADR-0051), the first
  half built, **and carrying audio in both directions the same day.**

  At 16:15:07 UTC a QSP server logged into another QSP server:
  `peer connected peer_id=3132912 callsign=K9MLS from=192.168.1.27:58483`,
  four milliseconds end to end. A minute later a hotspot user in Denton was
  heard on a Motorola repeater across it — `call started peer_id=3132910
  talkgroup=2 timeslot=2`, and **TS2 is the point**: every run over OpenBridge
  had read TS1, the repeater had been keying on the slot nobody monitors, and
  this time the radio opened squelch.

  The configuration that did it is one upstream block with a name, an address,
  a DMR ID, a password file and a callsign. `bridges=0`. No listen address, no
  export list, no import list, no timeslot, and no port forward on the dialling
  side. The link dials out over the homebrew peer conversation, so only
  the side that offered the peering needs a reachable address and the side that
  dials needs no port forward at all — the same reason a Pi-Star works behind a
  domestic router with nothing configured.

  It needs no bridge, no export list, no import list and no timeslot. Repeat
  reaches it the way repeat reaches a hotspot, so every talkgroup crosses and
  each side's own access lists decide what it keeps. `config.Validate` exempts
  it from the rule that a link nothing routes to is a fault, because for this
  kind of link that rule is false.

  **The talkgroup and the timeslot cross unchanged.** `homebrew.Link.Send`
  replaces the repeater ID and touches nothing else, and
  `TestTheSlotSurvivesTheWire` pins that against the coercion
  `openbridge.Encode` performs deliberately. §6b already gave talkgroups this
  rule; the timeslot now has it.

  An OpenBridge link is unaffected: it is not named in `QSPLinks`, it is still
  reached only by a bridge, and an empty list routes exactly as before.

- **A transmission is carried by the first path it arrives by, and QSP links
  relay** (ADR-0051). The two are one change: relaying is what lets a club join
  a network through one neighbour instead of peering with everybody — ten
  servers meshed is forty-five peerings and an eleventh means ten more — and
  deduplication is the only reason relaying is safe.

  `Core` remembers which path brought each transmission, keyed on source radio
  ID **and** stream ID because every network on a mesh picks stream IDs
  independently. A copy arriving by a second path is dropped at ingress, so two
  routes of different lengths produce one copy rather than an echo and a loop
  terminates at its first repetition. A duplicate reaches nothing at all,
  including the Motorola side: delivering it to the repeaters and not the
  hotspots would be the worst of both.

  Records age out on the same window the reservations use, swept during
  routing rather than on a timer, so the package still needs no goroutine and
  stays a pure function of its inputs and its clock (ADR-0013).

  **A foreign network keeps the blunt rule.** BrandMeister disconnects bridges
  caught re-bridging and its deduplication is not ours to rely on, so an
  OpenBridge target still refuses anything that arrived over a link. Only QSP
  links relay. And a link is still never sent its own frame, which is the half
  of the loop rule that survives unchanged.

  `TestAFrameFromALinkIsNotRelayedYet` was written to fail when this landed. It
  did, and it has been replaced rather than deleted.

### Fixed

- **Every container build reported `+dirty`, so the flag stopped meaning
  anything.** `deploy/docker/.env.example` is tracked and `.env` is not, and
  `.env` was not ignored either — so on any host that had followed the
  container instructions it sat untracked forever. Go marks a build dirty for
  untracked files as well as modified ones.

  The flag exists to tell an operator that a binary contains changes not in its
  commit, which is exactly what they need when a deploy behaves unexpectedly.
  Always on, it tells them nothing. Ignored in git and kept out of the build
  context, with a test on both — and the same test asserts `.git` stays in the
  context, because excluding it is the easiest way to silently undo the commit
  stamp 0278 added.

- **A disabled link was described as awaiting a restart, and advised to
  restart.** `reconcileLinks` never read `Enabled`, so a link deliberately
  turned off in the configuration was reported as *"configured and not open;
  QSP has not been restarted since this link was added"* with the advice
  *"restart QSP to open this link"*. Both sentences are false. Following the
  advice means restarting a live network — dropping every station on it — to
  discover that nothing changed.

  Seen on the test server on 2026-09-08, on a link turned off half an hour
  earlier. **And the test that should have caught it made the same mistake**:
  its fixture omitted `Enabled`, so it described a disabled link while
  asserting a restart would open one.

- **A working `qsp` link displayed "no network ID" as though it were a fault.**
  The page printed the network ID, or those words when there was none — and a
  qsp link has no network ID and never will. It registers as a station and is
  known by its DMR ID. Same operator question, different field, and the page is
  not the place to choose between them: the server now reports what the link
  announces, whatever its protocol calls that.

### Added

- **A link may not carry the master's own DMR ID, and two links may not share
  one.** Both faults report nothing at all. A station refuses to register with
  a master announcing the station's own ID and retries forever with no
  indication of cause — it has cost this project time twice. And the far end
  registers a link by ID, so a second link with the same one replaces the
  first: one goes quiet and both sides report healthy.

  The rule already existed for `ipsc.allowed_peers`. A link is the same station
  wearing a different hat. On 2026-09-08 both K9MLS servers were announcing IPSC
  master ID 3132911 while a link between them was being configured by hand, and
  nothing anywhere would have said so.

### Fixed

- **A clean stop exited 1, intermittently, and systemd recorded it as a
  failure.** Two things close an OpenBridge link — the goroutine `serve` starts
  on the context, and the `Set` closing at shutdown — and whichever lost the
  race got `use of closed network connection`. The `Set` returned it as its own
  error and `cmd/qsp` turned that into `shutdown was not clean` and exit 1, so
  the journal carried `Failed with result 'exit-code'` for stops that were
  entirely correct. That is the line somebody chases for an hour during a real
  fault.

  `Close` is now idempotent, guarded on the close itself rather than on the
  `running` flag — `serve` clears that flag on its way out, so keying
  idempotence to it would let a later `Close` return nil without ever closing
  the socket. A race between two goroutines rather than on memory, so the
  detector was never going to see it.

- **The container reported `0.1.119 (development build)`, which was the fix
  half-done.** The release number arrived from the `VERSION` file as intended;
  the suffix did not, because Go stamps the commit from the repository it
  compiles in and silently omits it when git is missing — and the builder image
  has none. So the first fix was reported as complete on the strength of the
  half that had changed.

  The builder installs git, and the fallback text no longer says "development
  build" beside a real release number: it says `commit unknown`. The suffix
  answers one question, and when the answer is unknown it should say so rather
  than assert something else. An operator can now tell "I cannot check the
  commit here" from "this is somebody's working tree", which are different
  problems.

- **The container could not say what it was.** `/qsp --version` read
  `development (development build)` on every image ever built: the Dockerfile
  took the version as a build argument and the compose override that was meant
  to supply it passed the literal string `development`, directly beneath a
  comment claiming it kept the version honest. Two statements individually true
  were together a lie, which §8a records as this project's most expensive shape.

  So §7's rule — check the running binary after every deploy — had no working
  implementation on that machine, and an afternoon went on a container that had
  not been rebuilt. The version is now read from the `VERSION` file already in
  the build context: derived from the tree, with no argument to forget and
  nothing to keep in sync. `TestTheContainerCanSayWhatItIs` fails if a literal
  comes back.

### Changed

- **A link's retry is jittered, and the backoff caps at two minutes rather than
  five** (ADR-0051). Ten links that lost one hub would otherwise all return on
  the same tick, and keep returning together for as long as the far end stayed
  down — a synchronised burst against a server that is probably restarting.

  **The first version clamped the jittered delay up to `MinBackoff`**, meaning
  to keep a first retry from being instant, and thereby removed the jitter from
  the only case that matters: ten links that lost a hub all sit at the minimum
  together. A test asserting that forty runs produce more than one delay caught
  it. Four fifths of five seconds is four seconds and needs no floor.

  The cap decides how long a network stays holed after a server returns from
  maintenance. Five minutes of silence following a four-hour outage is four
  hours and five minutes to anybody listening; the saving over two minutes is
  24 packets an hour against a host that is not there.

### Not yet built, and named so it cannot close quietly

- **Relaying has never been run with three servers.** Every test above is a
  unit test. The mesh this is for does not exist yet.

- **The accept form still writes a bridge, and still asks for a timeslot.** The
  console has not been changed yet, so a peering agreed through the page still
  produces an OpenBridge link. A `qsp` link is written by hand for now.

- **The ID-collision refusal and the arrived-frames console line.**

### Decided

- **ADR-0051: a link between two QSP servers is a peer, not a bridge.** A day of
  silence between two linked instances, then a repeater keying on network audio
  with nothing audible, had one cause: OpenBridge forces timeslot 1 because
  BrandMeister needs it to, and two instances of the same software were using it
  to talk to each other. The slot was thrown away and everything downstream had
  to guess.

  It had a home, and that is ADR-0019 repeating one layer out. The only way to
  get traffic to a link was to write a bridge, a bridge joins endpoints, and an
  endpoint carries a timeslot — so the accept form asked an operator a question
  the protocol had already answered. `Upstream.Export` and `Upstream.Import`
  being read by no routing code was not a defect; nobody wrote that code because
  there was never anything for those fields to decide.

  A link becomes one server logging into the other as a peer, on the port the
  master already listens on. Talkgroup and timeslot cross unchanged. Everything
  crosses by default and each side's access lists are the only fence — no
  bridge, no export list, no import list, no timeslot on the accept form. The
  blunt never-relay rule is replaced for QSP-to-QSP by deduplication on source
  radio ID and stream ID, because ten servers meshed is forty-five peerings and
  relaying is what makes a large network simple. Links retry forever with capped
  backoff. OpenBridge stays, narrowed to foreign networks.

  No code yet. The record comes first because it changes how a frame is
  addressed, and a decision this size rediscovered from the source is a decision
  half reverted.

### Known defects, not yet fixed

- **Both K9MLS servers announce IPSC master ID 3132911.** Production and the
  test server, simultaneously, on one LAN. They do not collide today because no
  repeater talks to both, and it is a near neighbour of a fault that has already
  cost time: a repeater will not register with a master announcing the
  repeater's own ID, and retries silently with no indication of cause.

- **The container bakes no version.** `/qsp --version` inside it reads
  `development (development build)`, so §7's rule — check the running binary
  after every deploy — has no working implementation on that machine. The build
  needs the ldflags the systemd binary gets.

- **A clean stop exits 1, intermittently.** `close udp [::]:62045: use of closed
  network connection` on shutdown, and systemd records `Failed with result
  'exit-code'` for a stop that was correct. Two closes race on the OpenBridge
  socket; whoever loses reports an error that reaches the exit code. Not a data
  race, so the detector will never see it. It means a journal carries failure
  lines for ordinary restarts, which is exactly what someone chases during a
  real fault.

### Fixed

- **A frame arriving over a link never reached a Motorola repeater**, on a
  server whose only local station is that repeater. Two defects wearing one
  message, and the message named neither.

  `DeliverFromUpstream` **never called `sendToIPSC` at all.** `forward` and
  `DeliverFromIPSC` both end there; the third ingress path did not, so the
  Motorola side was never offered a frame from a link. That is §8a's "declared
  and read by nothing" for the tenth time, and it read as a routing refusal
  because the result also carried a reason.

  The reason was the second defect. `routing.Core` wrote `every destination
  refused the frame` whenever nothing was delivered, including when nothing had
  judged the frame: the link target was skipped by the loop rule and the repeat
  target resolved to no peers, because there are no hotspots on that server.
  Had the call site existed, `sendToIPSC` would have read that sentence and
  turned the frame back.

  `Drop` now carries `NotAJudgement`, set only on the loop rule, and an empty
  result reports `nothing on the Homebrew side to deliver to` with
  `NoHomebrewDestination` when nothing judged it. **False stays the blocking
  answer** on both types, so a drop site added later keeps a refused frame off
  the repeaters until somebody classifies it. A talkgroup the access lists
  forbid still reaches no repeater by any path.

  The journal line for that case said "no hotspot has this radio", which was
  true of the private call that first set the flag and false of a group call
  arriving over a link. It now says where the frame went rather than guessing
  why.

- **Every peering the accept form created had the wrong timeslot, and so did
  the shipped example.** OpenBridge passes all traffic on TS1 —
  `openbridge.Encode` forces it — so every frame crossing a link arrives as
  TS1. The accept handler wrote the operator's chosen slot, 2 by default, onto
  the endpoint naming the link, and nothing arriving from that link could ever
  match it.

  Both ends configured, both links healthy, **no audio in either direction for
  a day.** The counters read Sent 50 / Received 0 on one side and Received 28 /
  Sent 0 on the other, which looks exactly like a network fault.

  `handleAcceptPeering` now writes `config.OpenBridgeTimeslot` on the endpoint
  naming the link and leaves the operator's slot on the local one, and
  `config.Validate` refuses any other value on an endpoint naming an enabled
  OpenBridge link — scoped to OpenBridge, since a homebrew link to XLX or DMR+
  carries both slots.

  **The rule caught `deploy/pair/alpha.json` and `deploy/pair/bravo.json` on
  its first run.** The shipped pair example had the same defect, so anyone who
  copied it got two instances that authenticated, reported healthy and carried
  nothing. `TestThePairFacesItself` had passed over it for as long as the
  example has existed.

  Refused rather than silently corrected: the configuration this rejects is one
  in which the link already carries nothing, so a startup error naming the fix
  replaces a day of healthy counters and silence.


### Fixed

- **The IPSC relay denied a capture that had existed for five days.** It logged
  on every start that no capture of a Motorola master sending voice existed.
  `testdata/ipsc/ipsc-master-voice.pcap` was captured on 2026-09-03 — 347
  packets, 288 of them voice, from an XPR8300's own RF — and four tests read it.

  A stale caveat is worse than none. When a repeater keyed up on network audio
  and transmitted silence, that sentence was read twice as evidence the
  direction could not be verified, while the reference to verify it against was
  in the repository. The caveat now says what the symptom is and names the
  capture to measure against, and `TestNoCaveatDeniesAFixtureThatExists` fails
  if a claim of absence outlives the thing it denies.


### Documentation

- **Handover, project memory §8m, and the standing brief** record the night the
  linking system was first used in anger: seven defects, five patches, and the
  count that settles the argument — nine defects found by running the system
  against three found by reading it, in the same session, over the same code.


### Known defects, not yet fixed

- **A listen address that binds locally and reaches nothing from outside is
  still accepted, and cannot be caught here.** A LAN address passes every check
  in 0261 — this host holds it, so the bind succeeds — and a far end across the
  internet sends into it forever. Nothing running on one machine can observe a
  port forward, a firewall rule or a NAT translation. Catching it needs the far
  end to answer, which belongs with the peering exchange rather than `-check`.

### Notes

- **The Links page failed five times in a row on first use**, and every failure
  was a design defect rather than operator error: no callsign box for a required
  field, a URL accepted where a host and port belong, a reciprocal demanding a
  passphrase that does not exist, an exchange that could not terminate, and a
  page that creates configuration it cannot remove. Fixed in 0257 through 0260.

- **The console had never been reviewed by using it.** Every one of those
  surfaced within ten minutes of an operator clicking through. This project's
  method — defects come from running the system — was applied all day to the
  radio side and never to the half an operator touches.

### Fixed

- **A peering completed successfully and the page stayed empty.** Found by
  running one across two servers: the exchange finished, both audit events were
  written, the configuration was applied, and the operator saw nothing.

  `handleLinks` returned early when the running link set was nil, **before
  reading the configuration at all** — and `cmd/qsp` decides that nil at
  startup, from the startup configuration: an instance that booted with no
  upstreams has no link source for the life of the process. So the reconcile
  added in 0262, whose entire purpose is showing a link that is configured and
  not yet open, could not run in the one case it was written for. **That case is
  every fresh install accepting its first peering.**

  The page also reported "this build has no links configured", which was true
  when it was written and false the moment a link was added. The configuration
  is read whether or not a link set exists now, and the empty case says
  something about the configuration rather than about the build.

- **Two links could share a listen address, and QSP would not start.** Upstream
  *names* were checked for duplicates and their listen addresses were not.
  Accepting two peerings without restarting in between — taking the page's own
  suggested `0.0.0.0:62045` both times — wrote two links on one port.

  **Every gate missed it.** The accept handler's bind probe could not catch it,
  because an accepted link opens no socket until a restart, so the first was
  not bound when the second was checked. `-check` could not, because it binds
  each address and closes it before trying the next. Startup caught it by
  refusing to start, and systemd crash-looped to its start limit — which is
  0261's failure reached by a different route.

  The rule now lives in `Validate`, the one gate that startup, `-check` and
  every console save all pass through. It covers `dmr`, `ipsc`, `server` and
  every enabled OpenBridge upstream, and treats `0.0.0.0` as colliding with any
  specific address on that port, because it is every interface on this machine.
  `cmd/qsp` no longer keeps its own copy of the listener list.

- **The peering exchange still could not terminate**, and 0259 had appeared to
  fix it. Recognising the end depended on an in-memory store *and* on the
  operator leaving the passphrase box empty so the lookup ran at all — while
  the offering operator holds that passphrase, because their own server
  generated it, beside a box asking for one. Filling it in produced another
  reciprocal, forever. A restart between the two halves made it unavoidable
  rather than merely available.

  [ADR-0050](docs/adr/ADR-0050-a-reciprocal-says-so.md): a reciprocal says so in
  the token. `omitempty` keeps an offer byte-identical to the previous format.

- **A refused acceptance consumed the held passphrase.** It was taken before
  the invitation, the name or anything else was checked, so a duplicate link
  name was enough to make the retry unable to fill it in. Peeked now, and
  forgotten once the peering is written.

- **A link name became a file path, unvalidated.** The passphrase is written to
  `name + ".pass"` beside the peer password file and that path is deleted when
  the link is removed, with the name taken straight from a form and checked for
  nothing but emptiness and uniqueness. Constrained in `Validate`, so a
  hand-edited document cannot do it either, and in the accept handler, because
  the file is written before the configuration is saved.

- **No peering had ever been audited.** `peering.offered`, `peering.accepted`
  and `peering.removed` were all emitted and none was declared, so `Record`
  refused every one at run time and the caller logged a warning nobody read.

  **SECURITY.md stated as fact that accepting a peering writes an audit event
  naming the far end's callsign and address whether it succeeds or fails**, and
  that removing a link records one either way. ADR-0032 required it. The
  documents were the only place any of it was true.

  The cause was that `recordPeering` took the action as a plain `string`, so an
  undeclared value compiled, vetted and passed staticcheck. It takes an
  `audit.Action` now, and `TestEveryDeclaredActionIsKnown` parses the
  declarations out of the source so the next one cannot be emitted without
  being declared.

- **The Links page reported two removed links as healthy for three hours.**
  Sockets bound, counters shown, a "Nothing yet" pill indistinguishable from a
  live link on a quiet network — while `DELETE /api/links/{name}` correctly
  answered 404 for both, because they were not in the configuration any more.

  `GET /api/links` read the running upstream set and `DELETE` read the
  configuration document, and **nothing compared them**, so the honest handler
  looked broken and the stale display looked authoritative. `/api/links` now
  reports each link against the document: running and configured, configured
  and not yet open, or open and no longer configured. A removed link's own
  advice — check the far end's address and firewall — is replaced rather than
  kept, because that is expensive and wrong advice for a link somebody deleted
  on purpose.

- **Nothing said a peering needs a restart.** Upstreams are built once at
  startup and `applyPending` does not touch them, so **an accepted link opens
  no socket and a removed one closes none** until QSP restarts. That is a
  recorded decision — `config.NeedsRestart` names `dmr.upstreams` and says
  links hold sockets and a handshake — but the accept response, the remove
  response and the page all stayed silent about it, and an operator was left
  waiting on a link that did not exist yet.

  All three now say so, from `config.NeedsRestart` rather than a hardcoded
  sentence, and the page carries one shared wording so the two write paths
  cannot drift apart.

### Added

- **Motorola repeaters can be configured from the console.** There was no IPSC
  surface anywhere in it — not hidden when disabled, absent — so IP Site
  Connect was editable only by hand-editing `qsp.json`, which is the activity
  that took production down. Every other subsystem has a page.

  The Network page now carries a **Motorola repeaters** panel, shown whether or
  not IPSC is enabled, because a section that appears only once a subsystem is
  on cannot be the place you turn it on. It sets the listen address, master ID,
  colour code, peer timeout, the repeater IDs allowed, and whether a set slot
  bit means timeslot 2 — the setting to reach for first when audio arrives and
  is not carried. Its summary distinguishes off, on with any repeater, and on
  with a list, which are three situations that all rendered as nothing before.

  Enabling is a toggle built on a real checkbox: the input carries the state,
  the keyboard behaviour and the accessible name, and the track is paint. A div
  with a click handler would need role, tabindex, aria-checked and key handling
  reimplemented and still would not be found by a screen reader looking for a
  control. The state is written as well as coloured.

### Fixed

- **Saving on the Network page appeared to do nothing.** The saved notice is the
  first element on that page and the Save button is the last, so on a long page
  the change count, the version number and the restart instruction all rendered
  several screens above where the operator was looking — indistinguishable from
  a button that does nothing, and reported as exactly that. The notice is
  brought into view now, honouring `prefers-reduced-motion`.

- **"Restart required" never said how.** It named the settings and left an
  operator to find the command, and QSP's two installs need different ones. It
  gives the service command and says a container is recreated.

### Changed

- **The Links page's copy blocks are one object each.** A label, a small
  outlined button floating to its right, and a separate box underneath that
  happened to be what the button acted on: three things that read as three
  things. The control sits inside the block's outline now, which is what says
  *this copies this* without a sentence explaining it. Copying confirms in the
  word as well as the icon, because colour alone carries nothing to somebody
  who cannot tell the two greens apart, and the space for the longer word is
  reserved so the button does not move out from under the pointer that pressed
  it. The token wraps rather than scrolling: an invitation has no internal
  structure, so wrapping costs nothing and lets an operator see they have all
  of it.

- **The accept form's loose fields have vertical rhythm.** A label, a textarea,
  a label, an input and a button sat next to each other as plain siblings,
  outside `.picker` — the only thing on that page giving anything a gap — and
  rendered touching.

### Added

- **"We listen on" and "They send to us at" are two boxes on the accept form,
  because they are exact opposites.** One box fed both: the local address to
  bind, and the address written into the reciprocal for the far end to send to.
  **Every value an operator could type was wrong, in one of three ways.**

  `0.0.0.0:62045` — *the placeholder the page itself suggested* — binds
  correctly and is refused by `Invitation.Validate` as somewhere to send to.
  That error was discarded, so the reciprocal came back empty and the console
  rendered an empty box under "send this back" with nothing said.

  A public name produces a valid reciprocal and an address this host cannot
  bind. QSP then refuses to start — correctly, rather than dropping a link an
  operator configured — and systemd crash-loops to its start limit. **This is
  what happened**, and recovery took two rounds of hand-edited JSON on a live
  production server.

  A LAN address does both and reaches nothing from outside: a link that reports
  itself configured and carries silence.

  The offer form beside it has had these as two fields all along. The note under
  the listen box also stopped saying the port "must reach you from the
  internet", which is a sentence about reachability under a field that is a bind
  address, and is what pointed an operator at a public name.

- **`internal/bindcheck`, and `-check` attempts the binds it can.** It reported
  `/var/lib/qsp/qsp.json is valid` for a document the process died on seconds
  later, at bind time. **A gate that gives false assurance is worse than no
  gate**, and the operator used it exactly as intended.

  It now tries every address QSP would bind — `server`, `dmr`, `ipsc` and each
  enabled OpenBridge upstream — and says what would fail. **An address already
  in use is not a failure**: `-check` is run against a live configuration while
  the service holding those ports is running, so reporting three faults on a
  healthy server would teach an operator to stop reading the output, and then it
  is not a gate. `EADDRINUSE` is also positive evidence that this host holds the
  address. The fault is `EADDRNOTAVAIL`, which is the one that took production
  down. Failures are listed by name, never counted.

  It still cannot prove a port is reachable from outside, and nothing in its
  output implies it can.

- **The accept handler reports why a reciprocal could not be built.**
  `peering.Reciprocal` validates and `peering.Encode` validates, and both errors
  were dropped by a caller that tested only for `err == nil`. A validation that
  exists, fires, and is never seen is not a validation.

### Fixed

- **A refused peering leaves nothing behind.** The passphrase file was written
  before any address was looked at, so any refusal below that line left a
  `.pass` for a link that was never created. Everything that can refuse the
  peering now refuses it above the first line that writes anything.

- **The reciprocal is built before the configuration is saved**, not after. Left
  where it was, the moment its error stopped being discarded would have produced
  a message on screen and a link on disk.

- **A link can be removed.** Accepting a peering wrote an upstream, a bridge and
  a passphrase file, and **nothing in the API or the console could undo any of
  it** — an operator whose first attempt went wrong was left with a broken link
  on the page for good, unless they edited JSON on the server. Which is exactly
  what that page exists to avoid.

  `DELETE /api/links/{name}` and a Remove button on each link. It takes two
  clicks, because removing a link takes a network down and a single button
  beside a status row is one slip away from doing it, and the armed state
  expires after five seconds.

  It removes only what accepting created: the upstream, the bridge named for it,
  and the passphrase file — **deleted after the configuration is saved, never
  before**, because a passphrase removed from under a link that is still
  configured leaves an instance that cannot authenticate and cannot say why. A
  bridge an operator wrote themselves is left alone even when it routes to that
  upstream, and named in the response rather than deleted as a side effect.

### Notes

- **The rule this broke: anything a page creates, it must be able to remove.**
  Nothing checked it, on any page, and the Links page had been shipped without
  it. `TestALinkCanBeRemovedFromThePage` checks this one.

- A third test today read prose instead of code — it searched the stylesheet
  for a token name and failed on the comment explaining why that token was
  *not* invented. Comments are stripped now.

### Fixed

- **A peering could never be completed: accepting a reply produced another
  reply, forever.** `handleAcceptPeering` built a reciprocal invitation
  unconditionally, so the side that closed the exchange was handed one more
  token and told to send it back. There was no end to it, and **no instruction
  could have got an operator out** — the page kept producing another.

  A reciprocal is now built only when there is somebody to send one to. The
  evidence was already present: the offering instance holds its own passphrase,
  so a held one means this invitation is the reply to an offer we made and the
  peering ends here. The page says so instead of showing an empty box.

- **The reciprocal announced the link's name as a callsign.** It sent
  `strings.ToUpper(name)`, so a link an operator called "Test Server" told the
  far end it was `TEST SERVER`. The callsign is what the other administrator is
  shown to decide whether they know who is asking; it comes from the instance
  identity now.

- **A bind address could be offered as somewhere to send to.** "We listen on" is
  correctly `0.0.0.0:62045` — every interface on this machine — and the reply
  copied it straight into the address the far end should send to, where it means
  every interface on *their* machine and reaches nothing. Refused, with a message
  saying what the field is for.

### Notes

- **Nothing tested the exchange as an exchange.** Every part had a test and the
  workflow had none, so a handler that could not terminate passed everything.
  `TestTheExchangeEnds` walks both halves and asserts the second one finishes.

### Fixed

- **A peering could be offered and never completed.** The side that offers
  generates the passphrase and already has it; a reciprocal invitation carries
  that secret's *fingerprint* rather than a new secret, exactly as
  `peering.Reciprocal` describes. So the administrator pasting a reciprocal back
  had nothing to type — and the form demanded it anyway, ending with
  `a passphrase must be at least 24 characters` printed under an empty box that
  could not be filled, on the second of two steps, after everything else had
  worked.

  The offering instance now holds its own passphrase, keyed by fingerprint,
  until the reciprocal arrives. In memory only, bounded, and forgotten on use:
  the secret lives in its passphrase file from that point and a second copy is
  one nobody asked for. An invitation this instance did not offer still asks.

- **No copy button on any of the token blocks.** They hold three hundred
  characters of base64 in a scrolling one-line box, there are three of them in
  one workflow, and copying one meant dragging across it and hoping both ends
  came too.

  The fallback matters as much as the button: `navigator.clipboard` needs a
  secure context and a console reached over plain HTTP on a LAN is not one, so
  selecting the whole block is the path most operators will take.

### Fixed

- **Nobody could offer a peering from the console.** `peering.Invitation`
  requires a callsign so the far end knows who is asking, and **the offer form
  had no callsign box at all.** The refusal named the missing field and the page
  then appended advice to check the network ID and the address, which were both
  already correct — so an operator got an error about something they could not
  enter, followed by instructions about two things that were not wrong.

  The callsign was read from `dmr.identity`, which `config.Default()` leaves
  empty and which nothing in QSP has ever asked anybody to fill in. `linkCallsign`
  was taught to prefer the instance identity over the links precisely because
  "an instance with no links has none" — fixed from one end while the other end
  still had no way to supply it.

  There is a callsign box now. It is saved as the instance's identity when the
  offer is made, and `/api/links` returns the identity so the form fills itself
  in — every box on it asked for something the server already knew.

- **The address field accepted `https://qsp.hopto.me:62045` without a word.** A
  peering is UDP to a host and a port: no URL, no TLS, nothing to speak HTTP to.
  Left alone it produces a link that resolves nothing and a far end waiting in
  silence, which is the hardest kind of fault to find. It is refused now with a
  message naming the correct shape.

### Notes

- **The Links page already existed and I proposed building it.** This is the
  fifth thing today found to be already present after being designed from
  scratch — after `/api/peers` redaction, IPSC `CallViews`, the console's `data`
  pill and the hint button. Every one was one grep away. §8a's rule about
  verifying an open item before working it needs the wider version: **check
  whether the thing exists before designing it.**

### Documentation

- **[ADR-0049](docs/adr/ADR-0049-first-account-setup-token.md)**: the first
  administrator account should be created from the home page, not from a
  terminal command an operator has to know about. Because the console binds to
  `0.0.0.0`, a plain setup page would be owned by whoever reached it first, so
  the decision is a one-time token printed to the journal on first start and a
  `/setup` route that ceases to exist once an account is created. Proposed;
  nothing built.

### Fixed

- **Nobody could create an account in the container, so nobody could sign in.**
  `adduser` turned terminal echo off by running `stty -echo`; the image is a
  `scratch` layer holding one static binary, with no stty, no shell and no
  `/bin`. It was the first thing an operator did after a successful install:

  ```
  qsp: cannot hide the password: stty is not available
  ```

  Echo is now turned off with a terminal ioctl in the process — `TCGETS`,
  `TCSETS` and `Termios` are all in the standard library, so this costs **no new
  dependency**, which ADR-0004 would have made the usual answer
  (`golang.org/x/term`) expensive. It fixes the same failure on any minimal
  systemd install too.

  The refusal to read a password from a pipe is kept, and is now the ioctl
  failing with `ENOTTY` rather than stty complaining: a password that arrives
  through a pipe is already in a shell history, a script or a CI log.

  Platforms other than Linux keep the stty fallback, because their ioctl
  request names differ and nothing here can test them. A port starts by writing
  that file.

- **The install guide never said to create an account**, which made a
  successfully installed server unusable. It is now a section immediately after
  the install, and the first-run message names the command too — some operators
  will read only that.

### Notes

- **A test in this patch was too strict, the mirror of one that was too lax
  this morning.** It searched `hideinput_linux.go` for the word `stty` and
  failed on the comment explaining why stty had been removed. Both were reading
  prose instead of code; it checks the `os/exec` import now.

### Fixed

Six defects, all found by running the container on a clean Ubuntu VM, none of
them findable by reading the code.

- **The database was outside the volume.** `config.Default()` uses the relative
  DSN `qsp.db`, and a `scratch` image has no working directory, so it resolved
  to `/qsp.db` in the container's writable layer while the volume held only the
  configuration and the password. **Every account and every call record would
  have been discarded on the next rebuild** — silently, weeks later, with no
  error. The bootstrap now writes an absolute path beside the configuration.

- **A refused first run left the password file behind.** It was written before
  the configuration was validated, so settings that do not validate produced a
  volume holding `peer-password` and nothing else. Everything is decided before
  anything is written now, and the password file is removed if the
  configuration cannot be.

- **The startup advisory about seven-digit IDs is a prompt, not an error**, and
  reading it as ground truth broke the working example. `.env.example` was
  briefly changed to `313291001`, which overflows the 24-bit subscriber field
  and made a first run refuse to start. The running network was the evidence:
  3132910, 3155413 and 3127045 are all registered and passing traffic. Restored,
  with a note in the guide that a plain seven-digit ID is ordinary and that the
  subscriber field cannot hold a nine-digit value.

- **The commented-out `build:` block produced invalid YAML.** Removing the
  `# ` leaves five spaces where four are needed, and the first command run on
  the test machine returned `did not find expected key`. Building from a
  checkout is now `docker-compose.build.yml`, an override file with nothing to
  edit.

- **The guide told operators to `cat` and `grep` inside a shell-less image.**
  There is no `cat` in `scratch`. It uses `-print-config` and names the host
  path now.

- **Forwarding is off and the guide never said so**, so peers connect, hear
  each other, and a newcomer expecting bridges reads silence as a fault.

### Added

- **A first run writes its own configuration.** Until now the only way to run
  QSP was to build it from source and write `qsp.json` by hand. Given a
  `-config` path that does not exist, QSP now writes a working configuration
  and a mode-0600 password file, says so in the journal, and **never touches
  the file again** — after the first run it is the operator's, including any
  mistake in it.

  **The radio ID this was going to ask for was never needed.** A Homebrew
  master has no radio ID of its own; peers bring theirs, and `MasterID` belongs
  to IP Site Connect, which starts disabled. `config.Default()` validates with
  no input at all. What the validator refuses is a listener with no password
  and no access policy, so a first run asks for `QSP_PEER_PASSWORD` and
  `QSP_ALLOWED_PEERS` — both things an operator genuinely has to decide.

  **The empty allow list turned out to be impossible, and that is better.** The
  plan was to write a permit list with no entries so a fresh instance carried
  nothing until its operator filled it in; the validator treats that as a
  mistake rather than a policy and refuses it. So an operator states who may
  connect before anything is listening, instead of starting a server that is
  silently useless. Talkgroups carry everything: registration is the safety
  boundary.

  It lives in `cmd/qsp` rather than an entrypoint script, so the image keeps no
  shell, the tests reach it, and the systemd install gets the same behaviour.

- **`deploy/docker` replaced**: a `scratch` image of one static binary, a
  compose file using host networking, `.env.example`, and an install guide that
  covers port forwarding and CGNAT **before** it covers `docker compose up`,
  because that is what actually defeats people.

- `cmd/qsp/deploy_test.go` checks the parts that drift silently: the
  environment variables the compose file passes against the constants the code
  reads, the volume path against the entrypoint, host networking against the
  absence of a `ports:` block, the image tag against `VERSION`, and the build
  stage's Go version against `go.mod`. **The version check caught its own drift
  the first time it ran.**

### Notes

- **None of the container work has been run.** Docker is not available where
  these tests run, so the image has never been built and no container has ever
  started — which is the same sentence ADR-0048 opens by writing about the
  files it replaced. It stops being true when somebody runs it on a machine
  that has never had QSP on it.

### Fixed

- **One text message put two rows in Last heard, and the more prominent of them
  carried no message.** A hotspot sends sixteen preamble CSBKs, each with its
  own stream ID, over 1.87 seconds — then the data header and the content
  blocks share a single stream and arrive in 142 ms. The call tracker grouped
  both correctly and there genuinely were two runs; the row reading 1.86s and
  fifteen frames was padding.

  A preamble exists so receiving radios wake up. Nobody sent it, and it is no
  longer recorded as a transmission.

  **Named by its opcode, not by its shape in the stream.** ETSI figure 7.8 puts
  the CSBKO in the low six bits of the block's first octet and the Feature ID in
  the second, and all sixteen preambles in
  `testdata/hbp/hbp-text-preambles.pcap` carry **opcode 61, feature ID 0**, with
  no other opcode present. The first idea — data type 3 alone in a stream —
  would also have hidden a radio check, a call alert and a **remote monitor**, a
  command that makes somebody's radio transmit without its operator knowing and
  the one thing an administrator most needs to see.

  `Stats.Preambles` counts what was skipped, so suppressing them is not the same
  as hiding them. A burst that does not decode is deliberately **not** treated
  as a preamble: when QSP cannot tell what something is, the console shows it.

### Added

- `dmrfec.CSBKOf` and `dmrfec.CSBK`, reading the opcode and Feature ID from a
  control block. TS 102 361-2 holds the table that would name opcode 61; this
  project does not have it, so `CSBKPreamble` records what a preamble carries
  rather than what the number is called.

- `testdata/hbp/hbp-text-preambles.pcap` — one whole text from a hotspot, with
  its sixteen preambles, its data header and its five **Rate 1/2** blocks. A
  short message fits the twelve-octet blocks BPTC carries, so both codings are
  now exercised by fixtures. The blocks reassemble into a UDP datagram on port
  4007 whose payload reads `K9MLS`.

### Notes

- **A test asserted the shape of the code rather than the property it
  protects**, and failed on the first burst the FEC corrected: it treated a
  damaged CSBK reading as opcode 60 as a failure, when recording that burst is
  exactly right. The property is that damage never turns something else *into* a
  preamble. Third such test today.

### Changed

- **The peers table's three-sentence caption is behind a hint button.** It was
  true, and it sat above the table permanently, costing a line of the panel on
  every load to say something an operator needs once.

  `hints.js` is the console's existing answer: a button beside the heading that
  reveals a paragraph in the flow. Its own header explains why it is not a
  floating tooltip — positioning against a measured box cost this project most
  of a day, hover does not exist on a touch screen, and the content security
  policy forbids the inline styles a positioned tooltip needs.

  The caption stays, because a table without one is announced by a screen
  reader as nothing in particular, and the address line is kept only when it
  says something: telling a signed-in administrator that addresses are for
  signed-in administrators is noise, while telling a signed-out one why the
  column is missing answers their question.

  The hint also now explains that colour code and talkgroups are learned from
  traffic, so "not heard yet" reads as a peer working rather than failing.

### Fixed

- **`index.html` did not load `hints.js`.** The new button would have rendered
  correctly, because the stylesheet is shared, and done nothing at all — which
  that file's own header calls "worse than no buttons at all".

  Fourteenth instance of something built, styled and never wired.
  `TestEveryHintButtonIsWiredAndSaysSomething` now checks every page for a hint
  button whose script is absent or whose disclosure does not exist, and
  `TestHintsAreReachableWithoutAMouse` checks each is a real `<button>` with a
  label and a type — the two properties `hints.js` chose a button for.

### Fixed

- **A text from a repeater left no trace: no journal line, no counter, no
  colour code.** The branch converted the burst and returned, so an operator
  could not tell a working text path from a broken one — which is the condition
  that hid ADR-0047's defect for eighteen patches while the network could not
  send a message at all.

  `recordText` writes one `text` line per transmission with source,
  destination, private flag, timeslot and stream. A text is many datagrams and
  one event: 154 datagrams in `ipsc-text-rate34.pcap` group into 16
  transmissions by stream ID alone, exactly as voice does, so a repeated stream
  updates the record rather than opening a second.

- **A repeater that had only ever sent text showed "not heard yet" for its
  colour code, indefinitely.** It was learned in `recordVoice` and nowhere
  else. Both Motorola peers on the live network read that way on 2026-09-07
  while text was working perfectly. It now comes from the text's own Slot Type,
  at the offset ADR-0047 measured — `Message.ColourCode` returns false for
  anything that is not voice by its first line.

- `Peer.TextFrames` counts text datagrams, **deliberately not added into
  `VoiceFrames`**: that figure is documented as audio and the console draws it
  as "voice frames", so a network whose text worked and whose audio did not
  would have read as healthy.

### Notes

- **A text is recorded as an instant, started and ended together**, because no
  reliable end marker exists for one. The flags bit that looks like it marks
  the last datagram holds for **nine of the sixteen** transmissions in the
  fixture; in the rest it is set twice, or on the first, or in the middle. Nine
  of sixteen is the same shape as ADR-0045's "nine exceptions", which turned
  out to be the whole defect.

- **Three open items turned out already done**, in one afternoon: `/api/peers`
  redaction, IPSC `CallViews` double-counting, and the console's `data` pill. A
  `Call.Text` flag and a second pill were built and removed before shipping.
  §8a now records the rule — **an open item that has survived several sessions
  is a claim about the past** — and says to verify the defect before working
  it.

### Fixed

- **Drop reasons were published to unauthenticated callers, and they name
  addresses.** `PeerView.Address` has been blanked for public callers since
  ADR-0043, on the argument that an address is a member's home internet
  connection plus the fact they are online now. The reasons in
  `traffic.recent_drops` carry the same addresses in prose, three hundred lines
  down the same function, and were not covered.

  It surfaced because the console began drawing those reasons on the page —
  the second time a leak here has been found by rendering it. The whole field
  is withheld rather than the addresses edited out of it: these are operator
  diagnostics, an operator is signed in, and a regular expression is not a
  thing to put between a member's home connection and a public page.

- **Every drop reason formats its address with `displayAddr` now.** They were
  printing raw, so a v4 peer read `[::ffff:203.0.113.60]:62032` — in the journal
  as well as on the page. The helper that unmaps it was in the same file, used
  by the structured log fields beside them.

### Changed

- **The drop list added earlier today is one line, and only when something was
  ignored.** It listed every drop verbatim: three journal lines of 120
  characters taking a third of the panel, all of them *answered* — a stale peer
  told to log in again, which is the protocol working — appearing after every
  restart while IGNORED read 0 and had nothing to explain.

  The counter that raises the question is `ignored`, so the note explains that
  counter and nothing else, grouped by source because eighteen frames of one
  transmission is one fact. It uses `.inline-note`, which the panel already
  had; the four classes invented for the list are gone.

  **Rendering a log line is not designing a panel**, and the first version was
  the former.

- `NEW-SESSION.md` names the four terminals and which commands belong to each.
  §7 has required this since it was written and it has been ignored all week.

### Fixed

- **A stale transmission lost a second of audio after every restart, in
  silence.** `handlePing` answers an unregistered keepalive with MSTNAK so the
  peer logs in again; `handleData` dropped unregistered frames without a word,
  so a peer that keyed up before its next keepalive transmitted into nothing.

  Measured: QSP restarted at 23:27:10 on 2026-09-06, a station keyed up at
  23:29:21, and **eighteen consecutive frames were dropped over 1.02 seconds**
  before the hotspot's keepalive arrived 51 ms later and was answered.

  The old code's reasoning — voice arrives every 60 ms and answering each would
  put hundreds of datagrams on the wire — is right about answering *each* and
  wrong about answering *at all*. The first frame from an unregistered peer is
  now answered, then suppressed for five seconds per repeater ID, which turns
  a transmission's worth of MSTNAKs into one. The map is bounded, because its
  key comes from an unauthenticated datagram.

- **The traffic panel said "the reasons are below" and drew nothing.** The
  payload has carried `recent_drops` — timestamp, source, reason verbatim and
  whether QSP answered — since the counters were added, and the console never
  rendered any of it. Thirteenth instance of something built, wired and never
  called.

  The timestamps are the point. "25 ignored" read at breakfast looks like a
  morning event; those 25 were eighteen frames of one transmission at 23:29 the
  night before. A cumulative counter with no time axis invites exactly that
  reading, and answering it took six commands and a wrong subsystem.

### Notes

- **A test passed with the feature deliberately deleted.** The first version of
  `TestTheTrafficPanelDrawsWhatItSaysItDraws` searched the whole file, and the
  comment explaining the rendering mentioned every field by name. It now strips
  comments first, and fails when the rendering is removed — checked by removing
  it.

- **And a test blamed the code for its own wrong assumption.** A new case used
  the `voice()` helper for two stations, not having read that it hardcodes
  `RepeaterID`; its first argument is a source radio. Same mistake as reading a
  constant off a hex dump by eye, one layer up, and the third in two days.

### Documentation

- **[ADR-0048](docs/adr/ADR-0048-container-install.md)** records the decisions
  for a `docker compose up` install: one value for the operator to fill in, the
  first-run config bootstrap in the binary rather than an entrypoint script,
  host networking, and the console's bind address gated on `/api/peers` being
  settled first. Proposed; none of it is built.

  **It also records that `deploy/docker` has never been run.** The compose file
  publishes no UDP ports and does not use host networking, so a container
  started from it cannot receive a single DMR packet; the build stage pins Go
  1.22 where the module needs 1.27; the volume is `/data` where everything else
  says `/var/lib/qsp`; and the healthcheck's comment and its command disagree.
  Twelfth instance of something built, wired and never called.

### Verified

- **The trellis tables are proved against real bursts, and the differential is
  total.** `testdata/hbp/hbp-text-rate34.pcap` holds 54 Rate 3/4 bursts from
  MMDVMHost on a Pi-Star. Decoded with the corrected table 10.3 mapping: **54
  of 54**. Decoded with the mapping that shipped in 0242: **none**.

  Everything about that codec before this capture rested on encode and decode
  agreeing with each other, which sixteen wrong constellation entries satisfied
  perfectly.

- **`dmrfec.Rate34AirOrder` is measured rather than reasoned.** 49 of the 54
  verify their CRC-9 read control-first; **none** verify control-last. The
  constant was already right, and it is no longer a defensible guess. ADR-0047
  is amended and no longer names an unmeasured step.

- **QSP's encoder reproduces a hotspot's bursts byte-for-byte**, all 49. This is
  the only check in the repository that a wrong table cannot pass, because the
  bytes on the other side came out of somebody else's encoder.

- **The message decodes end to end.** Three blocks reassemble into an IPv4
  datagram of total length 42, from `0c 2f cd ee` to `0c 30 25 ad`, UDP on port
  4007, UTF-16 little-endian `Hi`.

- **QSP transmitted twelve Rate 3/4 datagrams in production**, captured in
  `testdata/ipsc/ipsc-text-rate34-out.pcap` from build 0.1.85. Byte 30 reads
  `0x08`, the constants block reads `00 0d 80 0a 00 90`, byte 56 is zero and
  byte 57 is `0xb8`. Before 0243 that count was zero on the same path, which
  `ipsc-text-outbound.pcap` records.

  One of the twelve fails its CRC-9 and was relayed anyway — ADR-0047's decision
  to carry rather than drop, meeting real traffic on its first day.

### Added

- `testdata/hbp/hbp-text-rate34.pcap` and
  `testdata/ipsc/ipsc-text-rate34-out.pcap`, with provenance notes.
- Four tests in `internal/dmrfec` and one in `internal/ipscbridge` that end at
  facts outside this repository.

### Notes

- **A test written from an assumption failed the same way a constant read by
  eye does.** The outbound serial numbers were asserted to run 0, 1, 2, 3 three
  times over. They run 0, 1, 2, 3 and then the last block eight more times: a
  master owes no acknowledgement, so the sending end repeats until it gives up.

- **The capture that settled all of this sat on the server for eight hours.**
  It was recorded at 22:39 while a stale binary was being chased, and three
  further requests were made for a capture already on disk.

- **Confirmed on air.** Repeater to repeater works and displays. Hotspot
  delivery works without the sending radio's delivery confirmation, which is
  accepted: ADR-0045 established the ack comes from a repeater on RF one hop
  from the radio, and a hotspot has none. The outbound capture shows the same
  fact from the other end — the sender retries its last block eight times and
  gives up.

- **The stream IDs were not a second defect.** The 296 Homebrew frames carry
  242 stream IDs and decompose without remainder: 224 single-CSBK preambles and
  18 streams of a data header with its three blocks. 224 + 18 = 242, and
  224 + 18×4 = 296. Pinned by `TestTheStreamIDsGroupExactlyTwoWays`, because
  the journal makes it look alarming and the next person will wonder too.

### Fixed

- **Every content block of every text message was dropped, in both
  directions.** A text long enough to be worth sending is carried in Rate 3/4
  blocks; QSP handled only the twelve-octet BPTC ones and refused the rest, so
  the preamble crossed the bridge, the data header crossed, and the message
  never did. See [ADR-0047](docs/adr/ADR-0047-rate-34-text-blocks.md).

  It explains every report on the network: KD9EJA's texts arrive because his
  repeater's bursts are in a coding QSP accepts, K9MLS's never do because the
  content is dropped, neither radio acknowledges because no message is ever
  assembled to acknowledge, and group text on the local repeater works because
  it never crosses the bridge.

- **The Rate 3/4 codec added in 0242 had all sixteen constellation entries
  wrong.** It mapped the amplitudes to dibits as `+1 → 01, -1 → 00, +3 → 11,
  -3 → 10`; ETSI TS 102 361-1 table 10.3 gives `01 → +3, 00 → +1, 10 → -1,
  11 → -3`.

  **No test could have caught it.** The wrong mapping is a permutation of the
  four dibit values, so encoding and decoding agreed with each other perfectly
  and every shape test passed. Wiring the codec in as it stood would have put
  well-formed bursts on air that no radio could read, with a symptom identical
  to the one being fixed. The file's own header had warned that its tables were
  "checked only by this package agreeing with itself".

- **`ipsc.TextRate34Len` read 22 where a Rate 3/4 block is 18 octets.**
  Twenty-two octets from byte 38 runs to byte 59: the eighteen real ones
  followed by the zero, the Slot Type and both tail bytes, which is envelope
  handed out as message content. Nothing had ever exercised it, because the
  converter refused any block that was not twelve octets.

- **The Slot Type of a 60-byte text datagram is at byte 57, not 51.**
  Everything from the block onward sits six bytes later. ADR-0045 recorded that
  byte 51 disagreed with the frame's data type on exactly the nine Rate 3/4
  frames in its capture and filed it as an exception; it was the defect.

- **Bytes 32 to 37 of a Rate 3/4 datagram are not the constants a voice header
  carries.** They read `00 0d 80 0a 00 90` against `00 0a 80 0a 00 60`, and
  byte 37 is the payload bit count — 96 against 144. Copying the twelve-octet
  block's constants would have announced the wrong size.

### Added

- **`internal/dmrfec/rate34.go`**: the Rate 3/4 confirmed data block, its
  CRC-9, and burst assembly. `BuildRate34Burst` and `DecodeRate34Burst` sit
  beside the BPTC pair and share the burst layout, which Annex E.3 was read to
  confirm.

- **The block structure, measured rather than assumed.** Sixteen octets of user
  data, then a seven-bit serial number and a nine-bit CRC. The user-data halves
  of one transmission's six blocks concatenate into an IPv4 datagram whose
  addresses are Motorola's radio-IP encoding of the two radio IDs in the
  envelope, carrying UDP on port 4007 whose payload is the sentence the
  operator typed. Serial numbers run 0 to 5. The CRC-9 verifies on 42 blocks
  out of 42.

  **The CRC is not the one clause B.3.11 describes.** B.3.11 puts the serial
  first and adds an inversion polynomial, and that arrangement matches none of
  the 42 blocks under any nine-bit generator. A search over all 256 generators,
  seven message orderings and both inversions found exactly one combination
  that matches every block: B.3.11's own generator over the message in the
  order IP Site Connect presents it, with no inversion.

- **`rate34_block` in the `relaying transmission` journal line.** Which end of
  the block a sender puts the control pair is the one step of the text path
  nobody has measured, and it decides whether anything QSP transmits can be
  read. `DecodeRate34Burst` verifies the CRC-9 both ways round and reports the
  arrangement it actually found, so **one text from a Pi-Star settles it from
  the journal** instead of from an argument. `dmrfec.Rate34AirOrder` is the
  single constant that follows from the answer.

- **`testdata/ipsc/ipsc-text-rate34.pcap`**, 166 datagrams filtered from a
  whole-day session capture: 30 Rate 3/4 blocks in, 0 relayed out.
  **`testdata/ipsc/ipsc-text-outbound.pcap`**, what a remote peer received on
  2026-09-06 — thirty-three preambles, three data headers and no content at
  all. The defect, visible in one table.

### Changed

- `TestARateThreeQuarterBurstIsRefusedRatherThanTruncated` is deleted. It
  asserted the wrong belief and passed for eighteen patches while the network
  could not send a text. `TestARateThreeQuarterBurstCrossesTheBridge` replaces
  it and asserts the burst round-trips rather than merely that it was built;
  `TestABlockOfNeitherSizeIsStillRefused` keeps the guard the old test was
  actually providing.

- `testdata/README.md` no longer says IPSC has no fixture and no
  implementation, which stopped being true weeks ago, and names the one capture
  still wanted.

### Notes

- **Two readings taken by eye were wrong again, and a test caught both.** The
  Text Messaging Service header is ten octets rather than twelve, and its text
  is UTF-16 little-endian rather than big. Tenth and eleventh time.

- **staticcheck runs in the development container after all.** §7 and
  `HANDOVER.md` both say it cannot, and that a patch will fail as a gate chain
  stopping before the tests. With the 1.27 toolchain built through the full
  1.22 → 1.23 → 1.24.6 → 1.27 chain it runs clean over the whole tree.

### Added
- **§8i**, where the next session starts. §8g is superseded and says so: its
  open list claims text messages work, and repeater-to-hotspot text does not.
  §8h is marked as built.

- **§8a records the two diagnostics that found everything on 2026-09-04**, none
  of which was a test.

  *Log the same fact at two layers and read the gap.* The IPSC listener logs a
  call started and so does the DMR side; when the first appeared and the second
  did not, that was the whole diagnosis of the timeslot defect.

  *Read Last-heard first when two stations cannot hear each other.* A talkgroup
  appearing on two different timeslots from two stations is invisible in a log
  and unmissable in a four-row table — which is how the second half of the same
  fault, a codeplug on the wrong slot, was found in seconds after an evening of
  captures had not found it.

### Notes
- **TG 11 on timeslot 1 works on air, both directions**, and it needed both
  halves: 0220 so the frames crossed at all, and a codeplug correction so they
  arrived where the other station was listening. The programming error was
  hiding behind a real defect.


### Fixed
- **A destination refused by routing said why at debug, and production runs at
  info.** So a refusal was counted and never explainable: raising the level
  needs a restart, and by then the transmission is over.

  That is the same trap the `dropped` counter fell into, in a different place,
  and it cost an evening. An operator keyed up on a talkgroup a peer was not
  attached to, saw silence, and grepped the journal for `not attached` — which
  was being written, to a level nobody reads.

  Refusals are logged at **info** now, and **once per destination and reason
  every ten seconds** rather than once per frame, because a refused over is
  fifty frames a second and a refused text is twenty bursts. A line for each is
  a line nobody reads either.

  The memory is bounded at sixty-four distinct refusals: the key names a
  destination, so a peer transmitting to endless talkgroups could otherwise
  grow it without limit. Expired entries go first and the map is emptied if
  that is not enough — the cost is a duplicate line, and the alternative is
  memory a peer controls. **The first version of the bound did not work**, and
  the test written for it said so.

### Notes
- Both halves of this were written together and either could be undone alone: a
  refusal deduplicated but at debug is invisible, and one at info without
  deduplication floods. A source-level assertion covers the level, because the
  behaviour that matters is which function is called.


### Fixed
- **One whole timeslot of audio never crossed the bridge**, from the day the
  IPSC listener was written until 2026-09-04.

  **The frame marker at byte 30 carries the timeslot in its high bit.** A voice
  frame on the slot whose bit is set reads `0x8a`; one on the other slot reads
  `0x0a`. `FrameVoice` was recorded as `0x8a` — from captures that were all on
  one timeslot — so `Payload` refused every frame on the other, and the
  converter emitted nothing at all for it. 102 such frames sit in
  `ipsc-slot-tg.pcap`, which was captured for the slot bit and had them the
  whole time.

  **It hid because this network runs on TG 2 timeslot 2.** It was found by an
  operator keying up on talkgroup 11, timeslot 1, and reading the journal: the
  IPSC listener logged `call started` and the DMR side logged nothing, because
  `AsVoice` reads the flags and `Payload` reads the marker.

  The bit agrees with the slot bit in byte 17 on **all 528 captured voice
  frames**, across four captures and two repeater models, and is never set on a
  header or a terminator — which is why signalling was unaffected and the fault
  presented as a talkgroup problem rather than a timeslot one.

  `FrameKindOf` strips it. The encoder sets it, so a frame QSP builds names the
  slot the same way a repeater's does.

### Notes
- **This was not a text defect and the text investigation did not find it.**
  Three bug hunts, a fixture that contained the evidence, and a test suite that
  passed — the thing that found it was an operator keying up on an untried
  timeslot. Every significant defect in this project has been found by running
  the system, and this is the clearest example yet.

- The talkgroup access lists are all `mode: deny` with empty `ids`, which
  permits everything. Talkgroup 11 was never being refused; nothing was reaching
  the DMR side to refuse.


### Fixed
- **A text crossing the bridge was numbered wrongly.** Every stream a real
  MMDVM hotspot sends starts its sequence at 0 and counts up — three streams
  checked in `hbp-voice-live.pcap`. The voice path does the same, resetting when
  the stream ID changes.

  **Text used the raw IPSC sequence**, a free-running counter shared by every
  transmission on the link. A capture of a text crossing the bridge showed one
  stream starting at 69 and the next at 67.

  Whether MMDVM refuses on that is **unproven** and this is not claimed as the
  cause of anything. It is wrong on its own terms, and it was the one place text
  differed from the voice path that works.

  The counters are kept apart from the voice ones, because a text and an over
  are separate transmissions that can interleave on one timeslot.

### Notes
- **A text from a Motorola repeater reaches hotspots and is not displayed**, and
  this patch does not explain it. What the capture rules out: routing refused
  nothing, 46 of 46 bursts were converted and delivered, the DMRD header is
  correct in every field, the frame and data types match the input exactly, the
  burst is assembled by the same function voice headers use, and **no Rate 3/4
  bursts were present at all** — so the deliberate refusal of those is not
  involved. Length is not involved either: QSP sends 53 bytes for text and for
  the voice that works.

- **Routing refusals are logged at debug, and production runs at info.** So a
  destination refused by routing is countable and not explainable — the same
  trap the `dropped` counter fell into, in a different place. Datagram refusals
  already have `noteDrop` and twenty retained reasons; routing refusals have
  nothing equivalent. Recorded rather than fixed here, because the fix is its
  own patch and this one had to stay testable.


### Fixed
- **A transmission could end before it started, and the console showed
  `-470ms`.** Found on a live dashboard, not by a test.

  `Expire` sorted by peer and stream ID — chosen so logs and tests were
  reproducible — which is not chronological. The merge then assigned the
  finished call's end time to the entry it merged into, so a call whose last
  frame arrived *earlier* but expired *later* dragged that end time backwards.
  MMDVM's stream IDs are effectively random, so the ordering was too.

  Expiry is now oldest first, with peer and stream still breaking ties so the
  order stays reproducible. A merged entry also refuses to move its end time
  backwards — **that guard is belt-and-braces and the ordering is the fix**;
  removing the guard alone breaks nothing.

- **A text message produced fifteen `WARN call ended without a terminator`
  lines.** Data has no terminator and is not meant to, which the console already
  knew: it reserves "no terminator" for voice and labels data for what it is.
  The journal did not, so one text filled it with warnings about something that
  was never coming.

  A warning an operator learns to ignore stops working for the case it was
  written for — a lossy link, or a peer vanishing mid-over. Data now ends at
  debug, with the same fields, and the call-ended event is still published.

### Notes
- One text message still produces seventeen `call started` lines at info, one
  per burst, because each Homebrew burst carries its own stream ID and is its
  own transmission to the tracker. The history merges them into one entry; the
  log does not. Left alone as an observation rather than fixed, because
  suppressing them would hide the only per-burst record there is.


### Changed
- **Three derivations that had been written out repeatedly now have one copy
  each.** No defect was found in any of them — every copy agreed — which is
  precisely why they were worth collapsing: the slot polarity rule had two
  copies that agreed right up until one was changed.

  - **`dmrfec.SlotTypeInfo`** packs a colour code and a DMR data type into the
    octet that carries them. It was written inline twice in the IPSC encoder
    while `SlotType` computed the same nibbles a third time for the air
    interface. On the air the field is twenty bits, eight of these plus Golay
    parity; over IP Site Connect it is the eight alone. **Both now pack them
    the same way by construction**, which is what ADR-0045's finding — that
    byte 51 agrees with the frame's own data type in 153 of 162 captured frames
    — depends on.
  - **`ipscbridge.streamFor`** derives a 32-bit Homebrew stream ID from a
    16-bit IPSC one and the sender's radio ID. Three copies: voice signalling,
    voice frames, and text. A stream ID that disagreed with itself
    mid-transmission would split an over in two.

  A test checks the packing across all 256 colour code and data type
  combinations, and against three octets a real XPR8300 sent: `0x41` on a voice
  header, `0x42` on a terminator, `0x43` on a text burst.

### Notes
- The console already renders a text correctly: a non-voice call gets a "data"
  tag and the "no terminator" warning is reserved for voice, so a text ending by
  timeout does not read as a fault. Checked rather than assumed, and nothing
  needed changing.


### Fixed
- **One text message produced ten entries in the call history**, measured, which
  is how voice gets pushed out of a fifty-entry list.

  A call ended on any data sync frame after the first. That was complete while a
  data burst could only be a voice LC header or a terminator, and it survived
  the Homebrew text shape *by accident*: those bursts each carry their own
  stream ID and are one frame each, so the frame count never passed one and the
  line never fired.

  **An IPSC text is a run of bursts sharing one stream ID.** Every second one
  ended the call and opened another. This is the same damage that was fixed once
  already for the other shape, arriving through a door nobody had closed.

- **Every text burst after the first released the contention reservation.** So
  another station could key up and interleave with a message still in progress,
  which is the exact thing contention exists to prevent, and it would present as
  two people talking over each other with nothing in the journal to explain it.

  Both sites tested the frame type alone; both now require the data type that
  says which kind of data burst it is.

- **The `FrameType` doc asserted an invariant that is not one.** It said
  FrameTypeSync appears exactly twice per stream. That is true of a *voice*
  stream and false of a text, and reading it as general is what produced both
  defects above.

### Changed
- **Test fixtures now distinguish a voice header from a terminator.** They built
  both as a bare `FrameTypeSync`, so a helper made every data burst a
  terminator and would have let these defects through as passes.

  `hbp-voice-live.pcap` settles which is which: ten data sync frames of data
  type 1, the voice LC header that opens a transmission, and ten of type 2, the
  terminator that closes one. The captures were checked before the tests were
  changed, because the alternative was deciding the code was wrong on the
  evidence of a fixture that predated the distinction.


### Fixed
- **Parrot swallowed text messages, and one case lost them silently.** Found by
  a bug hunt, created by the text work earlier the same day.

  `Handles` tested the talkgroup, the call type and the timeslot, which was
  complete while IP Site Connect carried only voice. Since ADR-0045 a text
  arrives as a data burst, and one addressed to the parrot number matched every
  condition.

  A text to the parrot talkgroup was merely odd — recorded and played back.
  **A private text to the parrot radio ID was lost.** A private call to that
  number matches on either timeslot, so any private text to it was consumed,
  never routed and never delivered, while the sender's radio reported success:
  the repeater acknowledges on RF one hop away and a master is not part of that.
  Silent, plausible, and invisible to the operator.

  `hbp.Data.IsUserData` now distinguishes a message from audio and from the
  signalling that wraps it. **The first attempt rejected all data bursts and was
  wrong**, because a voice LC header and a terminator are data bursts too and
  belong to the transmission they open and close — rejecting them would have
  sent the beginning and end of an echo test to the whole network. The IPSC
  parrot test caught that within a minute.

- **`ipsc.MessageFor` was declared and called by nothing.** `cmd/ipsc-probe`
  uses `Responder` instead. `PeerMessageFor` was written directly beneath it as
  its mirror without anybody noticing the original was dead, so the pattern
  produced a second copy of itself before it was found.

- **The `ipsc` package doc said "seven message types".** It said that for as
  long as the package knew seven and went on saying it after voice and then text
  were added, so it read as a claim about the package while describing one
  capture. Ten now, with the provenance of each named.

### Removed
- **The text burst counter**, entirely. 0214 took it off the Traffic panel
  because a burst is not a message; what remained was a field populated on every
  text, summed in `app.go`, exposed in the API and read by nothing. Keeping it
  with a comment explaining why would have been the same pattern wearing a
  rationale.

### Notes
- `git checkout` on a file with uncommitted work reverted an entire fix rather
  than the deliberate break it was meant to undo, and the suite then reported no
  failures at all because nothing compiled. **A test run that reports nothing is
  not a test run that passed.** Breaks are undone with a file copy taken first.


### Changed
- **The Traffic panel is four metrics, not ten**: datagrams in, voice frames,
  collisions, ignored.

  An operator glancing at it asks four things — is anything reaching me, is
  audio moving, why was a transmission refused, is something being turned away.
  The other six answered none of them:

  - **Datagrams out** and **answered** both shadow datagrams in. Three columns
    for one fact.
  - **Forwarded** is a permanent zero without a bridge configured.
  - **Text bursts** is not a message count. One text is seventeen to
    twenty-odd bursts, so the number answers nothing anybody asked. If text
    ever deserves a figure it is *messages*, and Last-heard is its home.
  - The **two voice frame columns and two ignored columns** were the same
    question asked twice. Which protocol a peer arrived on is in the table
    below, where the Link column already says so.

  **The two listeners are summed in the console, not in the payload.** The API
  keeps every counter apart, `/healthz` still reports each socket, and nothing
  is lost for debugging — only the glance is simplified.

  This reverses a position taken earlier the same day, and the reason it
  reverses cleanly is that the earlier objection was to folding IPSC into a
  field named `frames_accepted` on the Homebrew listener. Renaming the column to
  plain "voice frames" makes the name true, and the objection dissolves.

### Fixed
- **A test required the panel to draw `answered`**, which was the wrong thing to
  assert. It exists because a single `dropped` counter showed a permanent amber
  2 — QSP working, indistinguishable from a fault — and splitting it into
  answered and ignored was the fix.

  **The split is what protects the operator, not whether both halves are
  drawn.** The assertion now requires that `ignored` is the counter shown and
  that `dropped`, which is both together, is not.

### Notes
- Breaking the merge was not caught by anything, so a test now requires the
  console to read `ipsc.voice_frames` and `ipsc.ignored`. Dropping the IPSC term
  is one line and would silently restore the panel's old lie: zero voice frames
  on a network carrying only Motorola audio, with a hint blaming a hotspot that
  was not involved.


### Added
- **A text from a hotspot reaches Motorola repeaters**, closing ADR-0045's
  second direction. The encoder reads the information block back out of the
  Homebrew burst and writes it where a repeater writes one, as `0x83` for a
  group text and `0x84` for a private one.

  **The whole bridge is asserted for one burst**: a real captured text is
  converted to Homebrew and encoded back, and the frame that comes out must be
  the frame that went in wherever this project understands the bytes — same
  twelve octets, same DMR data type, same call type, same Slot Type, 54 bytes.

### Fixed
- **`IsTerminator` answered true for anything that was not voice**, and that
  dropped every outbound text.

  `FrameTypeSync` means "a data burst", and a voice LC header, a terminator and
  a text message are all data bursts. The method tested the frame type alone.

  **It was harmless until text arrived and then it was not.** A voice header
  reaches the encoder before a transmission is open, so answering true for one
  cost nothing — but a text reaches it at any time and was treated as a
  terminator and discarded. The same reading would have cut an over short had a
  hotspot ever sent a voice header mid-transmission, which is a latent defect on
  the audio path that nothing had exercised.

  It now requires data type 2, Terminator with Link Control, which is what a
  terminator is.

### Notes
- **Byte 12 is the one byte the shared preamble writes wrongly for text.** Every
  captured data burst reads `0x01` there where voice reads `0x02`. It is
  corrected in the text builder rather than made a parameter that only one
  caller would ever pass, and a test asserts it on the wire.
- The outbound path no longer needs three headers, a superframe or a
  terminator: **a text is one datagram**, and the test requires exactly one
  message back from the encoder rather than at least one.


### Added
- **A text from a Motorola repeater reaches hotspots.** The inbound half of
  ADR-0045: the listener recognises `0x83` and `0x84`, the converter re-wraps
  the burst, and routing carries it like any other transmission.

  **Voice has to be rebuilt; text has to be re-wrapped**, and that is why this
  is short. IPSC strips the forward error correction from vocoder frames, so
  converting audio means regenerating FEC, computing an EMB and placing the
  burst in a superframe — none of it possible without state across frames. A
  text block is already the 96 bits a data burst carries. It needs BPTC coding,
  a Slot Type and a sync pattern, all from the burst in hand, and **no
  superframe state at all** — data bursts have no superframe, and inventing one
  would be state that lies.

- **`dmrfec.BuildDataBurstFromBlock`**, which assembles a burst from an
  information block that is already formed. `BuildDataBurst` computes
  Reed-Solomon parity over a Link Control on the way, and running a text block
  through it would compute parity over bytes that are not a Link Control and
  overwrite two of them with the result.

- **A text burst count**, per peer and on the Traffic panel, separate from
  voice frames. One figure covering both would answer neither question, and
  "voice frames" that included texts would be a number whose name is a lie.

### Notes
- **A private text stays private across the bridge**, and there is a test for it
  because the failure mode is the worst available: it works, it is silent, and
  everyone on the talkgroup sees the message.

- **A Rate 3/4 burst is refused rather than truncated.** Those carry twenty-two
  octets where a data burst holds twelve. Placing the first twelve would deliver
  a text with a hole in it, which a radio would display as text — **half a
  message delivered is worse than none, because it looks like it worked.**

- **The round-trip is asserted, not the shape.** The test decodes the burst the
  converter built and requires the same twelve octets back. "A burst was
  produced" is the assertion that passes while the bytes are wrong.

- The slot polarity rule existed in two places for about a minute. Both copies
  read the same, which is exactly how they stay right until one is changed.


### Added
- **`ipsc.KindTextGroup` and `ipsc.KindTextPrivate`, and `Message.AsText`** —
  the first half of text over IP Site Connect. Decoding only; nothing is routed
  yet.

  A text burst is laid out exactly as a **voice header**: twelve-octet block at
  byte 38, zero at 50, DMR Slot Type at 51, and the two-byte tail ADR-0042 could
  not derive. Byte 50 was zero in all 150 captured 54-byte frames and byte 51
  equalled `(colourCode << 4) | dataType` in all 150, so there was nothing new
  to design.

  **QSP does not decode the message.** A Rate 3/4 payload is an IPv4 UDP
  datagram whose source address is `0x0c` followed by the sender's 24-bit radio
  ID — Motorola's radio-IP scheme carrying its Text Messaging Service. ADR-0037
  settled the principle for audio and it holds here: a bridge carries the
  payload and rebuilds the wrapper. Reassembling TMS would be inventing a
  requirement.

  The 34-byte frame seen once at the end of a transmission is **refused rather
  than guessed at**. Its marker is `0x13`, which is not a DMR data type, and
  nothing in this project knows what it is.

### Notes
- **A first-draft test read the payload offsets off a single burst.** It checked
  that the destination inside the block matched the envelope on *every* burst,
  having taken the offsets from one CSBK and assumed they held everywhere. A
  Data Header lays its twelve octets out differently and the test failed on the
  first one it met. Caught by the test rather than on air, which is the first
  time today that has happened rather than the reverse.

- **Then the same class of thing again, in the tests themselves.** Moving
  `TextBlockAt` by one byte broke nothing: every assertion checked the block's
  *length* and its surroundings, and a block read one byte early is still twelve
  bytes long — simply the wrong twelve. A CSBK burst carries the destination and
  source inside the block, so those now pin the offset by content.


### Added
- **[ADR-0045](docs/adr/ADR-0045-ipsc-text-messages.md) and
  `testdata/ipsc/ipsc-text.pcap`**: text over IP Site Connect, decoded from a
  capture. No code is written for it yet; this records what the bytes are.

  **`0x83` is a group text and `0x84` a private one**, confirmed by the
  destination in both the envelope and the payload. Text is carried as real DMR
  data bursts — CSBK, Data Header, Rate 1/2 and Rate 3/4 — inside the same
  envelope as voice, including the `00 0a 80 0a 00 60` constants. Byte 12 reads
  `01` where voice reads `02`, byte 41 counts blocks remaining, and **byte 30
  equals the low nibble of byte 51 in 153 of 162 frames** — two independent
  encodings of the DMR data type agreeing, the same pattern that validated the
  voice frame shape.

  Byte 52 reads `0x3b` in 150 of 162, matching `ipsc-master-voice.pcap` from the
  same repeater. A third session finding it constant per device strengthens
  ADR-0042's reading that it is a measurement.

### Fixed
- **§8g's open list ran 1, 3, 4, 5.** Item 2 went missing in 0197 when parrot
  closed and the list was renumbered by hand. Corrected, with the text work
  added as item 1.

### Notes
- **The acknowledgement theory was wrong, and the operator disproved it in two
  sentences.** ADR-0045 originally read the four-to-five second repeats as a
  radio retrying against a reply QSP never sent. **The repeats were the operator
  pressing send**, and the radio reported success — while QSP dropped all 119
  bursts, so the recipient received nothing. The acknowledgement came from the
  repeater on RF, one hop from the radio, and a master is not part of it.

  So this is a parser and an encoder, with no protocol conversation to hold.
  ADR-0045 is amended in place rather than superseded, because its decision did
  not change — only a consequence marked unchecked, which is now checked and
  false.

  **A repeating pattern in a capture looks identical whether a machine or a
  person produced it**, and two questions settled in seconds what no amount of
  reading timestamps could. They should have been asked before the record was
  written.

- **Outbound text fails silently today, and has since the transmit path was
  written.** A text reaches `SendVoice`, `Encode` looks for a vocoder core,
  finds none, and returns nil. No frames, no error, no log line — the
  transmission evaporates. Whatever else changes, that must become visible.


### Added
- **A repeater's callsign is looked up and shown**, from the RadioID registry
  QSP already caches for call views.

  **A lookup is marked as one.** A Homebrew peer states its callsign at login
  and QSP repeats it; an IPSC repeater states nothing, so anything shown for one
  is QSP matching a radio ID against a public registry that can be stale, or
  that describes the operator rather than the repeater. The console renders it
  with a dotted underline and says so on hover, because presenting a guess in
  the same style as a statement is the shape of fake data §7 forbids.

  The registry is the *subscriber* database, so many repeater IDs are simply
  not in it. Those still read "not sent", which remains the honest answer.

### Notes
- **Parrot works on a Motorola repeater**, confirmed on air 2026-09-03.

  It proves more than parrot. The replay went out through `SendVoiceTo`, a path
  nothing else uses, and was paced by `parrot.Player`, the timing loop extracted
  from `internal/peers` in 0201. Both were written, tested against fixtures and
  never run until then.

- **§8d, §8e and §8f carry a superseded banner now.** §8f's open list still
  described IPSC as having no voice and no listener — true when written, false
  for weeks — and it sits *above* §8g, so anybody reading top-down met it first.
  That is the same failure as §0's table saying access control was missing, and
  it is the second time in one day a stale summary cost real work.

- Breaking the change caught it in `internal/server` and **not** in the adapter
  that fills the field: the server tests use fixtures, so they prove the flag
  survives the handler and say nothing about whether anything sets it. A source
  assertion in `cmd/qsp` covers that, the same blunt instrument used for the
  member password an hour earlier.


### Added
- **Motorola repeaters can be added and removed from the access control page**,
  and the change takes effect on save rather than on restart.

  `ipsc.allowed_peers` was read once when the listener was built. The console
  saves the whole configuration, so an operator could add a repeater, see the
  save succeed, get no restart warning, and watch the repeater go on being
  ignored. **That was live rather than latent**: `handleSaveConfig` already
  wrote the IPSC block to disk. It is the third instance of this shape found in
  one day, after the master's access lists and parrot before them.

  The allow list now sits behind an atomic pointer, replaced whole rather than
  mutated, because a map read on the serve goroutine and written by a config
  save is a race the detector would only sometimes catch.

  The page's IPSC section is deliberately not one of the four lists. The shape
  differs — a plain array of radio IDs with no mode — and so does the meaning:
  **an empty IPSC list admits everybody**, the opposite of an empty "allow only"
  list above. One control for two meanings is what the descriptions on that page
  exist to prevent. The panel is hidden entirely when IPSC is off.

- **`ipsc.enabled`, `listen_address`, `master_id`, `peer_timeout_seconds`,
  `colour_code` and `slot_bit_is_timeslot2` are named by `NeedsRestart`.** They
  are read when the listener is built and no running listener can adopt them.
  `allowed_peers` is deliberately absent, because it is now applied live.

### Changed
- **A member's password is ten characters, not forty-three.** The screen that
  issues one is aimed at a club member setting up a hotspot, probably typing on
  a phone; it was handing them 32 random bytes as mixed-case base64, because one
  function served both that and a link passphrase pasted between two servers.

  `peering.NewMemberPassword` draws ten characters from an alphabet with no
  `0`/`O` or `1`/`l`/`I`, grouped as `cg9w-b7d-frh`. That is a little over 47
  bits.

  **Not something memorable, and the reason is the protocol.** Homebrew
  authentication is a challenge-response, so the password never crosses the
  wire — which also means anyone who captures one login can try candidates
  offline as fast as they can hash. A postcode is five digits and falls in well
  under a second, and this port faces the internet with thousands of datagrams
  already logged from radio IDs it does not know. `NewPassphrase` is unchanged
  for links, and a test keeps the two apart.

### Notes
- **Existing passwords are unaffected.** They are PBKDF2 hashes in a file and
  nothing about them depends on how the plaintext was generated.
- Breaking each change checked the tests. **Two of the three were caught; the
  password swap was not**, because the test asserted what the generator can do
  rather than what the handler calls — the same wiring-versus-library gap that
  produced two bad tests earlier in the day. A source-level assertion now covers
  it, which is blunt and is the right instrument for "which function is called".


### Fixed
- **A banned radio was banned on hotspots and carried by Motorola repeaters**
  ([ADR-0044](docs/adr/ADR-0044-access-control-covers-ipsc.md)). The subscriber
  list bans a *radio*, not a repeater, and it was checked only on the Homebrew
  data path. The same operator got two answers on the same network depending on
  which door they walked through — an access control system that could be walked
  around by keying a different radio.

  The check now runs in `DeliverFromIPSC`, using the same lists and the same
  refusal wording. **There is no IPSC access configuration**: an IPSC repeater
  announces less, not more, and everything the checks need is in every frame.
  Registration was already covered by `ipsc.allowed_peers` and talkgroups by
  routing ingress, including the repeater-to-repeater path.

- **Two of the four access lists were saved from the console and did nothing.**
  Talkgroup lists reached the routing core on reload; registration and
  subscriber lists were read when the master was constructed and never again,
  and `NeedsRestart` named neither. **An operator banning a radio got a
  successful save, no restart warning, and a ban that was not in force** — the
  same failure recorded three lines into `NeedsRestart` for parrot, found the
  same way. `Master.SetAccess` applies them now.

- **§0's table said access control was "missing — next".** Line 764 of the same
  file said it was built, and the code agreed with line 764: all four lists
  parsed, wired and carrying traffic. Several turns were spent planning work
  that had been done, because §0 is what every session reads first and nobody
  re-reads.

### Changed
- **ADR-0020 moves from Proposed to Accepted.** It described a design that was
  built and has been carrying traffic for weeks; the status was stale rather
  than the decision unsettled.

### Notes
- **A refused IPSC transmission is logged once, not per frame.** Sixty frames a
  second of one radio is a journal nobody reads. Constitution §18 still holds:
  the transmission is named, with subscriber, talkgroup and timeslot.
- **The refusal happens after the console has observed it**, the same order the
  Homebrew path uses. An operator asking who is transmitting is better served by
  seeing the station being refused than by it vanishing.
- **The first version of the listener test passed with the check removed.** It
  sent a permitted transmission and then a banned one down one listener, and the
  second was refused for contention rather than by the ban, so the silence it
  asserted proved nothing. Each case now gets its own listener. That is the
  third time in this session a first-draft test asserted the wrong thing.


### Fixed
- **A doc comment was a malformed compiler directive**, and it stopped the
  operator's gate chain before the tests ran.

  `// go:embed cannot reach outside its own directory` reads to staticcheck as a
  typo for a real directive (SA9009), because a directive has no space after the
  slashes. `gofmt` and `go vet` both pass it, and the development container has
  no staticcheck and cannot get one — the module proxy is outside its allowlist.

  **The lint was the smaller half.** The gate chain is
  `gofmt && go vet && staticcheck && go test && go test -race`, so a staticcheck
  failure means **the suite never runs**, and the build and scp on the following
  lines are not part of the chain and run anyway. Patches 0203 and 0204 were
  both applied without their tests ever executing, and a binary reached the
  server that way.

  §8g records the two rules: never begin a comment line with a word a directive
  could start with, and expect an unverified staticcheck to fail as a chain that
  stops early rather than as a test that fails.


### Fixed
- **A changelog entry named a symbol the documentation gate read as a path**, so
  0203 as delivered failed `TestDocumentedPathsExist`. Reworded.

  **It reached a patch because the check before committing counted the failures
  into `/dev/null`** rather than listing them. §7 says never count failures, and
  this obeyed the letter while defeating the purpose — a pipeline ending in
  `-c`, `wc -l` or `>/dev/null` is the same defect in different clothes. §8g
  records the rule as "read the names", and the only safe form as the one that
  diffs sorted names against the baseline.

### Added
- **§8g now covers the whole of 2026-09-03**: the master voice capture and what
  it confirmed, parrot on the IPSC path, the two things learned at the bench,
  and a refreshed open list with four items closed.


### Fixed
- **The Traffic panel told the operator something false.** Its voice frame count
  came from the DMR listener alone, so a network whose only traffic was Motorola
  repeaters showed zero — and the console's hint then fired, advising the
  operator to check a hotspot that had nothing to do with anything.

  **A confidently wrong hint is worse than no hint**, because an operator who
  learns to disbelieve one warning stops reading all of them. The hint now also
  requires the IPSC frame count to be zero, and no longer names hotspots
  specifically.

  The Motorola listener's figures appear beside the DMR listener's rather than
  added into them: those are documented counters for one socket, and summing two
  into them would change what an existing number means without saying so. The
  two listeners also do not count the same things, and one total would imply
  they do.

- **`VERSION` is read by something now.** It was read by nothing at all: the
  number was bumped in three consecutive patches while `qsp --version` reported
  a pseudo-version from `debug.ReadBuildInfo`, and nobody noticed until an
  operator ran the command and compared.

  `cmd/qsp` already had a `version` variable for `-ldflags -X` that nothing ever
  set, which is the same failure one level along — a mechanism that exists, is
  documented, and is never invoked. A release built the way this project is
  actually built would still have reported nothing.

  The `Version` constant in `internal/buildinfo` is compiled in unconditionally, with
  **a test that reads the real VERSION file and fails when the two disagree**.
  Two places holding a release number is only safe if something notices when
  they drift. The linker flag still wins where it is set.

- **`qsp --version` now reports both**, as `0.1.44 (v0.0.0-…-6db5cc98ec75)`. The
  release number is what goes in a release note; the commit is how an operator
  checks that the binary on a server is the one they just built, which §7
  requires because `systemctl` reports that something started and not what.


### Added
- **Parrot runs for Motorola repeaters.** A repeater operator can key the parrot
  talkgroup and hear themselves back, which every hotspot user has been able to
  do since 0.1.12.

  **The reason it did not was a comment that had stopped being true.**
  `DeliverFromIPSC` said parrot could not run because "there is no path back to
  an IPSC peer". That path was built in 0195 and a repeater keyed on it the same
  evening; the comment outlived the fact and was switching off a feature. §7
  names a stale comment as a defect, and this is what one costs.

  It reuses the existing `parrot.Recorder` unchanged. The replay timing moved
  into a new `parrot.Player` so that **the sixty-millisecond frame interval
  exists in exactly one place** — a second copy of that loop is a second place
  for a drift bug to live and be fixed in only one of them. `internal/peers`
  keeps its own sink and all ten of its playback tests, unchanged.

- **`ipsclink.Listener.SendVoiceTo`**, which sends to one repeater and no other.
  It is a separate method rather than a flag on `SendVoice`, which deliberately
  excludes the origin: a boolean that inverted which peers receive a
  transmission would be one argument away from broadcasting somebody's echo test
  to the whole network, and the two call sites would look identical.

### Notes
- **The IPSC listener has its own recorder, not the DMR listener's.** Both key
  recordings by radio ID and the two protocols share the DMR ID space. This
  network had 3132910 registered on both listeners at once on 2026-09-02 — a
  Pi-Star and an XPR8300 — and a shared recorder would have merged their
  recordings and replayed one operator's audio into the other's radio with
  nothing logged. Two recorders degrade to two independent parrots.

- **A group call, on the same talkgroup as the Homebrew side, and both were
  already settled.** [ADR-0028](docs/adr/ADR-0028-parrot.md) established that
  QSP cannot answer a private call: the addressing lives inside the burst, in
  the Link Control, under its own error correction, and a radio believes that
  rather than the wrapper. Swapping source and target in the wrapper put five
  replays out at correct timing that the radio muted, because the Link Control
  still read "private call to 9990". Rewriting it means decoding and re-encoding
  a burst, which is what QSP does not do and what lets parrot exist without a
  vocoder.

  **There is one `dmr.parrot.talkgroup` and both listeners use it.** On this
  network it is 9990, in production since 2026-08-31, chosen because most radios
  already carry that number. Nothing about IPSC changes it.

- **The talkgroup must be in the repeater's codeplug**, and QSP cannot check it.
  ADR-0043 states the limit: authority over delivery, none over transmission. A
  repeater receives everything and decides for itself what to put on the air, and
  an IPSC peer announces no subscriptions. So IPSC parrot can be entirely correct
  and produce silence. The startup log says so where an operator will see it.

- **`dmr.parrot.timeslot` and `ipsc.slot_bit_is_timeslot2` interact**, and
  nothing relates them. They are set in different sections, and a parrot on
  timeslot 2 never claims frames from a repeater whose slot bit converts to
  timeslot 1. A test found this by failing.

- Each new assertion was checked by breaking the code it rejects: parrot not
  consuming, parrot consuming everything, replaying to every peer, and one
  shared recorder. **The first two were not caught by the first version of the
  tests**, which exercised `parrot.Recorder` rather than the listener's wiring
  of it — a test asserting the library rather than what a radio would hear.


### Added
- **`testdata/ipsc/ipsc-master-voice.pcap`: a Motorola master sending voice.**
  Every other IPSC fixture is a repeater talking to a master; this is the first
  byte this project has of a master talking to a repeater, captured with
  `cmd/ipsc-peer` against an XPR8300 in master role.

  **It confirms the shape ADR-0042 derived from peer captures alone.** Headers
  and terminators 54 bytes, voice 52/57/66, byte 31 equal to `len - 32` across
  276 voice frames with no violations, and the order `HHH (AfffLf)* T` in all
  three transmissions without exception.

  **22 of the 24 bytes from byte 30 onward are what QSP already builds**,
  including the Reed-Solomon parity `90 b2 a0` — computed from the Link Control
  rather than copied, and appearing in no earlier capture. Only bytes 52 and 53
  differ, which are the two ADR-0042 recorded as underivable and writes as zero.

- **A byte-for-byte differential test against that master**, plus a test that
  reads the header count out of the fixture rather than asserting a constant, so
  three headers is what the radio does rather than a number chosen when only
  peer captures existed.

### Notes
- **Bytes 52 and 53 are characterised, not decoded.** Byte 52 is constant within
  a session and varies between them: `0x3b` throughout this capture, `0x3c` and
  `0x1e` for the two hosts in `ipsc-two-peers.pcap`. Two sessions of the same
  colour code give different values, so it is not a function of the colour code
  — a correction to an earlier reading that aggregated across captures and
  concluded it varied within one. Byte 53 changes frame to frame, 35 to 65 here,
  and no sum, XOR, two's-complement or CRC-16 over any range tried reproduces
  it.

  One stable byte and one wandering byte, per device and per session, unrelated
  to the frame's contents, is the shape of a measurement rather than of derived
  data. **That is a reading of the numbers and not a decoding**, and nothing
  depends on it: a repeater accepted QSP's zeros on air and keyed.

- **A master with no peers registered sends nothing at all.** Four minutes of
  capture on a live link produced not one datagram from it. It binds its port
  and waits, so there is no announcement behaviour QSP is missing.

- **IPSC has a second refusal vocabulary after all.** §7 records that ICMP
  unreachable is ignored and silence is the only way it says no. A master whose
  port is not bound answers with ICMP port-unreachable, ten times in this
  session, once per registration attempt. The peer ignores it and retries, which
  is why registration succeeded the moment the port was corrected — but the ICMP
  was there, and a `tcpdump` filter containing `udp` hides it.

- The master's `0x91` and `0x97` bodies came back **byte-for-byte identical** to
  those committed in `responder.go` from a capture weeks earlier, and `0xf1`
  identical but for 19 bytes in the middle that differ between sessions,
  confirming that field is entropy.


### Added
- **`cmd/ipsc-peer`**, a bench instrument that registers to a real IP Site
  Connect master and prints everything that master sends.

  **Every capture in `testdata/ipsc` is the same half of the conversation**: a
  repeater talking to a master. There is not one byte of a master talking to a
  repeater. Everything QSP knows about being a master it inferred from watching
  peers, which shows what a master must *answer* and never what a master
  *initiates* — and a gap cannot be found by studying the thing that has it.

  It replays one SLR5700's registration from `ipsc-phase2-registration.pcap`
  with the sender ID substituted: `0x90` register, `0x96` keepalive, `0xf0`
  once after the reply, `0x85` periodically. Most of those bytes have no known
  meaning, so the program cannot be right by construction and the master is the
  oracle — if it accepts the registration the bytes were good enough, and if it
  does not, the failure says which of them matters.

  **It is not a route back to peer support.** ADR-0043 settles that QSP is the
  master and never a peer in production; this never ships in `cmd/qsp`, and an
  operator putting a repeater into master role for an afternoon is not a club
  running a second master.

- **`ipsc.PeerBody` and `ipsc.PeerMessageFor`**, the mirror of `CapturedBody`,
  carrying the same warning: a recording of one repeater's requests rather than
  an implementation of IPSC.

### Notes
- **A peer and a master do not open with the same byte**, and a test now says
  so. The first body byte is a property of the radio — `0x66` for the captured
  SLR5700, `0x6a` for the XPR8300. A tool reaching for `CapturedBody` where it
  meant `PeerBody` would announce itself with the master's value, and since
  IPSC's only refusal vocabulary is silence, that failure presents as a master
  that never answers with nothing to say why.
- `-listen` and `-master` are deliberately separate flags. A Motorola repeater
  has two port fields for the same reason, and conflating them produces ICMP
  unreachables from a configuration that looks correct. In the capture the peer
  sent to the master's 50000 and received on its own 50004.


### Added
- **[ADR-0043](docs/adr/ADR-0043-qsp-is-the-master.md): QSP is the master, and a
  club runs no second one.** Every Pi-Star and every Motorola repeater points at
  QSP. No Motorola master repeater alongside it, nothing commercial, no second thing to
  configure and keep alive.

  **QSP is never an IPSC peer in production**, which removes half a protocol
  from the project's obligations permanently: registration as a client, the
  ten-second retry, keepalive as a peer, and the behaviour of a peer whose
  master vanishes are all absent, and their absence is now a decision rather
  than a gap.

  The reasoning is that QSP is the only component that can see the whole
  network. A Motorola master sees IPSC peers; a Homebrew master sees hotspots.
  Routing, last-heard, subscription, access control and the call record are all
  whole-network facts, and every one is partial in a deployment where something
  else holds the centre.

  **It is replace, not augment**, and that cost is accepted on purpose: a club
  whose existing IPSC master they cannot reconfigure cannot adopt QSP
  incrementally.

  The record also states the limit of "QSP controls all audio": it has authority
  over *delivery*, not over *transmission*. A repeater receives everything and
  filters by its own codeplug, which QSP cannot learn and must not guess at.

### Notes
- **`VERSION` is deliberately not bumped for this patch.** The file is read by
  nothing: `qsp --version` comes from `debug.ReadBuildInfo()` and reports a
  pseudo-version carrying the commit hash. It was bumped three times in 0195,
  0196 and 0197 before anyone checked, which is the same
  declared-and-read-by-nothing shape §8a exists to catch — produced while
  quoting the rule that catches it.

  It wants a decision rather than a fourth bump: either stamp it into the build
  with `-ldflags -X` so `qsp --version` reports it, or delete it and let the
  commit hash be the only version there is. Bumping it again first would be
  choosing neither.


### Added
- **Motorola repeaters appear in Connected peers.** The IPSC listener has held
  peers and calls since it was written and nothing read them, so a repeater was
  visible in `/healthz` and the journal and nowhere an operator looks. The data
  was correct and merely unreachable, which is why nothing noticed — the
  "declared and read by nothing" shape §8a names, for the tenth time.

  **The two are labelled rather than merged silently.** A Homebrew peer
  announces a callsign, a location and its talkgroups; an IPSC repeater
  announces none of them, because IP Site Connect does not carry them. In one
  unlabelled table a repeater reads as a hotspot that failed to configure
  itself, and an operator would go looking for a fault that is not there. The
  peer table gains a Link column, and the cells that cannot be filled say why:
  *not sent*, *not heard yet*, *all, filtered at the repeater*.

- **A repeater's colour code is shown**, learned from its own traffic under
  ADR-0042. A repeater that has never transmitted reads *not heard yet*, which
  is exactly the case where the mirroring is falling back to
  `ipsc.colour_code` — the fastest way to see whether it is working.

- **`CallView.EndedAt`**, so recent calls from two listeners can be merged into
  one list that is genuinely most-recent-first. `Ago` is a rendered string and
  cannot be sorted; without a real timestamp the list would be two lists end to
  end, each internally correct and the pair misleading about what happened when.

### Fixed
- **A design token that resolves to nothing is now a test failure.** This patch
  shipped one on the way: a pill styled `var(--color-text-muted)`, a token that
  has never existed. An undefined custom property is not an error — the
  declaration is dropped and the element inherits, so text renders in whatever
  colour its parent had, which on a dark panel can be invisible. Nothing in the
  build, the tests or the browser console says a word, and the comment above
  `.muted` records the same failure reaching production once already.

  Every class was already checked; a class styled with a token that does not
  exist passed that check and still did nothing.

### Notes
- **Traffic counters are deliberately not merged.** They are a documented set
  of figures for one socket, and summing two into them would change what an
  existing number means without saying so. The IPSC listener's counters stay in
  `/healthz`, where they already have names.
- **`/api/peers` is unauthenticated and this adds radio IDs and addresses to
  it.** An IPSC peer is already dialling a public port, so the exposure is not
  new in kind, but it is now a larger surface and should be a decision rather
  than a side effect. Named here so it is not discovered later.
- Each new assertion was checked by breaking the code it exists to reject: a
  merged list appended rather than sorted, a second source never read, recent
  calls sorted oldest-first, and the undefined token above.


### Fixed
- **`PROJECT_MEMORY.md` held six copies of section 8f, in five different
  versions, and two of 8d** — 1,174 stale lines in a 2,726-line file that calls
  itself the single source of truth.

  **It caused real damage before it was found.** A session read the first copy,
  took it as current, and drew two wrong conclusions: that the destination
  field had never moved, and that the slot polarity might be a live defect.
  Both were already correctly recorded in a copy further down the same file.

  Collapsed by content hash, keeping the most complete version of each section;
  every fact unique to a dropped copy was folded into the new §8g, and nothing
  was removed by line number. §7's rule about finding a line by content rather
  than by number applies to this file as much as to a config on somebody
  else's machine.

### Added
- **§8g**, the current state: the frame shape defect, what it cost, and what
  the on-air confirmation settled.
- **§8h**, the design for putting IPSC repeaters on the dashboard, with the two
  decisions inside it and the three things that must not be lost.

### Notes
- **Header bytes 52 and 53 do not matter to a receiving repeater.** They were
  the fifth and weakest ADR-0041 assumption and the only one that could not be
  settled by reasoning about the captures held. QSP writes zero, and a Motorola
  repeater keyed anyway. Settled by observation.
- **The slot polarity defect was latent, not live.**
  `slot_bit_is_timeslot2` is `true` on the production instance, which is what
  the encoder hardcoded, so it cost no audio. It would have bitten the first
  operator who set it `false`.
- **`go test -race` needs `CGO_ENABLED=1` in the development container**, where
  the default is 0. Without it the command refuses rather than running, and a
  gate that declines to run scrolls past like one that passed. Recorded in §7.


### Fixed
- **The outbound frame shape was wrong, and no test could see it**
  ([ADR-0042](docs/adr/ADR-0042-the-outbound-frame-shape-is-measured.md)). QSP
  sent 33-byte headers where a repeater sends 54, and 66 bytes for every voice
  frame where a repeater cycles 52, 57, 57, 57, 66, 57. The header was built
  with no payload at all; a real one carries a full Link Control block. Frames
  reached a member's repeater — 494 of them on 2026-09-02 — and were ignored.

  **None of ADR-0041's four assumptions could have been the cause**, because
  the output was not the shape of an IPSC frame before the protocol question
  arose. All of it was measurable against fixtures already held: 326 voice
  frames and 93 headers and terminators from two repeater models, no equipment
  and no capture session.

  Measured and now built: byte 30 is the frame marker; byte 31 is
  `len - 32` on a voice frame and the timeslot on a header; the payload class
  at byte 32 decides the trailer and so the length; the trailer's last byte is
  the EMB, colour code and LCSS; bytes 38 to 49 of a header are the twelve-octet
  Link Control block, masked `0x969696` for a header and `0x999999` for a
  terminator; byte 51 is the DMR Slot Type.

  **The Link Control block reproduces bit-exact from its Link Control alone**,
  five headers and terminators from two models on two talkgroups. It is the same
  block BPTC(196,96) carries on the air, so the Reed-Solomon work already done
  under ADR-0040 supplied it unchanged.

- **The encoder ignored `ipsc.slot_bit_is_timeslot2`.** `Converter` read the
  operator's setting and the encoder hardcoded one polarity, so an instance
  configured the other way received audio on one timeslot and sent it back out
  marked as the other. Both halves were individually correct — the §8a shape.

### Added
- **A repeater is signed with its own colour code, not the network's.** A colour
  code is the air interface's co-channel discriminator: QSP does not filter on
  it and does not care what it is, but it has to write one into every header's
  Slot Type and every burst's EMB, and there is no value meaning "none". One
  number for the whole network is the one choice that cannot be right —
  `ipsc-two-peers.pcap` has two repeaters transmitting at the same moment on
  colour codes 1 and 4.

  The listener learns each peer's from the frames that peer sends, where it
  appears twice over, and mirrors it back. A peer that has never transmitted
  keeps `ipsc.colour_code`.

- **`dmrfec.LinkControlBlock`**, the twelve octets that carry a Link Control,
  factored out of `LinkControlPayload` because IPSC needs them as octets where
  the air interface needs them as bits.

- **`ipsc.Message.ColourCode`**, which reads a colour code out of either
  encoding a voice message carries.

### Notes
- **Two claims in the previous handover did not survive the fixture.**

  `body[20]` was recorded as a marker reading `0x67` on headers and
  `0x07`/`0xe7`/`0x87` on the three voice shapes. It is the low byte of the
  32-bit timestamp, equal to `timestamp & 0xff` in all 326 frames and taking 48
  distinct values. The timestamp advances by exactly 480, so the low byte falls
  by `0x20` per frame and the first superframe after the headers really does
  read those four values against those shapes. The next one does not. **A
  reading taken across a single superframe looked like a field.** Ninth time.

  **The destination field has moved.** §8f recorded that every captured
  transmission read 455. `ipsc-two-peers.pcap` holds both `0x000002` and
  `0x0001c7`, with the Link Control in the same frame agreeing.

- **Header bytes 52 and 53 are not derivable from any fixture held**, and are
  written as zero. 87 distinct values across 93 frames; seven CRC-16
  constructions over eight ranges in both byte orders match none, and sum-8,
  XOR-8 and sum-16 match at most two. This is a fifth ADR-0041 assumption and
  the weakest, because only a capture of a real master settles it.

- **Each new test was checked by breaking the code it exists to reject**, per
  §8a: a 14-byte trailer on every frame, a header with no payload, one wrong
  Link Control byte, and inverted slot polarity. Each is rejected by name.


### Fixed
- **The IPSC transmit path was never wired, and 0192 shipped inert.**
  `SetIPSCSink` was written, exported and unit-tested, and `cmd/qsp` never
  called it: the edit that should have added the call anchored on the wrong
  indentation and failed silently.

  **It built, passed `go vet`, passed `staticcheck` and passed every test**, and
  the only symptom was no audio reaching a Motorola repeater — which is
  indistinguishable from the inference in
  [ADR-0041](docs/adr/ADR-0041-ipsc-transmit-from-inference.md) being wrong. Had
  it not been caught by the absence of a startup log line, the next hours would
  have gone on debugging a protocol hypothesis while the code that implements it
  was unreachable.

  §8a names this shape — **what is declared and read by nothing** — and this is
  the ninth time. Two guards now: the startup always logs one of two states, so
  the absence of both is visible; and a test asserts that a sink set through
  `SetIPSCSink` is actually reached.

### Notes
- **Every capture in hand was checked for the missing direction.** Seven files,
  970 voice frames, all addressed to the master. No capture of a master sending
  voice exists, which is now verified exhaustively rather than assumed.

### Added
- **QSP sends voice to Motorola repeaters**
  ([ADR-0041](docs/adr/ADR-0041-ipsc-transmit-from-inference.md)). A Motorola
  operator is now heard by the network *and* hears it, and repeater to repeater
  works as a side effect.

  **This direction has never been captured, and it is built from inference at
  the operator's direction.** ADR-0029 is not withdrawn: it governs everything
  else, and it governs this the moment a capture exists. What is written is a
  hypothesis with a test plan.

  Measured, not guessed: bytes 1 to 4 are the **sender's own** radio ID, so a
  master relaying somebody else's audio signs it with its own and the
  originating radio travels in the body's 24-bit source. That was the field most
  likely to be wrong and a capture had already answered it.

  Assumed, in the order to check if it is silent on air: that a repeater accepts
  what a repeater sends; that bytes 12 to 14 are the constant `02 00 00` they
  read in every capture; that three headers matter because Motorola sends three;
  that the call counter may start anywhere.

- **54 vocoder cores round-tripped Motorola to Homebrew and back, unchanged.**
  The envelope may be wrong and a capture fixes that; audio that survived the
  round trip is the part that could not be discovered later.

- **A repeater receives everything and filters by its own codeplug.** An IPSC
  peer announces no talkgroups, unlike a Homebrew peer, so filtering here would
  mean guessing at somebody else's programming.

### Changed
- **A rule that was structural is now half withdrawn.** Until this patch a frame
  could not reach a Motorola repeater at all, and a test asserted it by naming
  one as a bridge endpoint and requiring no delivery. The test is **replaced
  rather than deleted**: a Motorola repeater is still not a Homebrew peer and
  cannot be resolved as a Homebrew destination. Audio reaches it out of the IPSC
  listener's own socket, which is a different path and a deliberate one.

### Added
- **`testdata/ipsc/ipsc-two-peers.pcap`** — three repeaters registered to QSP
  with two transmitting at once, and the richest IPSC capture in the project.

- **Voice is relayed through the master, not meshed between peers.** Two peers
  transmitted simultaneously and all 326 voice frames were addressed to the
  master; none went peer to peer. This was the fork in the road: had IPSC meshed,
  the format QSP must send would be the format it already receives, fully
  decoded, and the reverse path would need no further discovery. It does not.

- **A Motorola transmission is three headers, a superframe cycle, and a
  terminator**: `54 54 54`, then `52 57 57 57 66 57` repeating, then `54` with
  the last-frame bit. Six is a DMR superframe and the payload length varies with
  position in it, so these are one voice frame carrying different embedded
  signalling rather than four unrelated types. **The header is sent three
  times.** Both repeater models produce the identical pattern.

- **The capture reader accepts Linux cooked v2 as well as Ethernet.** A capture
  taken with `tcpdump -i any`, which is what a server with several interfaces
  needs, is link type 276; the reader refused anything but Ethernet and would
  have rejected every capture taken on the production VM.

### Notes
- **What a master sends to a peer is still uncaptured.** QSP sent ten packets in
  the whole capture, every one a keepalive reply. That direction is what stands
  between two Motorola operators hearing each other, and it needs one capture
  with a repeater in the master role — now confirmed necessary rather than
  assumed.
- The capture does not record **who keyed and when**, which it should have.

### Fixed
- **The IPSC health status names the peer being refused, and can recover.**
  It reported a lifetime count of datagrams turned away by the allow list and
  named none of them. A count without a subject is not actionable: on
  2026-09-02 it read 2144, and the answer turned out to be a member's repeater —
  KB9TYC's, radio ID 3155412 — retrying every ten seconds for hours to join the
  network. Finding that out took a journal search.

  A lifetime total also never falls, so a subsystem that once turned something
  away read degraded until the process restarted, and **a status that cannot
  recover is a status an operator stops reading.** The condition is now a peer
  being refused *now* rather than ever: the listener records the most recent
  refused radio ID with its time, and health degrades only inside a
  sixty-second window — longer than the ten-second retry an unregistered peer
  uses, so a repeater genuinely knocking stays reported between attempts.

  The total is still shown, as information rather than as a verdict.

### Notes
- **The degraded status was right and the first diagnosis of it was wrong.** It
  was read as internet background noise on a port that had just been opened to
  the world, and the remedy proposed was to stop degrading on refusals at all.
  Every one of the 1800 datagrams was from one address, one radio ID, at a
  ten-second cadence. **The check had surfaced something real that nobody had
  noticed**, which is what it is for; the defect was that it could not say what.

### Notes
- **A hotspot user heard a Motorola repeater**: KB9TYC heard KD9EJA's SLR5700
  across the bridge on 2026-09-02. The first confirmation that this path
  produces audio a person hears, rather than bursts that verify against
  fixtures.
- **A second repeater model registered unassisted.** Every byte in
  `internal/protocol/ipsc` was measured from one XPR8300 on one firmware, and
  [ADR-0029](docs/adr/ADR-0029-ipsc-from-capture.md) is explicit that this was
  all the evidence there was. An SLR5700 needed no change.
- **Terminators fixed the dropped over, confirmed on air.** Before 0188, key-ups
  seconds apart produced one set of relayed frames — destinations stayed
  reserved until a timeout and the rest were refused. After it, three overs
  under a second apart all relayed, with no `call ended without a terminator`
  and no abandoned-transmission releases.
- **IPSC remains one way, and that is the design.** Nothing has ever captured a
  master sending voice to a repeater, so QSP does not know what such a frame
  contains and will not invent one. A Motorola operator is heard by the network
  and hears nobody until that capture exists — the next milestone, and now
  possible with two repeaters available.
- **A remote IPSC peer cannot follow a changing WAN address.** Motorola CPS
  takes a literal Master IP with no name to point at, so a dynamic address means
  reprogramming every repeater by hand, and the failure is silent.

### Added
- **A bridged transmission now opens and closes.** `ipscbridge.Converter` emits
  the voice LC header before the first burst and the terminator after the last.
  ETSI TS 102 361-1 clause 5.1.2.2 says a voice transmission *shall* be preceded
  by a voice LC header, so what QSP was emitting — burst A with nothing in front
  of it — was not a valid transmission at all.

  Against the real capture: **3 keyups, 3 headers, 54 voice bursts, 3
  terminators.** The keyup count is read from the protocol's own first-frame
  flag rather than written into the test, so a different fixture does not break
  it.

- **`Convert` returns a slice**, because a moment in a transmission is not
  always one burst: nothing, a header and a burst, a burst alone, or a burst and
  a terminator.

### Fixed
- **The terminator survives a frame whose payload cannot be read**, which is the
  case that matters. Two earlier versions of this patch produced **zero**
  terminators on real traffic: the frame carrying the last-frame flag has no
  readable vocoder payload, and both attempts returned early before considering
  it. The flags are now read before the payload.

  A transmission that was opened is always closed. Losing 60 ms of audio at the
  end of an over is the smaller harm; losing the terminator costs the whole of
  the next one, because the destination stays reserved until a timeout and the
  next transmission is refused — observed on air on 2026-09-02, where a second
  key-up four seconds after the first produced no relayed frames at all.

### Notes
- **The capture holds three transmissions, not one.** Three frames carry the
  first-frame flag, three the last, and there are three distinct stream IDs.
  Two test assumptions written against "one transmission" were wrong, and the
  code was right; the tests now count keyups from the traffic.
- Deploying this is the first time a hotspot will have been offered a complete,
  well-formed DMR transmission from a Motorola repeater.

### Added
- **The Link Control checksum, which was the last unknown in burst
  construction.** `internal/dmrfec` now builds a complete voice header or
  terminator from scratch: Reed-Solomon (12,9) over the nine Link Control
  octets, the Golay (20,8) Slot Type, and the base-station data synchronisation
  pattern.

  **28 of 28 real data bursts rebuilt bit-exact from their Link Control alone.**
  Nothing has ever captured a master *sending* a voice header, so taking a real
  one apart, keeping only its addresses, and reconstructing all 33 bytes is the
  nearest substitute there is — and it exercises the Reed-Solomon parity, the
  BPTC encoder, the Slot Type and the sync field independently.

- **The data type masks are measured rather than read.** Computing the parity of
  each captured burst and subtracting what it carries leaves `0x969696` on all
  fourteen voice headers and `0x999999` on all fourteen terminators. A wrong
  construction would leave 28 unrelated values. The masks are documented in the
  standard and QSP does not take them from there: a measurement that agrees with
  a published constant also proves the construction that produced it.

- **[ADR-0040](docs/adr/ADR-0040-the-air-interface-is-specified.md): the air
  interface is specified and IPSC is not.** ADR-0029's capture-only rule exists
  because IP Site Connect has no published specification. The DMR side is ETSI
  TS 102 361-1, a free download, and deriving by search what is already written
  down is a longer route to the same answer with more chances to be wrong.

  That was demonstrated at cost. An attempt to recover this checksum by
  searching thirty thousand candidate constructions scored zero on every one —
  and the field polynomial and generator roots were both in the search space the
  whole time. The polynomial division applying them was wrong. **A wrong
  hypothesis scores zero, and so does a right hypothesis evaluated by broken
  arithmetic**, which is a limit of this project's method worth recording beside
  the method.

### Notes
- **A voice header is mandatory, not a refinement.** TS 102 361-1 clause 5.1.2.2:
  a voice transmission *shall* be preceded by a voice LC header. What the bridge
  has been emitting — burst A with nothing before it — is not a valid voice
  transmission, which is the best explanation yet for why no receiver un-mutes.
  §8e assumed late entry would cover it; TS 102 361-2 says late entry works from
  an embedded Link Control and recovers a talker's identity mid-stream rather
  than starting a transmission.
- **The pieces are built but not yet emitted.** Wiring the header and terminator
  into `ipscbridge` is the next patch, and it is assembly rather than discovery:
  every part is now constructible and proved against real traffic.

### Fixed
- **`ipsc.colour_code` was validated but never required, and the whole failure
  presented as no audio.** The field was a `uint8` checked for the range 0 to
  15. Zero is a legal DMR colour code, so a configuration that never mentioned
  it validated, started cleanly, logged `IPSC audio is bridged to DMR peers`,
  and built every burst with colour code 0. A receiver rejects a burst whose
  colour code is not its own and says nothing about it.

  0.1.31's changelog claimed this field was required. **It was not, and the
  claim is the defect** — it read as a fact and was in truth an intention, the
  same shape as ADR-0002's concurrency invariant a patch earlier. The field is
  now a pointer, so absent and zero are different things, and an enabled
  listener with no colour code refuses to start naming the field.

- **Bridged traffic reached no call record.** `DeliverFromIPSC` and
  `DeliverFromUpstream` both routed a frame without observing it, so a
  transmission crossed the bridge and appeared in neither last heard nor the
  console. The frame was carried and the record said nobody had spoken. Found
  by keying up and watching the dashboard stay empty.

- **`peers.Master` had no synchronisation at all, and `deliver` looks a peer up
  on every delivery** ([ADR-0039](docs/adr/ADR-0039-the-peer-table-is-shared.md)).
  The peer table, the attachments, the subscriber locations and the login
  throttle were a set of plain maps owned by the DMR socket's goroutine — so an
  upstream link delivering a frame from its own read goroutine has raced with
  peer registration since links were built.

  **0.1.31 locked `routing.Core` and stopped there**, which fixed the first
  thing that seam touched and left everything beneath it exposed. One
  `sync.RWMutex` now covers all of `Master`'s mutable state; one rather than
  four because `Handle` mutates all of it in a single message, and separate
  locks would need an ordering rule nothing enforces.

### Added
- **A radio ID shared between an IPSC repeater and a registered peer is
  reported.** Routing never sends a call back to the peer that transmitted it,
  and decides that by comparing IDs — so a hotspot whose repeater ID equals a
  Motorola repeater's is excluded from every one of that repeater's
  transmissions. Every other member hears them, and the journal shows the frames
  relayed, so it reads as success.

  This cost an afternoon: the operator testing the bridge was the one station
  that structurally could not hear it. The static form of the check already
  existed for `ipsc.master_id`; this is the same failure between two peers, and
  it warns at the first frame rather than at startup because the peer list is
  built as peers register. Once per ID, not once per frame.

### Notes
- **Late entry needs signalling, and QSP may not be sending it.** ETSI TS
  102 361-2 describes a receiver un-muting on an embedded LC PDU in the voice
  superframe carrying a matching address. So §8e's claim that a radio would
  "hear the audio and learn who is talking only through late entry" assumes an
  embedded LC that reaches it. Voice headers and terminators are the next patch,
  and are now believed to be a cause rather than a refinement.
- **Settled on air**: the destination field moved — 455, then 2, then 11 from
  one repeater — so `Voice.Destination` is an observation rather than a reading.
  `slot_bit_is_timeslot2` is `true`, settled from the journal against the
  timeslot the network already carries. The XPR8300 is on colour code 11,
  confirmed at the radio.
- **Whether the bursts are audible is still unknown.** They are built and
  written to peers; the only station in a position to listen shares a radio ID
  with the repeater and is excluded from every delivery.
- **The Pi-Star login drops every six or seven minutes** on the local path that
  is supposed to bypass NAT rebinding, leaving a window where a delivery to that
  peer goes nowhere. Recorded in §8f, deliberately not diagnosed alongside IPSC.

### Fixed
- **A Motorola repeater's two timeslots no longer destroy each other's audio.**
  `ipscbridge.Converter` held one superframe position, one stream and one
  sequence counter for a whole repeater, and a repeater carries two
  transmissions at once. Interleaved, the two streams reset each other on every
  frame.

  Measured against the real capture: 66 frames on one slot produce 54 bursts;
  the same 66 interleaved with a second slot produced **18** where 108 are due.
  Two thirds of working audio disappears the moment somebody uses the other
  slot. State is now per timeslot, inside the converter, so a caller cannot
  forget to separate them.

  Every fixture in the repository is single-slot, which is why nothing noticed.
  The regression test builds the second slot by flipping one bit in real frames
  and changing the stream ID — one known change, everything else held — and was
  confirmed to fail against the code it exists to reject.

- **`routing.Core` was reached by two goroutines and had no lock**
  ([ADR-0038](docs/adr/ADR-0038-routing-core-is-shared.md), amending
  [ADR-0002](docs/adr/ADR-0002-single-writer-routing-core.md)).

  **This was already a defect on a path an operator can configure today, not one
  this patch introduced.** `Core` documented itself as owned by the DMR socket's
  goroutine, and `internal/peers/reload.go` exists to honour that. But an
  upstream link calls `DeliverFromUpstream` from the link's own read goroutine,
  so a frame from another network and a frame from a hotspot could enter `Route`
  at the same instant, writing the same reservation map. It has never fired
  because no upstream has met a real far end and no test ran a link and a peer
  together under the detector.

  Wiring a second listener made it reproducible in one run. The mutable state —
  reservations, table, access lists — is now behind a mutex, so the invariant is
  enforced by the type rather than asserted in a comment. ADR-0002's claim that
  races became "structurally impossible rather than merely tested against"
  described an intention and is corrected in place.

### Added
- **Motorola audio reaches the rest of the network.** `ipsclink` converts each
  voice frame and hands the burst to `peers.Listener.DeliverFromIPSC`, which
  routes it to Homebrew peers. A converter is kept per peer and dropped when
  that peer times out.

- **The one-way rule is a property of the code, not a promise in prose.**
  Nothing has captured a master sending voice to an IPSC repeater, so QSP will
  not invent one. Destinations resolve through the DMR listener's peer table and
  are written to the DMR listener's socket; an IPSC repeater is in neither. The
  test configures a bridge that *names the Motorola repeater explicitly* and
  asserts nothing is delivered to it, and fails when that peer is forced into
  the lookup.

- **`ipsc.colour_code` and `ipsc.slot_bit_is_timeslot2`.** The colour code is
  validated 0 to 15 and has no default: one is the commonest value in amateur
  DMR, but defaulting to it is a claim about somebody else's network, and a
  receiver rejects a burst whose colour code is not its own — which presents as
  silence rather than as a misconfiguration.

- **The journal now records the timeslot and the raw slot bit at call start.**
  Which bit value means which slot was never written down at the radio. Logging
  both the bit and the slot it was read as makes one key-up on a known timeslot
  settle the polarity by differential, instead of by an operator's recollection.
  Logging only the interpretation would agree with the setting whether or not
  the setting is right.

### Notes
- **Parrot and unlink do not run on the IPSC path, deliberately.** Both answer a
  member by sending audio back, and there is no path back to an IPSC peer.
  Consuming the frame and delivering nothing would be worse than not running:
  the transmission would vanish while the journal said it had been handled.
  Triggers do run — opening a bridge needs no reverse path.
- **`Voice.Destination` is still a reading rather than an observation.** Routing
  now depends on it. Every capture to date reads 455, so nothing has moved
  bytes 9 to 11; a key-up on any other talkgroup settles it, and the journal
  line above is where the answer appears.
- Voice headers and terminators are still not produced. They need a Link Control
  checksum no capture has pinned down.

### Changed
- **`PROJECT_MEMORY.md` §8e replaces §8d.** §8d was written earlier the same
  evening, before `internal/dmrfec`, `internal/ipscbridge`, BPTC, the timeslot
  and the superframe order existed. That file is the first thing a new session
  reads, and it was stale in exactly the way it had been that morning.

  §8e records what the audio path now is, with the evidence for each piece
  beside it, and what remains: wiring, and three small unknowns that are each a
  sentence or a key-up away.

- **The method is stated with its count.** Seven times in two days a reading
  taken by eye was wrong and a differential was right — the trailer, the master
  ID, the "timeslot" that was a call counter, a 49-bit stride that is 50, the
  vocoder interleave, the EMB generator, the BPTC stride. **A wrong hypothesis
  scores zero, and that asymmetry is the evidence.**

- **Two traps are written down because both cost real time.** That a count of
  failures hides new ones — the rule existed and was broken the same day it was
  restated. And that the Homebrew captures hold every burst twice, so the
  obvious deduplication silently drops a burst.

- `NEW-SESSION.md` and `HANDOVER.md` brought current; numbering moves to 0184.

### Added
- **`internal/ipscbridge`: Motorola audio becomes Homebrew bursts.** A voice
  frame from an IP Site Connect repeater goes in and a 33-byte DMR burst comes
  out, with the forward error correction, synchronisation pattern and embedded
  signalling that IPSC leaves out rebuilt around it.

  Run over the real transmissions in `testdata/ipsc/ipsc-probe-voice.pcap` it
  produces **54 bursts, one synchronisation burst in six**, and every burst
  taken apart again yields **exactly the vocoder payload the repeater sent**.
  That last check is the whole argument: the audio a radio would reproduce is
  the audio the originating radio encoded.

- **It refuses to guess at its place in the superframe.** A transmission joined
  before a synchronisation frame has an unknown position, and a burst built at
  the wrong position carries signalling a receiver rejects. The converter emits
  nothing until it sees a boundary, which costs at most six frames — 360 ms —
  and a superframe that overruns puts it back into waiting rather than letting
  the count drift.

### Notes
- **The timeslot polarity is configuration, not a constant.** Which value of the
  IPSC slot bit means timeslot two was never written down at the radio, so
  `SlotBitIsTimeslot2` exists to let an operator say. Getting it wrong is then a
  setting rather than a rebuild.
- **Voice headers and terminators are not produced yet.** They need a Link
  Control checksum no capture has pinned down; `internal/dmrfec` can build the
  block the moment it is known. Until then a receiving radio hears the audio and
  learns who is talking only through late entry.
- The converter does not route. Handing bursts to peers is still to be wired,
  and that is the last piece before a Motorola repeater is audible on a hotspot.

### Added
- **BPTC(196,96), which is the last piece of burst construction.** A DMR data
  burst — a voice header or a terminator — carries 96 bits inside a block
  product turbo code: 13 rows of Hamming(15,11,3) crossed with 15 columns of
  Hamming(13,9,3), interleaved. QSP has to build one at the start and end of
  every bridged transmission, because that is what tells a radio who is talking
  to whom.

- **The interleave stride was measured, not assumed.** Taking the deinterleaved
  bit at `(i*181)%196` gives valid row parity on **252 of 252 rows** across the
  28 real data bursts in `testdata/hbp/`. The inverse mapping gives **zero of
  252**. A wrong stride scores nothing, so a hundred per cent is not a
  coincidence — the same asymmetry that settled the vocoder interleave.

- **An oracle that makes the decode trustworthy rather than merely
  self-consistent.** A voice header burst carries a Link Control with the same
  source and destination as the Homebrew header that delivered it. Two
  independent encodings of one fact, agreeing on **all 28 bursts**: 3132910 to
  9999. Nothing about the layout could be wrong while that held.

- **`EncodeBPTC` and `AssembleDataBurst`**, with the round trip proved bit-exact
  on every captured data burst. That matters more here than elsewhere: nothing
  has ever captured a master *sending* a voice header, so rebuilding a real one
  from its own payload and getting the identical bits back is the strongest
  substitute available.

- **`DecodeBPTC` reports how many rows passed parity**, so a caller can tell a
  data burst from a voice burst without this package guessing at burst types.
  Voice bursts read as BPTC score 5% of rows against 100% for real data bursts.

### Notes
- Everything a Homebrew peer needs is now constructible from what IP Site
  Connect sends: vocoder parameters, their FEC, the synchronisation pattern, the
  EMB, the embedded fragment, and now the voice header and terminator. What
  remains for Motorola audio to reach a hotspot is wiring, not discovery.

### Added
- **The superframe's LCSS order, derived from the captures and not from a
  standard.** After each synchronisation burst the sequence runs first,
  continuation, continuation, last, single. **73 of 74 superframes in
  `testdata/hbp/` follow it exactly**; the one that does not is a transmission
  with a burst missing, which shifts every position after it.

- **`MiddleForPosition`**, which builds the 48 bits between a burst's payload
  halves from a position, a colour code and a Link Control fragment: the
  synchronisation pattern at position zero and a computed EMB around the
  fragment everywhere else. **740 captured middles were rebuilt from nothing but
  a position and a colour code and matched the wire exactly.**

  That is the last piece of burst assembly. Everything a Homebrew peer needs in
  a voice burst can now be produced from what IP Site Connect sends.

### Notes
- **The captures hold every burst twice**, once arriving from a hotspot and once
  as QSP relays it onward — a capture taken at a master sees both halves of its
  own traffic. Unnoticed, that reads as a twelve-burst superframe.

  The obvious fix is the wrong one: skipping *equal* neighbours collapses the
  two genuine continuation positions into one and yields a plausible five-burst
  sequence that is silently missing a burst. Taking every second burst is
  correct. The wrong version was written first and caught by the order not
  matching.
- **The order test tolerates loss and says why.** A superframe missing a burst
  is a fact about a radio link, not about the encoding; a wrong order would
  score near zero rather than 98%.

### Added
- **The timeslot, which is the field Homebrew requires on every burst and IPSC
  had never revealed.** Fifteen transmissions were keyed from two radio channels
  carrying the same talkgroup and differing only by timeslot. They split into
  exactly two groups by **bit 0x20 of byte 17**, and nothing else in any header
  differs between them.

  A single-variable experiment with a single-bit answer, and the fifth time in
  two days that changing one thing has settled a question that reading bytes
  could not.

  It also completes a half-observation: byte 17 was noted as `0x20` on voice
  frames and `0x60` on terminators, which looked like one value changing. There
  are two independent bits — `0x20` is the timeslot and `0x40` marks the last
  frame.

- **`ipsc-slot-tg.pcap`** with provenance, taken against the **production**
  listener rather than the probe, which could not bind because QSP already held
  the port. The real listener served the repeater identically.

### Notes
- **`SlotBit` returns the raw bit, not a slot number.** Which value means slot 1
  was not written down at the radio, and mapping it would be a claim rather than
  an observation. One sentence from the operator closes it.
- **The destination is still unproven.** Both channels carry talkgroup 455, so
  this capture holds no talkgroup differential either. Bytes 9 to 11 have read
  455 in every transmission ever captured, and a third channel on any other
  talkgroup settles it in one key-up.
- Several transmissions are four frames — 180 ms, barely a touch of the PTT,
  consistent with keying while changing channel. They are kept: a transmission
  that short is exactly the case a naive implementation mishandles, and the
  listener bounded every one correctly.

### Changed
- **The EMB is computed for every colour code, not looked up for one.** The
  previous entry left the bridge able to serve colour code 11 and nothing else,
  which would have been a useless thing to ship, and it was one step short of
  the answer rather than a real limit.

  The parity is a fifteen-bit codeword with an overall parity bit appended.
  Under that model, searching all 256 degree-eight generators leaves **exactly
  one** that reproduces every captured EMB: x^8 + x^5 + x^4 + x^3 + 1. One
  survivor out of 256 against four independent nine-bit observations settles it.

  `EMBFor` now serves all sixteen colour codes and all four LCSS values, with
  `ValidEMB` for checking one off the wire. Tests confirm every combination is
  distinct and self-consistent, that no single-bit corruption passes the parity
  check, and — still — that the computed values match every non-sync voice burst
  in `testdata/hbp/`.

### Notes
- **The evidence is asymmetric and the documentation says so.** Every burst this
  project holds carries colour code 11, so the code was *fitted* on the LCSS
  axis and *predicts* the colour code axis. The prediction is almost certainly
  right and it is still a prediction; `EMB-CAPTURE-REQUEST.md` is now a
  verification rather than a blocker.
- Worth recording that the first version of this stopped at a lookup table and
  called the limit honest. Honest it was, but it was also premature: the search
  that resolved it took thirty seconds and had not been tried.

### Fixed
- **A documentation-accuracy failure that hid inside a count.**
  `testdata/hbp/EMB-CAPTURE-REQUEST.md` named a function in the
  package-dot-identifier style, which the gate reads as a file path because it
  looks exactly like one. Prose should say *the `EMBFor` function in
  `internal/dmrfec`* instead — and note that this entry cannot quote the
  offending form either, for the same reason.

  It reached a patch because the pre-flight check counted failures instead of
  listing them. The development container always fails `TestDocumentedPathsExist`
  for an unrelated reason — the SQLite driver is moved aside to compile there —
  so the total stayed at the documented eight and the new failure was invisible.

  **§7 has said "list failures by name rather than counting them" since two new
  ones hid inside a normal-looking count once before.** The rule was right, the
  reasoning behind it was right, and it was not followed. A count is a summary,
  and a summary of failures throws away the only part that matters.


### Added
- **The EMB, as far as the captures establish it and no further.** The 48 bits
  in the middle of a voice burst are an 8-bit EMB, a 32-bit Link Control
  fragment and another 8-bit EMB. IPSC omits the EMB because a Motorola repeater
  rebuilds it from its own colour code; anything bridging toward Homebrew has to
  supply one.

  `EMBFor`, `EmbeddedMiddle`, `SplitMiddle` and the LCSS constants, with the
  table checked against every non-sync voice burst in `testdata/hbp/` so a typo
  in it cannot survive.

### Notes
- **The parity is provably linear** — `parity(a^b) == parity(a)^parity(b)` holds
  exactly across every captured pair — **but every burst this project holds
  carries colour code 11.** Only the two LCSS bits ever moved, so only their
  contribution can be derived. The colour code bits never varied and nothing
  about them can be honestly inferred.

  It is not a systematic cyclic code in any bit order tried, so it cannot be
  recovered from a generator polynomial either. The lookup serves colour code 11
  and **refuses the rest, naming the capture that would extend it**. A wrong EMB
  produces a burst a radio silently drops: audio going nowhere with nothing in a
  log, which is a far worse outcome than an error.

- **`testdata/hbp/EMB-CAPTURE-REQUEST.md`** sets out the two-minute differential
  that completes it: change the hotspot's colour code, key up, note which value
  was set. Four linearly independent values span the field.

### Added
- **The two protocols line up burst for burst, and the last piece of the audio
  path is now visible.** A DMR burst puts 48 bits between its payload halves: an
  8-bit EMB, a 32-bit embedded Link Control fragment, another 8-bit EMB. The
  Homebrew captures show exactly six distinct middles across 888 voice bursts,
  148 of each — one superframe's worth. The IPSC captures show the same
  structure with the EMB omitted, because Motorola knows its own colour code and
  regenerates it.

  | Burst | Homebrew middle | IPSC class | IPSC trailer |
  |---|---|---|---|
  | A | `755fd7df75f7` (sync) | `0x40` | none |
  | B–E | `b2`·fragment·`69` etc. | `0x06` / `0x16` | fragment, plus assembled LC once |
  | F | `b0`·`00000000`·`1a` | `0x06` | `00000000`·`40` |

  **The final burst of every superframe carries an all-zero fragment in both
  protocols.** Two independently captured protocols agreeing on a value that had
  no reason to match unless both describe the same field. That is what confirms
  the mapping rather than merely suggesting it.

- **`EmbeddedFragment` and `SuperframePosition`** on an IPSC voice message.
  `SuperframePosition` deliberately does not return a letter A to F: the
  captures pin the sync burst and the 1:4:1 shape, and naming the middle four
  individually would be a claim the evidence does not support.

### Notes
- **What is left before a Motorola repeater can be heard on a hotspot is the
  8-bit EMB either side of the fragment.** It is the one field IPSC never sends
  and Homebrew always does, so it has to be synthesised: colour code and a
  two-bit LCSS, protected by a short code. The Homebrew captures contain every
  value a single colour code produces, which is a small enough space to verify
  exhaustively.
- The `0x16` frame is Motorola handing over the assembled Link Control
  alongside its fragment, so a bridge does not have to reassemble four fragments
  to learn who is talking to whom.

### Added
- **A Motorola repeater and an MMDVM hotspot produce the identical vocoder
  frame for silence, and that one observation closed the audio path.** The IPSC
  captures give `0x1F003533F19C1`; decoding the Homebrew captures through
  `internal/dmrfec` gives `0x1F003533F19C1` as by far the most common parameter
  frame, 236 times. Different days, different equipment, different protocols.

  It confirms three things at once: the IPSC packing, the FEC decode, and the
  claim that both protocols carry the same audio. Any one of them being wrong
  would have broken it. **56 of 162 captured Motorola vocoder frames appear
  verbatim in the Homebrew captures.**

- **`UnpackIPSCCore` and `PackIPSCCore`**, converting between IPSC's 19-byte
  vocoder payload and three parameter frames.

- **`BurstFromIPSC` and `IPSCFromBurst`**, the whole conversion in one call.
  **884 real Homebrew bursts were converted to the Motorola payload and back
  unchanged**, and every captured Motorola payload was built into a burst and
  taken apart again with nothing altered.

### Changed
- **The IPSC vocoder slot is 50 bits, not 49.** Three 49-bit frames would pack
  into 147 bits with a stride of 49, which is the obvious reading and is wrong.
  In a silence transmission — where one vocoder frame repeats — a captured core
  matches itself at an offset of exactly 50 bits and at no other offset at all.
  So each frame sits in a 50-bit slot with a spare bit, and two more spare at
  the end of the nineteen bytes.

  **Which end the spare bit sits at could not be measured from IPSC alone**, and
  was settled by the silence cross-check above: reading the frame as the first
  49 bits of its slot produces a value the Homebrew captures contain 236 times,
  and the other reading produces one they do not contain once.

### Notes
- That makes four readings in one day that looked obvious and were wrong — the
  trailer, the master ID, the "timeslot" that was a call counter, and now a
  49-bit stride that is 50. Each was settled by measurement rather than
  argument, and none by looking at another implementation.
- **The audio path is now complete and proved in both directions.** What remains
  before a Motorola repeater can be heard on a hotspot is the 48-bit field in
  the middle of each burst: a synchronisation pattern on the first burst of a
  superframe and embedded Link Control on the others. IPSC supplies the material
  in its 5- and 14-byte trailers; assembling it is the next patch.

### Changed
- **`PROJECT_MEMORY.md` §8d replaces §8c as where a session starts.** §8c was
  written this morning and said IPSC was blocked on a capture that did not
  exist; by evening there were seven fixtures, nine message types, a listener in
  production and a proved-lossless audio conversion. That file is the first
  thing a new session reads, so every hour it stayed stale was an hour of work
  starting from a version of this project that had stopped existing.

  **Phase 4's gate is met.** A Motorola repeater is a peer of a QSP master. It
  is not yet routed, and §8d says so rather than letting the closed gate imply
  more than it means.

- **What cost the most time is written down, because it would cost it again.**
  That a repeater will not register with a master carrying its own radio ID and
  that the failure is indistinguishable from a protocol fault. That a Motorola
  repeater has two port fields and the wrong one served a port nobody was
  calling. That silence is the only refusal IPSC has, that nothing says goodbye,
  and that an IPSC port on a public address will be found.

- **The method is stated plainly, because it was proved four times in one day.**
  Every byte read by eye was wrong — the trailer, the master ID, the "timeslot"
  that was a call counter, the interleave geometry. Every differential was
  right. Two captures differing in one known way beat ten differing in unknown
  ways.

- **`NEW-SESSION.md` and `HANDOVER.md` rewritten.** The network is three
  stations rather than two, and it has a Motorola repeater on it. Patch
  numbering moves to 0175. The Go bootstrap chain the container needs is
  recorded, since a documentation-only patch still has to pass a gate that is a
  Go test.

### Notes
- **The next thing is IPSC → HBP routing, and it needs no new capture and no
  equipment.** Parser, FEC and routing core all exist.
- **The reverse direction stays blocked.** Nothing has ever captured a master
  sending voice to a repeater, so what QSP would emit is a guess — and a
  repeater that receives malformed voice may key its transmitter with it.

### Added
- **`internal/dmrfec`: the bridge between Motorola and Homebrew is buildable,
  and it is provably lossless** ([ADR-0037](docs/adr/ADR-0037-dmr-fec-is-a-wrapper-not-a-codec.md)).
  ADR-0036 said IPSC voice would not ship unless reconstruction could be made
  lossless. It can, and this is the proof rather than the argument.

  **884 real bursts from `testdata/hbp/` were stripped to vocoder parameters,
  rebuilt, and compared. Zero changed.** 2,660 of 2,664 vocoder frames decode
  with a zero Golay syndrome; the four that do not carry genuine over-the-air
  bit errors, twelve of which the codes corrected. The synchronisation pattern
  falls in one burst in six, which is what a 360 ms superframe of six 60 ms
  frames requires.

- **The transformation, from published standards and nobody's implementation.**
  ETSI TS 102 361-1 defines the burst as 264 bits carrying three 72-bit vocoder
  frames including FEC plus a 48-bit synchronisation field in the *middle*, so
  the payload is two halves rather than one run. The 49-to-72 encoding is the
  P25 half-rate vocoder specification: a [24,12] extended Golay code and a
  [23,12] Golay code protecting the twenty-four most sensitive bits, twenty-five
  bits left bare because they tolerate errors, and a pseudo-random mask keyed on
  the first twelve. ADR-0029 stands: no IPSC implementation was read, and one
  that surfaced during research was deliberately not opened.

- **The interleave geometry was determined by experiment, not read off a page.**
  Three candidate readings were run against 2,748 frames of real captured
  speech. One scores 99% and the others score **zero**. That asymmetry is better
  evidence than a citation, and it is the method this project has used all day —
  every reading taken by eye today was wrong and every differential was right.

### Changed
- **A correction to ADR-0036's arithmetic.** It said every IPSC voice frame
  carries 19 bytes. The *vocoder core* is always 19; the full payload is 19, 24
  or 33 depending on position in the superframe. **33 is a DMR burst size and a
  coincidence** — the Link Control sits at the end, where a real burst carries
  it in the middle. Left uncorrected it would have invited somebody to build on
  a resemblance.

### Notes
- **This is not transcoding and the ADR says so in advance.** The forty-nine
  parameter bits are never inspected, decoded or re-encoded; they are copied,
  and only the wrapper changes. A change to `internal/dmrfec` that reads a
  parameter bit is out of scope for ADR-0037 and needs a new one, because *"we
  have to transform the payload"* is the sentence that ends with somebody
  decoding audio for convenience.
- **Nothing here implements a vocoder.** AMBE+2 is patented; QSP moves parameter
  bits between two wrappers and never encodes or decodes speech.

### Added
- **QSP serves Motorola repeaters.** `internal/ipsclink` is an IPSC listener
  wired to configuration, the health report and the application lifecycle. A
  repeater registers, keepalives are answered, transmissions are recorded, and
  `ipsc` reports as a real subsystem rather than one that arrives in a later
  phase.

  **What it does not do is route.** Voice frames are counted and calls are
  tracked so an operator can see who transmitted; the audio goes nowhere. IPSC
  carries nineteen bytes where DMR carries a thirty-three byte burst, so a
  bridge reconstructs rather than copies ([ADR-0036](docs/adr/ADR-0036-ipsc-voice-is-not-a-dmr-burst.md)),
  and QSP does not ship a bridge that might degrade audio.

- **The `ipsc` configuration block**, separate from `dmr` because they are
  different protocols on different ports and a club may run either, both or
  neither. Folding them together would mean one flag for two listeners and no
  way to run a Motorola repeater without also opening HBP.

- **`ipsc.master_id` may not equal any peer's, and validation says so.** This is
  six wasted minutes turned into a configuration error: an XPR8300 pointed at a
  master announcing the repeater's own ID retried thirty-nine times over six
  minutes while receiving correct replies promptly, and the failure was
  indistinguishable from a protocol fault. A repeater will not register with
  itself and gives no indication why.

- **`ipsc.allowed_peers`, because silence is the only refusal that exists.** No
  capture contains an authenticated registration or a rejection of any kind, and
  ICMP port unreachable is provably ignored — a kernel refused every request
  eighty microseconds later and the repeater's cadence did not change. So QSP's
  entire vocabulary for "no" is to say nothing, and unlisted peers get exactly
  that. They are counted and logged rather than silently dropped, and the health
  check reports them as degraded, because an IPSC port reachable from the
  internet attracts whatever is pointed at it — one turned up unannounced during
  a bench test today.

- **Peers expire on silence**, since nothing in any capture says goodbye. A
  repeater that is unplugged simply stops, so a peer quiet past the timeout is
  gone. The default is three missed keepalives plus a margin at the
  **registered** fifteen-second cadence — not the ten-second unregistered
  retry, which is a different clock for a different state.

### Changed
- **`ipsc` leaves `unbuiltSubsystems`.** The health check now reports peers,
  voice frames and the bound address, and names `ipsc.enabled` when it is off.
- **`ErrNotCaptured`'s wording.** It described one message type in a phrase the
  documentation-accuracy gate reads as a claim that a whole subsystem is
  missing, which failed the build the moment the listener existed. The gate was
  right to be strict — a reader skimming could have taken it the same way.

### Added
- **IPSC does not carry a DMR burst, and that decides how QSP will bridge
  Motorola** ([ADR-0036](docs/adr/ADR-0036-ipsc-voice-is-not-a-dmr-burst.md)).
  HBP delivers a **33-byte** burst — vocoder data inside the FEC and sync a
  radio put on the air — and QSP relays it verbatim, which is why the audio on
  this network is as good as the radio that made it. The hope was that IPSC did
  the same and that bridging would be a copy.

  Every one of the fifty-four captured IPSC voice frames carries **19 bytes**.
  19 bytes is 152 bits and three AMBE+2 frames at 49 bits is 147, so IPSC almost
  certainly carries the vocoder parameters without DMR's protective wrapper —
  that step is arithmetic rather than observation and is recorded as inference.
  What is observed is 19 bytes in every frame, changing frame to frame the way
  speech does, and nothing like 33.

  **A bridge therefore reconstructs the burst rather than copying it, and this
  is not transcoding.** The vocoder parameters cross unchanged; only the wrapper
  differs. The distinction is written into an ADR because "we have to transform
  the payload" is exactly the sentence that ends with somebody decoding and
  re-encoding audio for convenience. If reconstruction cannot be made lossless,
  IPSC voice does not ship — a club whose audio is quietly worse than their old
  server they replaced blames the radio.

- **The voice payload layout**, and a `Payload` accessor for it: frame class at
  byte 30 (header, voice or terminator), a length at 31, a payload class at 32,
  nineteen vocoder bytes, then a trailer of 0, 5 or 14 bytes that cycles with the
  DMR superframe.

- **`LinkControl`, which corroborates the destination field.** The long frame of
  each superframe carries Link Control — what DMR sends so a radio joining
  mid-transmission learns who is talking to whom — and it encodes the same
  24-bit destination and source as the header, in a different layout, in the
  same packet. Two encodings agreeing is the strongest evidence available for
  `Destination` short of moving it. Still one repeater and still one talkgroup,
  so the field stays marked unverified; but a coincidence of position twice over
  in one packet is unlikely.

### Notes
- **Nothing has been captured of a master sending voice to a repeater.** The
  probe never answered a voice frame and the repeater never asked it to, so the
  reverse direction — and whatever makes a repeater play audio rather than only
  send it — is entirely unknown.
- **A club running only Motorola repeaters needs no bridge at all.** QSP would
  be an IPSC master among IPSC peers and the bursts never leave the protocol.
  That case avoids everything above and may well be worth building first.

### Added
- **A Motorola repeater registered with QSP software and sent voice through
  it.** `cmd/ipsc-probe` answered an XPR8300's registration, held the link on
  fifteen-second keepalives, and received sixty-six voice frames across three
  transmissions. `testdata/ipsc/ipsc-probe-voice.pcap` is the file.

  **The replayed bytes were good enough.** Nine of eleven body bytes in `0x91`
  are still unexplained and one of them is an XPR8300's device byte that QSP has
  no business emitting, and the repeater did not care. That is the answer the
  probe existed to get and it was not available by reasoning.

- **What had to be got right first, because the failure looked like a protocol
  failure.** The probe was first told its master ID was 3132910 — the repeater's
  own — and was refused thirty-nine times over six minutes, replies sent
  promptly and ignored completely. **A repeater will not register with itself.**
  One flag fixed it. The capture holds both states, refused and accepted,
  because the capture was started before the probe by accident.

- **`KindVoice` (`0x80`) and a decoder for its header.** Sequence advances by
  one per frame and the timestamp by exactly 480 — 480 samples at eight
  kilohertz is sixty milliseconds, and sixty milliseconds is one DMR voice
  frame, so it is a media clock rather than an arrival time. Frame lengths cycle
  52, 57, 57, 57, 66, 57: six frames, a DMR superframe, bursts A to F.

  A call has a **marked beginning and end** — flags read `0x80dd` on the first
  frame, `0x805d` during and `0x805e` on the last. QSP learned on HBP what a
  stream with no terminator costs.

- **The field whose position invited the wrong reading.** Byte 5 sits exactly
  where a timeslot would sit and it is a **call counter**: it counted 1, 2, 3, 4
  across four key-ups including a restart of the probe, so the repeater is
  counting transmissions rather than sessions. It was called a timeslot in this
  session before four transmissions said otherwise.

- **Source is 24-bit where the envelope's sender is 32-bit.** Two fields at two
  widths, and they held the same number in these captures only because the radio
  keyed was the repeater's own ID. A test logs the day they differ.

### Notes
- **`Destination` is exposed and marked unverified**, and a test asserts that
  nothing has ever moved it. All four transmissions read 455 because all four
  went to the same place, so its position is a reading rather than an
  observation. Two key-ups on different talkgroups settle it in two minutes.
  When that capture exists the test should fail and be replaced.
- **Whether the DMR burst crosses IPSC verbatim is still open**, and under
  *audio is king* it is the question that matters most: it decides whether QSP
  can bridge Motorola to DMR with no transcoding at all. Frame payloads run 26
  to 40 bytes, which is not obviously 33. Comparing them against the HBP
  fixtures is desk work and needs no equipment.

### Added
- **`cmd/ipsc-probe`, an experiment that answers a Motorola repeater**, so that
  the question "are these bytes enough to be a master?" is settled by a repeater
  rather than by argument. It replays the bodies the captured XPR8300 master
  sent, with the sender ID substituted, and logs every datagram in and out.

  **It cannot be right by construction, and that is the point.** Nine of the
  eleven body bytes of `0x91` have no known meaning, and the first of them is
  known to belong to the *device* rather than the protocol — `0x6a` on the
  XPR8300 and `0x66` on the other repeater captured. QSP has no idea what its
  own should be and emits an XPR8300's. Whether a repeater cares is not
  available by thinking harder about the capture; it is available in five
  minutes with a repeater on a bench. If it registers and holds, the bytes are
  good enough. If it does not, the way it fails narrows which of them matters.

  It is deliberately **not** part of `cmd/qsp`. QSP does not ship an IPSC
  listener until one exists that was built rather than replayed, and `ipsc` goes
  on reporting unavailable in the health report until then.

- **`0xf1` is not a peer list.** It was the obvious reading — the largest
  message in any capture, sent once, at the end of registration — and it is
  wrong. The body contains neither the peer's radio ID in either byte order, nor
  either endpoint's IP address, nor either port. Sixteen of its thirty-nine
  bytes look like a single 128-bit value. A test asserts the absence, because
  the guess was attractive enough to be worth writing down as refuted.

  That matters practically: replaying one master's `0xf1` would be reckless for
  a list and is merely unknown for whatever this is.

### Notes
- **The voice capture produced no voice.** Three minutes with the link up and a
  radio to hand yielded 38 IPSC packets, all keepalives and `0x85`. Either
  nothing was keyed or the calls did not cross the link, and the difference
  matters: the second would be a talkgroup configuration question rather than a
  protocol one. Voice, private calls, text and disconnect remain uncaptured and
  are the last unknowns of any size.

### Added
- **Two Motorola repeaters registered to each other over the internet, and the
  capture is in the repository.** A K9MLS XPR8300 as master, a remote repeater
  fourteen hops away as peer, and a bridged capture host in the path. This is
  the file the phase table has been blocked on: it took IPSC from one message
  type to seven and contains **the reply to `0x90`**, which is the message a QSP
  master will have to produce.

- **Four new fixtures, including two failures kept on purpose.**
  `ipsc-phase2-registration.pcap` holds the six-packet registration exchange;
  `ipsc-phase2-established.pcap` holds twenty-four minutes of a settled link;
  `ipsc-phase2-master-not-bound.pcap` holds fifteen minutes of a master refusing
  everything; and `ipsc-rehearsal-two-peers.pcap` holds registration requests
  from two different repeaters in one file. All trimmed to the repeater
  conversation — 4.5 MB of bridged LAN broadcast down to 31 KB — because a
  bridge floods broadcast out every port and a fixture should not carry somebody's
  SSH session.

- **The envelope, which is the only structure everything agrees on.** Byte 0 is
  the type and bytes 1 to 4 are the sender's own radio ID, big-endian, across
  seven message types, two directions, two repeater models and two firmware
  versions.

  **It is the sender, not the subject**, and one repeater talking into silence
  could not have shown that. Phase 1 proved those bytes track the configured
  Radio ID by changing it, but with only one party there was nothing to
  distinguish "who sent this" from "who this concerns". In the phase 2 exchange,
  seconds apart, the peer's messages carry 315544 and the master's carry
  3132910.

- **Seven message kinds, four named for behaviour and three named for their
  byte.** `0x90`/`0x91` register, `0x96`/`0x97` keep alive. `0x85`, `0xf0` and
  `0xf1` are named for their bytes because their purpose is unknown and a
  descriptive name would be a claim. `0xf1` is forty-four bytes with sixteen
  that look like entropy; a peer list is the obvious guess and stays a guess,
  because the capture contains one peer and nothing distinguishes a list from a
  fixed record.

- **Registered and unregistered peers run on different clocks.** An unanswered
  peer retries `0x90` every ten seconds, flat. A registered peer sends `0x96`
  every fifteen, held to within twenty milliseconds across ninety-five intervals.
  An implementation using one interval for both is wrong in whichever state it
  was not written for, and looks correct when tested against itself.

### Changed
- **`internal/protocol/ipsc` is rebuilt around one `Message` type** rather than
  a struct per kind. Seven types agreeing on five bytes and on nothing else is
  an argument for encoding those five bytes and no more. `Body` stays whole and
  uninterpreted, because naming a field is a claim about it.

- **Observed lengths are recorded and deliberately not enforced**, for the
  reason patch 0167's trailer was not enforced — and that decision has now been
  vindicated twice in one day. The rehearsal capture shows two repeaters sending
  **different** `0x90` bodies: two of the nine bytes past the sender ID differ
  between an XPR8300 and the remote unit. Had 0167 enforced the trailer it had
  seen, QSP would have rejected the peer that made every phase 2 finding
  possible. `0xf1` is the same shape of risk in advance: captured at forty-four
  bytes with one peer registered, it may well grow with the number of peers, and
  a parser that rejected forty-eight would fail on the day IPSC starts being
  worth having.

### Fixed
- **An over-claim in the package documentation.** It said a peer "sources from
  50002", from a single repeater. The remote repeater sources from 50004. The
  invariant is that a peer does not use the master's port as its own — reply to
  the port a datagram came from, never the port it was sent to.

### Notes for the next session
- **A Motorola repeater has two port fields and they are not the same thing.**
  `Master UDP Port` is the master it dials; `UDP Port` is the port it binds. Set
  to 50000 and 50001, a master that looked correctly configured served a port
  nobody was calling, sent no UDP at all for fifteen minutes, and answered every
  request with an ICMP unreachable **from its own IP stack**. Two plausible
  theories came before the right one and both were wrong. What ended it was
  `nmap -sU` against the repeater, which found exactly one open port in the
  range. When a device's own stack sends the refusal, ask the device what it
  bound rather than re-reading its configuration page.
- **An IPSC port open to the internet will be found.** The rehearsal capture
  turned up a remote repeater already retrying against this network, unattended
  and unannounced. That is what made the phase 2 captures possible the same
  afternoon, and it is also a thing to expect rather than be surprised by.

### Added
- **The first Motorola IPSC traffic ever captured for this project, and a
  parser for the one message in it.** `testdata/ipsc/` was empty and that was
  the whole reason there was no IPSC implementation. It now holds two files.

  An XPR8300 on firmware R02.30.20 was configured as an IPSC peer and pointed
  at a host running nothing at all. It sent a fourteen-byte message beginning
  `0x90` every ten seconds and kept sending it. **The unanswered registration
  is the capture**: the packets are addressed to the capture host, so an
  ordinary `tcpdump` records them with no mirror port, no bridge, no second
  repeater and nothing on the air.

  **A single capture could not have named a field.** Any constant fits one
  file. The second capture changed exactly one setting — the Radio ID, 100 to
  3132910 — and four bytes moved:

  ```
  A  90 00 00 00 64 6a 00 00 80 4c 04 06 04 00     Radio ID 100
  B  90 00 2f cd ee 6a 00 00 80 4c 04 06 04 00     Radio ID 3132910
          ^^^^^^^^^^^
  ```

  `0x00000064` is 100 and `0x002FCDEE` is 3132910, both exact. **The peer ID is
  a big-endian uint32 at offset 1** — not offset 2, and it does not reach byte
  5, because `0x6a` held still through a change that moved everything the ID
  touches. That is a demonstrated reading rather than a plausible one, and it
  cost two minutes of capture rather than an afternoon of staring.

- **Three behaviours a master implementation has to respect**, all measured
  rather than assumed. The retry interval is **ten seconds flat** across
  thirty-five requests, spread three milliseconds, with no backoff and no
  give-up after five minutes. The peer **sources from 50002 while addressing
  50000**, so an implementation that replies to the port it was addressed on
  rather than the port the datagram came from will pass its own tests and fail
  against Motorola. And **ICMP port unreachable is ignored** — the kernel
  answered every request eighty microseconds later and the cadence did not
  change, so a master cannot refuse a peer by staying silent. Refusal has to be
  an IPSC-level message and no capture contains one, which means QSP cannot yet
  refuse a peer at all. That is named here rather than discovered later.

- **`internal/protocol/ipsc`, implementing exactly `0x90` and nothing else.**
  Every other leading byte returns `ErrNotCaptured`, including bytes other
  implementations are known to use. A wrong guess about a message type produces
  a master that misbehaves quietly, which is worse than one that plainly says it
  cannot handle something yet.

  The nine unexplained bytes are kept whole as `Trailer` rather than split into
  named fields, **because naming a field is a claim about it**. `ObservedTrailer`
  records what was seen and the parser accepts any value: both captures came
  from one repeater on one firmware with one codeplug, so their agreeing says
  nothing about whether another repeater would agree. A test asserts the
  observed value so that the day a capture disagrees is a visible event, and a
  second test proves an unfamiliar trailer is still parsed.

- **`ipsc` joins `unbuiltSubsystems`**, reporting `unavailable` with the phase
  that brings it, and `p25` moves to phase 5 to match the reordered phase table.
  A parser is not a subsystem: nothing listens, nothing answers, and a club with
  a Motorola repeater still cannot use QSP. The health report should say so.

- **Provenance for both fixtures**, with SHA-256s, equipment, firmware, codeplug
  version and what was done — matching the HBP convention. Capture B's record
  keeps **a false start**: the first attempt came back byte-identical to capture
  A and was discarded, because the codeplug write landed one minute after the
  capture ran. The repeater's own *Last Programmed* timestamp settled it,
  independently of anything inferred from the bytes. A differential capture that
  shows no difference looks like a finding about the protocol when it is a
  finding about the procedure.

### Changed
- **`testdata/ipsc/README.md` no longer says there are no fixtures.** It lists
  the two, says what they establish and — more usefully — what they do not: no
  reply, no keepalives, no peer list, no voice, no disconnect, and nine of
  fourteen bytes unexplained.

### Changed
- **`PROJECT_MEMORY.md` is current again, at 0.1.12.** It had drifted three ways
  from what the network actually is, and a new session reads it before anything
  else — so every hour it stayed stale was an hour of a session working from a
  version of this project that stopped existing on 2026-08-31.

  **§2** now says one CI job rather than eight, and says CI does not run on push.
  Version 0.1.12, schema 5, and a test count with the command that produces it
  written beside it, so the number means the same thing next time somebody
  compares it.

  **Phase 2's gate is closed**, not "closable". AD0MI was given the join page and
  a password and got onto the network without help. He is the only evidence that
  gate will ever have, because nobody is a first-time newcomer twice and the next
  member joins a console he did not see. Recording it as still open invites a
  future session to propose re-testing something that cannot be re-tested.

  **IPSC is promoted ahead of P25**, at the operator's direction, and the phase
  table renumbers to match. The reason is reach rather than difficulty: a club
  with a Motorola repeater cannot use QSP at all today, and those are already DMR
  clubs running the talkgroups QSP routes. P25 opens a mode nobody on this
  network operates. Both are blocked only on captures.

- **§6c: the two rules that break ties.** *Audio is king* — the best audio
  deliverable to the amateur community is the first requirement and it overrules
  features, convenience and elegance. It has already decided that Talker Alias is
  passed through and never injected, because injecting means writing bursts B–E,
  which is reported to distort or lose audio on Motorola repeaters and overwrites
  the Link Control a radio joining mid-transmission needs. With the correction
  that **BrandMeister does inject** when a radio sends nothing, prefixing the
  callsign to the SelfCare *APRS Text* field — not a name lookup, so smaller than
  its reputation. And that P25 is native and never transcoded to reach DMR
  (ADR-0034), because routing IMBE through AMBE+2 is tandem vocoding.

  Per-peer passwords (ADR-0035) are recorded in the same section, including the
  property revocation depends on: a per-peer password **overrides** rather than
  adds, so deleting a file cannot quietly return somebody to the shared secret
  they already know.

- **§8c replaces §8b as where a session starts.** §8b is kept for its
  *settled, do not reopen* list, which is still in force.

### Added
- **`testdata/ipsc/CAPTURE-PLAN.md`** — the operational plan for the equipment
  that actually exists: a K9MLS XPR8300 in the lab and an SLR5700 belonging to a
  colleague. `testdata/IPSC-CAPTURE-REQUEST.md` stays as the version handed to a
  club nobody knows; this one names machines and assumes two people on a phone
  call.

  **The difficulty is placing the capture host, not reading the protocol.** A
  MOTOTRBO repeater is a closed box with no shell, and a switch forwards unicast
  to one port — so capturing on a machine that merely shares the LAN records
  broadcast traffic and nothing else, which looks exactly like two repeaters
  refusing to link. Three placements work and are given in order: a bridged
  bump-in-the-wire, a mirrored switch port, and the router when it runs Linux or
  BSD.

  **Phase 1 needs one repeater and nobody else.** Point the XPR8300 at a Linux
  box running only `tcpdump`; the registration attempts are *addressed to the
  capture host*, so no mirror, bridge or second repeater is needed, and nothing
  goes on the air. It yields the registration request whole, the peer ID on the
  wire — checkable against what CPS says, which is the best sanity check
  available without a specification — and the retry behaviour.

  **And the technique that makes it worth more than one file:** capture the same
  event twice with exactly one setting changed and diff them. Change the radio ID
  in CPS and re-capture, and the field's offset, width and endianness fall out
  with no specification and without reading anybody's implementation. Two
  captures differing in one known way beat ten differing in unknown ways.

  Phase 0 names the three things that can cancel the session before it is booked:
  IP Site Connect is a purchased MOTOTRBO feature and may not be licensed on
  either unit; one CPS version may not program both platforms; and the two may
  not link across that generational gap at all — marked unverified, because there
  is no fixture for it and §7 says protocol and equipment claims are backed by
  one or marked.

### Fixed
- **`testdata/IPSC-CAPTURE-REQUEST.md` gave two instructions that produce a
  useless capture.** It said `-i any`, which on Linux records cooked-mode headers
  and discards the Ethernet header; and it said to filter `udp port 50000`, which
  is a common default rather than a fact about anyone's repeater. Filtering on an
  unconfirmed port produces an empty file, and an empty file looks like broken
  equipment for about an hour. Both now filter on the repeater's address and read
  the port out of what arrives.

### Notes for the next session
- **The development container ships without Go**, and no domain in the egress
  allowlist carries a Go binary: `go.dev/dl` and the module proxy are both
  blocked, `golang/go` on GitHub publishes source rather than binaries, and
  Ubuntu's newest package is 1.22. The toolchain has to be built from the source
  tag on `codeload.github.com`, and **1.22 cannot build 1.27 directly** — the
  bootstrap minimum is checked at run time rather than by a build tag, so the
  chain is 1.22 → 1.23 → 1.24 → 1.27 and takes about twenty minutes. Recorded in
  §7, because a documentation-only patch still has to pass the accuracy gate and
  the accuracy gate is a Go test.

### Changed
- **CI runs on request, weekly, and on a release tag — not on every push.** It
  ran eight jobs per commit to main, each paying its own checkout and Go setup,
  and about three minutes of every run was runner startup before any work
  happened. At this project's rate that consumed most of a month's minutes in a
  fortnight.

  **Five of the six jobs repeated what the development machine already runs
  before every patch** — gofmt, vet, staticcheck, the full suite and the race
  detector. Paying a hosted runner to repeat a check that has already passed
  locally buys nothing but a second opinion on the same commit.

  Folded into one job, ordered cheapest first so a formatting mistake fails in
  twenty seconds rather than after the race detector. Nothing here takes long
  enough for parallelism to be worth six runner startups.

  The weekly run is the one that earns its keep: it catches what a local run
  cannot, which is a toolchain or an action that has moved under a commit
  nobody touched. And the two checks the development machine genuinely does not
  do — the three cross-compiles and `go mod tidy` — are why CI still exists at
  all.

  Run it with `gh workflow run CI`.

### Notes for the next session

**Where this stands, 2026-08-31 evening.** Three stations on air across three
states — K9MLS Denton, KB9TYC Wisconsin, AD0MI Idaho — carrying voice,
private calls both directions, text and parrot. Schema at version 5. AD0MI is an
administrator.

**Phase 2's gate is closed.** AD0MI was given the join page and a password and
got onto the network unassisted. He is the only evidence that gate will ever
have, since nobody is a first-time newcomer twice.

**P25 moves behind IPSC**, at the operator's direction: finish DMR first. IPSC
is the larger gap by reach — a club with a Motorola repeater cannot use QSP at
all, and those are DMR clubs. Both are blocked only on captures, and the
operator has the equipment for both.

**Two rules now break ties.** *Audio is king* — the best audio deliverable to
the amateur community is the first requirement, and it has already decided that
Talker Alias is passed through rather than injected and that P25 is never
transcoded to reach DMR. And *talkgroup numbers are never renumbered*.

**Still to do, in order:** exercise the peering console between two machines
(built today, no button pressed yet); turn on subscription deliberately, with
static attachments configured first or members go silent until they transmit;
and ask AD0MI's TYT-owning counterpart whether his radio can display a received
alias before anything is built for it.

**`PROJECT_MEMORY.md` is not updated for today.** The development machine and
the container hold different versions of that file, and patching it blind is
what cost three failed applies. It needs a fresh bundle and an md5 comparison
before the next edit — everything above is recorded here instead, where both
sides are in sync.

### Added
- **`dmr.peer_passwords` is editable from the network settings page**, which the
  previous patch needed and did not have: issuing a member their own password
  refused until a directory was named, and nothing on any page named one.

  It is written even when blank, so clearing the field actually returns the
  network to one shared password rather than leaving the old directory in place
  — an operator who thinks they have turned something off should have turned it
  off.

- **Two refusals on that path.** It must be **absolute**, because a relative one
  resolves against wherever systemd happened to start the process, so a member's
  password would be written somewhere nobody thinks to look and read from
  somewhere else after a change to the unit file. And it must not be the same
  path as `dmr.password_file`, since a directory and a file are different things
  and pointing one at the other puts a member's password where the shared one
  lives.

### Added
- **A member's password can be issued and removed from the console**, on the
  access control page beside the list that refuses a radio ID. ADR-0035 made
  removal a matter of deleting one file; **a feature that requires SSH to use is
  one that gets used once and then avoided**, and the moment a credential most
  needs revoking is not the moment to be looking up a path.

  The generated password is shown once and is never readable again: it is
  written at mode 0600 in a directory created at 0700, and the configuration
  records only the directory.

  Removing a password that does not exist reports the state rather than a
  failure — an administrator asking twice should be told the peer was already
  using the shared one. And the panel says plainly that **removing a password
  stops the next login rather than the current session**, with the access list
  named as what puts somebody off the network now. An administrator who believes
  otherwise has not removed anybody.

  Both actions write an audit event naming the administrator and the radio ID,
  because *who removed whom, and when* is the question a club asks afterwards.

### Added
- **[ADR-0035](docs/adr/ADR-0035-per-peer-passwords.md): a member can be removed
  without changing everybody's password.** `dmr.peer_passwords` names a
  directory of files, each named for a radio ID. A peer with a file of its own
  authenticates against it; every other peer uses the shared password exactly as
  before.

  One shared secret means removing one person requires a new password and every
  remaining member reconfiguring their hotspot on the same evening — twelve
  members, twelve reconfigurations, to remove one. It also leaks through whoever
  is least careful with it, and nobody can tell which of them it was: one of this
  network's passwords reached a chat log inside a week.

  **A per-peer password overrides rather than adds**, and that is the property
  revocation depends on. If the shared password still worked for a peer that has
  its own, deleting somebody's file would silently return them to the secret they
  already know, and an administrator would believe they had revoked access they
  had in fact restored — quiet, and it looks like success.

  An unreadable or world-readable file is a refusal for that peer, never a
  fallback: falling back on a permissions mistake turns it into a silently
  weakened network. A directory of paths rather than values, for the reason
  ADR-0012 gives about the configuration document being versioned, exportable
  and diffable — and because removal is then `rm`, which works when the console
  is down and the person doing it is on a phone over SSH.

  **The shared password stays, and stays the default.** A three-member club
  issuing three individual secrets has added work and removed nothing, and a
  scheme that is tedious at small scale is one people work around by sharing one
  file — the shared password again, with extra steps.

  `MasterConfig.Password` has been keyed by repeater ID since it was written,
  with a comment saying per-peer secrets are supported because the signature
  allows them. Nothing ever supplied one.

### Added
- **[ADR-0034](docs/adr/ADR-0034-p25-is-native.md): P25 is a network of its own,
  and audio is never transcoded to reach it.**

  The operator's rule — **audio is king** — decides this one, and it decides it
  against the design most cross-mode software has chosen. P25 Phase 1 carries
  IMBE and DMR carries AMBE+2; routing one through the other means decoding and
  re-encoding, and tandem vocoding always sounds worse. That is not a quality of
  implementation a careful program can avoid.

  So a P25 call between P25 endpoints crosses QSP without a vocoder, exactly as
  a DMR call does. ADR-0028's guarantee is extended to P25 rather than broken
  for it.

  **A club running only P25 is not a degraded DMR club.** Most clubs will run
  one protocol or the other, and P25-only is the whole product for that club —
  which rules out an architecture where P25 is a translation layer over a DMR
  core, since that club would pay a transcode for traffic that never touches
  DMR.

  One binary, both listeners, chosen by configuration rather than at install
  time: an install-time choice is irreversible in practice, and a club adding a
  P25 repeater next year should not reinstall. Bridging the two is explicit,
  opt-in, and states its cost where somebody turns it on.

- **`testdata/p25/CAPTURE-REQUEST.md`.** The idle capture exists and contains no
  voice, which is the only remaining blocker. The request asks for the capture
  to start before the gateway does and to cover **two** transmissions: one shows
  the shape, two show what changes between them, and a field constant across one
  call is a field nobody can identify.

### Changed
- **Phase 2's gate is closed.** AD0MI was given the join page and a password and
  got onto the network unassisted — the first member to join after this project
  started, and the only evidence that will ever exist for that gate, since
  nobody is a first-time newcomer twice.

- **PROJECT_MEMORY records "audio is king" as the rule that breaks ties.** It has
  already decided that Talker Alias is passed through rather than injected:
  writing one into bursts B–E is reported to cause distorted or lost audio on
  Motorola repeaters, and those bursts carry the Link Control a radio joining
  mid-transmission needs. Two ways to hurt audio for a cosmetic gain — and
  BrandMeister's own default alias is the callsign and the ID again rather than
  a name, so the gain is smaller than it appears.

### Added
- **Subscription and call retention are editable from the console**, so no
  setting added today still needs `/var/lib/qsp/qsp.json` opened by hand.

  The subscription panel says plainly what turning it on does: **until somebody
  transmits they hear nothing**, so a talkgroup everyone must always have needs
  pinning to each peer first — which is not yet editable here and is named as
  such rather than left to be discovered.

  Retention offers *nothing is kept* as a first-class choice, because a club
  that would rather not hold a log of who transmitted when should be able to say
  so from the page rather than by knowing that zero means off.

  A stored duration the list does not offer is left alone rather than rewritten
  to whichever option happens to be selected. A form that quietly changes what
  it was shown is worse than one that cannot express it.

### Added
- **The station identity is editable from the console.** `dmr.identity` was
  added and had no page, which leaves an administrator editing
  `/var/lib/qsp/qsp.json` by hand — and a hand-edited configuration is what
  stopped this network for twenty minutes. A setting with no page is a setting
  that gets changed the dangerous way.

  Callsign, location and coordinates, on the network settings page. A coordinate
  is written only when it parses: an unset one is left out rather than saved as
  zero, because **zero is a real place** and being plotted in the Gulf of Guinea
  is worse than not being plotted — which is exactly why QSP already refuses a
  hotspot announcing 0,0.

### Added
- **`dmr.identity` — one callsign and one position for the instance.**
  `UpstreamIdentity` carries both on every link, so an instance with three links
  stated its callsign three times with nothing keeping them consistent. Worse,
  the peering console read only the links, so the first peering an operator ever
  attempted had no callsign at all — on precisely the instance that has never
  peered with anything.

  A station has one callsign and one position. A link may still override any
  field, and per-link wins where it is set: an administrator who states
  something on one link means it, and defaulting over the top would silently
  discard a deliberate choice.

  **Decimal degrees**, matching Pi-Star, the DMR configuration message and every
  dashboard in this ecosystem. A conversion at each boundary is where sign
  errors live. Optional — an instance that would rather not publish a position
  leaves them out.

### Fixed
- **Two callsign rules that did not know about each other.** The existing check
  demanded a callsign on every homebrew link and would have refused an instance
  that set `dmr.identity.callsign` once. It checks the merged value now, and the
  duplicate rule added alongside it is gone rather than left to disagree — which
  is the fault that stopped a live network from starting once already.

  The rule also applies only to homebrew links. OpenBridge sends no
  configuration message and has no dashboard to appear on; requiring a callsign
  there would refuse a working link over a field it never transmits.

### Added
- **The peer table shows which talkgroups each peer is receiving.** ADR-0023
  named this as a consequence of building attachment at all: *"why can I not
  hear that talkgroup" is the most common question on any DMR network, and the
  answer is a list QSP holds and does not currently display.* It held it for a
  while longer.

  Static attachments are filled and dynamic ones outlined, because "you cannot
  drop this" and "this lapses if you stop using it" are different promises and a
  member needs to tell them apart at a glance. An em dash when subscription is
  off, since every peer then receives everything and a list of talkgroups would
  imply a limit that does not exist.

### Fixed
- **Per-peer talkgroup attachment was fully built and never switched on.**
  `internal/peers/attachments.go` has static and dynamic attachment, the
  timeout, expiry, and the `Attached` the routing core already consults —
  ADR-0023 implemented in full. `Master.SetSubscription` **had no caller
  anywhere in the program**, so `dmr.subscription.enabled` did nothing and every
  peer received every talkgroup regardless.

  The same shape as the audit trail and the export lists: built, wired,
  documented, and never called. Found by starting to write a second
  implementation and discovering the first.

### Added
- **A member can drop their talkgroups from the radio.**
  `dmr.subscription.unlink` names a talkgroup that, transmitted on, releases
  every dynamic attachment the peer holds. Configuration rather than a constant,
  for parrot's reason: 4000 is what most members have programmed because
  BrandMeister uses it, and PNWDigital does not use it at all. Hardcoding a
  talkgroup number is the one thing §0 says QSP must never do.

  **Static attachments survive it.** A member pressing disconnect says what they
  want to stop hearing; a static attachment is an administrator's statement
  about what a peer must always carry, and a PTT does not overrule it —
  otherwise somebody drops themselves off the club calling channel and cannot
  work out why they have gone deaf.

  Waiting out the fifteen-minute timeout is not a control, it is a delay.
  Landing on a talkgroup, finding it empty and moving on is what exploring a
  network looks like, and it wants to happen now.

  The frame is consumed rather than relayed: a member dialling disconnect is
  addressing this server, not the network, and forwarding it would put a burst
  of their audio onto whatever that number means elsewhere. Acted on once per
  keyup, keyed on the stream ID, so a three-second transmission drops the
  attachments once instead of logging forty-nine times.

### Removed
- **The list of refusal reasons is gone from the overview.** It answered a
  one-time question — "what is that 2?" — with a permanent panel on the page an
  operator looks at most, showing three identical lines about MSTNAK rebinds
  after every restart. A permanent display of something working correctly is
  noise, and noise on the overview teaches somebody to stop reading it. That is
  the same fault as painting the counter amber, made in the course of fixing it.

  The counters stay: `answered` for refusals QSP replied to, `ignored` for
  traffic nobody asked for. Those are the numbers, and a number is what a
  routine event deserves. The reasons remain in `/api/peers` for whoever needs
  them.

### Added
- **A Call record page, which is the half of ADR-0033 that makes it useful.**
  The record was stored and nothing displayed it, so a net control station still
  could not read back the check-in they missed — which is the entire reason it
  exists.

  Every completed transmission, newest first, with a window from two hours to
  thirty days. **The radio ID always shows**, with the callsign beside it when
  the registry knows one: the ID is what the record is about, and a name is a
  convenience that can be missing or wrong. Text messages are marked as such
  rather than counted as transmissions, and can be hidden — a text arrives as
  several one-frame data bursts and would otherwise bury the voice.

  Times are shown in local time, because somebody reading a net back is thinking
  in the clock on their wall.

  `GET /api/calls` **requires a session, unlike the live list on the overview.**
  The overview shows what is happening now, which anybody within range of a
  repeater can hear anyway. This is up to thirty days of who transmitted and
  when. Callsigns are resolved at read time rather than stored: a callsign can
  be wrong when a call happens and right a week later, and the record's job is
  to say which radio transmitted rather than to freeze a guess about whose it
  was.

- **Completed calls are kept, so last heard survives a restart.** It held fifty
  in memory and lost them on every deploy. That is a display and it worked as
  one — until an operator named the use it was actually being put to: **a net
  control station recovering a check-in they missed.**

  That is a record, and it is the only one. Nobody writes down twenty callsigns
  in real time as a backup for software that already saw every one of them. So
  it has to hold a whole net, survive the restart that follows the evening, and
  be readable tomorrow.

  One row per completed call, never per frame: a busy club evening is a few
  hundred rows and SQLite does not notice. **The in-memory ring stays** — it
  answers what is happening now, at memory speed, polled every few seconds,
  which is not a question worth a query.

  `dmr.calls.retain` defaults to **30 days**, and retention is by age rather
  than by count because the question a club asks is what happened at Tuesday's
  net — a count means a busy Saturday silently erases it. **Zero keeps
  nothing**, which is a real answer for a club that would rather not hold a
  record of who transmitted when, and the configuration should be able to say so
  rather than making everybody keep a month.

  Pruned at startup and six-hourly after, not on every write: deleting on each
  insert makes every transmission pay for the policy. A failed write costs the
  record and not the display, because the ring keeps the call regardless and a
  member transmitting is not the moment to fail loudly at somebody who cannot
  act on it.

  No audio is stored. QSP carries bursts it never decodes, and a record of who
  spoke is not a recording of what they said.

  [ADR-0033](docs/adr/ADR-0033-last-heard-is-a-record.md) and migration 0005.
  **The console has no view of this yet** — the page that reads a net back to
  net control is separate work, and the feature is not finished until it exists.

- **A peering can be agreed from the console.** `internal/peering` had the
  invitation format and no page used it; a link was still a configuration edit,
  which is how one took a live network down.

  **Offer** generates an invitation and the passphrase behind it. They travel
  separately and the page says so where somebody about to send both in one email
  will read it: the invitation carries only a fingerprint, and the passphrase is
  shown once and never readable from the console again.

  **Accept** takes an invitation and the passphrase, and is two steps
  deliberately. The first reads the token and shows who is asking; the second
  writes the link, a bridge to carry it, and the passphrase file. `confirm` is a
  required flag on the request, so a peering cannot be created by a call made in
  passing — ADR-0032 says a peering is agreed by two people, and one click is
  not agreement.

  The bridge is written alongside the link because a link with nothing routing
  to it opens, authenticates, and carries nothing. That is the failure this page
  exists after.

  The reply carries the agreed passphrase's fingerprint rather than a new
  secret. OpenBridge authenticates every datagram against one shared passphrase,
  and a second would produce a link that works one way while both ends report
  healthy.

  An audit event names the far end's callsign and address on both success and
  failure — a failed acceptance is worth having later, and its absence would
  suggest nobody tried. The passphrase is written beside `dmr.password_file` at
  mode 0600; configuration is versioned, stored in the database, and shown in a
  console, so a secret in it is a secret in all three.

  Neither endpoint checks that a callsign belongs to whoever sent the
  invitation. It is a claim, checkable against RadioID.net by a person, and an
  operator agreeing to peer has already decided who they are dealing with.

- **A Links page, because nothing showed a link anywhere.** One opened,
  authenticated, and carried audio between two servers on two machines, and the
  only report of any of it was a line in `/healthz`. An operator asked twice
  where to see it and the honest answer both times was that there was nowhere.
  A working link and a dead one looked identical from a console, which cost an
  afternoon of deciding which it was.

  Each link shows its far end, protocol, announced network ID, and **frames
  sent, received and rejected separately**. One direction is not evidence of the
  other: a link that has sent thousands and received none is working perfectly
  on a quiet network, or is unauthenticated at the far end, and no single number
  tells those apart. Rejected is the one that names a passphrase the two ends
  disagree about, which is otherwise indistinguishable from silence.

  `GET /api/links` **requires a session, unlike `/api/peers`.** A peer list
  describes stations whose operators chose to join this network. A link names
  somebody else's server, its address, and whether their passphrase is
  verifying — theirs to disclose rather than this instance's.

  ADR-0032 names a console view of every link as required rather than optional,
  and this is that half of it. Creating a link from the console — the paste-an-
  invitation flow `internal/peering` exists for — is not built yet; a link is
  still added by editing configuration.

- **`qsp -config <file> -check` validates a configuration and exits**, binding
  nothing, opening no database, dropping no member. It exists because a
  configuration edit was verified by restarting the service, an invalid file
  then stopped a live network, and systemd gave up after five attempts. The
  validation was always there; the only thing missing was a way to ask for it
  without a restart. Exit status is non-zero and the reason names the field.

### Fixed
- **Traffic and Connected peers stopped rendering.** `renderDrops` was appended
  after `console.js`'s closing `})();`, so it could not see `escapeText` and
  threw on the first render. The traffic panel and the peer list are painted
  after that call and stayed empty; Last heard, painted before it, was fine. The
  API returned 200 with correct JSON throughout, which is what made the console
  look like a network fault.

  `TestEveryScriptKeepsItsHelpersInScope` fails on any declaration at column
  zero after a script's closure. Nothing here executes JavaScript, so it checks
  the one property that matters and can be checked.

- **The overview had no Links or Call record entry.** Both were added by
  matching markup the admin pages share and `index.html` does not, so the page
  an operator starts from lost both — and the tests that check every page links
  to them omitted `index.html`, so nothing noticed. Both lists include it now.

- **A new counter collided with an existing field.** `/api/peers` already
  carries a `refused` list of registration refusals, with addresses and reasons,
  and the split drop counter reused that key for a number — two meanings under
  one name in one object. The counter is `answered` now, which is also the more
  accurate word: it names what QSP did rather than what it declined to do.

- **A test waited on the wrong condition.** `TestSnapshotIsSafeUnderConcurrentReads`
  waited for the peer snapshot to be non-empty and then asserted the callsign,
  but a peer enters the snapshot when it logs in and its callsign arrives later
  with the Config message. It passed whenever the machine was quick enough,
  failed once on a developer's machine, and did not fail in seventy runs here.
  It waits for the callsign now.

- **The dropped counter could not be investigated without destroying it.**
  Production showed `2` dropped, painted amber, unchanged across three stations
  and thousands of frames. The reason for each drop is logged at **debug**;
  production runs at **info**; raising the level needs a restart, and the counter
  reads *since start*. So an operator could not see why a number was what it was
  without resetting the number.

  It was almost certainly the MSTNAK rebind path of ADR-0011 — QSP working
  exactly as intended — and it was unverifiable.

  **The counter is two counters now.** A datagram QSP *answered* is the protocol
  working: a keepalive from a peer that has not registered is answered so the
  peer logs in again. A datagram it *ignored* is traffic nobody asked for.
  Counting them together produced one permanently non-zero amber number that
  looked like a fault, and a permanently amber number meaning "correct" teaches
  an operator to ignore amber — which `console.css` already argues about
  spending it on ordinary conditions. Only *ignored* wears amber now.

  **And the reasons are kept in memory**, the last twenty, shown beneath the
  traffic panel with the time, whether QSP answered, and what the master said
  verbatim. No restart, no log level, no debugging a number by deleting it.

  The debug log level stays as it was: a master on the public internet is
  scanned constantly, and warning on every stray packet would bury the signal.
  The fix was never the log level — it was that the counter had to carry its own
  explanation.

- **A test that could not run where it was written.**
  `TestLastHeardSurvivesARestart` lived in `cmd/qsp` and asserted through the
  DMR listener, which `testConfig` never builds because `config.Default()` has
  DMR off. The development container has no SQLite driver, so every test in that
  package is skipped there — the failure was invisible until it reached a
  machine with one.

  Moved to `internal/calls`, where it runs everywhere, and rewritten against the
  public API: seeding fills the history newest-first, respects the ring's
  capacity, and leaves alone a history that already holds something.

  **A test that cannot be executed where it is written is not a test**, which is
  the same lesson as the three assertions found earlier that passed against the
  code they existed to reject.

- **Last heard still emptied on every restart, which is what was actually
  asked for.** ADR-0033 kept completed calls in a database and gave them their
  own page — and the panel an operator looks at reads the in-memory ring, which
  still began at nothing. Storing a thing and displaying it somewhere else is
  not the same as fixing it, and an operator said so twice before I heard it.

  The tracker is seeded from the record at startup, which fixes it once for
  every consumer of the tracker rather than teaching each display to merge two
  sources.

  **And seeding alone was not enough.** The call snapshot the console reads is
  refreshed only when a frame arrives, so a seeded ring stayed invisible until
  somebody transmitted — the history sitting in the tracker the whole time. The
  listener publishes its snapshot once at construction now.

  Two correct-looking pieces that between them did nothing. The test asserts a
  second instance against the same database, which is what a deploy is.

- **A navigation heading looked like a link.** "Operations" and "Administration"
  sat at the same indent as the items beneath them, in the same weight,
  differing only by size and colour — which reads as a link that happens to be
  quieter, and somebody clicks it. Being dimmer is not being different in kind.

  Each heading now has a rule above it, wider letter spacing, and
  `cursor: default`, so the pointer stops promising something the element cannot
  do.

- **A form field with no note under it sat lower than its neighbours.** The
  timeslot select on the peering page, visibly below the inputs beside it. A
  flex row sizes every field to the tallest, and a grid whose content is shorter
  than its box distributes the slack between its rows, so the control drifted
  down by the height of a note it did not have. `align-content: start`.

- **The links page rendered its form as browser defaults.** White boxes on a
  dark background, labels sitting inline, the button jammed against the
  paragraph above it. The `.picker` and `.config` rules existed in `join.css`,
  which that page does not load.

  `TestEveryClassTheScriptsUseIsStyled` passed throughout, because the classes
  *are* styled — it never asked whether the page using them can see the file.
  Checking that a rule exists somewhere is not checking that it reaches the
  markup, which is the same fault as asserting a mechanism instead of an
  outcome.

  `TestEveryClassIsStyledBySomethingThePageLoads` reads each page's own `<link>`
  tags and checks every class against only those stylesheets. It found `.config`
  on its first run, which I had not noticed.

### Added
- **Guidance on the peering page**, which asked for a network ID, a listen
  address and a talkgroup with nothing explaining any of them.

  Both panels have hints now, covering what the page cannot say in a label: that
  an offer is not a connection and nothing happens until the other operator
  accepts, and that a passphrase arriving in the same email as its invitation
  should be replaced.

  Every field has a placeholder showing the shape of an answer **and** a note
  that stays while it is being typed into. A placeholder is a hint and never a
  label: it disappears at the moment somebody is checking whether they got the
  format right.

- **The audit trail never reached the database.** Migration 0002 created
  `audit_events` with two indexes, the schema reached version 4 carrying it,
  SECURITY.md said the trail records who did what and that roles are
  deliberately absent because of it — and `audit.LogRecorder` was the only
  implementation of `audit.Recorder` in the program.

  **A production instance running for weeks held zero rows in that table**, and
  could not have held any. Every part existed: the table, the migration, the
  interface, the redactor, the event type, the action constants, the sensitive
  key list. Nothing joined them.

  `audit.SQLRecorder` writes them now, and `audit.Multi` writes to the log and
  the database both, because they fail independently and the log copy is the one
  most likely to be shipped somewhere durable. Every recorder is attempted even
  after one fails, so a locked database does not silently cost the other copy.

  `Redact` is applied on the way in. A secret written to an append-only table is
  a secret in every backup of it, and the table's own comment makes redaction
  the recorder's job.

  The test asserts the join rather than any of the parts, because each part was
  already correct and individually tested.

- **No authentication was ever audited.** `login.go` contained no audit call at
  all: every sign-in, sign-out and refused password went to the log and none of
  it reached `audit_events`, while `ActionUserLogin`, `ActionUserLogout` and
  `OutcomeDenied` sat declared and unused.

  SECURITY.md says roles are deliberately absent because one kind of account can
  do everything, and that the audit trail records who did what. It could not
  answer who was in the system at all.

  All four paths record now, and **the failures matter more than the
  successes**: an attempt against a username holding no account is the shape of
  somebody guessing, and a trail of successes alone cannot show it. A lockout is
  recorded as `denied` rather than `failure`, so the two are distinguishable.
  Logout reads the session before ending it, or the record names nobody. A trail
  that cannot be written warns rather than failing the request — a sign-in that
  succeeded is not undone by a database problem, and refusing would lock an
  operator out of their console over one.

  Three existing tests failed against this, correctly and for the wrong reason:
  they indexed `rec.events[0]` on a recorder shared with the login that precedes
  a save. They filter by action now. Positional assumptions about a shared
  recorder break whenever anything else starts recording, which is what should
  keep happening.

- **The database connection took SQLite's defaults, and all three were wrong for
  a server.** `sql.Open` was handed a bare DSN and no pragma was ever set.

  `busy_timeout` was **0**, so any lock contention returned busy immediately
  rather than waiting. `database.busy_timeout` was documented, defaulted to five
  seconds, validated on startup, and **applied to nothing** — the third field
  found this way today, after the link export lists and `--target-min`. QSP
  writes an audit event whenever a peer connects and reads a session on every
  console request, against a pool of four connections.

  `journal_mode` was **DELETE**, under which a writer blocks every reader for
  the length of its transaction. WAL costs nothing here and is what a server
  wants.

  `foreign_keys` was **OFF**, SQLite's default. Migration 0003 declares
  `sessions.user_id REFERENCES users(id) ON DELETE CASCADE` and that cascade has
  never fired. Nothing deletes a user today and the session lookup is an inner
  join, so an orphaned row cannot authenticate — but a constraint the schema
  states and the database ignores is one somebody eventually relies on.

  Set with SQL rather than DSN parameters, because DSN syntax belongs to the
  driver and ADR-0005 keeps this package from knowing which driver it has.

- **The first peering an operator ever attempted could not be offered.** The
  invitation took its network ID from an existing link, and an instance with no
  links has none — so it was refused for carrying no network ID, on precisely
  the instance that has never peered with anything. Which is every instance, the
  first time.

  The console asks for it now, alongside the address, and a refusal says which
  fields to fill in rather than only which one is absent.

- **Two functions left behind when the per-talkgroup rules were removed.**
  `sorted` and `Talkgroup.target` lost their only callers and staticcheck failed
  CI on both (U1000). `Arrives` is still a field on the input type, so a caller
  holding a club's talkgroup list can pass it through unchanged, and the
  documentation now says plainly that nothing in the package reads it.

  It reached CI because staticcheck was not being run before the patch was sent.
  It is now: the release binary is fetched from GitHub rather than through the
  module proxy, which this container cannot reach, and it is the same version CI
  uses.

- **The network settings page refused to save a configuration describing a
  working network.** It reported that no bridge carried the published
  talkgroups — true, and irrelevant: with `dmr.forwarding` on, a repeating
  master carries every talkgroup between peers and no bridge is involved. That
  is how most clubs run and how this one does.

  **The third instance of one mistake.** A rule written when bridging was the
  whole routing model and left behind by ADR-0019, correct-looking until
  somebody ran it. The first refused forwarding without bridges; the second
  required export lists on a link and stopped a live network from starting.
  Each was found by an operator, none by the suite.

  The rule now applies only when forwarding is off, which is when bridges really
  are the only path and a talkgroup nothing carries is one a member is told to
  dial into silence. Both directions are tested, and the failing case reproduces
  the exact message the console showed.

- **Two validation rules that did not know about each other stopped a live
  network.** One required an enabled link to carry `export` or `import`. The
  other, added the same afternoon, required a bridge to name it. A
  configuration with a bridge and no export satisfied one and failed the
  other — and the failure was a service that would not start, on a network with
  a member connected.

  **The export rule is gone rather than reconciled.** Those lists route
  nothing: no code reads them to move a frame, which is why bridges gained the
  ability to name a link in the first place. Requiring a field that does
  nothing, alongside a rule requiring the field that does, is worse than either
  alone. `Upstream.Export` and `Upstream.Import` stay in the schema — removing a
  documented field would refuse configurations already written against it — and
  now say plainly in their own documentation that they carry nothing yet.

  `TestUpstreamCarryingNothingIsRefused` asserted the removed rule and is
  replaced by one that checks what actually carries traffic, plus
  `TestTheConfigurationThatStoppedALiveNetwork`, which is the exact shape of the
  file that broke.

  The claim that `Export` and `Import` are read by nothing was made earlier the
  same day and was half wrong: no *router* reads them, and a *validator* did.
  It was arrived at by grepping for readers of the field, and the rule that
  required them does not mention them by name.

- **`internal/peering` makes a link between two instances something two
  administrators agree to.** Two instances were run on one machine and linked
  without either being asked to confirm anything. The link *was* consented to —
  OpenBridge has no connection, so it exists only because both sides hold a
  passphrase agreed out of band — but a script wrote both halves, which made
  real consent look automatic. Nothing in a console showed the far end, nothing
  recorded who agreed, and `pair-test-passphrase` was accepted without
  complaint.

  Invisible consent is worth very little. Between two instances on one desk that
  is untidy; when club #2 is a different person's server it is the difference
  between a network and an open relay.

  **Nothing changes on the wire.** A QSP-only handshake would mean QSP peers
  with QSP and nothing else, which is the opposite of the point — ADR-0018 chose
  OpenBridge for interoperability and that is not reopened. The out-of-band
  exchange becomes an artefact instead: one line of text an administrator sends
  by whatever channel they already trust, pasted into the other console, which
  shows who is asking and what is proposed before anything is written.

  **The passphrase does not travel with the invitation.** The token carries a
  fingerprint and never the secret. `internal/hotspot` already refuses to put a
  peer password in generated configuration on the grounds that it is the one
  thing that must not travel by email, and applying that to a club member but
  not to a peering carrying the whole network's audio would be incoherent. A
  mistyped passphrase then fails at the paste rather than as silence on a link
  that reports itself configured.

  QSP generates the passphrase — 256 bits from `crypto/rand` — and refuses one
  under 24 characters even when it matches the fingerprint. Invitations expire
  after fourteen days, and expiry is reported before a mismatch so an
  administrator is told to ask for a new one rather than sent hunting for a
  secret that would not have worked. The reply carries the agreed secret rather
  than a new one, since a second passphrase produces a link that works one way
  while both ends report healthy.

  A truncated paste says so: the token carries a CRC, because half a token in an
  email otherwise decodes into a plausible invitation with a wrong address.

  Recorded in [ADR-0032](docs/adr/ADR-0032-peering-is-agreed.md), which also
  writes down what this does not do — it does not verify that a callsign belongs
  to whoever sent it, and OpenBridge authenticates without encrypting and has no
  replay protection.

  Pure, no I/O. Not yet wired to the console.

- **`deploy/pair` and `scripts/pair.sh` run two instances peered to each
  other.** Every upstream path in this project is code that has never met a far
  end: OpenBridge written from its specification, outbound peer mode from
  ADR-0024, both exercised only by tests that supply their own other side. A
  test that provides both halves of a conversation proves the halves agree, not
  that either is right.

  Two processes on loopback, ports nothing else uses, everything under `/tmp`,
  and nothing touching the production instance. `docs/FEDERATION-TEST.md` says
  what to watch and — more usefully — what it does not prove: no NAT, no MTU
  limit, no jitter, and nothing at all about whether a radio opens its squelch
  at the far end.

  The pair exports and imports the same talkgroup on purpose. That is the
  ordinary club configuration and the one that would loop, so it is the one
  worth watching not loop with a real socket in between.

- **`TestShippedExamplesAreValid` loads every configuration under `deploy/`.**
  A broken example is worse than none: somebody following it has no reason to
  doubt a file the project ships, so a typo is debugged as a fault in QSP.
  Nothing read these files before. It found two faults in the pair
  configurations on its first run.

  **`TestThePairFacesItself`** reads both halves together, because OpenBridge
  has no connection establishment and each end sends to an address agreed in
  advance. A mismatched port pair produces a link reporting itself healthy while
  carrying nothing in one direction.

### Changed
- **Nothing renumbers a talkgroup any more.** 2 is 2, 11 is 11, on both sides of
  a hotspot.

  The generator emitted a rule per published talkgroup, so a club adding one
  meant every member editing a file again — and any of those rules could map a
  number to a different number. The blanket rule already reaches every talkgroup
  and preserves the number, so the per-talkgroup rules are gone. A talkgroup
  added in the console now works with no change on any hotspot.

  The console no longer offers an **Arrives** field. Teaching renumbering as
  normal is how a network ends up carrying a rewrite nobody remembers writing,
  and the symptom is a member transmitting into silence with every log healthy.
  This project has spent parts of three days on exactly that, and the last of
  them was a talkgroup that stopped working because a rule covered one number
  and not the next.

  `JoinTalkgroup.Arrives` stays in the schema and is marked deprecated: a club
  that inherited a rewrite it cannot change still has to be able to describe
  one. Nothing creates one.

  **A hotspot carrying only this network needs no rewrite rules at all**, which
  is what the generator already emits for that case and what most members
  should run.

- **[ADR-0031](docs/adr/ADR-0031-loop-prevention.md) is amended before it was
  ever implemented, because it overstated the hazard it was written for.** It
  argued that loops were open and that no link should carry traffic until a
  fingerprint scheme existed.

  `routing.Core.route` already refuses to send a frame that arrived on a link to
  any link, and `RouteFromUpstream` already documents why — a club exporting and
  importing one talkgroup relays every frame from BrandMeister straight back to
  BrandMeister — and already rejects the hop count the ADR considered, on the
  grounds that it needs every participant to cooperate. That rule is stronger
  than the one proposed: it does not detect loops, it makes them unformable.

  The record was written after searching for `StreamID` and `sourceKey` and not
  reading `route` past the point that answered them. What survives is duplicate
  suppression — two links to one far network, or a far end reaching this
  instance twice — which is real and much less urgent. The claim that peering
  must wait is withdrawn, and the recommendation that federation stay shallow is
  restated as what the code already enforces rather than as advice.

- **The join page generates the DMRGateway block, and stops assuming a member
  runs nothing else.** Step one told every member to turn BrandMeister off. For
  a quarter of this club that is wrong: they follow it and lose a network they
  wanted, or ignore it and get a talkgroup collision instead — which presents as
  transmitting into silence with every log healthy.

  The page asks first. A single-network member gets the instruction as before. A
  multi-network member gets a generated `[DMR Network N]` block that puts QSP
  behind a leading digit and leaves their other networks alone.

  **Both choices belong to the member.** Which leading digit and which network
  slot are free is answerable only from `/etc/dmrgateway` on their own hotspot,
  and the rewrite happens there before anything reaches QSP — so one member
  choosing 7 and another choosing 3 affects neither the network nor each other.
  That is why they are controls on the page rather than settings an
  administrator fills in once.

- **`GET /api/join/config`**, which renders the block. It returns nothing
  `/api/join` does not already return, arranged as configuration, with the
  password left as a placeholder that is never substituted.

  **The radio ID is observed, never derived.** QSP has seen the ID of every
  radio that transmitted through a peer, and `CallView.Source` is the radio
  rather than the hotspot. Stripping a peer ID's two-digit suffix would be
  arithmetic on a convention the access work already established is not a rule
  of the protocol, and a private call rule naming the wrong radio sends a
  member's texts somewhere they will never look. Unknown produces no private
  call rules and says so on the page.

  `JoinSettings` carries the parrot talkgroup now, so the generated block can
  convert it from a group call to a private one with `TypeRewrite` on the
  hotspot — which is how a member keeps the parrot already in their codeplug
  while QSP still never rewrites a Link Control (ADR-0028).

### Fixed
- **Nothing could send traffic to a link. The fields that were supposed to were
  read by no code at all.** Two instances peered over OpenBridge: both sockets
  opened, the far end authenticated, keepalives flowed both ways for an hour,
  and six transmissions on the bridged talkgroup were routed to local peers and
  to nothing else.

  `routing.Endpoint` has carried an `Upstream` since links existed, and the only
  place it was ever set was `RouteFromUpstream`, on the inbound side. So traffic
  could arrive from another network and never leave for one. `config.Endpoint` —
  what a bridge is built from — had `Peer`, `Talkgroup` and `Timeslot` and no
  way to name a link, so **outbound was unreachable from any configuration a
  person could write.**

  `Upstream.Export` and `Upstream.Import` were validated, stored, documented as
  what crosses in each direction, and consulted by nothing. A search of every
  `.go` file finds the field declarations and no reader.

  A bridge endpoint can name a link now, which makes links first-class in the
  mechanism that already handles scheduling, triggers and enabling rather than
  a second parallel one.

  **And a link nothing routes to is refused at startup.** That is the shape of
  this fault: a socket that opens, authenticates, reports no traffic, and sends
  an operator to check somebody else's address. It is a configuration error and
  it now says so before the process runs.

  Recorded honestly: this was asserted the wrong way round earlier today. When
  a bridge endpoint naming an `upstream` was rejected as an unknown field, that
  was read as using the wrong mechanism and written into a commit message as
  though it were a finding. The error was reporting that the feature did not
  exist.

- **The `hidden` attribute did nothing on any element whose class set a display
  mode.** `[hidden] { display: none }` comes from the user-agent stylesheet, and
  any author rule with a class selector outranks it — so `.empty { display:
  flex }` left the access page's "Loading — reading this instance's
  configuration" panel on screen above a form that had already finished loading
  and rendered underneath it.

  The scripts were correct. Every `hide()` set the attribute exactly as
  intended, and the attribute was ignored. **The access page had never worked**,
  and an operator said so; nothing in the suite had ever noticed, because the
  suite reads the script and the script is right.

  `tokens.css` now declares `[hidden] { display: none !important }`. This is the
  one place `!important` is the correct tool: `hidden` is not a suggestion, and
  the alternative is remembering to re-hide in every component that sets
  `display`, which is the arrangement that produced the fault.

  `TestHiddenMeansHidden` also had to be corrected before it could fail: its
  first version searched for the phrase `[hidden] {`, found it inside the
  comment that quotes the user-agent rule to explain the bug, and measured the
  comment. That is the same fault as the wrapping check earlier today —
  asserting something adjacent to the thing that matters. It anchors to the
  start of a line now.

- **The pair harness used a talkgroup nobody had programmed.** It carried TG 9
  because the soak configuration does; this network runs TG 2. A test rig on a
  talkgroup that is not in the radio costs a codeplug edit every time it is
  used, which is a reliable way to ensure it never gets used. Both
  configurations now carry TG 2 TS2, and `docs/FEDERATION-TEST.md` says to
  change `export`, `import` and `join.talkgroups` together for a club that runs
  something else.

- **The pair harness could not receive a frame from anything.** Both DMR
  listeners bound `127.0.0.1`, which is tidy and made the whole rig useless: no
  hotspot on the LAN could reach either instance, so the only traffic either
  ever saw was the console polling itself. Watching bravo's log during the first
  run showed `/healthz` and `/api/peers` and nothing else, which reads exactly
  like a broken link and was a harness with no way in.

  The listeners bind `0.0.0.0` now. Both configurations already carry an
  explicit permit-everything `access` block, which is the deliberate statement
  ADR-0020 asks for. `TestThePairFacesItself` fails if either listener returns
  to loopback, and compares bind ports rather than addresses — `0.0.0.0:62041`
  and `127.0.0.1:62041` are different strings and the same socket, so comparing
  addresses would pass a pair that cannot both start.

  `docs/FEDERATION-TEST.md` also records what a capture cannot do: the login
  handshake answers a challenge whose salt differs every time, so a recorded
  session from `testdata/hbp` will not authenticate. Traffic without a radio
  needs a tool that speaks the client side.

- **A link reported open, blamed the far end, and could never have carried
  anything.** Two instances peered over OpenBridge with `dmr.forwarding` off:
  each logged `link open` with its target and listening addresses, bound its
  socket, and then reported degraded with advice to confirm the far end's public
  address and that UDP was reaching the port. The routing table is built only
  inside `if cfg.DMR.Forwarding`, so no frame was ever offered to either link.

  Three statements, each true, together sending an operator to debug somebody
  else's network over a fault three lines above in their own log. A link now
  says so itself: open, forwarding off, nothing can reach it.

  **Found by running two processes.** The suite passed on both configurations,
  including `TestShippedExamplesAreValid`, written the same day to catch exactly
  this class of thing.

- **The configuration validator refused the ordinary club network.**
  `dmr.forwarding` with no bridges was rejected as relaying nothing — true while
  bridging was the whole routing model, false since ADR-0019 made a repeating
  master the ordinary case. The health check was corrected for ADR-0019 and the
  validator was not, so the `Forwarding` field's own documentation described a
  configuration its validator refused, twenty lines apart in one file.

  Inverting the rule was the second mistake and survived one test run: off with
  no bridges is the observation mode the field exists to provide — running as a
  master and watching peers connect before putting audio on anybody's repeater.

  **Both states are legitimate, so the rule is gone rather than reversed.** It
  was a judgement about what an operator probably meant, and that belongs in the
  health report, which already says plainly that forwarding is off and peers
  cannot hear each other. A validator refuses what cannot work; it does not
  guess at intent. `TestForwardingWithoutBridgesIsRejected` is replaced by two
  tests asserting each state is valid.

  The pair configurations carried `forwarding: false` only to satisfy that rule,
  which is why the harness shipped unable to relay in either direction.

- **A test that could not fail, found while checking that it could.**
  `TestTheGeneratedBlockIsNotWrapped` asserts the generated configuration uses
  `white-space: pre`, because a DMRGateway rule broken across two lines is one a
  member pastes as two. The first version tested for the substring `white-space:
  pre` — which `pre-wrap` contains — so it passed against the exact value it
  exists to reject. It now requires the terminating semicolon and names the
  wrapping values explicitly. Confirmed by setting `pre-wrap` and watching both
  assertions fire.

- **`internal/hotspot` generates the network block a member pastes into their
  own hotspot.** The join page describes the settings; describing them is what
  costs the evening, because a member reading prose and typing rewrite rules is
  a member making one of the two mistakes that took the first hotspot two days
  to connect.

  **The syntax is taken from a working `/etc/dmrgateway`, not from
  documentation.** Five networks in that file — BrandMeister, DMR+ IPSC2,
  HBLink and SystemX among them — and three of them implement the same prefix
  scheme with a different leading digit. That is the pattern generated here: a
  blanket seven-digit rule so a talkgroup added later is reachable without
  editing anything, shortcuts for the talkgroups the club publishes, private
  call rules in both directions, and source rules so a reply displays the
  number that was dialled.

  **The prefix belongs to the member, not to the club.** The rewrite happens on
  their hotspot before anything reaches QSP, so two members may choose different
  digits with no effect on each other or on the network — and QSP cannot choose
  for them, because the only file that says which digits are free is the one on
  their own Pi.

  Zero prefix means QSP is the only network, which is most members: no rewrite
  rules at all, just `PassAllTG` and `PassAllPC` on both slots. Every rule is a
  thing that can be wrong, and rules serving no purpose are maintenance.

  `Enabled=1` is the first setting in the block, because a dashboard reporting a
  network as enabled while the file said otherwise is what cost the two days.
  **No radio ID means no private call rules** rather than a guess: the two-digit
  suffix is a convention and not a rule of the protocol, and a rule naming the
  wrong radio sends a member's texts somewhere they will never look. The parrot
  is converted from a group call to a private one by `TypeRewrite` on the
  hotspot, which is how a member keeps the parrot they already have programmed
  without QSP ever rewriting a Link Control (ADR-0028).

  The password is never generated. Warnings cover what the generator cannot
  check: whether the prefix collides, whether the block number is free, and that
  `/etc/dmrgateway` is edited by searching for a line and never by its number.

  Pure, no I/O, no state. Not yet wired to the join page.

- **[ADR-0031](docs/adr/ADR-0031-loop-prevention.md) decides how a looped
  transmission is recognised, before any link can create one.** Every instance
  is a leaf today, so nothing loops because nothing connects — and that is
  exactly why this is written now. A protocol behaviour is a commitment to every
  instance already speaking it, and once clubs are federated the rule cannot be
  changed without changing all of them at once.

  **The field naming where a frame came from is rewritten in transit; the field
  naming which transmission it belongs to is not.** `openbridge.Encode` assigns
  the local network ID into `RepeaterID` on every frame it sends, so a relayed
  frame carries the last server's identity and no trace of the first. `StreamID`
  and `SourceID` survive — the codec's own comment records the voice fixture
  showing one StreamID on both links as a gateway relays.

  So a transmission is fingerprinted as `(SourceID, StreamID)` and the first
  ingress path to present it owns it for the life of the stream. `sourceKey`
  cannot be reused: it keys on `RepeaterID`, which OpenBridge overwrites, and on
  the arriving link, which is the thing that differs between the original and
  the looped copy. Keyed that way a returning frame looks like a new
  transmission from a different sender.

  No field is added to the wire. A hop count would fit in the bytes QSP already
  preserves as `Trailing`, and putting one there would produce frames that
  behave differently depending on who relays them, failing at the far end of
  somebody else's network. The rule lives entirely in the receiver, so a QSP
  peering with somebody else's server is protected by it too.

  Also recorded: parrot must take a fresh StreamID, or a replay is dropped as a
  loop of what it is replaying; federation stays shallow, because each hop adds
  a jitter buffer and a 60 ms cadence does not forgive four of them; and the
  first federated link is a scheduled point-to-point one between two
  administrators who can telephone each other, because no unit test can show
  that a real relay preserves StreamID across a real peering.

- **`console/static/nav.js`, and the administration nav says when its links lead
  nowhere.** Signed out, the console offered four administration pages that can
  only ever answer with a sign-in notice. Nothing behind them leaks — every
  admin page keeps its form hidden until `/api/config` answers, and
  `/api/config` is behind `requireSession` — but a dead end presented as a
  destination is its own defect. The group carries one line saying so.

  The links stay live. Disabling a control that would in fact respond is a
  different lie from the one being fixed.

  It also ends five copies of the same `/api/session` fetch, of which **only one
  could sign out**: the overview page grew a sign-out button and the other four
  did not, which is drift rather than a decision anybody made. Sign-out now
  works from every page with a nav. A failed fetch asserts nothing rather than
  reporting a signed-out session it cannot vouch for.

- **[ADR-0020](docs/adr/ADR-0020-access-control.md) decides access control**,
  the layer 2 gap ADR-0019 named. Four lists in HBlink's vocabulary; a pure
  `internal/access` package that neither `peers` nor `routing` has to own; the
  talkgroup list checked on egress as well as ingress, because an ingress-only
  check permits bridged and upstream traffic while stopping a club's own
  members; and a zero value that permits everything, so upgrading does not
  disconnect a running club.

  A listener reachable from beyond the host, with no access block written at
  all, now refuses to start. Saying `{"mode": "deny", "ids": []}` — deny nobody
  — starts without complaint. A startup warning would have been read once by
  whoever was watching the journal, which is a weak mitigation for the moment
  UDP 62031 is forwarded at the router.

- **`internal/access`, the lists themselves.** Parsing, merging and evaluation,
  with no I/O and no state, so `peers` and `routing` can both depend on it
  without `routing` acquiring an edge to `peers`. Twenty tests and a fuzz
  target.

  **The three lists do not share a ceiling, and this was nearly a field bug.** A
  talkgroup and a subscriber ID travel in 24 bits, but a repeater ID travels in
  32, and a hotspot registers with its owner's seven-digit ID plus a two-digit
  suffix. One shared ceiling would have refused every hotspot on the network.

  Registration entries of seven or eight digits produce an advisory rather than
  an error, because the registry's numbering is a convention and not a rule of
  the protocol.

  Not yet enforced: `peers` and `routing` do not consult the lists yet.

- **The `access` block in the configuration**, with validation that names the
  exact field — including which timeslot — so an error points at the line to
  edit rather than at the block.

- **A capabilities reference**, stating what QSP does, mapping the vocabulary
  an operator arrives with onto QSP's layers, and saying where the line is
  today. QSP is ahead on scheduling, on the repeat model and on being free;
  behind on access control, per-peer subscription, and being administrable
  without SSH.

  It also names three things that reference does not cover: outbound peer
  mode, which is the single largest gap by reach and is what would let QSP
  dial XLX, DMR+ or IPSC2 rather than only accept connections; IPSC, which is
  what makes QSP a drop-in for clubs running Motorola repeaters rather than a
  reason to replace them; and data calls, which sit outside the layer model
  entirely because the layers describe where a frame goes and data is a
  question of what a frame is.

- **Access control is enforced at the master.** The registration list is checked
  at login, before the password lookup, so a refused ID never reaches the
  credential path and the log says which of the two refused it — "wrong
  password" and "not permitted here" being very different messages to an
  operator whose hotspot will not connect. The subscriber list is checked per
  frame.

  **A refused subscriber does not disconnect its peer.** On DMR a hotspot is
  shared infrastructure and the offending party is a radio, so the peer is still
  heard from and its timeout still resets.

  **A refused transmission is announced once, not once per frame.** Thirty
  seconds of a held key is roughly five hundred frames. The opening frame
  explains itself and the rest are counted — never silently, since a caller
  counting drops still sees every one.

  Ten tests. Talkgroup lists are deliberately not consulted here: refusing at
  the master would drop a frame before any destination was known, including
  destinations the list would have allowed.

- **Table rows alternate, and highlight under the pointer.** Following one row
  across a wide table is exactly what gets hard when there is enough traffic for
  it to matter. Both shades darken rather than lighten, which takes text
  contrast up rather than down, and the contrast test now measures a striped and
  a hovered row as surfaces in their own right.

- **Panels stay one column at every width.** Two columns were tried and
  reverted: connected peers and health both carry columns that need width, and
  halving the page put health's detail column back to being cut off — the exact
  defect the full-width tables were meant to fix. A tall page that can be read
  beats a compact one that cannot.

- **Wide tables scroll instead of clipping.** `.table` was `width: 100%`, so a
  table squeezed itself into whatever space it was given and the cells
  overflowed instead — the scroll container never engaged and the panel's
  `overflow: hidden` cut the text off. A peer's address rendered as `192.168.`
  with no way to see the rest. Each scroll region is now reachable by keyboard
  and named for a screen reader.

  Columns holding prose wrap; columns holding identifiers, times and statuses do
  not. `nowrap` on every cell is right for a radio ID, where a break mid-value is
  worse than a wider table, and wrong for the health summaries, which are
  sentences and pushed that table past its panel.

- **The page description collapses.** It is read once and scrolled past
  forever, and it was occupying the top of a page an operator is monitoring. It
  stays in the markup and in the accessibility tree; it just no longer takes the
  best space on the screen by default. A chevron marks it as openable, since
  laying the summary out with flex suppresses the browser's own marker and it
  rendered as plain text with nothing to say it could be clicked.

- **The console's panels are separated from the page.** Surface and background
  differed by 1.09:1, which is not a difference anyone can see, so a column of
  panels read as one continuous area with hairlines drawn on it — reported by an
  operator looking at the screen, which is becoming a theme.

  The page is darker, the surface lighter, and panels finally use
  `--shadow-raised`, which had been defined in `tokens.css` and applied nowhere.
  Most of the perceptual separation comes from the shadow: there is very little
  room above 1.27:1 before subtle text on a panel breaks the 4.5:1 floor.

  A panel's header band now darkens rather than lightens, because lightening it
  by the same amount put subtle text at 4.39:1. Panels space themselves in CSS
  instead of each carrying an inline margin that two of them disagreed about.
  An empty state inside a panel drops its dashed border, since it was drawing a
  box inside a box.

- **The console has a health page.** The Health link went to `/healthz` and
  showed the operator raw JSON. The report was already being fetched every few
  seconds for the status pill, with everything else thrown away; it now renders
  as a table of subsystems, each with its own verdict, and an unavailable one
  names the phase that brings it — a roadmap rather than a fault.

- **The configuration endpoints.** `GET /api/config` reads the running
  configuration, `POST /api/config` saves a new one, and
  `GET /api/config/versions` lists the history. All three require a logged-in
  administrator and refuse a cross-origin write. **QSP can now be reconfigured
  without SSH**, which is the last thing the parity document marks against it.

  A save validates, records a version, writes the file, and queues the change
  for the goroutine that owns the routing core, in that order. A bridge added
  from a browser is live within a second and nobody mid-transmission is cut off.

  The response says what changed and names any setting that was saved and cannot
  take effect until a restart — a bare "restart required" would tell an operator
  to interrupt their network without saying what for. An invalid configuration
  reports every problem at once with a suggested fix for each, because somebody
  fixing a form should see all of it rather than discovering the next one on
  each attempt. A read-only instance says so when the console asks, before a
  form is filled in, rather than at the moment somebody presses save.

  Every save is an audit event naming the administrator, **including a save that
  failed** — an operator who could not save is a fact worth having, and no
  record would look as though nobody tried. That is what `audit_events.actor`
  has been waiting for since it was created.

  Saving an unchanged configuration records nothing, so a form saved without an
  edit does not fill the history with identical versions.

- **The reload handoff and the version store.** A configuration change is
  queued with `Listener.Apply` and installed by the listener's own goroutine at
  the top of its next sweep — because `routing.Core` is single-writer and owned
  by that goroutine, so an HTTP handler calling `SetTable` is a data race the
  detector would only sometimes catch.

  A second save before the first is applied replaces it: two saves a half-second
  apart should leave the instance running the later one. Access lists are
  applied unconditionally, since their zero value permits everything and is a
  setting rather than an absence — skipping it when empty would make "remove
  every restriction" impossible to save. A static attachment that is no longer
  configured becomes dynamic rather than disappearing, so a member using it does
  not lose it because an administrator saved something unrelated.

  `SQLVersionStore` is three statements, checked against the migration the same
  way the auth SQL is. That check first examined five of twenty-seven column
  references, because its identifier pattern required an underscore and most of
  these columns do not have one.

- **The configuration writer and the restart check**, the first code
  [ADR-0027](docs/adr/ADR-0027-configuration-writes.md) calls for.

  A save is a temporary file in the same directory and a rename, so an instance
  that restarts mid-write starts with a whole configuration or the old one, and
  never with half of either. The file's mode is preserved — a configuration that
  was 0600 must not become world-readable because somebody pressed save — and an
  invalid configuration is never written at all, since one that cannot be loaded
  again strands the operator at the next restart.

  `Writable` reports whether a save could succeed without attempting one, so the
  console can say it is read-only up front rather than after a form has been
  filled in. It checks the directory, not just the file: the write is a rename,
  so a writable file in a read-only directory still cannot be saved.

  `NeedsRestart` returns the fields that changed and cannot take effect live,
  rather than a boolean. "Restart required" tells an operator to interrupt their
  network without saying what for, and they will reasonably want to know whether
  it can wait until the net is over. Upstreams are compared by encoding rather
  than field by field, so a field added to them later is noticed without anybody
  remembering to update the check.

- **[ADR-0027](docs/adr/ADR-0027-configuration-writes.md) decides the
  configuration write path**, which is what the admin interface needs before any
  of its forms are worth building. Three questions, none of them about forms.

  **The file stays the source of truth and a save writes it.** The database
  becoming authoritative after the first save would silently ignore a
  hand-edited file from then on — a trap laid for exactly the operator this
  project is written for, who would edit, restart, and find the change gone with
  no error. `configuration_versions` is history, and a rollback works by writing
  the file again.

  **An HTTP handler cannot apply a change.** `routing.Core` is single-writer and
  owned by the listener's goroutine ([ADR-0002](docs/adr/ADR-0002-single-writer-routing-core.md)),
  so calling `SetTable` from a handler is a data race the detector would only
  sometimes catch. A save hands the configuration over and the listener applies
  it on its next sweep, within a second.

  **Some settings cannot apply at all** — listen addresses, the password file,
  the database, the sockets an upstream holds. Those are saved and not applied,
  and the save says so and names the field. Refusing to save them would make the
  interface unable to configure half of QSP; pretending they took effect would
  be worse than either.

- **A sign-in page.** The login API existed with no way to use it — an
  omission spotted by looking at the console rather than at the code. `/signin`
  has a form, and the console's topbar shows who is signed in with a link to
  sign in or out.

  **The console still needs no account**, and saying "Sign in" rather than
  demanding it is the difference: everything it shows is readable without one,
  and this is a way in for the administrator rather than a gate in front of
  everybody. An instance with no accounts says so and gives the `adduser`
  command, because a form that cannot succeed is worse than no form.

  The password field is cleared on every outcome, not only on success, since a
  failed attempt otherwise leaves it in a form on a screen somebody may walk
  away from. A disabled button is muted rather than translucent: an opacity
  there would drop its label under the contrast floor, which is a mistake this
  project has already made once.

- **`qsp unlock <username>` clears a lockout**, and expired sessions are now
  swept hourly. Both were gaps noticed while the login was being tested by hand:
  five wrong passwords meant a real fifteen-minute wait with no way out, and
  `SweepSessions` existed with nothing calling it, so the table grew one row per
  login for the life of the instance.

  Unlock clears attempts and nothing else — an operator running it must not find
  their passphrase reset. The sweep is hourly because nothing depends on it
  being prompt: an expired session is already refused and deleted on sight, so
  this only reclaims rows.

### Fixed
- **A hint opened beside its title instead of beneath it, and had done since it
  was written.** `.panel__head` is `display: flex; justify-content:
  space-between` and the disclosure paragraph was a sibling of the title inside
  it. Closed, the button was distributed into the dead centre of the header
  band, touching nothing and explaining nothing. Opened, the paragraph became a
  fourth item on the same row — beside the button, jammed against the count,
  pulled up by the row's baseline alignment.

  Neither rule was wrong. A `space-between` header is right and a disclosure
  that positions nothing is right; the pair was wrong, and no amount of reading
  either one would have found it.

  **The existing test passed throughout.**
  `TestHintsAreDisclosuresRatherThanTooltips` asserted the mechanism — hints.js
  never calls `getBoundingClientRect`, always sets `aria-expanded`, wires
  idempotently — every word of which was true while the thing rendered wrongly.
  `TestAHintOpensBeneathItsHeading` asserts the outcome instead: it walks div
  nesting to find each header band and fails if anything expandable is inside
  one. A regex would stop at the first `</div>` — the one closing the heading
  group — and report success for exactly the markup it is meant to catch.

  Every disclosure now sits in a `.panel__disclosure` band between the header
  and the content; the title and its button are grouped in `.panel__heading`, so
  `space-between` distributes two items rather than three.

- **`.hint` was two rules six hundred lines apart.** A block paragraph with
  padding and a top border, and a 20px circular button. Same class, same
  specificity, so the later won — and the overview page's "no voice frames yet,
  only keepalives" note was being drawn as a 20px circle with its text spilling
  out of it. The note is `.inline-note` now and a test fails if `.hint {` opens
  more than once.

- **The hint button's outline failed WCAG 1.4.11 at 1.64:1.** It used
  `--color-border-strong`, which is a colour for separating two surfaces rather
  than for the visible edge of something a user has to find and click. New
  `--color-border-control` measures 3.77:1 on a panel header band and 3.40:1 on
  a panel surface — both, because the same button appears in both places.

  The contrast tests measured text and nothing else, so the one part of this
  control that failed was the one part nothing checked.
  `TestControlBoundariesMeetTheNonTextFloor` covers non-text boundaries at the
  3:1 floor, and fails if the token is defined and referenced by nothing.

- **The hint button was a 20px target against a declared 44px minimum.**
  `--target-min` existed in `tokens.css` and was referenced by nothing. The
  circle is 28px and the target is 44px, via a centred overlay: padding would
  have grown the circle with it and punched a hole in the header band.

- **Parrot answers a group call, and the private-call replay never worked.**
  Five replays went out at correct DMR timing to a radio that played none of
  them.

  **A DMR voice header carries the call's addressing inside the 33-byte burst**,
  in the Link Control, under its own error correction — and a radio believes the
  Link Control rather than the wrapper around it. Swapping the source and target
  in the wrapper, which is what the previous patch did, only made the two
  disagree: the frames arrived saying "private call to 9990" and were muted.

  Rewriting the Link Control means decoding and re-encoding a DMR burst, which
  is exactly what QSP does not do and what lets parrot exist without a vocoder.
  The swap is removed, and the network settings page says to program parrot as a
  group call — replayed unchanged, the Link Control still says "group call to
  this talkgroup" and a radio with it in the receive list un-mutes with nothing
  rewritten anywhere.

  A private parrot stays possible and is a different piece of work: the first
  place QSP would have to understand a burst rather than carry it.

- **The console reported "Cannot reach QSP" on a working instance.** Removing
  the map deleted a neighbouring function, `renderRefused`, and left its call
  site — so every poll threw, the catch reported the instance unreachable, and
  the peer list and traffic counters went blank while the server was perfectly
  healthy.

  A test now reads every console script and fails if it calls a function nothing
  in that file defines. JavaScript has no compiler to notice, and nothing else
  here read the files for consistency. Confirmed by deleting the same function
  again and watching it fail.

- **A hotspot behind a rebinding router lost its session every eight to nine
  minutes.** QSP requires a peer to authenticate again when its source address
  changes ([ADR-0011](docs/adr/ADR-0011-nat-rebind.md)) and dropped the
  mismatched keepalives **in silence** — so the peer only recovered when its own
  timeout fired, and the network was dead for that member until it did.

  Measured on a live instance: `Login to the master has failed, retrying login`
  on that cycle all day, from the moment the hotspot first connected, with
  nobody noticing because reconnection worked.

  A mismatched keepalive is answered with `MSTNAK` now, which is what an
  *unregistered* keepalive already received and for the same reason. **The rule
  is unchanged** — the peer still completes the whole handshake from its new
  address before passing traffic. The cost is a reflection vector, and a test
  asserts the answer stays smaller than the request so it cannot quietly become
  an amplification one.

  ADR-0011 asked for exactly this field validation and is amended with it. The
  rule was right; the silence was not.

- **Radio ID lookups never ran.** The console's view source captures the
  resolver by value and was built before the resolver was assigned, so the view
  held nil: no ID was ever queued, the cache stayed empty, and the instance
  logged `radio ID lookups enabled` throughout.

  Nothing failed. The feature was simply never reached, which is why an
  operator's live instance sat with lookups on, a migrated `callsigns` table,
  and not one row in it. Found by checking the table rather than by trusting the
  startup line.

  The resolver is now built immediately after the migrations, before anything
  that could capture it. A test reads `app.go` and fails if a reader appears
  first — ordering inside one function is not something the compiler checks and
  not something a unit test can reach.

- **Hints on every admin section, including the ones drawn by script.** The
  four access lists each explain themselves now: that an empty deny list carries
  everything, that the two timeslots are independent paths, that registration is
  checked before a password so the log can say which refused a station, and that
  a refused subscriber is silenced without disconnecting the hotspot carrying
  it. The history page explains that a restore is itself a save.

  `hints.js` exposes a wiring function, because a form drawn after the script
  runs would otherwise have buttons that do nothing — worse than no buttons.
  Wiring is idempotent, since a page that re-renders on a revert would otherwise
  double up the handlers and produce a hint that never opens.

- **Hints on the admin pages.** A button beside each panel heading reveals an
  explanation: what a talkgroup list mode actually does, why registration and
  subscriber checks differ, what dialled and arrives mean, why parrot wants a
  group call, and that a scheduled bridge is off outside its windows whatever
  its own setting says.

  **They are disclosures, not floating tooltips.** Anything floating has to be
  positioned, and positioning against a measured box is the class of bug that
  cost this project a day. Hover is also unavailable on a touch screen and
  unreachable from a keyboard, so a button is both the accessible answer and the
  robust one — nothing about a hint is positioned at all.

  The text is in the markup rather than the script, so a page without the script
  still carries its explanations and somebody reading the HTML can see them.

- **The map works, and the cause was QSP's own content security policy.**
  `style-src 'self'` forbids inline style attributes, so every
  `style="left:…"` on a tile or pin was silently refused and all of them stacked
  at their container's origin — in a corner while the plane was at the corner,
  at the centre once it was centred. Both screenshots were one fault seen twice.

  Positions are set through `element.style` now, which is CSSOM and which the
  policy permits, so the policy is unchanged. **This is the third feature QSP's
  own headers broke**: `img-src` blocked the tiles, `Referrer-Policy` made the
  tile server refuse them, and `style-src` stopped them being placed.

  Verified against a DOM that throws on a style attribute exactly as the policy
  does: 27 tiles spanning the frame and two pins straddling the centre, with no
  attribute written anywhere. A test now fails if any console script writes one,
  by either route.

- **The map is back, and the bug was in the design.** Every position was
  computed from a measured width, and the measurement was wrong: the caption
  added to make the map report itself showed a frame of 1920 against a canvas of
  1550, because the size routine took the largest width in the element's
  ancestry and found the viewport.

  **Positions are offsets from the map's centre now.** A tile goes at
  `tx * 256 - centreX`, the plane is centred by CSS, and no width appears in the
  arithmetic. Verified against a simulated DOM at frame sizes from 1550×360 down
  to 50×50: a single peer lands at offset zero every time, two peers straddle
  the centre. A measurement cannot misplace what it is not used to place.

  Six attempts argued about which measurement to trust. None asked why a
  measurement was being trusted at all.

### Removed
- **The peer map.** It was built, deployed, and could not be made to work on the
  instance running it. [ADR-0025](docs/adr/ADR-0025-no-bundled-map.md) records
  the withdrawal alongside the design, because a decision reversed is worth
  being able to read.

  What was established: the arithmetic is correct — run against a simulated DOM
  at frame widths from 1520 down to 10, it emitted 21 to 24 tiles every time,
  positioned across the frame with the marker at the centre — and the instance
  served that exact file, confirmed through the proxy. The rendered page showed
  one tile in a corner regardless. **The positions computed are not the
  positions rendered, and nothing available from the source side can find out
  why.**

  Six attempts were made, each reasoning about which measurement was at fault,
  each producing the same screenshot. A feature that cannot be made to work by
  the person maintaining it is not a feature.

  Peer positions remain on `/api/peers`, and the peers table still shows each
  peer's location with a link out to a map — which answers "where is this
  station", the question actually being asked. A club that wants a map can build
  one against the API and will be able to see what it is doing.

- **The map reports what it measured and drew**, in a line beneath it: tile
  count, frame size, canvas size, zoom.

  This exists because the map has been wrong five times and every fix was a
  guess about which measurement was at fault. Running the real `map.js` against
  a simulated DOM settles the question from this side — **at frame sizes from
  1520×360 down to 10×10 it emits 21 to 24 tiles every time**, so the code
  cannot produce the single tile that keeps appearing. Whatever is executing in
  the browser is not this file, and nothing in the source can discover that from
  the inside.

- **Radio IDs resolve to names in the console.** `dmr.callsigns.enabled` with a
  contact address turns it on; Last heard then shows a callsign and given name
  beside the number for radios the registry knows.

  **A hotspot's own registration still wins.** That is the station describing
  itself, and it is right more often than a registry for the case it covers — a
  reassigned or misregistered ID is somebody else's record and the station in
  front of you is not.

  Resolution happens on a background goroutine and never on a request path. The
  fetch is made outside the lock the console reads under, so a slow registry
  cannot stall a page. A registry that is down is logged once as it starts
  rather than once a minute.

- **The registry client and the cache table.** `migrations/0004_callsigns.sql`
  holds resolved names so a restart does not re-ask for everything QSP already
  knew, and the HTTP client identifies itself with QSP's version and the
  operator's contact address.

  **A rate-limit answer is an error, not an absence.** The registry may
  rate-limit at any time, and recording that as "this ID does not exist" would
  cache their refusal as a fact about somebody's own members. An empty result
  is an absence; HTTP 429 is a temporary failure worth retrying later.

  The response is read bounded and only the displayed fields are kept, so the
  cache does not drift towards being a copy of the registry — which is the thing
  their policy puts behind approval. The endpoint is a constant rather than a
  setting: QSP is a client of the amateur DMR registry, not a general client of
  whatever somebody points it at.

- **[ADR-0030](docs/adr/ADR-0030-radio-id-lookup.md) decides how radio IDs are
  resolved**, and `internal/callsigns` implements the part that needs no
  network. A club should see names without maintaining alias lists in every
  radio.

  The design is shaped by the registry's data use policy more than by its
  endpoint. **No bulk download**, because mirroring is behind approval and a
  club needs a few dozen records rather than hundreds of thousands. **The
  operator supplies a contact address or there are no lookups** — automated
  clients are asked to identify themselves, and QSP has no business inventing an
  address for somebody else.

  **Nothing blocks on a lookup.** An ID seen in a transmission is queued and
  resolved later; a network call has no business near a routing decision, and a
  registry that is slow costs nothing but the name. One transmission queues one
  request however many frames it carries.

  Absences are cached too, or every unregistered radio becomes a request on
  every transmission. A *failed* request is not an absence: a registry briefly
  unreachable has said nothing, and remembering that would hide a real name for
  a day.

  Thirteen tests. **The HTTP fetcher and the cache table are not written yet**,
  so nothing is resolved from the registry.

- **A text message is one entry in Last heard, not thirty.** Each data burst
  carries its own stream ID and completed as its own call, so fifty of them
  pushed every voice transmission out of a history that holds fifty — seen on a
  live network while two members exchanged messages.

  Consecutive single-frame bursts from the same radio to the same target within
  five seconds now merge into one entry with a frame count. Merging happens in
  the tracker rather than the console, because the eviction is what does the
  damage: by the time a page renders, the voice is already gone.

  **Only a single-frame burst merges.** A stream with structure is a
  transmission that carried no audio rather than a burst of data, and hiding
  those would lose something worth seeing. Two messages a minute apart stay two
  entries, because they are two things that happened.

- **A configuration history page**, at `/history`, with restore. The admin
  pages can change a running network within a second and there was no undo:
  `configuration_versions` had been recording every save since the first
  migration and nothing read it back.

  **A restore is a save.** It writes a new version whose contents match an older
  one, so the history is never rewritten and a restore can itself be undone —
  which is what [ADR-0027](docs/adr/ADR-0027-configuration-writes.md) decided
  and why those rows are never updated or deleted.

  Restoring shows exactly what it would change before it does it. A restore
  applies within a second, so that is the only chance an operator gets, and
  "restore version 4" means nothing without knowing what version 4 said. The
  newest version offers no button, because restoring what is already running
  would do nothing and a button that does nothing is worse than a sentence.

  `GET /api/config/versions/{number}` returns one version's document with its
  difference from what is running. The list still omits documents: fifty
  versions carrying fifty configurations is a response nobody reads.

- **A bridges and schedule page**, at `/bridges`. The last configuration area
  with no interface at all: bridges, their endpoints, and the windows that turn
  them on for a net.

  **A bridge named by any window is controlled entirely by the schedule**, so it
  is off outside its windows whatever its own setting says. The page says so
  beside that setting, because the alternative is an operator discovering it
  when their net does not open. Renaming a bridge or repointing a window redraws
  those notes, since either changes which bridges the schedule owns.

  A new bridge starts with two endpoints, because validation refuses fewer and
  an operator should not have to learn that by pressing save. A blank peer means
  every peer carrying the talkgroup, which the model expresses by the field
  being absent rather than zero.

  The timezone must be an IANA name, and the page shows one: an abbreviation
  cannot express "20:00 local all year" across a daylight-saving change, which
  is the sort of thing worth saying before somebody types CST.

- **Last heard shows callsigns where QSP knows them.** A hotspot announces its
  own callsign when it registers, and on most hotspots the operator's radio
  carries the same DMR ID — so "3155413" is KB9TYC and QSP can say so without
  anybody's database.

  **Only an exact match counts.** A radio behind a hotspot with a different ID
  stays a number: QSP knows which hotspot carried it and nothing about whose
  radio it is, and labelling somebody else's transmission with the hotspot
  owner's callsign would be worse than the number. Resolving those needs a
  registry, which is a §0 decision rather than a lookup.

  A group call's target is never given a callsign, because a talkgroup number is
  not a radio ID and looking one up finds whichever radio happens to share it.
  The number stays beside the callsign, since the number is what somebody
  programmed and what they will search for.

- **Panels on the admin pages had nothing between them.** `.main` is a grid and
  its gap separates its own children, so a page that wraps its panels — as the
  admin pages do, to hide the whole form until the configuration loads — got the
  gap once around the wrapper and the panels inside it touched. A test fails if
  a page stacks panels in a wrapper with nothing to space them.

- **Health reports blocked sources and parrot activity.** An address being
  refused for repeated failed logins is reported as degraded rather than
  healthy: QSP is working exactly as intended, and it is also the state where a
  member cannot get on the network and nobody has told the operator. It clears
  itself when the lockout lifts, so nobody is left with a permanent warning
  about somebody who fixed their password an hour ago.

- **A network settings page**, at `/network`. The network's name, the address
  members point at, the talkgroups shown on the join page, and parrot — all of
  which were previously a matter of hand-editing JSON or posting it with curl.

  **The talkgroup form separates what is dialled from what arrives**, because a
  hotspot may rewrite a number on its way out and the two are easy to configure
  apart and very hard to diagnose from either end. A morning went into exactly
  that this week.

  A save names the settings that need a restart rather than warning without
  saying what for, which is what parrot needs and what the page says up front.

- **The map draws a minimum grid.** The tile arithmetic has been correct
  throughout and the measurement wrong three times, so the grid now has a floor
  of seven columns by three rows widened around the centre. A map drawn against
  a bad measurement is off-centre rather than a single tile in a corner, and the
  worst case is a few tiles nobody sees rather than a map nobody can use.

- **Text messages were being dropped by contention, and now are not.** A DMR
  text is a sequence of short data bursts, each carrying its own stream ID, and
  the contention key included the stream — so every burst looked like a
  different station keying up. The first reserved the destination and the rest
  were refused until it lapsed two seconds later.

  Seen on a live network as seventeen frames offered and two delivered, which is
  why a message needed endless retries and usually failed. **Contention now
  compares the station rather than the stream** for data: one radio's successive
  bursts are one station, not thirty.

  Voice is untouched. Two people keying up still contend, and a data burst still
  cannot take a destination that is carrying somebody's voice — both have tests,
  because the rule this relaxes is the one that stops audio interleaving into
  something nobody can understand.

- **A text message no longer looks like fifty failed transmissions.** A text is
  a handful of one-frame data bursts, each with its own stream ID, so each
  became its own entry in Last heard — and every one was marked "no terminator",
  which is a false alarm: a single burst has no terminator and is not meant to
  have one. Fifty of them buried the voice traffic the panel exists to show.

  Calls now record whether any voice frame arrived. Data is labelled as data, in
  muted type rather than amber, because it is a label and not a warning — and
  "no terminator" is kept for voice, where it means something.

- **A parrot change now says it needs a restart.** The recorder is built once at
  startup and handed to the listener, so enabling parrot on a running instance
  saved the setting and changed nothing — while the save reported no restart was
  needed. That is exactly the quiet lie `NeedsRestart` exists to prevent, and it
  was found by enabling parrot on a live server and watching nothing happen.

- **Parrot answers a private call**, which is how most networks do it and how
  most operators program their radios — it lets somebody test without the whole
  club hearing them. `Handles` matched only group calls, so a private call to
  the parrot number fell straight through to routing.

  **A private replay is addressed back to the radio that made it.** A radio
  un-mutes a private call only when the target is its own ID, so replaying one
  with the original addressing would produce frames it receives and refuses to
  play — parrot appearing to work and sounding like nothing. A group replay
  keeps its addressing, because the talkgroup is what the radio is listening to.

  A private call is matched on either timeslot: it is addressed to a number
  rather than carried on a talkgroup, so requiring one would refuse the
  commonest way parrot is used. A test asserted the opposite of all this and had
  encoded the assumption that parrot is a group service.

- **Repeated failed logins stop being answered, say why, and are visible.**
  Three faults, one story: forty refusals from one address in six minutes is
  indistinguishable from somebody guessing the peer password, QSP answered every
  one, the log said only "authentication failed", and the operator found out
  because the member messaged them.

  A source address that fails six times in fifteen minutes is ignored for five
  minutes — including the challenge, which is where a guesser would otherwise
  collect a fresh salt on every attempt. Throttling is per address rather than
  per repeater ID, since an ID is whatever the caller claims. A successful login
  clears the history, so a member who fixes their password is not held to the
  attempts before they did, and the lockout lifts on its own.

  Every refusal now names its reason — wrong password, unknown ID, answered from
  a different address, or no challenge outstanding — because those need
  different things done about them. **A run is reported once**, not once per
  attempt: a hotspot retrying every ten seconds produced forty identical lines,
  which is how an operator learns to skim past the one that matters.

  `/api/peers` carries what is being refused and the console shows it, hidden
  when there is nothing to say. It is reported even when no peer is connected,
  which is exactly the case where nothing else on the page explains the silence.

  Sixteen tests.

- **The join page is in the navigation**, and the access page shows the link to
  send members with a button to copy it. The page an operator hands to their
  club existed with no link from anywhere — findable only by somebody who
  already knew the URL, which is not the person who needs it.

  The link is built from the address the browser is already using rather than
  from configuration, because an operator reading the page arrived by the same
  route their members will: through a proxy, on a hostname, or on whatever port
  is actually reachable. A configured value would be wrong for most of those.

  Copying falls back to an instruction when the browser refuses clipboard access
  — which it does on an insecure origin, and a club on a LAN over plain HTTP is
  the ordinary case rather than an error.

- **The map can be dragged, and draws more than one tile.** Three separate
  faults, all present at once.

  Pressing a tile started the browser's own drag-and-drop, which takes the
  pointer and stops the map dead after a few pixels. Tiles also captured the
  pointer from the canvas that handles dragging. And every `pointermove`
  rebuilt the whole tile grid — far more often than the screen refreshes —
  which is what made dragging feel broken rather than merely imperfect. Redraws
  are now coalesced to one per animation frame.

  Tiles are no longer lazily loaded: a tile is wanted the moment it is drawn,
  and deferring it leaves a map filling in as somebody scrolls, or not at all
  for tiles the browser judges far away.

  **The frame is measured by taking the largest answer anything offers** — the
  element, its bounding box, and its ancestors. Three attempts to fix this by
  reasoning about which measurement was correct all failed, and a map that draws
  a few tiles more than it needs is a far smaller fault than one that draws a
  corner. What it measured is recorded on the element as `data-measured`, so the
  inspector answers the question rather than another round of guessing.

- **Map and admin page adjustments.** The map frame is explicitly full width
  and falls back to its container's width when it measures narrower, which is
  what left a full-width panel showing one tile in the corner. The tile
  arithmetic was verified against a known size and is correct — it emits a grid
  that covers the frame and centres a single point — so the element's own sizing
  was the thing to pin down.

  The talkgroup boxes on the access page are capped at a sensible width: a
  column of numbers does not need the width of a monitor, and a box that wide
  invites a paragraph. Panels gained a little breathing room at the bottom.

- **Parrot replays**, and the transport that does it. A recording is sent back
  at DMR timing by a goroutine — **the only part of QSP that writes to the peer
  socket without being the listener**, which is a deliberate exception to
  [ADR-0002](docs/adr/ADR-0002-single-writer-routing-core.md) named rather than
  left to be discovered. It exists because frames must leave 60 milliseconds
  apart and the sweep runs every second, sixteen times too slow for one frame.

  Frames are paced by a ticker rather than by sleeping, so a long recording does
  not drift slower against the radio as the time spent writing accumulates. One
  dropped packet does not end a replay: UDP to a hotspot on a domestic
  connection loses some, and abandoning a recording over one would make parrot
  look broken when it is not. Keying up stops a replay in progress, and
  shutdown stops every one.

  Ten more tests, including that frames leave paced rather than as fast as the
  socket will take them — a replay a radio cannot decode would look like parrot
  working and sound like nothing.

- **Parrot records and replays**, so a member can prove their whole path works
  with nobody else awake. [ADR-0028](docs/adr/ADR-0028-parrot.md). That case is
  the ordinary one rather than the unlucky one: a club has a handful of active
  operators, and somebody keying up into silence cannot tell a broken radio from
  an empty channel.

  **QSP replays bytes it never understood.** A transmission is frames carrying
  DMR bursts and nothing here decodes one, which is why this arrives long before
  the vocoder — parrot is a buffer, not an audio feature.

  A recording goes back to the peer that sent it and to no one else, carrying a
  new stream ID because a repeated one is a duplicate to a radio and is
  discarded as one. Source and target are preserved, so the member's display
  shows what it showed when they transmitted. **A recording never enters the
  routing core**, so it cannot face access control or contention on the way back
  and cannot leak onto a bridged network.

  A transmission ends in silence rather than in a distinguishable frame: the
  header and the terminator share a frame type and only position tells them
  apart, which `internal/calls` discovered first. Keying up again starts over.
  Two hotspots may test at once.

  There is **no default talkgroup** — 9990 is conventional on some networks and
  9998 on others, and shipping one network's number is what §0 refused for
  talkgroup lists and tile servers. Fourteen tests. **The playback transport is
  not written yet**, so nothing replays.

- **Peer coordinates are a pill rather than four decimal places.** Latitude and
  longitude next to a place name made a row that no longer scanned — digits
  nobody reads, in a table meant to be followed across the page. The numbers
  moved to the link's title, where somebody who wants them can still find them.

- **An access control page**, at `/access`. Talkgroups per timeslot,
  registration and subscribers, saved through the write path so a change applies
  within a second and is recorded as a version with the administrator's name on
  it.

  **Each list says in words what it does**, and that is the reason the page
  exists rather than a nicety: `{"mode": "deny", "ids": []}` is correct and
  tells an operator nothing. It now reads "Everything is allowed. Nothing is
  blocked." — and the line updates as the form is edited, so the consequence of
  a change is visible before it is saved rather than after.

  A refused save lists every problem with its suggested fix. A read-only
  instance says so and disables the button rather than letting somebody fill in
  a form that cannot be submitted.

  The page is served to anyone and shows a sign-in prompt when nobody is signed
  in; the endpoints behind it are what require a session.

- **OpenStreetMap refused every tile with a 403.** QSP sends
  `Referrer-Policy: no-referrer` and their tile policy requires a `Referer`
  identifying the site, so the map drew a picture saying access was blocked. The
  tile images now carry `referrerpolicy="origin"` — scheme and host, for those
  requests only, with every other request QSP makes staying anonymous. Relaxing
  the site-wide header would have been the larger change for the smaller reason.

- **Console assets were cached with no way to tell they had changed.** Embedded
  files carry no modification time, so neither `Last-Modified` nor `ETag` was
  sent and browsers cached them heuristically. **An operator who upgraded got
  the new server and the old console**, indefinitely, with no way to know why a
  fix had not arrived. They now carry `Cache-Control: no-cache`, which means
  revalidate rather than do not store.

- **The content security policy blocked every map tile.** `img-src 'self' data:`
  and tiles come from somebody else's server by definition, so the browser
  refused all of them silently and the map drew an empty frame. The policy now
  allows the configured tile origin — scheme and host, derived from
  `server.map.tile_url`, and nothing else. Clearing the tile URL restores the
  original policy exactly.

  This is the failure the map could never have worked through, and no amount of
  drawing arithmetic would have fixed it.

- **The map measured itself once, before it had a size.** A panel not laid out
  when `show()` ran measured zero, fell back to 600×320 inside a frame nearly
  three times wider, and placed every tile and pin relative to a viewport that
  did not exist — which is what put the only pin in the top-left corner. It now
  measures at draw time and redraws when the element's size changes, so a map
  created before layout draws correctly the moment there is one. A resize
  redraws without refitting: somebody who has panned away should not be yanked
  back because the window changed width.

- **`.muted` was used and never defined**, so the coordinate link in the peers
  table fell through to the browser's default blue — underlined and unreadable
  on a dark panel. A new test fails when any class the scripts use has no rule
  in any stylesheet, which is the general form of this: a class name is a string
  in one file and a selector in another, and nothing connected them.

- **A saved join or map setting applied to nothing.** Both are derived from the
  configuration and were captured once when the server was constructed, so a
  save changed the file and the routing table and left the join page serving the
  old network name — while the response reported that no restart was needed.
  Two individually reasonable statements that together were a lie: the operator
  was told the change was live, and it was not.

  Found by changing the network name through the API on a live instance and
  watching the join page keep the old one. The server now picks up the settings
  a running instance can change, through atomics rather than a mutex the
  handlers would take on every request.

- **A live configuration change logged "console" as its author.** The version
  row could attribute it and the log line could not; the author now travels with
  the change.

- **`Writable` called a writable instance read-only.** It checked the
  configuration file's permission bits, which do not gate the operation: saving
  replaces the file by renaming a temporary one over it, and `rename(2)` needs
  write permission on the *directory*. A root-owned `0444` file in a writable
  directory is replaced without complaint.

  Found on a live server, where the check happened to pass and the reasoning
  behind it turned out to be wrong anyway — the comment claimed it caught an
  immutable attribute, which does not appear in the permission bits at all.

- **A flaky test that CI caught and no local run did.**
  `TestUnbridgedTrafficIsRepeatedToOtherPeers` read the forwarded counter the
  instant the receiving peer had the frame. The counter deliberately lags: the
  listener writes to the socket and increments afterwards, so a write that
  failed is not counted — which leaves a window the race detector's slowdown
  widened enough to lose.

  Two tests in that file already polled before asserting and two did not, so the
  loop is now a named helper the next one cannot forget.

- **Login, logout and session endpoints**, with the middleware that will guard
  every write endpoint that follows. `POST /api/login` exchanges credentials for
  a session cookie, `POST /api/logout` ends it, and `GET /api/session` reports
  who the caller is — answering "nobody" with a 200 rather than an error, so a
  console loading normally does not produce one in the browser.

  `Secure` on the cookie follows `server.behind_proxy`. Setting it
  unconditionally would silently break a club on plain HTTP over a LAN: the
  browser drops the cookie and the login appears to succeed and do nothing.

  A wrong password and an unknown username give identical responses, byte for
  byte, and neither sets a cookie. A locked account says so plainly, because an
  operator told only "incorrect" keeps trying and extends a lockout they cannot
  see. Logout answers the same with or without a session, since "you were not
  logged in" tells whoever sent it something about a cookie they may not own.

  **`requireSession` also enforces the origin check**, because the two questions
  are asked of exactly the same requests and separating them is how one gets
  forgotten on a new endpoint. `SameSite=Lax` is honoured by browsers rather
  than guaranteed by them; this is the second lock on the same door. A request
  with no `Origin` passes, since curl and scripts are not what CSRF protects
  against.

  Nineteen tests. `SECURITY.md` gains the three endpoints, which the
  documentation gate requires.

- **`qsp adduser` checks the name before asking for a password.** Found on the
  first real run: it prompted twice and then said the name was taken, which is
  the wrong order to discover that in. `CreateAccount` still refuses a
  duplicate, since two of these running at once would both pass the early check
  and the folded unique index is what actually decides — the new check exists to
  fail early and politely, not to fail correctly.

- **`qsp adduser` creates an administrator**, and per
  [ADR-0026](docs/adr/ADR-0026-authentication.md) it is the only thing that
  does. It reads the same configuration the server does, so it writes to the
  same database, runs the migrations so a fresh install needs no separate step,
  and refuses rather than falling back to somewhere writable — an account in an
  unexpected database is one the server never sees.

  The password is prompted twice and never echoed. **Echo is turned off with
  `stty` rather than a library**, because the standard library exposes no way to
  do it and `golang.org/x/term` would be QSP's second direct dependency; ADR-0004
  and ADR-0017 are careful about that count, and a dependency is a poor trade
  for a program already required to run on a Unix host with a terminal attached.

  `stty` doubles as the terminal check, and is a better one than inspecting the
  mode of standard input: `/dev/null` is a character device too, so a password
  piped from it would have looked like somebody typing.

- **The SQL behind the login flow**, `auth.SQLRepository`. Six statements and
  nothing else: every decision — lockout, timing, expiry, revocation — is in
  `Service` and tested without a database, so the part that cannot be executed
  in a container with no SQL driver is also the part with the least in it.

  **It is checked against the schema rather than run.** A column named
  `last_login` where the migration says `last_login_at` compiles, lints, and
  fails at the first login; so does an `INSERT` whose value list is a different
  length from its column list. Two tests read the statements and the migration
  and compare them, and both were confirmed by introducing exactly those errors.

  Times are stored as RFC 3339 in UTC because the expiry sweep compares text: a
  format where `2026-9-30` sorts after `2026-10-01` would leave expired sessions
  alive and delete live ones, quietly, and only around a month boundary. The
  zero time stores as empty, since never-locked and never-logged-in are the
  common cases and a timestamp in year one would read as a date.

- **The login flow**, in `internal/auth`. Accounts, sessions, lockout and
  revocation, behind a `Repository` interface so the behaviour worth testing is
  testable without a database — the SQL is a thin adapter over six methods and
  none of the interesting parts live in it.

  **An unknown username costs the same as a wrong password.** It is answered
  with the same error, and a decoy hash is verified so it takes the same time;
  without that it returns in a microsecond against twelve milliseconds for a
  real account, which turns the login form into a way of asking which callsigns
  hold accounts here. There is a test that fails if the decoy is removed.

  Lockout counts on the account rather than in memory, and the counter resets
  with the lock so an account is not one mistake from relocking forever. A
  success clears it. Session expiry is checked server-side, because a cookie's
  lifetime is a hint the browser may ignore, and a session seen to be dead is
  deleted rather than left for the sweep.

  Seventeen tests. **The SQL adapter is not written**, and is the part that
  cannot be verified in the development container.

- **`docs/architecture/hbp-protocol.md` records that DMRGateway blanks the
  announced position.** A WPSD hotspot with correct coordinates in
  `/etc/mmdvmhost` sends `0.000000` and `00.000000` to QSP, because DMRGateway
  builds its own `RPTC` per upstream rather than forwarding the one MMDVMHost
  produced. Setting `Enabled=1` in its `[Info]` block, with the coordinates
  already there, changed nothing.

  So **the map will be empty for most WPSD users**, since DMRGateway is the
  common configuration, and there is no QSP-side fix. That is worth knowing
  before anyone relies on the map, and it is recorded rather than left looking
  like something a later version might address.

- **The map says why a peer has no pin.** "No peer has announced a position"
  read the same whether a hotspot sent nothing or sent something QSP refused,
  and those need different things done about them: the first is a hotspot nobody
  configured, the second is one configured wrongly, and only its owner can tell
  which if nothing says.

  Found on real hardware. A WPSD hotspot with DMRGateway's `[Info]` block
  disabled announces latitude `0.000000` and longitude `00.000000` — not blanks,
  zeros — so the Null Island rule refused them correctly and the console then
  reported the wrong reason. `/api/peers` now carries the refusal and the map
  shows it, naming the peer and what it announced.

  The rule itself is vindicated rather than changed: an unconfigured hotspot in
  the field sends exactly 0,0, and without that check the pin would have been in
  the Gulf of Guinea.

- **[ADR-0026](docs/adr/ADR-0026-authentication.md) decides authentication**,
  which is what the admin interface has been waiting on, and
  `migrations/0003_users.sql` adds the accounts and sessions it needs.

  **The first administrator is created from the command line and there is no
  other way.** A setup page open until the first account exists is a race an
  instance loses silently — restarted with an empty database and reachable from
  the internet, it belongs to whoever loads it first, and the result looks
  exactly like a working setup. `qsp adduser` needs shell access on the host,
  which whoever installed QSP has and nobody else should. The web surface
  therefore never has an unauthenticated path that writes anything, at any point
  in the instance's life.

  Sessions are rows rather than signed tokens, so removing an administrator
  takes effect on the next request; a self-contained token cannot be revoked
  without a list of revoked ones, which is the sessions table arriving by a
  worse route. `Secure` on the cookie follows `server.behind_proxy`, because
  setting it unconditionally silently breaks a club on plain HTTP over a LAN and
  omitting it leaks a session on a public instance.

  Failed attempts are counted on the account rather than in memory, since a
  restart would otherwise be a free reset for whoever is guessing, and a wrong
  password and an unknown username answer identically — a login that replies
  faster for a name nobody holds is a list of valid callsigns.

  Deliberately not decided: roles, and password reset by email. **No code yet
  beyond the schema.**

- **The console has a map**, and QSP vendors nothing to draw it.
  [ADR-0025](docs/adr/ADR-0025-no-bundled-map.md). A slippy map is Web Mercator
  arithmetic, a grid of image elements and a drag handler — about a hundred and
  fifty lines. Leaflet is a fine library and most of it is features this does
  not need, and writing the arithmetic keeps the console what it is: markup, one
  stylesheet, scripts, no build step, servable from a LAN.

  `server.map.tile_url` chooses the tile source and defaults to OpenStreetMap,
  because a map needing setup before it shows anything is one most operators
  never see. **Clearing it leaves a working map with no background** — the pins
  still draw, which is the right answer on a network with no route out. An
  instance large enough to matter should point it elsewhere: those servers are
  funded by donations.

  Attribution renders whenever tiles do and cannot be configured away, because
  it is a licence condition of the data rather than a courtesy.

  The map is created on first use, so an instance whose peers never announce a
  position fetches no tiles at all. A peer without usable coordinates is absent
  from it rather than placed somewhere, and the count says how many of the
  connected peers are shown so the gap is visible.

  A test fails if any script appears in `static/` that QSP did not write, since
  vendoring a library is how the no-dependency guarantee ends quietly.

### Changed
- **An opened hint is no longer amber.** `--color-primary` and
  `--color-degraded` are the same hue family, so a paragraph somebody chose to
  read wore the colour this console uses to mean "something needs attention" —
  against a note already in `console.css` saying that spending amber on an
  ordinary condition teaches an operator to ignore amber. Open is a filled
  neutral disc.

- **The hint's `?` is drawn rather than typed.** A stroked path at the brand
  mark's 1.6 weight, so it cannot be substituted by whatever font loads and
  scales with the button. `hints.js` is unchanged: the markup carries the text
  and this file only wires the buttons, which is why a structural fault in four
  pages needed no change to the behaviour.

- **[ADR-0025](docs/adr/ADR-0025-no-bundled-map.md) is amended, and its first
  version was wrong twice.** It argued that a compiled-in tile URL made every
  QSP install share one blast radius; tiles are fetched by the browser carrying
  each instance's own `Referer`, so a tile server sees many small sites rather
  than one application. And it withheld the map on privacy grounds — the same
  positions are published by the networks these operators already use, every
  station chooses what its hotspot announces, and declining to draw data QSP
  already serves as text is paternalism rather than privacy. Both arguments are
  kept in the record rather than deleted.

- **Peers report where they say they are**, which is the map's foundation.
  PROJECT_MEMORY §8 says QSP discards the coordinates hotspots send in `RPTC`.
  It does not: they have been parsed and kept on the peer all along and simply
  never exposed. `/api/peers` now carries them and the console shows a Location
  column.

  **Says, not is.** These are fixed-width free text from a station QSP does not
  control, and nothing verifies them. The place name is shown as announced,
  because "Denton, TX" is useful whether or not a pin can be drawn; coordinates
  appear only when they parse and are plausible, because a pin in the wrong
  place is believed while a missing one prompts somebody to ask.

  0,0 is refused. It is a real coordinate in the Gulf of Guinea and is almost
  never where a hotspot is; it is what an unset field looks like. A zero on one
  axis alone is kept, since the equator and the prime meridian are real places —
  and latitude and longitude are pointers in the JSON so that a station on the
  equator is distinguishable from one that announced nothing.

- **Outbound peer mode is wired into startup.** A homebrew upstream now builds
  a `PeerLink`, registers a health check like any other link, and no longer
  refuses startup. It still must not be pointed at BrandMeister; see
  [ADR-0018](docs/adr/ADR-0018-openbridge.md).

  **Health advice now comes from the link rather than the health check.** What
  to check differs entirely between the two protocols: OpenBridge has no
  keep-alive, so its advice is about addresses and quiet talkgroups, while a
  homebrew link has one, so silence is a fault and the advice is about
  credentials. One hardcoded string was wrong for one of them, and wrong advice
  is worse than none.

- **The outbound link's transport**, `upstream.PeerLink`. It drives the
  handshake over a connected UDP socket — connected rather than merely bound,
  because QSP is dialling out and the kernel can then discard datagrams from
  anywhere else before they reach any of this.

  **It owns the state machine's concurrency**, which is the part worth stating.
  `homebrew.Link` is deliberately single-writer in the style of
  [ADR-0002](docs/adr/ADR-0002-single-writer-routing-core.md), and three things
  want to touch it: the socket reader, the ticker, and whichever goroutine is
  routing a frame outward. Serialising them here is what lets the state machine
  stay a pure function and be tested without any of this.

  `upstream.Connection` lets one `Set` hold both link kinds. OpenBridge and a
  homebrew peer differ entirely in how they reach the far end and not at all in
  what a caller wants from them: a name, a lifecycle, somewhere to put a frame,
  and something honest to say about themselves.

  Unlike OpenBridge, a homebrew link has a keep-alive, so silence is a fault
  rather than the ambiguity between a quiet talkgroup and a dead link that
  OpenBridge leaves. The status says so.

  Nine tests against a fake master over real sockets, race clean.

- **The outbound link state machine**, `internal/protocol/homebrew`. QSP has
  spoken the master side of this handshake since phase 1; this is the same
  conversation from the other end, which is what reaches XLX, DMR+, IPSC2 and
  another QSP.

  It is pure and clock-injected like `peers.Master`, so reconnection, backoff
  and every timeout are testable without a network — and the events that matter
  most are the ones that happen when *nothing* arrives, which a test driven only
  by incoming datagrams never reaches.

  **A link that has never connected and a link that has dropped are different
  things** and read differently, because the first is usually a wrong password
  and the second is usually the network. Backoff doubles and is bounded, and
  resets only on a completed handshake — resetting it earlier would let a link
  that authenticates and then fails at the configuration step retry at the
  minimum delay forever. Frames are dropped rather than queued while
  disconnected: one arriving after the transmission it belonged to had ended is
  worse than one that never arrives.

  Eighteen tests and a fuzz target; 1.3 million executions found nothing. **The
  transport that drives it is not written**, so nothing connects anywhere yet.

- **[ADR-0024](docs/adr/ADR-0024-outbound-peer-mode.md) decides outbound peer
  mode**, the last structural gap in ADR-0019's model, and its configuration is
  accepted now so the admin interface can be built against a schema that will
  not move. **The protocol is not written yet**, and an enabled homebrew link
  refuses startup with a message saying so rather than being handed to the
  OpenBridge builder or silently skipped.

  It is a `protocol` option on the existing `upstreams` block rather than a new
  one, because an upstream is already "a link to another network" and how it is
  carried is not what it is for. An absent protocol means OpenBridge, so every
  existing document keeps meaning what it meant.

  **It must not be pointed at BrandMeister.**
  [ADR-0018](docs/adr/ADR-0018-openbridge.md) records that their operators
  define peer bridging as prohibited and ask that nobody build software without
  an onboard radio that impersonates those protocols. A capability existing is
  not permission to use it where its use has been refused, and this does not
  shorten the wait for a bridge. QSP does not enforce it: detecting one
  network's addresses would mean carrying their hostnames in the codebase, which
  is what §0 refused for talkgroup lists and for the same reasons.

  What it does reach is XLX, DMR+, IPSC2 — and another QSP, which lets two clubs
  link directly without either asking a third party for anything.

- **Peers attach talkgroups, which is layer 3.**
  [ADR-0023](docs/adr/ADR-0023-talkgroup-subscription.md). Repeat sent every
  talkgroup to every peer, so a member sitting on their local talkgroup had a
  statewide net arriving on the same hotspot — and on a simplex hotspot with one
  timeslot they cannot have both anyway.

  **A peer attaches a talkgroup by transmitting on it**, and the attachment
  lapses after fifteen minutes of silence. That is the half that matters: a
  configured-only list would mean asking an administrator to edit a file every
  time somebody wanted to work a talkgroup for ten minutes. Static attachments
  remain for what transmitting cannot serve — a calling channel that must be
  there before anybody speaks.

  The attaching frame is itself delivered. Attaching after routing would clip
  the first syllable of every transmission onto a newly attached talkgroup,
  which is the mistake [ADR-0016](docs/adr/ADR-0016-ptt-triggered-bridging.md)
  records making with PTT triggers.

  **Off by default**, so a club that configures nothing notices no change.
  Bridges ignore attachment, since an operator who bridged a talkgroup to
  somebody has already said it should arrive. Access control runs first, so
  nobody can subscribe their way past a refusal. Twenty tests.

- **Private calls are routed.** Radio-to-radio calling is used constantly on DMR
  and QSP routed none of it: repeat fired only on group calls, and nothing
  handled a call whose target is a radio rather than a talkgroup. A private call
  now resolves the called radio to the one peer it is behind and is delivered
  there and nowhere else — a private conversation on every hotspot would be the
  obvious way to get this wrong.

  The called radio's ID stays in the target field, because that is what opens
  the receiving radio's squelch. Only the timeslot comes from where the radio
  was last heard, since a peer's two slots are independent paths.

  Group and private calls contend identically thanks to
  [ADR-0022](docs/adr/ADR-0022-timeslot-contention.md), with no special case for
  either. A call to a radio not heard recently is refused with a reason naming
  the radio, because silence leaves an operator unable to tell a failure from
  somebody not answering. Eight tests. **Untested on hardware.**

- **QSP now knows where radios are**, the prerequisite
  [ADR-0021](docs/adr/ADR-0021-private-calls-and-data.md) named for private
  calls and radio-to-radio text. A private call's destination is a radio rather
  than a talkgroup, and a radio's whereabouts is a property of where somebody is
  standing, so it is learned from traffic and never configured.

  The newest sighting wins with no confirmation step: a radio moving between
  hotspots is somebody driving, and preferring the older record would send calls
  to the hotspot they have just left. `dmr.subscriber_timeout` defaults to two
  hours, far longer than `peer_timeout`, because a peer that stops sending
  keepalives is gone while a radio that stops transmitting is merely quiet.

  A radio refused by the subscriber access list is not recorded, so it does not
  become reachable as a private call destination — one list governing both, as
  ADR-0021 asked. A radio whose peer has since disconnected is listed but not
  routable, since routing to a departed peer would be silence with no
  explanation.

  Ten tests. **Nothing routes on this yet**; private call routing is next.

- **The traffic hint cried wolf.** A peer connected and sending keepalives with
  no voice frames drew an amber warning saying its transmissions were not
  reaching QSP. But a hotspot sends identical keepalives whether its owner is
  misconfigured or simply not talking, so nothing on this page can tell the two
  apart — and the message picked one and stated it as fact. On a quiet club
  network, and for several minutes after every restart, that is an alarm about a
  fault that does not exist.

  The hint now names both possibilities and asserts neither, and is muted rather
  than amber. Amber is a promise that something needs attention; spending it on
  a condition that is usually fine teaches an operator to ignore amber, which
  costs more than the hint was worth.

- **`tokens.css` promised 4.5:1 and nothing checked it.** The promise had been
  broken twice: once by an opacity applied to muted text, once while widening
  the gap between panels and the page. Both were caught by somebody doing the
  arithmetic by hand at the right moment.

  `console` now measures every text colour against every surface it is drawn
  on, including the composited header band, and fails the build below 4.5:1. It
  found a third violation immediately: lifting the surface had taken
  `--color-unavailable` from 4.70:1 to 4.40:1, so that colour is lightened. It
  also asserts that panels carry a shadow and that no component stylesheet
  contains a raw hex, since a colour outside `tokens.css` is one nothing can
  audit.

- **The routing health check called a working master degraded.** It reported
  degraded whenever no bridges were configured, which was right while bridging
  was the whole routing model and wrong from the moment the master learned to
  repeat. A club whose members all sit on one talkgroup configures no bridges
  and is working exactly as intended; telling their operator the instance is
  degraded sends them hunting a fault that is not there.

  The summaries now lead with what routing mostly does — peers on a talkgroup
  hearing each other — and mention bridges as the additional thing. Switching
  forwarding off says what is lost rather than only that a flag is unset.

- **Two talkgroups could be delivered to one peer's timeslot at the same
  moment.** A DMR timeslot is one TDMA channel and carries one call; sending two
  down it is interleaved audio nobody can understand — exactly what
  [ADR-0014](docs/adr/ADR-0014-contention.md) exists to prevent, missed because
  reservations were keyed on `(peer, talkgroup, timeslot)` and the two
  talkgroups therefore looked like separate destinations.

  A peer destination is now reserved by `(peer, timeslot)`.
  [ADR-0022](docs/adr/ADR-0022-timeslot-contention.md) records it.

  **Repeat made this ordinary rather than exotic.** Before ADR-0019 a peer
  received only the talkgroups a bridge named; a master that repeats sends every
  talkgroup any peer transmits on to every other peer, so several converging on
  one slot is now the normal shape of a busy club network.

  **A link keeps the old key**, deliberately. Contention models a physical
  constraint and an OpenBridge link is an IP socket rather than a radio channel;
  BrandMeister carries several talkgroups over one, and applying the timeslot
  rule there would refuse deliverable traffic.

  Some traffic that used to be delivered is now refused, which is the point — it
  was going to a slot that could not carry it. Refusals name the talkgroup
  already on the slot, since "busy" alone tells an operator nothing. Six tests,
  and every routing test that predates this passes unchanged.

- **A master restart cost a minute of dead network.** QSP dropped keepalives
  from a peer it no longer had a registration for, in silence, so the peer only
  discovered it had been forgotten when its own timeout fired. Observed on the
  soak VM: a restart at 13:37:36, the peer back at 13:38:37, and 25 datagrams
  dropped in between.

  A stale keepalive is now answered with MSTNAK, which is what
  `docs/architecture/hbp-protocol.md` has always said the message is for — it
  both refuses a login and tells a stale peer to log in again, and only the
  first half was used.

  Voice frames from a stale peer are still dropped silently. They arrive every
  60 ms, so answering each would put hundreds of datagrams on the wire for one
  transmission; a keepalive arrives every ten seconds and is the peer's own
  liveness check.

- **The console told operators forwarding was off while it was relaying.** The
  notice was static markup with no condition on it, so it rendered
  unconditionally — a soak instance that had been repeating for eleven hours
  displayed it the whole time. `/api/peers` now reports `forwarding`, and the
  notice and the Last heard caption follow it.

  The Overview text was stale in the same way: it described QSP as relaying
  "between bridged talkgroups on a schedule", which was the whole model before
  ADR-0019 and has not been since. It now leads with peers on a talkgroup
  hearing each other, and treats bridges as the additional thing they are.

  The documentation accuracy gate scans Markdown, so it could catch none of
  this. Three stale claims in HTML and JavaScript, all describing a QSP that
  stopped existing when the master learned to repeat.

- **`internal/peers` claimed two things were absent that are built.** Its
  package doc said RPTCL could not be parsed and that a refused peer was
  dropped rather than answered — both true when it was written, both false
  since ADR-0008's specification pass. `handleClose` removes a cleanly
  disconnecting peer, and `reject` answers with MSTNAK.

  The documentation accuracy gate scans Markdown, not Go doc comments, so CI
  could not have caught this. A live log did: a WPSD hotspot disconnected on
  2026-08-28 and the master recorded `peer disconnected cleanly`, which is
  the path the doc said did not exist. `docs/architecture/hbp-protocol.md` now
  records RPTCL as observed rather than merely implemented; MSTNAK is still
  unverified and still wants a wrong-password capture.

- **Talkgroup access control is enforced in the routing core**, which completes
  layer 2. The list is checked twice, which is ADR-0020's substantive decision:
  once when a frame arrives, and once per destination it would reach.

  The second check is not redundant. A bridge translates, so a frame arriving on
  TG 9 and leaving on TG 91 is tested against two different entries — and
  traffic arriving over a bridge or an OpenBridge link never crossed the first
  check at all, which is precisely the traffic an operator can least vouch for.
  Exports to a link are subject to the same lists, so a talkgroup this instance
  does not carry is not handed to somebody else's network.

  A refused destination becomes a `Drop` with a reason, which the console
  already renders, and is **not reserved** — reserving it would make it look
  busy to the next transmission, quietly turning an access list into a denial of
  service on everybody else.

  `SetAccess` takes effect on the next frame rather than the next transmission,
  deliberately unlike `SetTable`. Ten tests, and every routing test that
  predates this passes unchanged.

- **[ADR-0021](docs/adr/ADR-0021-private-calls-and-data.md): private calls and
  data are in scope, and share one missing thing.** Private calls do not work at
  all — repeat fires only on a group call, and nothing routes a call whose
  target is a radio. That is layer 1 work that was missed in the same way repeat
  was missed, not a feature sitting above the model.

  Both need **subscriber location**: which peer a radio was last heard through.
  It cannot be configured, because it changes when somebody drives to work, so
  it is learned from traffic and aged out. Nothing tracks it today.

  Data splits into two jobs of very different size. A text message to a
  talkgroup is a group call carrying data bursts and may already work, which is
  a hardware question rather than a design one. A text message to another radio
  is a private call and needs everything above.

- **A DMR listener on an address reachable from beyond its host now refuses to
  start without an `access` block.** This is a breaking change for any instance
  bound to `0.0.0.0` or a LAN address, which is most of them.

  The fix is one line, and the validation error contains it: an empty `"access":
  {}`, or the `{"registration": {"mode": "deny", "ids": []}}` the message
  suggests, both mean deny nobody and permit everything — exactly the behaviour
  of 0.1.9. What changes is that permitting everything is now something an
  operator wrote down, in a document that is versioned and diffed, rather than
  something that happened silently. A listener on loopback is unaffected, and so
  is a disabled one.

## [0.1.9] — 2026-08-27

The master repeats. QSP does the thing a DMR network is for.


### Fixed
- **Successful polls are logged at debug rather than info.** The join page polls
  `/api/join` every three seconds per open browser — one member watching
  overnight is roughly 28,000 lines. A club's worth during a net would rotate a
  500 MB journal past the evidence an operator needs, which during a fourteen-day
  soak is the entire record of whether it passed. A poll that *fails* still logs
  at warning or error, because that is the case worth seeing.
- `docs/SOAK.md` explains `start-limit-hit`. Five restarts in five minutes trips
  systemd's rate limiter, which is correct behaviour for an unattended run and
  reads exactly like a crash. `systemctl reset-failed` is the answer and is not
  obvious. The pass criterion is also corrected to no *unexplained* restarts: a
  restart after a configuration change counts, and a number with no note beside
  it cannot be told from a crash at day fourteen.


### Added
- **The master repeats.** A group call on a talkgroup now reaches every other
  peer on that talkgroup and timeslot, with no bridge involved. Four hotspots on
  TG 9 hearing each other — the thing a DMR network is for — had no
  configuration in QSP until now. See
  [ADR-0019](docs/adr/ADR-0019-master-repeats.md).

  Repeat is on by default and switched off with `NoRepeat`, because a master
  that does not repeat is inert and nobody wants one by accident.

  Ten tests, including a hundred hotspots on one talkgroup, contention between
  two simultaneous talkers, one copy per peer when a talkgroup is also bridged,
  and that private calls are not broadcast.

### Fixed
- **A contention hole found while building repeat.** Deduplicating a delivery
  also skipped its reservation, so a destination reached by both a bridge and
  repeat looked free to the next transmission and two people's audio could
  interleave on it. The reservation is now taken whether or not a second copy is
  sent.
- **`TestUnbridgedTrafficIsNotRelayed` asserted the bug.** It expected a
  talkgroup no bridge covers to reach nobody. It is now
  `TestUnbridgedTrafficIsRepeatedToOtherPeers` and checks the opposite over real
  sockets.

### Changed
- Four routing tests had expectations that the new model supersedes, each
  updated with the reason stated: reservation counts include repeat, a nil table
  still repeats, and a disabled bridge stops traffic crossing to another
  talkgroup without stopping peers hearing each other.
- The schedule and PTT gating tests now build their core with `NoRepeat`,
  because they measure bridge gating and repeat would deliver regardless —
  correctly, since a closed window closes a bridge and not a talkgroup.

## [0.1.8] — 2026-08-27

OpenBridge, end to end.

### Changed
- **ADR-0008 amended for IPSC, and one of its own claims corrected.** It
  recorded DMRlink as CC BY-SA 3.0; the source files carry a GNU GPL v3-or-later
  header. That correction changes the picture, because GPL-3.0 into GPL-3.0 is
  the arrangement that licence exists to permit rather than a conflict to
  reconcile.

  The larger finding is that IPSC has **no published specification** at all, so
  the "protocol documents" route HBP used does not exist for it. But the interim
  rules already permit implementing from **captured traffic**, and the club runs
  the exact repeaters IPSC is wanted for — so the preferred route needed no
  amendment. Reading DMRlink where captures fall short is now permitted
  explicitly and narrowly, at the cost of attribution and a derivative-work
  notice that cannot be undone later.

  The CC BY-NC-SA question remains open. IPSC does not touch it.

### Added
- **OpenBridge is wired end to end.** `upstream.Set` holds the links and routes
  sends by name; the listener gains `Upstreams` for outbound and
  `DeliverFromUpstream` for inbound, since it owns the socket peers are
  reachable on. Each link registers its own health check rather than one
  aggregate, because an operator with two links needs to know which is quiet.

  A stale link reports **degraded**, not unhealthy: QSP does not know it is
  broken, and claiming a fault it cannot confirm teaches an operator to ignore
  the report. Each degraded state carries an actionable fix — check the
  passphrase is byte-identical, confirm the far end has this address, or raise
  `stale_after` if the talkgroup really is quiet.

  A bridge naming a link that is not configured is refused with the name, rather
  than appearing to work while carrying nothing.
- **`internal/upstream`** — the link itself. One UDP socket per configured
  upstream, signing frames outbound and verifying them inbound, making no
  routing decisions of its own.

  The clock is injected, so a four-hour staleness threshold is tested in
  microseconds. A test that had to wait four hours would never have been
  written and the threshold would have gone unverified.

  `Status` distinguishes three cases an operator would otherwise conflate.
  Nothing ever received, with datagrams rejected, means both ends are
  configured and disagree about the passphrase — the one fault QSP can name
  precisely, and the one that otherwise costs an evening. Nothing ever
  received, with no rejections, means traffic is not arriving at all: check the
  far end has this address. And received-but-not-lately means it stopped, which
  is a different place to look. Rejections are logged for the first five only,
  because a misconfigured sender can produce them as fast as the network allows.

  Verified over real loopback sockets, twenty consecutive runs and five under
  the race detector.
- **Upstreams route through the existing core.** `routing.Endpoint` gains an
  `Upstream` field, `Result` gains `Upstreams`, and `Core.RouteFromUpstream`
  handles traffic arriving over a link. Contention, talkgroup translation and
  the drop accounting all apply unchanged — the point of routing through the
  core rather than beside it.

  `Route` keeps its signature, so the existing routing tests are untouched and
  become the regression check. All of them still pass.

  Two subtleties found while writing it. `Endpoint.Matches` had to learn that a
  link is not a peer: an upstream endpoint carries `AnyPeer` by default,
  `AnyPeer` matches everything, and the table concluded the link *was* the peer
  that had just transmitted — so it declined to send the frame there, on the
  grounds that a call is never sent back where it came from. The bridge would
  have appeared configured and carried nothing. And `sourceKey` gains the link
  name, because two networks choose stream IDs independently: a frame from
  BrandMeister sharing a stream ID with a local transmission would otherwise
  look like a continuation of it, and two people's audio would interleave.
- **`dmr.upstreams` configuration**, with validation. Named links, each with a
  far-end address, a local listen address, a network ID, a passphrase file, and
  separate `export` and `import` lists naming **local** talkgroups — QSP applies
  the TS1 rule rather than leaving an administrator to remember it.

  Two validation decisions worth naming. A **disabled** link is checked only for
  its name, because an administrator writes the configuration down before
  BrandMeister grants the bridge and has neither passphrase nor address yet;
  requiring them would mean the only way to record the intent is not to. And an
  enabled link carrying **neither** export nor import is refused: it connects,
  authenticates and does nothing, which looks identical to a broken link and
  which the far end eventually removes for showing no traffic.
- **`internal/protocol/openbridge`** — the wire format. Sign, verify, parse and
  encode; no sockets, no retries, no forwarding decisions, for the same reason
  ADR-0013 keeps routing pure.

  Thirteen tests, of which the ones worth naming: the signature is checked
  against an independently computed HMAC-SHA1 rather than only round-tripping,
  because Sign and Verify sharing a mistake would pass a round-trip and fail
  against the far end. Nine tamper cases cover every field a mischievous sender
  would want to alter. An empty passphrase is refused outright — it produces a
  signature anyone else with an empty passphrase can forge, which is worse than
  no authentication because it looks like authentication. And `Encode` forces
  TS1 and stamps the network ID, both of which are the protocol's rules rather
  than an administrator's to remember.
- **[ADR-0018](docs/adr/ADR-0018-openbridge.md): OpenBridge for linking to other
  networks.**

  QSP will not log into a BrandMeister master as a homebrew peer. That is not a
  preference: BrandMeister requires OpenBridge for interconnecting a network,
  prohibits peer bridging, and asks specifically that nobody build software
  without an onboard radio that impersonates Homebrew or MMDVM. QSP is exactly
  what they are describing.

  The ADR settles four things worth arguing with before there is code. Upstreams
  are named blocks with separate `export` and `import` lists, because a club may
  send its net up while accepting a nationwide talkgroup down. A frame that
  arrived from an upstream is never sent to an upstream — blunt rather than
  clever, because the failure mode of a hop count is a broadcast storm on
  somebody else's network. Upstreams route through the existing core rather than
  beside it, so contention and translation apply unchanged and the 297 existing
  tests become the regression check. And because OpenBridge has no keep-alive,
  QSP cannot tell a quiet talkgroup from a dead link, so the health summary says
  exactly that rather than guessing.
- **Evidence for the link-health decision**, added after a research pass. A
  silently dead OpenBridge link is the documented top failure — the BrandMeister
  FAQ leads with it, and an address change breaks a link with no local signal.
  BrandMeister states plainly that alerting operators to down connections is not
  their responsibility, and that bridges showing no traffic for 60 days may be
  removed without notice. So a link that quietly died is a link that will
  quietly be taken away. Staleness reporting is the most valuable thing this
  feature offers, not a nicety.
- Also records that proper OpenBridge passes all traffic on **TS1** with the
  slot bit clear, so club talkgroups on TS2 must be translated on the way out
  and back on the way in. That is a routing rule, not an option.

### Fixed
- ADR-0017 was never added to `docs/adr/README.md`.

## [0.1.7] — 2026-08-26

Member onboarding shipped, and the network's direction settled and written down
so it stops being rediscovered.

### Changed
- **`BLUEPRINT-v1.md` rewritten.** It now opens with the rule that governs every
  other decision: QSP is built for the amateur radio community, not one club, so
  talkgroups, masters, repeater IDs and passwords are administrator
  configuration rather than design-time questions. That mistake was made three
  times in one session.
- **How QSP relates to the existing networks is recorded.** Its routing model is
  the commercial one — always-on, scheduled, on-demand — which is `enabled`,
  `schedule`
  and `triggers`, built before anyone checked. BrandMeister's subscription model
  is documented as a difference rather than a defect, with the one real gap
  named: QSP's PTT trigger opens a bridge network-wide, where a dynamic
  talkgroup should attach to a single peer.
- **BrandMeister linking is OpenBridge.** Not a preference: BrandMeister forbids
  peer bridging and asks that nobody build software impersonating Homebrew or
  MMDVM without an onboard radio. OpenBridge is DMRD-only, no handshake, no
  keepalive.
- **IPSC is scheduled as its own phase**, master and peer modes both, for the
  Motorola repeaters club sites actually run. Blocked on ADR-0008, with the
  likely resolution recorded: DMRlink and HBlink3 are GPL-3.0 and so is QSP,
  while ADR-0008's restrictive limb concerns CC BY-NC-SA non-commercial terms.
  Amending an ADR to record reasoning is right; editing it to say "accepted"
  because something is wanted is not.
- **Deployment targets a server or VM**, with the Pi kept as the proven minimum.
- Phases reordered: OpenBridge before admin setup, IPSC after.
- `PROJECT_MEMORY.md` §7a carries the same summary, so a new session reads it
  before proposing work.
- A live node map is recorded as near-term feasible: hotspots already send
  latitude, longitude, height and location in `RPTC`, and QSP discards them.

### Also in this release

### Added
- **`dmr.join` configuration**, feeding `/api/join`. It is configuration rather
  than something QSP derives, and the reason is the whole difficulty of
  onboarding: the number a member dials is rewritten by their own hotspot
  before QSP ever sees it. QSP knows only the arriving talkgroup; only the
  admin, who has read the `TGRewrite` lines in `/etc/dmrgateway`, knows both.
- **Validation catches a talkgroup no bridge carries.** An admin who mistypes
  `arrives` sends every member to a destination that goes nowhere — they hear
  silence, conclude QSP is broken, and the admin cannot reproduce it without a
  second radio. Startup now refuses, naming the entry and pointing at the
  hotspot's DMRGateway configuration. Timeslot is checked too, because TG 9 on
  TS1 is not TG 9 on TS2. Duplicate arrivals are refused for the same reason:
  once rewritten they are indistinguishable.
- **`GET /api/join` — member onboarding.** A club network is one admin and fifty
  to a hundred members, each of whom must point a hotspot at it. Getting the
  first one connected took two sessions, and QSP was never at fault: the
  obstacles were `Enabled=0` in `/etc/dmrgateway` while the WPSD dashboard said
  otherwise, and a rewrite meaning the number dialled was not the number that
  arrived. Told fifty times, that becomes the product's reputation.

  The endpoint returns the address, port and — critically — **both** talkgroup
  numbers, dialled and arriving. It reports whether the listener is even
  enabled, and identifies the caller's own hotspot by source address, so the
  machine confirms it worked rather than the member wondering.

  It deliberately carries **no credential**, which is what makes it safe to show
  a club's members when the rest of the console is not. A test greps the raw
  response for the password rather than trusting the struct to lack a field for
  it.

- **`/api/join` reports the member's own transmission.** The page previously
  ended by telling them silence was normal — true, and useless: they keyed up
  and learned nothing. QSP already knows whether the audio arrived and how many
  frames it carried, so it says so. Matched on the peer's radio ID rather than
  the call's source, because a relayed call keeps the originating radio's ID
  and that member did not send it.
- **The `/join` page**, in `console/static/` — five steps, one
  column, readable on a phone in a shack. The dialled talkgroup number is set
  in the largest type on the page because it is the one thing a member must get
  right, and "arrives as" is shown beside it so the unfamiliar number in their
  hotspot's log does not read as a fault.

  Step 4 is "check it really saved", and exists solely because the WPSD
  dashboard once displayed a network as enabled while the file said otherwise.
  Step 5 watches for the member's own hotspot and turns green when the server
  sees it.

  No build step and no CDN, matching the rest of the console: a hotspot is often
  on a network with no route to the internet. Polling rather than SSE, because
  this page is read by people simultaneously restarting hotspots and reloading
  dashboards. Every colour comes from `tokens.css`; there are no raw hex values.

  Decided without an approval workflow: HBP uses one shared secret per network,
  a club of fifty knows its own members, and vetting needs admin sessions that
  do not exist. It can be added later — the peer registry already records who
  connected and when.
- **`internal/peers/fanout_test.go` — scale and provenance.** `forward_test.go`
  already relayed between two peers over real sockets; what it used were frames
  this project constructed, and only two peers. This adds a hundred, and adds
  frames a radio actually sent.
- **A captured transmission survives the wire.** 242 frames recorded from a WPSD
  hotspot are relayed through the listener and read off the far end, translated
  to the destination talkgroup and timeslot with the originating radio's ID
  intact and the 33-byte burst byte-identical. Frames are sent and read one at a
  time, at the pace a radio produces them. Constructed frames prove the relay agrees with our idea of a
  transmission; only captured ones can reveal the idea is wrong — the same
  argument `docs/architecture/testing.md` makes against fabricated fixtures.
- **Fan-out is measured rather than estimated.** One transmission to 100 peers
  is **1,650 deliveries per second of speech**; 242 frames to 99 destinations
  costs about 10 ms of CPU. BLUEPRINT-v1's arithmetic said 1,700.
- Registry and `max_peers` behaviour at 100 peers.

### Fixed
- **A correction to a correction.** The previous entry here claimed audio had
  never crossed between two stations and that `README.md` was wrong to say
  otherwise. That was itself wrong: `TestTrafficIsRelayedBetweenTwoRealPeers`
  and `TestWholeTransmissionIsRelayed` had covered it over real sockets all
  along. The genuine gap was hardware — two *physical* hotspots have never been
  connected to one instance — and the documents amended on the false premise are
  corrected here.

## [0.1.6] — 2026-08-26

Persistence, and with it the project's first dependency.

### Added
- **`docs/SOAK.md`**, the Phase 3 procedure, plus a hardened
  `deploy/systemd/qsp.service` and `deploy/soak/qsp.json`. Four windows a day
  gives 112 scheduler transitions over the fortnight rather than 28, so a fault
  surfaces in hours instead of days. The 23:30 window crosses midnight
  deliberately.
- **`modernc.org/sqlite` v1.57.0 is registered**, in `cmd/qsp/driver_sqlite.go`.
  Roughly two hundred lines of migration and storage code had never executed in
  any build, because `database.Open` always returned `ErrDriverNotRegistered`.
  It runs now.
- **[ADR-0017](docs/adr/ADR-0017-first-dependency.md)**, documenting purpose,
  licence, maintenance status and build implications — the terms ADR-0004 set
  for ever taking a dependency. `CGO_ENABLED=0` still builds for amd64, arm64
  and armv7; that was verified before the ADR was written.
- `TestPersistenceIsRealNow` and `TestSchemaSurvivesARestart`. The second is the
  property the two-week soak depends on: a restart on day nine must not lose the
  first nine days.

### Changed
- **Moved to Go 1.27** from 1.22, which left support around the 1.24 release and
  had received no security patches since. The driver requires 1.25, so this was
  forced, but it was overdue independently. No source changes were needed.
- `testConfig` takes a `*testing.T` and redirects the DSN into `t.TempDir()`.
  With a driver registered, the default relative `qsp.db` would otherwise have
  had every test write a real database beside the source and leak state between
  runs.
- `TestBuildSucceedsWithoutADatabaseDriver` now reaches the absent-driver path
  by configuring a driver that cannot exist, which is what an operator pointing
  at postgres would hit.
- `cache: true` in CI. `go.sum` exists now, so the reason for disabling it is
  gone.
- **`staticcheck` bumped from `2024.1.1` to `2026.2.1`.** The old release no
  longer compiles under Go 1.27 — the failure was an invalid array length in
  staticcheck's own source, at the install step rather than the run step. Clean
  across the version jump, on 15,800 lines. The pin did its job: the breakage
  arrived when the toolchain was deliberately changed and someone was watching,
  rather than on an unrelated day.
- ADR-0004 is amended rather than rewritten. It records a decision that was
  correct when taken and remains the default for everything else.

### Fixed
- `build`'s doc comment said the binary registers no SQL driver. It does.
- **ADR-0017's justification was wrong and is corrected in place.** It claimed
  the driver was needed so a restart during the soak would not lose evidence.
  It would not have: the audit trail goes to the log, and nothing writes to the
  database at all. The dependency is still worth taking, for narrower reasons
  now stated accurately.

## [0.1.5] — 2026-08-26

### Added
- **QSP refuses to start if the peer password file is readable beyond its
  owner.** It was documented as mode 0600 and never verified, so a `0644` file
  worked silently — the worst shape a security failure can take, since nothing
  at runtime distinguishes it from a correct setup. `ssh` refuses a loose
  private key for the same reason, and this follows that rather than warning and
  continuing: a warning in a log nobody reads is not a control.
- `config.CheckPeerPasswordMode` takes a `fs.FileMode` rather than a path, so it
  is tested without a filesystem and the platform decision sits with the caller.
  15 cases covering the boundaries, including that type bits are ignored and
  that the error names the fix.

### Not changed
- **The check does nothing on Windows**, in `passwordmode_windows.go`. `os.Stat`
  there does not report an ACL — it synthesises a mode from the read-only
  attribute, so an ordinary file reads as `0666` however tightly it is secured.
  Enforcing the POSIX rule would reject every correctly protected file and teach
  operators to route around a control rather than satisfy it. Split by build tag
  rather than a `runtime.GOOS` branch so the Windows binary carries no check it
  can never apply.

## [0.1.4] — 2026-08-25

The Phase 1 gate closed and the repository went to GitHub. Documentation
regenerated against both.

### Added
- `testdata/hbp/hbp-voice-live.pcap` — the first capture of a live DMR
  transmission reaching QSP, with notes.
- `docs/architecture/hbp-protocol.md` records the 2026-08-25 validation: `DMRD`
  decoded against a live radio, frame timing within 1.5 % of nominal, all 576
  LAN payloads round-tripping byte-for-byte, and both dialects captured
  concurrently.
- A warning, in three places, that Ethernet padding on sub-60-byte frames looks
  exactly like a protocol defect unless the payload is clipped to the UDP length
  field. This cost real debugging time.
- **First staticcheck run**, on the first CI run. `S1011` in
  `internal/peers/fuzz_test.go`: a copy loop replaced with a variadic append.
- CI actions bumped to `checkout@v5` and `setup-go@v6`. Node.js 20 is removed
  from GitHub runners in September 2026, so the previous versions were on a
  deadline rather than merely deprecated.
- `cache: false` in every CI job. `setup-go` keys its cache on `go.sum`, which a
  zero-dependency module does not have.

### Changed
- **`README.md` no longer claims only a handshake was validated.** It states
  what the live run proved, and adds that the two-week unattended soak has not
  started — something the previous banner left a reader free to assume.
- **`PROJECT_MEMORY.md` regenerated.** CI is green rather than never run;
  hardware validation is complete rather than partial; the critical path is now
  the Phase 3 soak.
- **Next steps reordered around the soak**, since a fortnight of wall-clock time
  is the only constraint that cannot be compressed by working harder.
  Registering a SQL driver is promoted to a prerequisite: without persistence, a
  restart at day nine loses nine days of evidence.
- **`docs/HARDWARE-TEST.md` rewritten from a run that happened.** The previous
  version had the operator key up on TG 9990 expecting parrot — a BrandMeister
  service QSP does not implement, in a procedure that requires BrandMeister off.
  It could not have worked. It now derives the talkgroup from the `TGRewrite`
  rule in `/etc/dmrgateway` and treats a climbing frame count as the gate. It
  also adds the step that cost a session: read the config file, not the
  dashboard. Windows, Linux and Pi are covered in one document rather than two
  that would drift.

### Fixed
- Two gap tables claimed a parrot session would close the repeater-ID rewrite.
  It would not, and the 2026-08-25 capture did not: one peer, forwarding off,
  nothing relayed. Closing it needs two peers.

### Not changed
- **`S1016` in `internal/peers/master.go` is suppressed with a reason.**
  staticcheck suggests converting `Ping` to `Pong` rather than naming the field.
  They are distinct wire messages sharing a shape by coincidence; a conversion
  would silently copy any field later added to both. The message is hoisted to a
  local so the `//lint:ignore` sits on the line it suppresses — the directive
  applies to the following line only, and inside a composite literal that is not
  where the diagnostic lands.

### Known gaps
- `password_file` is documented as mode 0600 and never checked. QSP starts on a
  `0644` file silently. Close before anything runs unattended.

## [0.1.3] — 2026-08-25

Documentation regenerated against the code it describes.

### Changed
- **`PROJECT_MEMORY.md` regenerated.** It described 289 tests, 12 commits and a
  seven-subsystem health report, and listed hardware validation without noting
  that the Phase 1 gate it was meant to satisfy remains open.
- **Phase-gate status is now stated explicitly**, in `PROJECT_MEMORY.md` §2 and
  §6. BLUEPRINT §16 requires hardware validation at every gate; the 2026-08-23
  session confirmed registration and keepalives but no voice frame ever reached
  QSP, so Phase 1 is code-complete and gate-open. Recording a passing test suite
  as though it were a gate is the same class of error as stale prose.
- Three gaps added to the known-gaps table that were true but unwritten: no
  authentication on any endpoint, the accuracy gate's blindness to over-claiming,
  and `overall: healthy` while ten of eleven subsystems are unavailable.
- Working conventions now record that documentation accuracy is a CI gate, and
  that two different trees must never carry the same version.

## [0.1.2] — 2026-08-24

Documentation accuracy becomes a gate rather than a habit.

### Added
- **Documentation accuracy is now a CI gate.** `cmd/qsp/docaccuracy_test.go`
  checks documented endpoints against the registered routes, paths named in
  prose against the filesystem, emptiness claims against directory contents, and
  absence claims against the health registry. Every documentation defect found
  in this project so far fails at least one of these checks. Escape hatches
  require a written reason; see `docs/architecture/testing.md`.
- **P25, AllStar, Zello and EchoLink now register health checks.** Constitution
  §3 requires an absent subsystem to report its absence, and four of them were
  reporting nothing at all — `/healthz` was silent about most of the roadmap
  while `README.md` and `PROJECT_MEMORY.md` both claimed each reported
  `unavailable`.

### Fixed
- **Seven places described a build that no longer existed.** 0.1.1 fixed this in
  the console; the same stale prose survived in `cmd/qsp/main.go` and
  `internal/protocol/doc.go` (both package docs, so `go doc` printed them),
  `ARCHITECTURE.md` §1 — which contradicted itself on the peer lifecycle within
  one paragraph — and `docs/architecture/testing.md`, which called the `testdata`
  directories empty while three captures sat committed beside it.
- **`GET /api/peers` was missing from two endpoint inventories**, in
  `SECURITY.md` and in the text an operator sees when no console is embedded. It
  returns callsigns, radio IDs and source addresses, so its absence from the
  security inventory understated what an exposed instance discloses.
- A broken reference to the SQLite driver ADR in `README.md`, found by the new
  path check.

### Changed
- **API routes are declared once**, in `server.apiRoutes`. The handler registers
  from that list and `handleNoConsole` reports from it, so the operator-facing
  endpoint list can no longer fall behind the routes actually served.
- `BLUEPRINT.md` is marked as frozen at v0.4 and no longer reads as a
  description of the current build.
- `staticcheck` is pinned in CI rather than tracking `@latest`, so an upstream
  release cannot fail a commit that changed nothing.

## [0.1.1] — 2026-08-23

First build validated against real hardware.

### Added
- **PTT-triggered bridging.** A bridge opens when somebody transmits on a
  declared endpoint and closes after a hang time. With the scheduler, this
  completes the feature the blueprint names as QSP's reason to exist.
- **Traffic counters on the console.** During hardware testing `/healthz`
  diagnosed in one request what the console could not show at all.
- Canonical GPL-3.0 licence text and a separate `COPYRIGHT` notice.
- `PROJECT_MEMORY.md`.

### Fixed
- **Shutdown hung for 15 seconds with a console tab open.** `Shutdown` waits for
  active connections but does not cancel their request contexts, so a streaming
  handler never returned. Found by an operator on the first real run.
- **The console described a build that no longer existed**, claiming no
  protocol, routing or scheduling code was present.
- **Health summaries quoted the phase plan** rather than the running instance.
- Peer addresses displayed as IPv4-mapped IPv6.

### Validated
- A WPSD hotspot completed the login handshake, registered, and held its session
  with keepalives cycling. Confirmed the auth construction, the `RPTC` field
  offsets, and the keepalive direction chosen against the specification.

## [0.1.0] — 2026-08-23

Initial development build: foundation, HBP codec, peer lifecycle, UDP listener,
call observation, routing, scheduler. 16 ADRs. Zero dependencies.
