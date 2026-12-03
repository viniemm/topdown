package ui

// The main screen, in the layout of omp's model picker:
//
//	sidebar  Apps · Recent · Projects · one entry per agent with conversations
//	body     scope title, search line, list, detail panel
//	footer   key hints for whatever has focus

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/viniemm/topdown/internal/agent"
	"github.com/viniemm/topdown/internal/catalog"
	"github.com/viniemm/topdown/internal/config"
	"github.com/viniemm/topdown/internal/folders"
	"github.com/viniemm/topdown/internal/fuzzy"
	"github.com/viniemm/topdown/internal/hypr"
	"github.com/viniemm/topdown/internal/mux"
	"github.com/viniemm/topdown/internal/omarchy"
	"github.com/viniemm/topdown/internal/theme"
	"github.com/viniemm/topdown/internal/update"
	"github.com/viniemm/topdown/internal/util"
)

const (
	page        = 40
	searchLimit = 300
	// projectScan is how many conversations the Projects views group by folder.
	projectScan = 2000
)

type rowKind int

const (
	rowApp rowKind = iota
	rowAdd
	rowSession
	rowMore
	rowEmpty
	rowNew     // a new conversation on an agent's page, in dir
	rowProject // a folder with conversations: dir, count, s is its latest
	rowNewIn   // a new conversation in a project's folder (dir): Enter picks the agent
	rowUpgrade // a newer release is out: Enter has the default agent install it
)

type row struct {
	kind rowKind
	app  int // index into Hub.apps
	s    agent.Session
	text string
	// rowNew: where it starts, whether that folder has to be made, and what
	// topdown knows about it
	dir    string
	create bool
	folder folders.Folder
	// rowProject: how many conversations, and which agents had them
	count  int
	agents []string
}

// Result is what the hub picked, for Options.Act to carry out while the hub
// stays open.
type Result struct {
	Action  string // "quit", "launch", "resume", "focus", "attach"
	App     config.App
	Session agent.Session
	Extra   []string
	Cwd     string    // launch: the folder to start in
	Quit    bool      // close the hub once it's carried out
	Address string    // focus: the window
	Pane    *mux.Pane // focus/attach: the herdr pane to select first
}

type addItem struct {
	label string
	app   *config.App
}

type modal struct {
	kind     string // "message", "confirm", "input", "add", "folders", "sheet", "agents"
	lines    []string
	onYes    func() error
	title    string
	input    textinput.Model
	onSubmit func(string) error
	items    []addItem
	cursor   int
	// launch sheet
	row     row
	agentID string
	options []agent.Option
	values  []int
	// folder picker: the choices for what's typed, and the launch to make;
	// agent picker: one rowNew per agent, all in the same folder
	choices []row
	app     int
	extra   []string
}

type Options struct {
	ChooseDefault bool
	Version       string
	// Act launches or switches to what was picked, in a window of its own.
	Act func(Result) error
}

type scopeAt struct {
	scope  string
	cursor int
}

// refreshDoneMsg: a background usage refresh finished.
type refreshDoneMsg struct{ id string }

// latestMsg: the background update check found the latest release.
type latestMsg struct{ version string }

// launchedMsg comes a little after a launch, once the agent is likely up, to
// mark its conversation open.
type launchedMsg struct{}

// notesMsg: the release notes of the versions between this one and latest.
type notesMsg struct {
	latest string
	rels   []update.Release
}

const launchSettle = 2 * time.Second

type Hub struct {
	opts          Options
	width, height int
	apps          []config.App
	scope         string
	prevScope     *scopeAt // where an agent's or a project's page was opened from
	focusScope    bool
	rows          []row
	cursor        int
	scroll        int
	limit         int
	more          bool
	live          map[string]int
	search        textinput.Model
	modal         *modal
	bodyRows      int
	frame         frame
	anim          animState
	refreshing    map[string]bool // agent ids whose usage is being refreshed
	// an agent's page: the folders its New rows can start in (zoxide first)
	cands      []folders.Folder
	candsAgent string
	// latest is the newest release known (cached; refreshed daily in the background)
	latest      string
	checkLatest bool
	// notes are the release notes up to notesFor, fetched once a newer release is known
	notes    []update.Release
	notesFor string
	Result   Result
}

func New(opts Options) *Hub {
	h := &Hub{opts: opts, scope: "apps", limit: page, live: map[string]int{}, width: 100, height: 30,
		frame: frame{title: "topdown", minW: 16, maxW: 26}, refreshing: map[string]bool{}}
	h.anim.init(time.Now())
	h.search = textinput.New()
	h.search.Prompt = ""
	h.search.Focus()
	h.apps = config.LoadApps()
	var ids []string
	for _, a := range h.apps {
		if a.Agent != "" {
			ids = append(ids, a.Agent)
		}
	}
	theme.AssignAgents(ids)
	if config.CheckUpdates() {
		h.latest, h.checkLatest = update.Latest()
	}
	h.reload(false)
	return h
}

// upgradable: a newer release than this build is out.
func (h *Hub) upgradable() bool {
	return !h.opts.ChooseDefault && update.Newer(h.latest, h.opts.Version)
}

// fetchNotes gets the release notes the upgrade prompt summarises, in the background.
func (h *Hub) fetchNotes() tea.Cmd {
	if !h.upgradable() || h.notesFor == h.latest {
		return nil
	}
	current, latest := h.opts.Version, h.latest
	return func() tea.Msg {
		rels, _ := update.Releases(current, latest)
		return notesMsg{latest, rels}
	}
}

func (h *Hub) Init() tea.Cmd {
	if !h.checkLatest || h.opts.Version == "dev" {
		return tea.Batch(h.schedule(), h.fetchNotes())
	}
	return tea.Batch(h.schedule(), h.fetchNotes(), func() tea.Msg { return latestMsg{update.Check()} })
}

// ---------- data ----------

func (h *Hub) entries() []entry {
	es := []entry{{id: "apps", kind: "apps", label: "Apps", annotation: fmt.Sprint(len(h.apps))}, {id: "recent", kind: "recent", label: "Recent"},
		{id: "projects", kind: "projects", label: "Projects"}}
	agents := config.SessionAgents(h.apps)
	if len(agents) > 0 {
		es = append(es, entry{id: "sep", kind: "separator"})
	}
	for _, id := range agents {
		ann := ""
		app, _ := config.AppFor(h.apps, id)
		if t, ok := omarchy.Tightest(omarchy.ReadUsage(omarchy.UsageID(app.Usage, id))); ok {
			ann = fmt.Sprintf("%.0f%%", t*100)
		}
		es = append(es, entry{id: "agent:" + id, kind: "agent", label: id, annotation: ann})
	}
	return es
}

func sameRow(a, b row) bool {
	if a.kind != b.kind {
		return false
	}
	switch a.kind {
	case rowSession:
		return a.s.Agent == b.s.Agent && a.s.ID == b.s.ID
	case rowApp:
		return a.app == b.app
	case rowNew, rowNewIn, rowProject:
		return a.dir == b.dir
	}
	return true
}

func (h *Hub) reload(keepCursor bool) {
	query := strings.TrimSpace(h.search.Value())
	var prev *row
	if h.cursor < len(h.rows) {
		p := h.rows[h.cursor]
		prev = &p
	}
	h.rows = nil
	h.live = agent.Live(config.SessionAgents(h.apps)...) // for ● markers
	if h.scope == "apps" {
		idx := make([]int, len(h.apps))
		for i := range idx {
			idx[i] = i
		}
		if query != "" {
			idx = fuzzy.Rank(idx, query, func(i int) string { return h.apps[i].Label + " " + h.apps[i].Agent + h.apps[i].Command })
		}
		for _, i := range idx {
			h.rows = append(h.rows, row{kind: rowApp, app: i})
		}
		if query == "" {
			h.rows = append(h.rows, row{kind: rowAdd})
			if h.upgradable() {
				h.rows = append(h.rows, row{kind: rowUpgrade})
			}
		}
	} else if h.scope == "projects" {
		projects := groupProjects(catalog.Recent(config.SessionAgents(h.apps), projectScan).Sessions)
		if query != "" {
			projects = fuzzy.Rank(projects, query, func(r row) string { return util.Project(r.dir) + " " + r.dir })
		}
		h.rows = projects
		if len(h.rows) == 0 {
			text := "no projects yet"
			if query != "" {
				text = "no projects match"
			}
			h.rows = append(h.rows, row{kind: rowEmpty, text: text})
		}
	} else {
		agents := config.SessionAgents(h.apps)
		if strings.HasPrefix(h.scope, "agent:") {
			agents = []string{strings.TrimPrefix(h.scope, "agent:")}
		}
		limit := h.limit
		if query != "" {
			limit = max(limit, searchLimit)
		}
		if i := h.appIndex(agents[0]); strings.HasPrefix(h.scope, "agent:") && query == "" && i >= 0 {
			h.rows = append(h.rows, row{kind: rowNew, app: i, dir: config.Workdir()})
		}
		pg := catalog.Recent(agents, limit)
		if dir, ok := strings.CutPrefix(h.scope, "project:"); ok {
			all := catalog.Recent(agents, projectScan).Sessions
			pg = inProject(all, dir, limit)
			if query == "" {
				h.rows = append(h.rows, row{kind: rowNewIn, dir: dir, agents: projectAgents(all, dir)})
			}
		}
		sessions := pg.Sessions
		if query != "" {
			sessions = fuzzy.Rank(sessions, query, func(s agent.Session) string {
				return s.Agent + " " + util.Project(s.Cwd) + " " + s.Title
			})
		}
		h.more = query == "" && pg.More
		for _, s := range sessions {
			h.rows = append(h.rows, row{kind: rowSession, s: s})
		}
		if h.more {
			h.rows = append(h.rows, row{kind: rowMore})
		}
		if k := len(h.rows); k == 0 || h.rows[k-1].kind == rowNew || h.rows[k-1].kind == rowNewIn {
			text := "no conversations yet"
			if query != "" {
				text = "no conversations match"
			}
			h.rows = append(h.rows, row{kind: rowEmpty, text: text})
		}
	}
	if keepCursor && prev != nil {
		for i, r := range h.rows {
			if sameRow(r, *prev) {
				h.cursor = i
			}
		}
	}
	h.cursor = max(0, min(h.cursor, len(h.rows)-1))
}

// folderChoices are the folder picker's rows: the workdir and the most-used
// folders, or, for what's typed, the folders that match (zoxide's, the agent's
// projects, or a typed path), then a new folder when it isn't one yet.
func (h *Hub) folderChoices(i int, query string) []row {
	agentID := h.apps[i].Agent
	work := config.Workdir()
	if h.candsAgent != agentID {
		convs := map[string]int{}
		for _, s := range catalog.Recent([]string{agentID}, 300).Sessions {
			convs[s.Cwd]++
		}
		h.cands, h.candsAgent = folders.Candidates(convs), agentID
	}
	var out []row
	seen := map[string]bool{}
	add := func(f folders.Folder) {
		if !seen[f.Path] && len(out) < folderChoicesMax {
			seen[f.Path] = true
			out = append(out, row{kind: rowNew, app: i, dir: f.Path, folder: f})
		}
	}
	if query == "" {
		add(h.knownFolder(work))
		for _, f := range h.cands {
			add(f)
		}
		return out
	}
	// A typed path that's already a folder comes first, then what it completes to.
	p := folders.Expand(query, work)
	if folders.IsPath(query) && util.IsDir(p) {
		add(h.knownFolder(p))
	}
	for _, f := range folders.Match(h.cands, query, work) {
		add(f)
	}
	if !util.IsDir(p) && validName(query) {
		out = append(out, row{kind: rowNew, app: i, dir: p, create: true})
	}
	return out
}

// folderChoicesMax is how many folders the picker offers.
const folderChoicesMax = 8

// knownFolder is p with what topdown knows about it (zoxide's score, conversations).
func (h *Hub) knownFolder(p string) folders.Folder {
	for _, c := range h.cands {
		if c.Path == p {
			return c
		}
	}
	return folders.Folder{Path: p}
}

// openFolders is the folder picker for a new conversation of app i.
func (h *Hub) openFolders(i int, extra []string) {
	m := &modal{kind: "folders", app: i, extra: extra,
		input: newInput("", "")}
	m.input.Placeholder = "search folders (zoxide), a path, or a new name"
	m.choices = h.folderChoices(i, "")
	h.modal = m
}

// startNew starts a new conversation in a folder row, making the folder first if needed.
func (h *Hub) startNew(r row, extra []string) tea.Cmd {
	if r.create {
		if err := os.MkdirAll(r.dir, 0o755); err != nil {
			h.message(theme.Fg(theme.Error, err.Error()))
			return nil
		}
	}
	folders.Added(r.dir)
	return h.done(Result{Action: "launch", App: h.apps[r.app], Extra: extra, Cwd: r.dir})
}

// validName: what's typed could be a folder to make (not a search with
// characters no one puts in a folder name).
func validName(q string) bool {
	return strings.TrimSpace(q) == q && !strings.ContainsAny(q, "*?\"|<>:\x00")
}

// appIndex is the app that runs agentID (-1: none in the list).
func (h *Hub) appIndex(agentID string) int {
	for i, a := range h.apps {
		if a.Agent == agentID {
			return i
		}
	}
	return -1
}

// groupProjects is one row per folder that has conversations, most recently active first.
func groupProjects(sessions []agent.Session) []row {
	var out []row
	at := map[string]int{}
	for _, s := range sessions { // newest first, so a folder's first is its latest
		if s.Cwd == "" {
			continue
		}
		i, ok := at[s.Cwd]
		if !ok {
			i, at[s.Cwd] = len(out), len(out)
			out = append(out, row{kind: rowProject, dir: s.Cwd, s: s})
		}
		r := &out[i]
		r.count++
		if !slices.Contains(r.agents, s.Agent) {
			r.agents = append(r.agents, s.Agent)
		}
	}
	return out
}

// projectAgents are the agents that had conversations in dir, most recent first.
func projectAgents(sessions []agent.Session, dir string) []string {
	var out []string
	for _, s := range sessions {
		if s.Cwd == dir && !slices.Contains(out, s.Agent) {
			out = append(out, s.Agent)
		}
	}
	return out
}

// openAgents is the agent picker for a new conversation in a project's folder:
// the agents already used there (latest first), then the default, then the rest.
func (h *Hub) openAgents(r row, extra []string) {
	if !util.IsDir(r.dir) {
		h.message(util.ShortPath(r.dir) + " isn't there any more.")
		return
	}
	order := append(append([]string{}, r.agents...), config.Default())
	for _, a := range h.apps {
		order = append(order, a.Agent)
	}
	var choices []row
	seen := map[int]bool{}
	for _, id := range order {
		if i := h.appIndex(id); id != "" && i >= 0 && !seen[i] {
			seen[i] = true
			choices = append(choices, row{kind: rowNew, app: i, dir: r.dir})
		}
	}
	if len(choices) == 0 {
		h.message("No agents in the list yet: ^A adds one.")
		return
	}
	h.modal = &modal{kind: "agents", choices: choices, extra: extra, title: util.ShortPath(r.dir)}
}

// inProject is a page of the conversations held in dir.
func inProject(sessions []agent.Session, dir string, limit int) catalog.Page {
	var in []agent.Session
	for _, s := range sessions {
		if s.Cwd == dir {
			in = append(in, s)
		}
	}
	if len(in) > limit {
		return catalog.Page{Sessions: in[:limit], More: true}
	}
	return catalog.Page{Sessions: in}
}

// openProject shows the conversations held in one folder.
func (h *Hub) openProject(dir string) {
	h.prevScope = &scopeAt{h.scope, h.cursor}
	h.setScope("project:"+dir, 0)
}

// sidebarScope is the sidebar entry the current scope sits under (a project's page: Projects).
func (h *Hub) sidebarScope() string {
	if strings.HasPrefix(h.scope, "project:") {
		return "projects"
	}
	return h.scope
}

// openPage shows an agent's page: New conversation on top, its conversations below.
func (h *Hub) openPage(app int) {
	h.prevScope = &scopeAt{h.scope, h.cursor}
	h.setScope("agent:"+h.apps[app].Agent, 0)
}

// goBack leaves an agent's or a project's page for where it was opened from (false: not on one).
func (h *Hub) goBack() bool {
	if !(strings.HasPrefix(h.scope, "agent:") || strings.HasPrefix(h.scope, "project:")) || h.prevScope == nil {
		return false
	}
	p := *h.prevScope
	h.prevScope = nil
	h.setScope(p.scope, p.cursor)
	return true
}

func (h *Hub) setScope(scope string, cursor int) {
	h.scope, h.limit, h.cursor, h.scroll = scope, page, cursor, 0
	h.search.SetValue("")
	h.reload(false)
}

func (h *Hub) current() (row, bool) {
	if h.cursor < len(h.rows) {
		return h.rows[h.cursor], true
	}
	return row{}, false
}

func (h *Hub) rowAgent(r row) string {
	switch r.kind {
	case rowApp, rowNew:
		return h.apps[r.app].Agent
	case rowSession:
		return r.s.Agent
	}
	return ""
}

// ---------- input ----------

func (h *Hub) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		h.width, h.height = msg.Width, msg.Height
		return h, h.touch()
	case tickMsg:
		return h, h.onTick(msg)
	case refreshDoneMsg:
		delete(h.refreshing, msg.id)
		return h, h.touch()
	case latestMsg:
		h.latest = msg.version
		if h.modal == nil {
			h.reload(true) // the upgrade row comes or goes
		}
		return h, h.fetchNotes()
	case notesMsg:
		if len(msg.rels) > 0 {
			h.notes, h.notesFor = msg.rels, msg.latest
		}
		return h, nil
	case launchedMsg, tea.FocusMsg:
		if h.modal == nil {
			h.reload(true)
		}
		return h, nil
	case tea.KeyPressMsg:
		scope, cursor := h.scope, h.cursor
		var cmd tea.Cmd
		switch {
		case h.modal != nil:
			cmd = h.modalKey(msg)
		case h.focusScope:
			cmd = h.scopeKey(msg.String())
		default:
			cmd = h.bodyKey(msg)
		}
		if h.scope != scope || h.cursor != cursor {
			h.anim.selAt = time.Now() // the selection bar fades in at its new row
		}
		return h, tea.Batch(cmd, h.touch())
	case tea.PasteMsg:
		if m := h.modal; m != nil && (m.kind == "input" || m.kind == "folders") {
			return h, h.modalEdit(msg)
		}
		return h, h.edit(msg)
	}
	return h, nil
}

// modalEdit passes a key or paste to the modal's input; the folder picker
// refilters when what's typed changed.
func (h *Hub) modalEdit(msg tea.Msg) tea.Cmd {
	m := h.modal
	before := m.input.Value()
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	if m.kind == "folders" && m.input.Value() != before {
		h.refilter()
	}
	return cmd
}

// refilter recomputes the folder picker's choices for what's typed.
func (h *Hub) refilter() {
	m := h.modal
	m.choices, m.cursor = h.folderChoices(m.app, strings.TrimSpace(m.input.Value())), 0
}

// done carries out what was picked. Quitting closes the hub; a launch or a
// switch happens in another window while the hub stays open as a launcher,
// unless it was only open to choose the default agent.
func (h *Hub) done(r Result) tea.Cmd {
	h.Result = r
	if r.Action == "quit" || h.opts.Act == nil {
		return tea.Quit
	}
	if err := h.opts.Act(r); err != nil {
		h.message(theme.Fg(theme.Error, err.Error()))
		return nil
	}
	if h.opts.ChooseDefault || r.Quit {
		return tea.Quit
	}
	if r.Action == "focus" {
		return nil
	}
	return tea.Tick(launchSettle, func(time.Time) tea.Msg { return launchedMsg{} })
}

func (h *Hub) scopeKey(key string) tea.Cmd {
	var es []entry
	for _, e := range h.entries() {
		if e.kind != "separator" {
			es = append(es, e)
		}
	}
	i := 0
	for j, e := range es {
		if e.id == h.sidebarScope() {
			i = j
		}
	}
	switch key {
	case "up":
		if i > 0 {
			h.setScope(es[i-1].id, 0)
		}
	case "down":
		if i < len(es)-1 {
			h.setScope(es[i+1].id, 0)
		}
	case "enter", "right", "tab":
		h.focusScope = false
	case "esc", "ctrl+c":
		return h.done(Result{Action: "quit"})
	}
	return nil
}

// edit passes a key or paste to the search box and refilters when it changed.
func (h *Hub) edit(msg tea.Msg) tea.Cmd {
	before := h.search.Value()
	var cmd tea.Cmd
	h.search, cmd = h.search.Update(msg)
	if h.search.Value() != before {
		h.cursor, h.scroll = 0, 0
		h.reload(false)
	}
	return cmd
}

func (h *Hub) bodyKey(msg tea.KeyPressMsg) tea.Cmd {
	query := h.search.Value()
	r, _ := h.current()
	switch msg.String() {
	case "up":
		h.move(-1)
		return nil
	case "down":
		h.move(1)
		return nil
	case "pgup":
		h.move(-h.bodyRows)
		return nil
	case "pgdown":
		h.move(h.bodyRows)
		return nil
	case "tab":
		if h.scope == "apps" {
			h.setScope("recent", 0)
		} else {
			h.setScope("apps", 0)
		}
		return nil
	case "right":
		// → is Enter everywhere in the list (← goes back), except while it
		// can still move the cursor through what's typed in the search.
		if h.search.Position() < len([]rune(query)) {
			break
		}
		return h.activate(nil)
	case "left":
		if h.goBack() { // out of an agent's view, search and all
			return nil
		}
		if query != "" {
			break
		}
		h.focusScope = true
		return nil
	case "esc":
		if query != "" {
			h.search.SetValue("")
			h.reload(false)
			return nil
		}
		if h.goBack() {
			return nil
		}
		return h.done(Result{Action: "quit"})
	case "ctrl+c":
		return h.done(Result{Action: "quit"})
	case "enter":
		return h.activate(nil)
	case "ctrl+o":
		h.openSheet()
		return nil
	case "ctrl+d":
		h.makeDefault()
		return nil
	case "ctrl+r":
		// Refreshing can take seconds: run it in the background with a spinner.
		if id := h.rowAgent(r); id != "" && !h.refreshing[id] {
			usage := ""
			if r.kind == rowApp {
				usage = h.apps[r.app].Usage
			}
			h.refreshing[id] = true
			uid := omarchy.UsageID(usage, id)
			return func() tea.Msg {
				omarchy.RefreshUsage(uid)
				return refreshDoneMsg{id: id}
			}
		}
		return nil
	case "ctrl+a":
		h.openAdd()
		return nil
	case "ctrl+e", "f2":
		h.rename()
		return nil
	case "ctrl+x":
		h.delete()
		return nil
	case "delete":
		if query == "" {
			h.delete()
			return nil
		}
	}
	return h.edit(msg) // anything else edits the search
}

func (h *Hub) move(delta int) {
	h.cursor = max(0, min(len(h.rows)-1, h.cursor+delta))
	// Near the end of what's loaded: fetch the next page, keeping the cursor.
	if h.more && h.cursor >= len(h.rows)-4 {
		h.limit += page
		h.reload(true)
	}
}

// ---------- actions ----------

func (h *Hub) activate(extra []string) tea.Cmd {
	r, ok := h.current()
	if !ok {
		return nil
	}
	switch r.kind {
	case rowAdd:
		h.openAdd()
	case rowUpgrade:
		return h.upgrade()
	case rowMore:
		h.move(1)
	case rowApp:
		app := h.apps[r.app]
		if h.opts.ChooseDefault {
			if !h.makeDefault() {
				return nil
			}
		} else if app.Agent != "" && extra == nil {
			// An agent: its page, to pick a folder or a conversation.
			// (The launch sheet still starts it right away.)
			h.openPage(r.app)
			return nil
		}
		return h.done(Result{Action: "launch", App: app, Extra: extra})
	case rowNew:
		h.openFolders(r.app, extra)
	case rowProject:
		h.openProject(r.dir)
	case rowNewIn:
		h.openAgents(r, extra)
	case rowSession:
		if pid, open := h.live[r.s.ID]; open {
			// Already open: switch to it instead of running it twice.
			if p, ok := mux.Find(pid); ok {
				// Inside herdr: select its pane, then show a client that's
				// already attached, or attach one.
				for _, c := range p.Clients() {
					if addr := hypr.WindowForPID(c); addr != "" {
						return h.done(Result{Action: "focus", Address: addr, Pane: &p})
					}
				}
				return h.done(Result{Action: "attach", Pane: &p})
			}
			if addr := hypr.WindowForPID(pid); addr != "" {
				return h.done(Result{Action: "focus", Address: addr})
			}
			h.message("That conversation is open in a terminal topdown can't switch to.")
			return nil
		}
		return h.done(Result{Action: "resume", Session: r.s, Extra: extra})
	}
	return nil
}

// upgrade starts the default agent in a new window on a first message that
// says how to install the latest release here and what's new in it, then
// closes the hub so the install doesn't replace topdown under it.
func (h *Hub) upgrade() tea.Cmd {
	id := config.Default()
	ad := agent.Get(id)
	if ad == nil || ad.Prompt == nil { // none, or one that can't start on a first message
		h.message("Agent unavailable.", "Upgrade from "+update.LatestPage)
		return nil
	}
	app, ok := config.AppFor(h.apps, id)
	if !ok {
		app = config.App{ID: id, Label: ad.Label, Agent: id}
	}
	var rels []update.Release
	if h.notesFor == h.latest {
		rels = h.notes
	}
	prompt := update.Prompt(h.opts.Version, h.latest, update.Detect(), rels)
	// Somewhere of its own, so a downloaded package doesn't land in a project.
	dir := filepath.Join(util.CacheDir(), "upgrade")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		h.message(theme.Fg(theme.Error, err.Error()))
		return nil
	}
	return h.done(Result{Action: "launch", App: app, Extra: ad.Prompt(prompt), Cwd: dir, Quit: true})
}

func (h *Hub) message(lines ...string) { h.modal = &modal{kind: "message", lines: lines} }

// makeDefault makes the current app the default agent (false: it isn't an agent).
func (h *Hub) makeDefault() bool {
	r, _ := h.current()
	if r.kind != rowApp {
		return false
	}
	if h.apps[r.app].Agent == "" {
		h.message("Only agents can be the default agent.")
		return false
	}
	config.SetDefault(h.apps[r.app].Agent)
	return true
}

func newInput(prompt, value string) textinput.Model {
	in := textinput.New()
	in.Prompt = prompt
	in.SetValue(value)
	in.Focus()
	return in
}

func (h *Hub) uniqueID(id string) string {
	out := id
	for n := 2; ; n++ {
		taken := false
		for _, a := range h.apps {
			if a.ID == out {
				taken = true
			}
		}
		if !taken {
			return out
		}
		out = fmt.Sprintf("%s-%d", id, n)
	}
}

func (h *Hub) openAdd() {
	listed := map[string]bool{}
	for _, a := range h.apps {
		listed[a.Agent] = true
	}
	var items []addItem
	for _, a := range agent.All {
		if !listed[a.ID] && a.Installed() {
			app := config.App{ID: a.ID, Label: a.Label, Agent: a.ID}
			items = append(items, addItem{label: a.Label + "  " + dim(a.ID), app: &app})
		}
	}
	items = append(items, addItem{label: theme.Fg(theme.Accent, "Custom command…")})
	h.modal = &modal{kind: "add", items: items}
}

var nonID = regexp.MustCompile(`[^\w.-]`)

func (h *Hub) addCustom() {
	h.modal = &modal{kind: "input", title: "Command to run in a terminal (e.g. lazygit, aider --model sonnet)",
		input: newInput("command › ", ""),
		onSubmit: func(command string) error {
			c := strings.TrimSpace(command)
			if c == "" {
				return nil
			}
			id := nonID.ReplaceAllString(strings.Fields(c)[0], "")
			if id == "" {
				id = "app"
			}
			h.apps = append(h.apps, config.App{ID: h.uniqueID(id), Label: id, Command: c})
			h.reload(false)
			return config.SaveApps(h.apps)
		}}
}

func (h *Hub) rename() {
	r, _ := h.current()
	switch r.kind {
	case rowApp:
		i := r.app
		h.modal = &modal{kind: "input", title: "Rename " + h.apps[i].Label, input: newInput("name › ", h.apps[i].Label),
			onSubmit: func(v string) error {
				if v = strings.TrimSpace(v); v == "" {
					return nil
				}
				h.apps[i].Label = v
				h.reload(true)
				return config.SaveApps(h.apps)
			}}
	case rowSession:
		store := agent.Get(r.s.Agent).Sessions
		rn, ok := store.(agent.Renamer)
		if !ok {
			h.message(fmt.Sprintf("Renaming %s conversations isn't supported yet.", r.s.Agent))
			return
		}
		if _, open := h.live[r.s.ID]; open {
			h.message(fmt.Sprintf("%q is open right now; rename it there (/rename).", util.Oneline(r.s.Title, 60)))
			return
		}
		s := r.s
		h.modal = &modal{kind: "input", title: "Rename conversation", input: newInput("name › ", s.Title),
			onSubmit: func(v string) error {
				title := strings.Join(strings.Fields(v), " ")
				if title == "" || title == s.Title {
					return nil
				}
				if err := rn.Rename(s, title); err != nil {
					return err
				}
				h.reload(true)
				return nil
			}}
	}
}

func (h *Hub) delete() {
	r, _ := h.current()
	switch r.kind {
	case rowApp:
		i := r.app
		h.modal = &modal{kind: "confirm",
			lines: []string{"Remove " + theme.Bold(h.apps[i].Label) + " from the list?", dim("It stays installed.")},
			onYes: func() error {
				h.apps = append(h.apps[:i], h.apps[i+1:]...)
				h.reload(false)
				return config.SaveApps(h.apps)
			}}
	case rowSession:
		del, ok := agent.Get(r.s.Agent).Sessions.(agent.Deleter)
		if !ok {
			h.message(fmt.Sprintf("%s has no delete command, so its conversations can't be deleted here.", r.s.Agent))
			return
		}
		if _, open := h.live[r.s.ID]; open {
			h.message(fmt.Sprintf("%q is open right now.", util.Oneline(r.s.Title, 60)),
				"Close it first: a running agent writes it straight back.")
			return
		}
		s := r.s
		lines := []string{fmt.Sprintf("Delete %s (%s)?", theme.Bold(fmt.Sprintf("%q", util.Oneline(s.Title, 60))), s.Agent)}
		if util.Now()-s.When < 120 {
			lines = append(lines, theme.Fg(theme.Warning, "It changed "+util.Ago(s.When)+". If it's still open somewhere, the agent will write it back."))
		}
		where := "This uses the agent's own delete command."
		if s.Path != "" {
			where = "It goes to the Trash."
		}
		lines = append(lines, dim(where))
		h.modal = &modal{kind: "confirm", lines: lines, onYes: func() error {
			if err := del.Delete(s); err != nil {
				return err
			}
			h.reload(false)
			return nil
		}}
	}
}

func (h *Hub) openSheet() {
	r, ok := h.current()
	id := h.rowAgent(r)
	a := agent.Get(id)
	if !ok || a == nil {
		h.message("No launch options for this row.")
		return
	}
	var opts []agent.Option
	for _, o := range a.Options {
		if !o.ResumeOnly || r.kind == rowSession {
			opts = append(opts, o)
		}
	}
	if len(opts) == 0 {
		h.message(fmt.Sprintf("No launch options for %s yet.", id))
		return
	}
	h.modal = &modal{kind: "sheet", row: r, agentID: id, options: opts, values: make([]int, len(opts))}
}

func sheetArgs(m *modal) []string {
	var extra []string
	for i, o := range m.options {
		if m.values[i] != 0 {
			extra = append(extra, o.Args(o.Choices[m.values[i]])...)
		}
	}
	return extra
}

func (h *Hub) modalKey(msg tea.KeyPressMsg) tea.Cmd {
	m := h.modal
	key := msg.String()
	closeModal := func() { h.modal = nil }
	fail := func(err error) {
		if err != nil {
			h.message(theme.Fg(theme.Error, err.Error()))
		}
	}
	switch m.kind {
	case "message":
		closeModal()
	case "confirm":
		switch key {
		case "y", "enter":
			closeModal()
			fail(m.onYes())
		case "n", "esc", "ctrl+c":
			closeModal()
		}
	case "input":
		switch key {
		case "esc", "ctrl+c":
			closeModal()
		case "enter":
			closeModal()
			fail(m.onSubmit(m.input.Value()))
		default:
			return h.modalEdit(msg)
		}
	case "add":
		switch key {
		case "esc", "ctrl+c":
			closeModal()
		case "up":
			m.cursor = max(0, m.cursor-1)
		case "down":
			m.cursor = min(len(m.items)-1, m.cursor+1)
		case "enter":
			it := m.items[m.cursor]
			if it.app == nil {
				h.addCustom()
				return nil
			}
			closeModal()
			app := *it.app
			app.ID = h.uniqueID(app.ID)
			h.apps = append(h.apps, app)
			h.reload(false)
			fail(config.SaveApps(h.apps))
		}
	case "folders":
		switch key {
		case "esc", "ctrl+c":
			closeModal()
		case "up":
			m.cursor = max(0, m.cursor-1)
		case "down":
			m.cursor = min(len(m.choices)-1, m.cursor+1)
		case "tab":
			// Complete to the highlighted folder and look inside it, like a shell.
			if m.cursor < len(m.choices) && !m.choices[m.cursor].create {
				m.input.SetValue(util.ShortPath(m.choices[m.cursor].dir) + "/")
				m.input.CursorEnd()
				h.refilter()
			}
		case "enter":
			if m.cursor >= len(m.choices) {
				return nil
			}
			r := m.choices[m.cursor]
			closeModal()
			return h.startNew(r, m.extra)
		default:
			return h.modalEdit(msg)
		}
	case "agents":
		switch key {
		case "esc", "ctrl+c", "left":
			closeModal()
		case "up":
			m.cursor = max(0, m.cursor-1)
		case "down":
			m.cursor = min(len(m.choices)-1, m.cursor+1)
		case "enter", "right":
			r := m.choices[m.cursor]
			closeModal()
			return h.startNew(r, m.extra)
		}
	case "sheet":
		o := m.options[m.cursor]
		switch key {
		case "esc", "ctrl+c":
			closeModal()
		case "up":
			m.cursor = max(0, m.cursor-1)
		case "down":
			m.cursor = min(len(m.options)-1, m.cursor+1)
		case "left":
			m.values[m.cursor] = (m.values[m.cursor] + len(o.Choices) - 1) % len(o.Choices)
		case "right", "space":
			m.values[m.cursor] = (m.values[m.cursor] + 1) % len(o.Choices)
		case "enter":
			// Non-nil, even with every option at its default: from the
			// sheet, an app starts right away rather than opening its page.
			extra := append([]string{}, sheetArgs(m)...)
			closeModal()
			return h.activate(extra)
		}
	}
	return nil
}
