package server

import (
	"net/http"
	"sort"
	"time"

	"github.com/k9mls/qsp/internal/peers"
)

// AttachmentView is one talkgroup a peer is receiving.
type AttachmentView struct {
	Talkgroup uint32 `json:"talkgroup"`
	Timeslot  int    `json:"timeslot"`
	// Static distinguishes what an administrator pinned from what the member
	// attached by transmitting — the difference between "you cannot drop this"
	// and "this lapses if you stop using it".
	Static bool `json:"static"`
	// IdleFor is how long since it last carried traffic, empty for a static
	// attachment nobody has used.
	IdleFor string `json:"idle_for,omitempty"`
}

// PeerView is one peer as the console sees it.
//
// It is a deliberate projection rather than the domain type. The registry holds
// a peer's outstanding challenge salt, and exposing the domain struct directly
// would put a live credential one careless JSON tag away from the network.
// Adding a field here is an explicit act.
// Where a callsign came from. See PeerView.CallsignSource.
const (
	CallsignFromPeer     = "peer"
	CallsignFromRegistry = "registry"
	CallsignFromOperator = "operator"
)

type PeerView struct {
	// ID is the peer's DMR repeater or radio ID.
	ID uint32 `json:"id"`
	// CallsignSource says where the callsign came from: "peer" if the peer
	// announced it, "registry" if QSP looked it up, "operator" if an
	// administrator wrote it down. Empty when there is no callsign.
	//
	// **They are three different claims and the console shows three.** A
	// Homebrew peer states its callsign at login and QSP repeats it; an IPSC
	// repeater states nothing, so a registry match is QSP guessing from a
	// public database that can be stale, wrong, or describing the operator
	// rather than the repeater; and an operator's own label is neither
	// announced nor verified, but it is the person who owns the repeater
	// saying what it is. Presenting a guess in the same style as a statement
	// is the shape of fake data §7 forbids.
	//
	// It replaced a CallsignLookedUp bool, which could express two of the
	// three and quietly filed the third under "announced".
	CallsignSource string `json:"callsign_source,omitempty"`
	// Protocol is which listener this peer belongs to.
	//
	// **A blank column means two different things without it.** A Homebrew
	// peer announces a callsign, a location and its talkgroups; an IPSC
	// repeater announces none of them, because IP Site Connect does not carry
	// them. Merged into one list unlabelled, a repeater reads as a hotspot
	// that failed to configure itself, and an operator would go looking for a
	// fault that is not there. §7's rule against fake anything covers an empty
	// field that means "not applicable" and looks like "not set".
	Protocol string `json:"protocol"`
	// Callsign is what the peer announced. Empty until it is configured.
	Callsign string `json:"callsign"`
	// Address is where its datagrams arrive from.
	//
	// **Empty unless the caller is signed in.** It is not something the peer
	// announced; it is a member's home connection plus the fact that they are
	// on the air right now, and this endpoint is public. See handlePeers.
	Address string `json:"address"`
	// State is its position in the login sequence.
	State string `json:"state"`
	// Ready reports whether it may pass traffic.
	Ready bool `json:"ready"`
	// Received, Sent and Refused count frames each way for this peer.
	//
	// **Pointers, because not measured is not zero.** The Links page printed a
	// dash for an inbound link's counters when nothing counted them, and a plain
	// uint64 cannot tell "this link has carried nothing" from "nobody is
	// counting" — which is the sentence that page exists to stop saying wrongly.
	// A protocol that does not count leaves these nil and the page still prints
	// a dash.
	// TrafficIdle is how long since a frame was accepted from this peer, in
	// seconds. Nil when it has never carried one, and distinct from IdleFor,
	// which measures keepalives and never grows old on a live registration.
	TrafficIdle *float64 `json:"traffic_idle,omitempty"`
	Received    *uint64  `json:"received,omitempty"`
	Sent        *uint64  `json:"sent,omitempty"`
	Refused     *uint64  `json:"refused,omitempty"`
	// ConnectedFor is how long since it completed registration. Zero if it
	// never has.
	ConnectedFor string `json:"connected_for,omitempty"`
	// IdleFor is how long since anything was last heard from it.
	IdleFor string `json:"idle_for"`
	// ColorCode is the peer's announced colour code. Empty until configured.
	ColorCode string `json:"color_code,omitempty"`
	// Location is the place name a peer announced, free text and unverified.
	// Shown even when the coordinates did not parse, because "Denton, TX" is
	// useful to an operator whether or not a pin can be drawn.
	Location string `json:"location,omitempty"`
	// Latitude and Longitude are decimal degrees, present only when the peer
	// announced coordinates that parsed and are plausible.
	//
	// **Pointers, so absent and zero are distinguishable.** A station on the
	// equator would otherwise be indistinguishable from one that sent nothing,
	// and a map would either lose it or draw it in the Gulf of Guinea.
	Latitude  *float64 `json:"latitude,omitempty"`
	Longitude *float64 `json:"longitude,omitempty"`
	// Height is metres above ground, omitted when zero or unannounced.
	Height int `json:"height,omitempty"`
	// Attachments are the talkgroups this peer is receiving, static first.
	//
	// **"Why can I not hear that talkgroup" is the most common question on any
	// DMR network**, and until now the answer was a list QSP held and did not
	// display. Omitted entirely when subscription is off, because then every
	// peer receives everything and a list would imply a limit that does not
	// exist.
	Attachments []AttachmentView `json:"attachments,omitempty"`
	// Software is what the peer said it runs, verbatim and unverified.
	//
	// **It is how a linked network is told from a hotspot** (ADR-0052). Both
	// arrive by the same handshake on the same port, so without this the
	// listening end of a link cannot know that peer 3132912 is a whole network
	// with its own peers rather than one operator's radio — and its Links page
	// showed nothing while a link carried audio.
	Software string `json:"software,omitempty"`
	// LinkName is the name the far end's administrator gave this link, when it
	// announced one. Empty for anything that is not a QSP link.
	//
	// **The same link has one name at both ends** because of this. The far end
	// of a link that dialled in receives a registration rather than a
	// configuration, so it has no name of its own to give.
	LinkName string `json:"link_name,omitempty"`
	// Network is the name of the network on the other side of a link.
	Network string `json:"network,omitempty"`
	// PositionRefused explains coordinates that arrived and were not used.
	//
	// A peer that announced nothing and one that announced 0,0 both produce no
	// pin, and an operator can only act on the second if somebody says which
	// happened.
	PositionRefused string `json:"position_refused,omitempty"`
}

// The protocols a peer can arrive on, as PeerView.Protocol reports them.
const (
	// ProtocolHomebrew is a hotspot or repeater on the Homebrew/MMDVM
	// protocol, which is what most members run.
	ProtocolHomebrew = "homebrew"
	// ProtocolIPSC is a Motorola repeater on IP Site Connect.
	ProtocolIPSC = "ipsc"
)

// IPSCTraffic is what the Motorola listener can report.
//
// It is deliberately shorter than Traffic. The IPSC listener counts what it has
// had a reason to count, and inventing zeroes for figures it does not keep
// would be a panel reporting numbers nobody measured.
type IPSCTraffic struct {
	// VoiceFrames is voice frames received from registered repeaters, summed
	// across peers.
	//
	// **This is why the type exists.** Before it, a network whose only traffic
	// was Motorola repeaters showed "0 voice frames" and a note advising the
	// operator to check a hotspot that was not involved.
	VoiceFrames uint64 `json:"voice_frames"`
	// Ignored is datagrams from radio IDs not on the allow list.
	Ignored uint64 `json:"ignored"`
	// Unparsed is datagrams this build does not recognise. It is expected to
	// be non-zero: eight message types are known and IPSC has more.
	Unparsed uint64 `json:"unparsed"`
}

// P25Traffic is what the P25 listener can report.
//
// Like IPSCTraffic it is deliberately short: it reports what the listener
// keeps, and inventing a figure it does not measure would be a panel showing a
// number nobody counted.
type P25Traffic struct {
	// VoiceFrames is voice frames received from registered gateways, summed.
	//
	// **Not polls.** The listener counted both into one field until
	// 2026-09-12, so an idle reflector reported twelve received frames a
	// minute. Polls are below and separate.
	VoiceFrames uint64 `json:"voice_frames"`
	// Polls is registration polls received. A gateway sends one every five
	// seconds and QSP echoes it back verbatim; a steady count with no voice
	// frames is a healthy idle link rather than a fault.
	Polls uint64 `json:"polls"`
	// Refused is datagrams from callsigns not on the allow list, and voice
	// from an address that has not polled.
	Refused uint64 `json:"refused"`
	// RefusedLast names the most recent refused callsign, because a refusal
	// is worth naming rather than counting — the IPSC listener learned that
	// with 2,144 unnamed refusals on 2026-09-02.
	RefusedLast string `json:"refused_last,omitempty"`
	// Unparsed is datagrams this build does not recognise. Expected to be
	// non-zero in principle: three captures are not the whole protocol.
	// Measured at zero against a live P25Gateway on 2026-09-12.
	Unparsed uint64 `json:"unparsed"`
	// Gateways is one row per registered gateway.
	Gateways []P25GatewayView `json:"gateways,omitempty"`
	// GatewaysOff reports that the gateway listener is not running, so the
	// console does not say "no gateways have linked yet" about a listener
	// that is not there to be linked to.
	GatewaysOff bool `json:"gateways_off,omitempty"`
	// RepeaterFrames is voice frames heard from Motorola repeaters, which
	// VoiceFrames includes. Separate as well, so the two can be told apart.
	RepeaterFrames uint64 `json:"repeater_frames,omitempty"`
	// Repeaters is one row per Motorola P25 repeater with a tunnel open.
	Repeaters []P25RepeaterView `json:"repeaters,omitempty"`
	// HeldCalls is repeater transmissions, and HeldFrames gateway voice
	// frames, heard and not carried because another station was talking. One
	// call at a time crosses between gateways and repeaters; these are the
	// ones that lost.
	HeldCalls  uint64 `json:"held_calls,omitempty"`
	HeldFrames uint64 `json:"held_frames,omitempty"`
}

// P25RepeaterView is one Motorola P25 repeater, linked over V.24 through a
// router's serial tunnel, as the console sees it.
type P25RepeaterView struct {
	// Router is the address of the router carrying its serial line. Withheld
	// from a public view, like a gateway's address.
	Router string `json:"router,omitempty"`
	// Site is the site number the repeater gave for itself, and Type what it
	// said it is. Both are absent until it has introduced itself.
	Site int    `json:"site,omitempty"`
	Type string `json:"type,omitempty"`
	// Up reports an open link.
	Up bool `json:"up"`
	// UpForSeconds is how long it has been open.
	UpForSeconds int `json:"up_for_seconds,omitempty"`
	// Transmitting reports a transmission in progress.
	Transmitting bool `json:"transmitting,omitempty"`
	// Frames is voice frames heard and Calls transmissions finished.
	Frames uint64 `json:"frames"`
	Calls  uint64 `json:"calls"`
	// Relayed is voice frames carried onward, to gateways and to other
	// repeaters. Held is transmissions not carried because another station
	// was talking.
	Relayed uint64 `json:"relayed"`
	Held    uint64 `json:"held,omitempty"`
	// Sent is voice frames sent to this repeater to transmit, from gateways
	// and from other repeaters.
	Sent uint64 `json:"sent"`
	// RTRTDisabled reports that its calls are marked RT/RT disabled, which
	// other repeaters do not transmit.
	RTRTDisabled bool `json:"rtrt_disabled,omitempty"`
	// Talkgroup and SourceID are the last transmission that said who it was.
	// Zero until one has; zero is not a talkgroup.
	Talkgroup uint16 `json:"talkgroup,omitempty"`
	SourceID  uint32 `json:"source_id,omitempty"`
	// Heard reports that LastHeardAgoSeconds means something.
	Heard               bool `json:"heard,omitempty"`
	LastHeardAgoSeconds int  `json:"last_heard_ago_seconds,omitempty"`
}

// P25GatewayView is one registered gateway as the console sees it.
type P25GatewayView struct {
	// Callsign is what the gateway announced. Asserted, never verified —
	// there is no login on this protocol, so this is a claim.
	Callsign string `json:"callsign"`
	// Address is where its polls came from, which is where frames go back.
	Address string `json:"address"`
	// Talkgroup is the last talkgroup it sent traffic on, or zero. Read from
	// frame 0x65.
	Talkgroup uint16 `json:"talkgroup,omitempty"`
	// SourceID is the last radio heard through it, or zero. Read from frame
	// 0x66, confirmed against the operator's APX across four talkgroups.
	SourceID uint32 `json:"source_id,omitempty"`
	// Polls, Frames and Sent are this gateway's own counters.
	Polls  uint64 `json:"polls"`
	Frames uint64 `json:"frames"`
	Sent   uint64 `json:"sent"`
	// LastPollAgoSeconds is how long since its last poll. A gateway is
	// forgotten after five missed polls.
	LastPollAgoSeconds int `json:"last_poll_ago_seconds"`
}

// CallView is one transmission as the console sees it.
type CallView struct {
	// Source is the radio ID that keyed up. Unlike the peer ID this survives
	// relaying, so it is the identity an operator recognises.
	Source uint32 `json:"source"`
	// SourceName is the callsign, when QSP knows it.
	//
	// **Only from a hotspot's own registration.** A radio whose ID matches a
	// connected peer is that peer, and QSP can say so without anybody's
	// database. A radio behind a hotspot with a different ID is left as a
	// number: QSP knows which hotspot carried it and nothing about whose radio
	// it is, and labelling it with the hotspot owner's callsign would be worse
	// than the number.
	SourceName string `json:"source_name,omitempty"`
	// TargetName is the called party's callsign, for private calls only.
	TargetName string `json:"target_name,omitempty"`
	// Target is the talkgroup or radio being called.
	Target uint32 `json:"target"`
	// Group reports a group call rather than a private one.
	Group bool `json:"group"`
	// Timeslot is 1 or 2.
	//
	// **Absent for a P25 call, which has none.** P25 is one channel, not two
	// slots, and printing TS0 or TS1 for it would be a statement about a
	// thing that does not exist. A DMR timeslot is 1 or 2 and never zero, so
	// zero is free to mean "no timeslot" and is left out of the payload.
	Timeslot int `json:"timeslot,omitempty"`
	// Mode is "DMR" or "P25", **and is set only on a server running both**.
	// A network with one mode has nothing to tell apart, and a column saying
	// the same word on every row is noise.
	Mode string `json:"mode,omitempty"`
	// Via is where a P25 call came into QSP: a Motorola repeater by type and
	// site, or a gateway by the callsign it announced.
	Via string `json:"via,omitempty"`
	// NotCarried reports a P25 call that was heard and not relayed, because
	// another station was talking when it began.
	NotCarried bool `json:"not_carried,omitempty"`
	// Duration is how long the call ran, or has been running.
	Duration string `json:"duration"`
	// StartedAt is when the first frame arrived, in UTC.
	//
	// **The console counts a live call's time from it.** Duration is a
	// rendered string, fresh only when the page polls, so an On air timer
	// built on it stood still for ten seconds and then jumped. Absent when
	// the start is not known, so the page falls back to Duration rather than
	// counting from 1970.
	StartedAt time.Time `json:"started_at,omitzero"`
	// Ago is how long since it ended. Empty while in progress.
	Ago string `json:"ago,omitempty"`
	// EndedAt is when it ended, in UTC, and absent while in progress.
	//
	// It exists because two listeners' recent calls have to be merged into one
	// list that is genuinely most-recent-first, and Ago is a rendered string
	// that cannot be sorted. The console may also use it to keep relative
	// times fresh between polls.
	EndedAt time.Time `json:"ended_at,omitzero"`
	// Frames counts the frames received.
	Frames int `json:"frames"`
	// Voice reports whether any voice frame arrived. A text message is a few
	// one-frame data bursts, and without this the console cannot tell one from
	// a transmission that failed halfway.
	Voice bool `json:"voice"`
	// Lost reports that the call ended without a terminator, which usually
	// means a lossy link or a peer that vanished mid-transmission.
	Lost bool `json:"lost,omitempty"`
}

// Traffic is what the listener has seen since it started.
//
// These counters diagnosed a real problem that the console could not: a hotspot
// was connected and sending keepalives, but its voice frames were being dropped
// upstream and never arrived. The peer table looked healthy and Last heard
// looked empty, which is indistinguishable from nobody talking. The counters
// said 28 datagrams in six minutes with nothing refused, which is the keepalive
// rate exactly — and that settled it in one request.
//
// An operator should not have to read /healthz to learn that.
type Traffic struct {
	// DatagramsIn is every datagram received, including keepalives.
	DatagramsIn uint64 `json:"datagrams_in"`
	// DatagramsOut is every datagram sent.
	DatagramsOut uint64 `json:"datagrams_out"`
	// Dropped is datagrams refused, each for a logged reason.
	Dropped uint64 `json:"dropped"`
	// Answered is the subset QSP replied to, and Ignored the subset it did not.
	//
	// **Named "answered" rather than "refused" deliberately.** This payload
	// already carries a `refused` list of registration refusals, with addresses
	// and reasons, and two different meanings under one key in one object is
	// how a console reads the wrong thing.
	//
	// **A refusal QSP answered is the protocol working.** A keepalive from a
	// peer that has not registered is answered with MSTNAK so the peer logs in
	// again, which is what ADR-0011 intends — and counting it beside a stray
	// port scan produced a permanently non-zero number that looked like a fault
	// and was not.
	Answered uint64 `json:"answered"`
	Ignored  uint64 `json:"ignored"`
	// RecentDrops explains those counters without a restart.
	//
	// The reason for a drop is logged at debug, production runs at info, and
	// raising the level needs a restart — which resets the counter. An operator
	// could not see why a number was what it was without destroying the number.
	RecentDrops []peers.DropNote `json:"recent_drops,omitempty"`
	// IPSC carries the Motorola listener's figures, when that listener is
	// running. Nil when it is not.
	//
	// **A separate object rather than added into the counters above**, because
	// those are documented figures for one socket and summing two into them
	// would change what an existing number means without saying so. It is also
	// the honest shape: the two listeners do not count the same things, and a
	// single total would imply they do.
	IPSC *IPSCTraffic `json:"ipsc,omitempty"`
	// P25 carries the P25 listener's figures, when that listener is running.
	// Nil when it is not.
	//
	// **A separate object for the same reason IPSC is one**: the three
	// listeners do not count the same things and a single total would imply
	// they do. It also carries what no page has ever shown — a gateway's
	// talkgroup and the last radio heard through it, both computed on every
	// voice frame since 2026-09-11 and read by nothing until now.
	P25 *P25Traffic `json:"p25,omitempty"`
	// FramesAccepted is voice frames accepted from registered peers.
	FramesAccepted uint64 `json:"frames_accepted"`
	// FramesForwarded is frames relayed to another peer.
	FramesForwarded uint64 `json:"frames_forwarded"`
	// Collisions is frames a destination refused.
	//
	// **Contention is one of the reasons, not the only one** — this said
	// "frames refused because a destination was already carrying another
	// transmission", which described one of the several things it counts, and
	// an operator asking what 88 of them were on 2026-09-12 is how that was
	// noticed. The rest are the access lists, a peer not attached to the
	// talkgroup, deduplication, and a bridge naming an upstream on a server
	// with no links configured.
	//
	// A refusal that decided nothing is **not** counted: the loop rule
	// declines to send a frame back to the link it arrived on, which is a
	// rule about links rather than a verdict, and counting it made the number
	// rise at the frame rate on any server carrying a link. See
	// routing.Drop.NotAJudgement.
	//
	// The name is still wider than the word suggests. Splitting contention
	// out from the refusals is a separate decision and wants a number that is
	// actually wrong first.
	Collisions uint64 `json:"collisions"`
	// RecentCollisions explains Collisions: the latest runs of refused
	// frames, newest first, each a sentence and a time. A key-over says who
	// talked over whom.
	//
	// Signed-in only, as RecentDrops is. These name no addresses, but they
	// are an operator's diagnostics, and the console draws them only for one.
	RecentCollisions []peers.CollisionNote `json:"recent_collisions,omitempty"`
}

// PeerSource supplies the current peer list.
//
// The server depends on this narrow interface rather than on the peers package
// so that it can be tested without a UDP socket, and so that the console cannot
// reach any further into peer state than this.
type PeerSource interface {
	// PeerViews returns a point-in-time snapshot, safe to call from any
	// goroutine.
	PeerViews(now time.Time) []PeerView
	// CallViews returns in-progress and recently finished transmissions.
	CallViews(now time.Time) (active, recent []CallView)
	// Traffic returns the listener's counters.
	Traffic() Traffic
}

// peersResponse is the shape returned by /api/peers.
type peersResponse struct {
	// Enabled reports whether the DMR listener is running at all.
	//
	// It exists so the console can tell "nobody is connected" from "QSP is not
	// accepting connections", which look identical in an empty list and mean
	// very different things to an operator.
	Enabled bool `json:"enabled"`
	// Reason explains a disabled listener. Empty when enabled.
	Reason string `json:"reason,omitempty"`
	// Map is how the console should draw peer positions. It travels with the
	// peer list because that is the only response that needs it, and a second
	// endpoint for three fields would be three fields and an endpoint.
	Map MapSettings `json:"map"`
	// Refused reports logins QSP is currently turning away.
	//
	// **Nothing surfaced this before.** Forty failed logins from one address in
	// six minutes looked, from the console, like the dropped counter going up —
	// and the operator found out because the member messaged them.
	Refused []peers.LoginFailure `json:"refused,omitempty"`
	// Forwarding reports whether this instance relays traffic.
	//
	// It exists because the console cannot otherwise tell a master that is
	// observing from one that is repeating, and it told the operator the wrong
	// one: the banner was static markup that always said forwarding was off,
	// including on an instance that had been repeating for eleven hours.
	Forwarding bool `json:"forwarding"`
	// Peers is the current list, ordered by ID. Never null.
	Peers []PeerView `json:"peers"`
	// Active are transmissions in progress right now. Never null.
	Active []CallView `json:"active_calls"`
	// Recent are finished transmissions, most recent first. Never null.
	Recent []CallView `json:"recent_calls"`
	// Servers are the QSP servers with a position: this one, and those it
	// dialled that announced where they are. Never null. A server that
	// dialled this one is in Peers, with a LinkName, as it always was.
	Servers []ServerPin `json:"servers"`
	// Traffic is what the listener has seen since it started.
	Traffic Traffic `json:"traffic"`
	// GeneratedAt is when the snapshot was taken, in UTC.
	GeneratedAt time.Time `json:"generated_at"`
}

// ServerPin is a QSP server on the map.
//
// **Public, as the rest of this response is, and for the same reason**: it is
// a position somebody chose to announce. A server's operator enters it on the
// Network page and may enter a town's rather than a street's, or nothing.
type ServerPin struct {
	// Name is the server's display name, when it has one.
	Name string `json:"name,omitempty"`
	// Callsign is its operator's callsign, when given.
	Callsign string `json:"callsign,omitempty"`
	// Location is the place name it gives for itself, free text.
	Location string `json:"location,omitempty"`
	// Latitude and Longitude are decimal degrees.
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	// Self marks this server, as against one it is linked to.
	Self bool `json:"self,omitempty"`
}

// MapSettings is what the console needs to draw a map.
type MapSettings struct {
	// TileURL is a slippy-map template. Empty draws pins on no background,
	// which is the right answer on a network with no route out.
	TileURL string `json:"tile_url,omitempty"`
	// Attribution is rendered over the map whenever tiles are. It is a licence
	// condition of the data rather than a courtesy.
	Attribution string `json:"attribution,omitempty"`
	// MaxZoom bounds how far in the map will go.
	MaxZoom int `json:"max_zoom,omitempty"`
	// Self is this server on its own map, or nil when it has been given no
	// position. Carried here because it changes when the map's settings do,
	// on a save, and sent in the response's Servers rather than with these.
	Self *ServerPin `json:"-"`
}

// tagModes names the mode of every call when the server runs more than one,
// and of none when it runs one.
//
// It is called with the DMR calls already in body and the P25 calls about to
// be added. A server with only P25 has no DMR listener and so nothing in body
// to tell P25 apart from; a server with only DMR never reaches here.
func tagModes(body *peersResponse, dmr bool, p25Active, p25Recent []CallView) {
	mode := ""
	if dmr {
		mode = "P25"
		for i := range body.Active {
			body.Active[i].Mode = "DMR"
		}
		for i := range body.Recent {
			body.Recent[i].Mode = "DMR"
		}
	}
	for i := range p25Active {
		p25Active[i].Mode = mode
	}
	for i := range p25Recent {
		p25Recent[i].Mode = mode
	}
}

// handlePeers serves the current peer list.
//
// It is read-only. QSP exposes no endpoint that changes state until
// authorisation is designed; see SECURITY.md.
func (s *Server) handlePeers(w http.ResponseWriter, r *http.Request) {
	now := time.Now().UTC()
	body := peersResponse{
		Peers:       []PeerView{},
		Active:      []CallView{},
		Recent:      []CallView{},
		Servers:     s.serverPins(),
		GeneratedAt: now,
	}

	_, signedIn := s.session(r)

	// Before the early return. A refusal is exactly what an operator needs to
	// see when the peer list is empty — the case where somebody is trying to
	// connect and failing is the one where nothing else on the page says so.
	//
	// **An operator, so signed in.** Each of these is an address, the ID it
	// claimed and whether it is still trying: a member's home connection,
	// and that they are at it now. 0.1.264 took exactly that off the event
	// stream and left it here, on the one endpoint anybody can read (found
	// 2026-10-07). The whole list goes, for the reason RecentDrops gives
	// below.
	if r := s.loginReporter(); r != nil && signedIn {
		body.Refused = r.LoginFailures(now)
	}

	// **A server without DMR is not a server with nothing to show.** This
	// returned here when the DMR listener was off, before P25 was ever
	// looked at, so a network running only P25 had an Overview that said
	// "the DMR listener is not enabled" and nothing else.
	if s.opts.Peers == nil {
		body.Reason = s.opts.PeersDisabledReason
		if body.Reason == "" {
			body.Reason = "the DMR listener is not enabled"
		}
	} else {
		body.Enabled = true
		// **An address is not something a peer announced.** /api/peers is
		// deliberately unauthenticated: it describes stations that chose to
		// announce themselves on a network their operators joined, which is what
		// makes the callsign, the location and the talkgroups fair to publish. The
		// address is not that. It is an artefact of the connection, observed by
		// this server, and it is a member's home internet connection together with
		// the fact that they are online right now.
		//
		// A callsign already leads to a name through the licence database. What an
		// address adds is precise and actionable: where to aim traffic to put one
		// member off the air during a net. An operator diagnosing a peer is signed
		// in anyway.
		body.Forwarding = s.Forwarding()
		body.Map = s.MapSettings()
		body.Peers = append(body.Peers, s.opts.Peers.PeerViews(now)...)
		body.Traffic = s.opts.Peers.Traffic()
		active, recent := s.opts.Peers.CallViews(now)
		body.Active = append(body.Active, active...)
		body.Recent = append(body.Recent, recent...)

		// Motorola repeaters, when that listener is running. They are appended
		// rather than replacing anything, and Traffic is deliberately left as the
		// DMR listener's: it is a documented set of counters for one socket, and
		// summing two sockets into it would change what an existing number means
		// without saying so. The IPSC listener's counters are in /healthz.
		if s.opts.IPSCPeers != nil {
			// The Motorola listener's own figures, kept beside the DMR listener's
			// rather than folded into them.
			body.Traffic.IPSC = s.opts.IPSCPeers.Traffic().IPSC
			body.Peers = append(body.Peers, s.opts.IPSCPeers.PeerViews(now)...)
			a, r := s.opts.IPSCPeers.CallViews(now)
			body.Active = append(body.Active, a...)
			body.Recent = append(body.Recent, r...)
		}

		// The P25 gateways, on the same terms as IPSC: kept beside the DMR
		// listener's counters rather than folded into them.
	}

	if s.opts.P25Gateways != nil {
		body.Traffic.P25 = s.opts.P25Gateways.Traffic().P25
		// **Appended, and this is not the duplication the IPSC adapter was
		// told off for.** That adapter's calls were already in the DMR
		// tracker, so appending them drew each one twice. A P25 call is in no
		// other tracker: one event, one record, from one source (ADR-0059).
		a, r := s.opts.P25Gateways.CallViews(now)
		tagModes(&body, s.opts.Peers != nil, a, r)
		body.Active = append(body.Active, a...)
		body.Recent = append(body.Recent, r...)
	}

	if !signedIn {
		for i := range body.Peers {
			body.Peers[i].Address = ""
		}
		// **The drop reasons name addresses too**, and blanking the peer field
		// while leaving them readable three hundred lines away is not
		// redaction. "keepalive from repeater ID 3132910 at 192.168.1.155:42602,
		// which is not registered" carries exactly what the field above was
		// withheld to protect, and the console started drawing those reasons
		// on the page before anybody noticed.
		//
		// The whole field goes rather than the addresses within it. These are
		// operator diagnostics — why did this peer not connect — and an
		// operator diagnosing a peer is signed in. Editing an address out of
		// free prose would be a regular expression standing between a member's
		// home connection and a public page, which is not a thing to rely on.
		body.Traffic.RecentDrops = nil
		body.Traffic.RecentCollisions = nil
		// **And a P25 gateway's address.** The same disclosure as a peer's,
		// one field further down a different object; the callsign and the
		// counters stay, because a public view showing who is linked is the
		// point of it.
		if body.Traffic.P25 != nil {
			for i := range body.Traffic.P25.Gateways {
				body.Traffic.P25.Gateways[i].Address = ""
			}
			// And the router a repeater is reached through: an address on
			// the operator's own network.
			for i := range body.Traffic.P25.Repeaters {
				body.Traffic.P25.Repeaters[i].Router = ""
			}
		}
	}

	// One list, ordered as each was ordered alone: peers by ID, recent calls
	// most recent first. Appending one source after another would group by
	// protocol instead, and a "recent calls" list that is really two lists
	// end to end misleads about what happened when.
	sort.SliceStable(body.Peers, func(i, j int) bool {
		return body.Peers[i].ID < body.Peers[j].ID
	})
	sort.SliceStable(body.Recent, func(i, j int) bool {
		return body.Recent[i].EndedAt.After(body.Recent[j].EndedAt)
	})

	writeJSON(w, s.log, http.StatusOK, body)
}

// serverPins is this server and the servers it dialled, where each has said
// where it is.
//
// **A link's own name is not used**: it is what this server's operator called
// the link in their configuration, and this response is public. The far end's
// announced name is, then its callsign.
func (s *Server) serverPins() []ServerPin {
	pins := []ServerPin{}
	if self := s.MapSettings().Self; self != nil {
		pins = append(pins, *self)
	}
	if s.opts.Links == nil {
		return pins
	}
	for _, l := range s.opts.Links.LinkStatuses() {
		if l.Latitude == nil || l.Longitude == nil || !l.Open {
			continue
		}
		pins = append(pins, ServerPin{
			Name:      l.Network,
			Callsign:  l.Callsign,
			Location:  l.Location,
			Latitude:  *l.Latitude,
			Longitude: *l.Longitude,
		})
	}
	return pins
}
