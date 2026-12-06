package util

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"
)

// The current-window target is implemented on Linux for KDE Plasma (X11 and Wayland) by loading a tiny
// KWin script that reports every window activation back to deej over the session D-Bus.
// Wayland offers no generic way to query the focused window, so a compositor-specific approach is required.

const (
	kwinService          = "org.kde.KWin"
	kwinScriptingPath    = "/Scripting"
	kwinScriptingIface   = "org.kde.kwin.Scripting"
	kwinScriptPluginName = "deej-active-window"

	// well-known bus name owned by the running deej instance. it doubles as a single-instance guard for the
	// KWin script: whoever owns this name owns the (single, fixed-name) script
	trackerBusName    = "io.github.omriharel.deej"
	trackerObjectPath = "/ActiveWindow"
	trackerIface      = "io.github.omriharel.deej.ActiveWindow"

	// how long the cached process names of the active window stay valid before being re-scanned
	// (child processes, such as browser audio processes, may spawn after the window gets focus)
	activeWindowNamesTTL = 10 * time.Second
)

const kwinScriptTemplate = `
var deejService = %q;

function deejReport(w) {
	if (!w) {
		return;
	}

	callDBus(deejService, %q, %q, "Update",
		String(w.pid), String(w.resourceClass || ""), String(w.resourceName || ""));
}

if (workspace.windowActivated) {
	// KWin 6
	workspace.windowActivated.connect(deejReport);
	deejReport(workspace.activeWindow);
} else {
	// KWin 5
	workspace.clientActivated.connect(deejReport);
	deejReport(workspace.activeClient);
}
`

type activeWindowTracker struct {
	conn       *dbus.Conn
	scriptPath string

	lock          sync.Mutex
	pid           int
	resourceNames []string
	names         []string
	namesAt       time.Time
}

var (
	tracker        *activeWindowTracker
	trackerInitErr error
	trackerOnce    sync.Once
)

// Update is invoked over D-Bus by the KWin script whenever the active window changes
func (t *activeWindowTracker) Update(pid string, resourceClass string, resourceName string) *dbus.Error {
	parsedPID, _ := strconv.Atoi(pid)

	t.lock.Lock()
	defer t.lock.Unlock()

	t.pid = parsedPID
	t.resourceNames = nonEmpty(resourceClass, resourceName)
	t.names = nil

	return nil
}

func (t *activeWindowTracker) currentNames() []string {
	t.lock.Lock()
	defer t.lock.Unlock()

	if t.names == nil || time.Since(t.namesAt) > activeWindowNamesTTL {
		names := append([]string{}, t.resourceNames...)
		if t.pid > 0 {
			names = append(names, processTreeNames(t.pid)...)
		}

		t.names = names
		t.namesAt = time.Now()
	}

	return append([]string{}, t.names...)
}

func startActiveWindowTracker() (*activeWindowTracker, error) {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil, fmt.Errorf("connect to session bus: %w", err)
	}

	t := &activeWindowTracker{conn: conn}

	if err := conn.Export(t, trackerObjectPath, trackerIface); err != nil {
		conn.Close()
		return nil, fmt.Errorf("export tracker object: %w", err)
	}

	// claim our bus name. if another deej instance holds it, leave its KWin script alone
	reply, err := conn.RequestName(trackerBusName, dbus.NameFlagDoNotQueue)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("request bus name: %w", err)
	}

	if reply != dbus.RequestNameReplyPrimaryOwner {
		conn.Close()
		return nil, errors.New("another deej instance is already running")
	}

	// write the KWin script, pointing it at our bus name
	script := fmt.Sprintf(kwinScriptTemplate, trackerBusName, trackerObjectPath, trackerIface)

	runtimeDir := os.Getenv("XDG_RUNTIME_DIR")
	if runtimeDir == "" {
		runtimeDir = os.TempDir()
	}

	t.scriptPath = filepath.Join(runtimeDir, fmt.Sprintf("deej-active-window-%d.js", os.Getpid()))
	if err := os.WriteFile(t.scriptPath, []byte(script), 0600); err != nil {
		conn.Close()
		return nil, fmt.Errorf("write kwin script: %w", err)
	}

	scripting := conn.Object(kwinService, kwinScriptingPath)

	// we own the bus name, so any loaded script is a leftover from a deej run that didn't exit cleanly
	var unloaded bool
	_ = scripting.Call(kwinScriptingIface+".unloadScript", 0, kwinScriptPluginName).Store(&unloaded)

	var scriptID int32
	if err := scripting.Call(kwinScriptingIface+".loadScript", 0, t.scriptPath, kwinScriptPluginName).Store(&scriptID); err != nil {
		t.cleanup()
		return nil, fmt.Errorf("load kwin script (is this KDE Plasma?): %w", err)
	}

	if scriptID < 0 {
		t.cleanup()
		return nil, errors.New("kwin refused to load script")
	}

	// run it - try the per-script object first (KWin 5.21+/6), fall back to starting all loaded scripts
	scriptObj := conn.Object(kwinService, dbus.ObjectPath(fmt.Sprintf("/Scripting/Script%d", scriptID)))
	if err := scriptObj.Call("org.kde.kwin.Script.run", 0).Err; err != nil {
		if err := scripting.Call(kwinScriptingIface+".start", 0).Err; err != nil {
			t.cleanup()
			return nil, fmt.Errorf("run kwin script: %w", err)
		}
	}

	return t, nil
}

func (t *activeWindowTracker) cleanup() {
	if t.conn != nil {
		var unloaded bool
		_ = t.conn.Object(kwinService, kwinScriptingPath).
			Call(kwinScriptingIface+".unloadScript", 0, kwinScriptPluginName).Store(&unloaded)

		t.conn.Close()
	}

	if t.scriptPath != "" {
		os.Remove(t.scriptPath)
	}
}

func getCurrentWindowProcessNames() ([]string, error) {
	trackerOnce.Do(func() {
		tracker, trackerInitErr = startActiveWindowTracker()
	})

	if trackerInitErr != nil {
		return nil, trackerInitErr
	}

	return tracker.currentNames(), nil
}

func stopCurrentWindowTracking() {
	if tracker != nil {
		tracker.cleanup()
	}
}

// processTreeNames returns the names (comm, executable basename) of the given process and all its descendants
func processTreeNames(rootPID int) []string {
	children := map[int][]int{}

	entries, err := os.ReadDir("/proc")
	if err == nil {
		for _, entry := range entries {
			pid, err := strconv.Atoi(entry.Name())
			if err != nil {
				continue
			}

			if ppid, ok := parentPID(pid); ok {
				children[ppid] = append(children[ppid], pid)
			}
		}
	}

	names := []string{}
	visited := map[int]bool{}
	queue := []int{rootPID}

	for len(queue) > 0 {
		pid := queue[0]
		queue = queue[1:]

		if visited[pid] {
			continue
		}
		visited[pid] = true

		names = append(names, processNames(pid)...)
		queue = append(queue, children[pid]...)
	}

	return names
}

func processNames(pid int) []string {
	procDir := filepath.Join("/proc", strconv.Itoa(pid))
	names := []string{}

	if comm, err := os.ReadFile(filepath.Join(procDir, "comm")); err == nil {
		names = append(names, strings.TrimSpace(string(comm)))
	}

	if exe, err := os.Readlink(filepath.Join(procDir, "exe")); err == nil {
		names = append(names, filepath.Base(strings.TrimSuffix(exe, " (deleted)")))
	}

	return nonEmpty(names...)
}

func parentPID(pid int) (int, bool) {
	stat, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(pid), "stat"))
	if err != nil {
		return 0, false
	}

	// format: pid (comm) state ppid ... - comm may contain spaces/parens, so split after the last ')'
	closingParen := strings.LastIndexByte(string(stat), ')')
	if closingParen < 0 {
		return 0, false
	}

	fields := strings.Fields(string(stat[closingParen+1:]))
	if len(fields) < 2 {
		return 0, false
	}

	ppid, err := strconv.Atoi(fields[1])
	return ppid, err == nil
}

func nonEmpty(values ...string) []string {
	result := []string{}
	for _, value := range values {
		if value != "" {
			result = append(result, value)
		}
	}

	return result
}
