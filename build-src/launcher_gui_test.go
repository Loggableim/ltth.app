package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"html/template"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestServerReadyMessageProvidesDashboardURL(t *testing.T) {
	msg := serverReadyMessage(4321)

	var payload map[string]interface{}
	if err := json.Unmarshal([]byte(msg), &payload); err != nil {
		t.Fatalf("serverReadyMessage returned invalid JSON: %v", err)
	}

	if payload["serverReady"] != true {
		t.Fatalf("expected serverReady=true, got %#v", payload["serverReady"])
	}
	if payload["dashboardUrl"] != "http://localhost:4321/dashboard.html" {
		t.Fatalf("unexpected dashboardUrl: %#v", payload["dashboardUrl"])
	}
}

func TestUpdateProgressRawClampsProgressForStateAndClients(t *testing.T) {
	launcher := NewLauncher()
	client := make(chan string, 1)
	launcher.clients[client] = true

	launcher.updateProgressRaw(125, "too high")

	if launcher.progress != 100 {
		t.Fatalf("expected stored progress to be clamped to 100, got %d", launcher.progress)
	}

	msg := <-client
	var payload map[string]interface{}
	if err := json.Unmarshal([]byte(msg), &payload); err != nil {
		t.Fatalf("progress update returned invalid JSON: %v", err)
	}
	if payload["progress"] != float64(100) {
		t.Fatalf("expected client progress to be clamped to 100, got %#v", payload["progress"])
	}
}

func TestUpdateProgressRawClampsNegativeProgressToZero(t *testing.T) {
	launcher := NewLauncher()

	launcher.updateProgressRaw(-10, "too low")

	if launcher.progress != 0 {
		t.Fatalf("expected stored progress to be clamped to 0, got %d", launcher.progress)
	}
}

func TestWaitingAttemptProgressNeverReachesCompleteState(t *testing.T) {
	for _, attempt := range []int{54, 500} {
		if got := waitingAttemptProgress(attempt); got != 99 {
			t.Fatalf("waiting attempt %d progress = %d, expected 99", attempt, got)
		}
	}
}

func TestLauncherHTMLKeepsLauncherOpenCheckedByDefault(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("assets", "launcher.html"))
	if err != nil {
		t.Fatalf("failed to read launcher HTML: %v", err)
	}

	input := regexp.MustCompile(`<input[^>]*id="keepLauncherOpen"[^>]*>`).FindString(string(data))
	if input == "" {
		t.Fatal("keepLauncherOpen checkbox not found")
	}
	if !strings.Contains(input, "checked") {
		t.Fatalf("keepLauncherOpen should be checked by default, got: %s", input)
	}
}

func TestLauncherHTMLTemplateParsesWithDiagnosticsData(t *testing.T) {
	tmpl, err := template.ParseFiles(filepath.Join("assets", "launcher.html"))
	if err != nil {
		t.Fatalf("launcher template should parse: %v", err)
	}

	data := map[string]interface{}{
		"AppName":            "LTTH",
		"TagLine":            "Open-Source TikTok LIVE Tool",
		"Locale":             "de",
		"Version":            "v1.3.21",
		"HasProfiles":        true,
		"Profiles":           []ProfileInfo{{Username: "pupcid", Modified: time.Now()}},
		"ProfileLabel":       "Benutzerprofil",
		"NoProfilesText":     "Keine Profile",
		"TabChangelog":       "Changelog",
		"TabApiKeys":         "API Keys",
		"TabCommunity":       "Community",
		"StatusTitle":        "Fortschritt",
		"StatusInitializing": "Initialisiere...",
		"ChangelogTitle":     "Changelog",
		"ChangelogLoading":   "Lade...",
		"ChangelogError":     "Fehler",
		"ApiKeysTitle":       "API Keys",
		"ApiKeysIntro":       "Intro",
		"MandatoryWarning":   "Warnung",
		"FallbackWarning":    "Fallback",
		"ElevenLabsDesc":     "ElevenLabs",
		"OpenAIDesc":         "OpenAI",
		"SiliconFlowDesc":    "SiliconFlow",
		"FishAudioDesc":      "FishAudio",
		"CommunityTitle":     "Community",
		"CommunityIntro":     "Intro",
		"HelpAppreciated":    "Danke",
		"LinkRepo":           "Repo",
		"LinkDiscussions":    "Discussions",
		"LinkIssues":         "Issues",
		"LinkDiscord":        "Discord",
		"ContributeQuestion": "Helfen?",
		"ContributeText":     "Text",
		"PoweredBy":          "Powered by",
		"ThemeLabel":         "Theme",
		"ThemeDay":           "Tag",
		"ThemeNight":         "Nacht",
		"ThemeHighContrast":  "Kontrast",
		"KeepOpenLabel":      "Offen halten",
		"KeepOpenHint":       "Logs",
		"OpenAppLabel":       "Zur App",
		"AppNotReady":        "Nicht bereit",
		"AppReady":           "Bereit",
		"TabLogs":            "Logs",
		"LogsTitle":          "Logs",
		"LogsIntro":          "Intro",
		"LogsLoading":        "Lade Logs",
		"LogsEmpty":          "Leer",
		"LogsError":          "Fehler",
		"CurrentTheme":       "night",
		"KeepLauncherOpen":   true,
		"SafeMode":           true,
		"UpdateChannel":      updateChannelBeta,
		"FirstRunComplete":   false,
	}

	var out bytes.Buffer
	if err := tmpl.Execute(&out, data); err != nil {
		t.Fatalf("launcher template should execute: %v", err)
	}
	html := out.String()
	for _, expected := range []string{"tab-diagnostics", "safeModeToggle", "updateChannel", "firstRunPanel"} {
		if !strings.Contains(html, expected) {
			t.Fatalf("rendered launcher template missing %q", expected)
		}
	}
}

func TestResolveProfileDatabasePathRejectsTraversal(t *testing.T) {
	configDir := t.TempDir()
	expectedPath := filepath.Join(configDir, "pup.cid.db")
	if err := os.WriteFile(expectedPath, []byte("placeholder"), 0644); err != nil {
		t.Fatalf("failed to create db placeholder: %v", err)
	}

	resolved, err := resolveProfileDatabasePath(configDir, "pup.cid")
	if err != nil {
		t.Fatalf("expected valid profile path, got: %v", err)
	}
	if resolved != expectedPath {
		t.Fatalf("expected %s, got %s", expectedPath, resolved)
	}

	for _, name := range []string{"", ".", "..", "../evil", `..\evil`, `C:\temp\evil`, "evil/name", "evil:name", "evil\x00name"} {
		if _, err := resolveProfileDatabasePath(configDir, name); err == nil {
			t.Fatalf("expected profile name %q to be rejected", name)
		}
	}
}

func TestSQLiteVacuumScriptUsesExistingDatabaseAndCheckpoint(t *testing.T) {
	script := sqliteVacuumScript()

	for _, expected := range []string{
		"better-sqlite3",
		"fileMustExist",
		"wal_checkpoint(TRUNCATE)",
		"VACUUM",
		"optimize",
	} {
		if !strings.Contains(script, expected) {
			t.Fatalf("vacuum script should contain %q", expected)
		}
	}
}

func startLauncherHealthTestServer(t *testing.T, pid int, name string) (int, func()) {
	t.Helper()

	reportedPort := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/health" {
			http.NotFound(w, r)
			return
		}

		_ = json.NewEncoder(w).Encode(ServerHealthInfo{
			Status:  "ok",
			Success: true,
			Name:    name,
			PID:     pid,
			Port:    reportedPort,
		})
	}))

	parsedURL, err := url.Parse(server.URL)
	if err != nil {
		server.Close()
		t.Fatalf("failed to parse test server URL: %v", err)
	}

	_, portText, err := net.SplitHostPort(parsedURL.Host)
	if err != nil {
		server.Close()
		t.Fatalf("failed to split test server host: %v", err)
	}

	port, err := strconv.Atoi(portText)
	if err != nil {
		server.Close()
		t.Fatalf("failed to parse test server port: %v", err)
	}
	reportedPort = port

	// The launcher probes http://localhost:<port> with a 350 ms budget. On some Windows
	// hosts the first "localhost" resolution of a process takes longer than that, which
	// would fail whichever test happens to run first. Warm that path up once here.
	warmupDeadline := time.Now().Add(20 * time.Second)
	for {
		resp, err := (&http.Client{Timeout: 10 * time.Second}).Get("http://localhost:" + portText + "/api/health")
		if err == nil {
			resp.Body.Close()
			break
		}
		if time.Now().After(warmupDeadline) {
			server.Close()
			t.Fatalf("test health server is not reachable via localhost: %v", err)
		}
		time.Sleep(50 * time.Millisecond)
	}

	return port, server.Close
}

func TestStopDetectedLTTHServersTerminatesExternalHealthPID(t *testing.T) {
	port, closeServer := startLauncherHealthTestServer(t, 4242, "LTTH - Pup Cids little TikTool Helper")
	defer closeServer()

	launcher := NewLauncher()
	launcher.exeDir = t.TempDir()
	launcher.preferredPort = port

	var terminated []int
	oldTerminate := terminateProcessTreeByPID
	oldWait := waitForHealthyServerToStop
	oldCommandLine := serverProcessCommandLine
	terminateProcessTreeByPID = func(pid int) error {
		terminated = append(terminated, pid)
		return nil
	}
	waitForHealthyServerToStop = func(_ *Launcher, _ int, _ time.Duration) bool {
		return true
	}
	serverProcessCommandLine = func(_ int) string { return filepath.Join(launcher.exeDir, "app", "server.js") }
	defer func() {
		terminateProcessTreeByPID = oldTerminate
		waitForHealthyServerToStop = oldWait
		serverProcessCommandLine = oldCommandLine
	}()

	stopped, err := launcher.stopDetectedLTTHServers("TEST")
	if err != nil {
		t.Fatalf("expected external LTTH server to stop cleanly, got: %v", err)
	}
	if !stopped {
		t.Fatal("expected stopDetectedLTTHServers to report that a server was stopped")
	}
	foundExpectedPID := false
	for _, pid := range terminated {
		if pid == 4242 {
			foundExpectedPID = true
			break
		}
	}
	if !foundExpectedPID {
		t.Fatalf("expected PID 4242 to be terminated, got %#v", terminated)
	}
}

func TestStopDetectedLTTHServersPreservesForeignHealthPID(t *testing.T) {
	port, closeServer := startLauncherHealthTestServer(t, 4243, "LTTH - Pup Cids little TikTool Helper")
	defer closeServer()

	launcher := NewLauncher()
	launcher.exeDir = t.TempDir()
	launcher.preferredPort = port

	oldTerminate := terminateProcessTreeByPID
	oldCommandLine := serverProcessCommandLine
	terminated := false
	terminateProcessTreeByPID = func(_ int) error {
		terminated = true
		return nil
	}
	serverProcessCommandLine = func(_ int) string { return `C:\Other\app\server.js` }
	defer func() {
		terminateProcessTreeByPID = oldTerminate
		serverProcessCommandLine = oldCommandLine
	}()

	stopped, err := launcher.stopDetectedLTTHServers("TEST")
	if err != nil {
		t.Fatalf("foreign health process should not be treated as a stop failure: %v", err)
	}
	if stopped || terminated {
		t.Fatal("foreign LTTH-looking health process must not be terminated")
	}
}

func TestPrepareFreshBackendStartupStopsOldServerOnSelectedPort(t *testing.T) {
	port, closeServer := startLauncherHealthTestServer(t, 5252, "LTTH - Pup Cids little TikTool Helper")
	defer closeServer()
	oldPortAvailable := selectedPortAvailable
	selectedPortAvailable = func(_ int) bool { return true }
	defer func() { selectedPortAvailable = oldPortAvailable }()

	launcher := NewLauncher()
	launcher.exeDir = t.TempDir()
	launcher.preferredPort = port
	launcher.settings = defaultLauncherSettings()
	launcher.settings.PreferredPort = port

	var terminated []int
	oldTerminate := terminateProcessTreeByPID
	oldWait := waitForHealthyServerToStop
	oldCommandLine := serverProcessCommandLine
	terminateProcessTreeByPID = func(pid int) error {
		terminated = append(terminated, pid)
		return nil
	}
	waitForHealthyServerToStop = func(_ *Launcher, _ int, _ time.Duration) bool {
		return true
	}
	serverProcessCommandLine = func(_ int) string { return filepath.Join(launcher.exeDir, "app", "server.js") }
	defer func() {
		terminateProcessTreeByPID = oldTerminate
		waitForHealthyServerToStop = oldWait
		serverProcessCommandLine = oldCommandLine
	}()

	stopped, err := launcher.prepareFreshBackendStartup("TEST")
	if err != nil {
		t.Fatalf("prepareFreshBackendStartup failed: %v", err)
	}
	if !stopped {
		t.Fatal("expected old LTTH server to be stopped before fresh backend startup")
	}
	if launcher.preferredPort != port {
		t.Fatalf("expected selected launcher port %d to be preserved, got %d", port, launcher.preferredPort)
	}

	foundExpectedPID := false
	for _, pid := range terminated {
		if pid == 5252 {
			foundExpectedPID = true
			break
		}
	}
	if !foundExpectedPID {
		t.Fatalf("expected PID 5252 to be terminated, got %#v", terminated)
	}
}

func TestPrepareFreshBackendStartupClearsStalePortFileAndStopsPortOwners(t *testing.T) {
	oldPortAvailable := selectedPortAvailable
	selectedPortAvailable = func(_ int) bool { return true }
	defer func() { selectedPortAvailable = oldPortAvailable }()

	launcher := NewLauncher()
	launcher.exeDir = t.TempDir()
	launcher.preferredPort = 3001
	launcher.settings = defaultLauncherSettings()
	launcher.settings.PreferredPort = 3001
	if err := os.WriteFile(launcher.runtimePortFilePath(), []byte("3001"), 0644); err != nil {
		t.Fatalf("failed to create stale runtime port file: %v", err)
	}

	called := false
	oldStopStale := stopStaleLTTHPortOwners
	stopStaleLTTHPortOwners = func(_ *Launcher, source string) (bool, error) {
		called = source == "TEST"
		return true, nil
	}
	defer func() {
		stopStaleLTTHPortOwners = oldStopStale
	}()

	stopped, err := launcher.prepareFreshBackendStartup("TEST")
	if err != nil {
		t.Fatalf("prepareFreshBackendStartup failed: %v", err)
	}
	if !stopped {
		t.Fatal("expected stale port owner cleanup to be reported as stopped")
	}
	if !called {
		t.Fatal("expected stale LTTH port owner cleanup to be invoked")
	}
	if _, err := os.Stat(launcher.runtimePortFilePath()); !os.IsNotExist(err) {
		t.Fatalf("expected stale runtime port file to be removed, got err=%v", err)
	}
	if launcher.preferredPort != 3001 {
		t.Fatalf("expected selected startup port 3001 to be preserved, got %d", launcher.preferredPort)
	}
}

func TestBackendPortConfigPinsMaxPortToPreferredPort(t *testing.T) {
	preferred, maxPort := backendPortConfig(3000)
	if preferred != 3000 || maxPort != 3000 {
		t.Fatalf("expected backend port config 3000/3000, got %d/%d", preferred, maxPort)
	}

	preferred, maxPort = backendPortConfig(0)
	if preferred != 3000 || maxPort != 3000 {
		t.Fatalf("expected invalid preferred port to fall back to 3000/3000, got %d/%d", preferred, maxPort)
	}

	preferred, maxPort = backendPortConfig(4321)
	if preferred != 4321 || maxPort != 4321 {
		t.Fatalf("expected manual preferred port to be fixed, got %d/%d", preferred, maxPort)
	}
}

func TestCandidatePortsUsesOnlySelectedPort(t *testing.T) {
	launcher := NewLauncher()
	launcher.exeDir = t.TempDir()
	launcher.preferredPort = 4321
	launcher.serverPort = 3000
	if err := os.WriteFile(launcher.runtimePortFilePath(), []byte("3001"), 0644); err != nil {
		t.Fatalf("failed to write stale runtime port file: %v", err)
	}

	ports := launcher.candidatePorts()
	if len(ports) != 1 || ports[0] != 4321 {
		t.Fatalf("expected only selected port 4321, got %#v", ports)
	}
}

func TestProductionInstallArgsUseCleanProductionInstall(t *testing.T) {
	args := productionInstallArgs()
	if len(args) != 2 || args[0] != "ci" || args[1] != "--omit=dev" {
		t.Fatalf("expected npm ci --omit=dev, got %#v", args)
	}
}

func TestProductionDependencyVerificationUsesSelectedNodeAndAppDirectory(t *testing.T) {
	launcher := NewLauncher()
	launcher.appDir = t.TempDir()
	launcher.nodePath = filepath.Join(t.TempDir(), "node.exe")

	var gotExecutable string
	var gotArgs []string
	var gotDir string
	launcher.dependencyCommandRunner = func(executable string, args []string, dir string, _ []string) ([]byte, error) {
		gotExecutable = executable
		gotArgs = append([]string(nil), args...)
		gotDir = dir
		return []byte("production-dependencies-ok"), nil
	}

	if err := launcher.verifyProductionDependencies(); err != nil {
		t.Fatalf("valid dependency verification failed: %v", err)
	}
	if gotExecutable != launcher.nodePath {
		t.Fatalf("integrity CLI executable = %q, expected selected Node %q", gotExecutable, launcher.nodePath)
	}
	expectedCLI := filepath.Join(launcher.appDir, "modules", "dependency-integrity-cli.js")
	if len(gotArgs) != 1 || gotArgs[0] != expectedCLI {
		t.Fatalf("integrity CLI args = %#v, expected [%q]", gotArgs, expectedCLI)
	}
	if gotDir != launcher.appDir {
		t.Fatalf("integrity CLI cwd = %q, expected app directory %q", gotDir, launcher.appDir)
	}
}

func TestProductionDependencyPreflightAcceptsValidInstallWithoutRepair(t *testing.T) {
	launcher := NewLauncher()
	launcher.appDir = t.TempDir()
	launcher.nodePath = filepath.Join(t.TempDir(), "node.exe")
	if err := os.Mkdir(filepath.Join(launcher.appDir, "node_modules"), 0755); err != nil {
		t.Fatalf("failed to create node_modules: %v", err)
	}

	verifyCalls := 0
	installCalls := 0
	launcher.dependencyCommandRunner = func(_ string, _ []string, _ string, _ []string) ([]byte, error) {
		verifyCalls++
		return []byte("production-dependencies-ok"), nil
	}
	launcher.dependencyInstaller = func() error {
		installCalls++
		return nil
	}

	repaired, err := launcher.ensureProductionDependencies()
	if err != nil {
		t.Fatalf("valid dependency preflight failed: %v", err)
	}
	if repaired {
		t.Fatal("valid dependency tree should not be repaired")
	}
	if verifyCalls != 1 || installCalls != 0 {
		t.Fatalf("valid dependency preflight calls: verify=%d install=%d, expected 1/0", verifyCalls, installCalls)
	}
	if !launcher.dependenciesVerified {
		t.Fatal("valid dependency preflight should authorize server start")
	}
}

func TestProductionDependencyPreflightRepairsPartialSDKExactlyOnceAndReverifies(t *testing.T) {
	launcher := NewLauncher()
	launcher.appDir = t.TempDir()
	launcher.nodePath = filepath.Join(t.TempDir(), "node.exe")
	if err := os.Mkdir(filepath.Join(launcher.appDir, "node_modules"), 0755); err != nil {
		t.Fatalf("failed to create node_modules: %v", err)
	}

	verifyCalls := 0
	installCalls := 0
	launcher.dependencyCommandRunner = func(_ string, _ []string, _ string, _ []string) ([]byte, error) {
		verifyCalls++
		if verifyCalls == 1 {
			return []byte("production dependency integrity check failed"), errors.New("exit status 1")
		}
		return []byte("production-dependencies-ok"), nil
	}
	launcher.dependencyInstaller = func() error {
		installCalls++
		return nil
	}

	repaired, err := launcher.ensureProductionDependencies()
	if err != nil {
		t.Fatalf("partial SDK should be repaired: %v", err)
	}
	if !repaired {
		t.Fatal("partial SDK should report a dependency repair")
	}
	if verifyCalls != 2 || installCalls != 1 {
		t.Fatalf("partial SDK repair calls: verify=%d install=%d, expected 2/1", verifyCalls, installCalls)
	}
	if !launcher.dependenciesVerified {
		t.Fatal("successful re-verification should authorize server start")
	}
}

func TestProductionDependencyPreflightRepairsMissingNodeModulesBeforeVerification(t *testing.T) {
	launcher := NewLauncher()
	launcher.appDir = t.TempDir()
	launcher.nodePath = filepath.Join(t.TempDir(), "node.exe")

	verifyCalls := 0
	installCalls := 0
	launcher.dependencyCommandRunner = func(_ string, _ []string, _ string, _ []string) ([]byte, error) {
		verifyCalls++
		return []byte("production-dependencies-ok"), nil
	}
	launcher.dependencyInstaller = func() error {
		installCalls++
		return os.Mkdir(filepath.Join(launcher.appDir, "node_modules"), 0755)
	}

	repaired, err := launcher.ensureProductionDependencies()
	if err != nil {
		t.Fatalf("missing node_modules should be repaired: %v", err)
	}
	if !repaired {
		t.Fatal("missing node_modules should report a dependency repair")
	}
	if verifyCalls != 1 || installCalls != 1 {
		t.Fatalf("missing node_modules repair calls: verify=%d install=%d, expected 1/1", verifyCalls, installCalls)
	}
}

func TestFailedProductionDependencyReverificationRefusesServerStart(t *testing.T) {
	launcher := NewLauncher()
	launcher.appDir = t.TempDir()
	launcher.nodePath = filepath.Join(t.TempDir(), "node.exe")
	if err := os.Mkdir(filepath.Join(launcher.appDir, "node_modules"), 0755); err != nil {
		t.Fatalf("failed to create node_modules: %v", err)
	}

	verifyCalls := 0
	installCalls := 0
	serverStartCalls := 0
	launcher.dependencyCommandRunner = func(_ string, _ []string, _ string, _ []string) ([]byte, error) {
		verifyCalls++
		return []byte("production dependency integrity check failed"), errors.New("exit status 1")
	}
	launcher.dependencyInstaller = func() error {
		installCalls++
		return nil
	}
	launcher.serverCommandStarter = func(_ *exec.Cmd) error {
		serverStartCalls++
		return nil
	}

	repaired, err := launcher.ensureProductionDependencies()
	if err == nil {
		t.Fatal("failed dependency re-verification should fail startup preflight")
	}
	if !repaired {
		t.Fatal("failed dependency re-verification should report the attempted repair")
	}
	if verifyCalls != 2 || installCalls != 1 {
		t.Fatalf("failed repair calls: verify=%d install=%d, expected 2/1", verifyCalls, installCalls)
	}
	if launcher.dependenciesVerified {
		t.Fatal("failed re-verification must not authorize server start")
	}

	cmd, startErr := launcher.startTool()
	if startErr == nil || cmd != nil {
		t.Fatalf("server start should be refused after failed dependency preflight, cmd=%v err=%v", cmd, startErr)
	}
	if serverStartCalls != 0 {
		t.Fatalf("server command was started %d time(s) after failed dependency preflight", serverStartCalls)
	}
}

func TestNativeDependencyInstallRevokesAuthorizationUntilIntegrityReverification(t *testing.T) {
	launcher := NewLauncher()
	launcher.appDir = t.TempDir()
	launcher.nodePath = filepath.Join(t.TempDir(), "node.exe")
	launcher.dependenciesVerified = true
	if err := os.Mkdir(filepath.Join(launcher.appDir, "node_modules"), 0755); err != nil {
		t.Fatalf("failed to create node_modules: %v", err)
	}

	installCalls := 0
	verifyCalls := 0
	serverStartCalls := 0
	launcher.dependencyInstaller = func() error {
		installCalls++
		return nil
	}
	launcher.dependencyCommandRunner = func(_ string, _ []string, _ string, _ []string) ([]byte, error) {
		verifyCalls++
		return []byte("production dependency integrity check failed"), errors.New("exit status 1")
	}
	launcher.serverCommandStarter = func(_ *exec.Cmd) error {
		serverStartCalls++
		return nil
	}

	err := launcher.installAndVerifyProductionDependencies()
	if err == nil {
		t.Fatal("failed integrity verification after native dependency install should fail")
	}
	if installCalls != 1 || verifyCalls != 1 {
		t.Fatalf("native dependency repair calls: install=%d verify=%d, expected 1/1", installCalls, verifyCalls)
	}
	if launcher.dependenciesVerified {
		t.Fatal("dependency installation must revoke stale startup authorization")
	}

	cmd, startErr := launcher.startTool()
	if startErr == nil || cmd != nil {
		t.Fatalf("server start should be refused after failed post-install verification, cmd=%v err=%v", cmd, startErr)
	}
	if serverStartCalls != 0 {
		t.Fatalf("server command was started %d time(s) after failed post-install verification", serverStartCalls)
	}
}

func TestConcurrentManualStartsPerformOneRepairAndStartAtMostOnce(t *testing.T) {
	launcher := NewLauncher()
	launcher.exeDir = t.TempDir()
	launcher.appDir = filepath.Join(launcher.exeDir, "app")
	launcher.nodePath = filepath.Join(launcher.exeDir, "runtime", "node", "node.exe")
	port := 43210
	launcher.preferredPort = port
	launcher.settings = defaultLauncherSettings()
	if err := os.MkdirAll(filepath.Join(launcher.appDir, "node_modules"), 0755); err != nil {
		t.Fatalf("failed to create node_modules: %v", err)
	}

	oldPortAvailable := selectedPortAvailable
	selectedPortAvailable = func(_ int) bool { return true }
	defer func() { selectedPortAvailable = oldPortAvailable }()

	var repaired atomic.Bool
	var installCalls atomic.Int32
	var startCalls atomic.Int32
	installEntered := make(chan struct{}, 2)
	allowInstall := make(chan struct{})
	serverDone := make(chan struct{})

	launcher.dependencyCommandRunner = func(_ string, _ []string, _ string, _ []string) ([]byte, error) {
		if repaired.Load() {
			return []byte("production-dependencies-ok"), nil
		}
		return []byte("partial SDK"), errors.New("exit status 1")
	}
	launcher.dependencyInstaller = func() error {
		installCalls.Add(1)
		installEntered <- struct{}{}
		<-allowInstall
		repaired.Store(true)
		return nil
	}
	launcher.serverCommandStarter = func(_ *exec.Cmd) error {
		startCalls.Add(1)
		return nil
	}
	launcher.serverCommandWaiter = func(_ *exec.Cmd) error {
		<-serverDone
		return nil
	}

	firstResult := make(chan error, 1)
	secondResult := make(chan error, 1)
	go func() { firstResult <- launcher.manualStartServer(port) }()
	<-installEntered
	go func() { secondResult <- launcher.manualStartServer(port) }()

	secondRepairStarted := false
	var secondErr error
	select {
	case <-installEntered:
		secondRepairStarted = true
	case secondErr = <-secondResult:
	case <-time.After(2 * time.Second):
		t.Fatal("concurrent server start did not reject or enter dependency repair")
	}
	close(allowInstall)

	firstErr := <-firstResult
	if secondRepairStarted {
		secondErr = <-secondResult
	}
	close(serverDone)

	if secondRepairStarted {
		t.Fatal("concurrent server start entered a duplicate dependency repair")
	}
	if firstErr != nil {
		t.Fatalf("first server start failed: %v", firstErr)
	}
	if secondErr == nil {
		t.Fatal("concurrent server start should be rejected while the first transaction is reserved")
	}
	if installCalls.Load() != 1 || startCalls.Load() != 1 {
		t.Fatalf("concurrent starts performed install=%d start=%d, expected 1/1", installCalls.Load(), startCalls.Load())
	}
}

func TestConcurrentManualStartsDoNotRetryOrStartAfterFailedPreflight(t *testing.T) {
	launcher := NewLauncher()
	launcher.exeDir = t.TempDir()
	launcher.appDir = filepath.Join(launcher.exeDir, "app")
	launcher.nodePath = filepath.Join(launcher.exeDir, "runtime", "node", "node.exe")
	port := 43211
	launcher.preferredPort = port
	launcher.settings = defaultLauncherSettings()
	if err := os.MkdirAll(filepath.Join(launcher.appDir, "node_modules"), 0755); err != nil {
		t.Fatalf("failed to create node_modules: %v", err)
	}

	var installCalls atomic.Int32
	var startCalls atomic.Int32
	installEntered := make(chan struct{}, 2)
	allowInstall := make(chan struct{})

	launcher.dependencyCommandRunner = func(_ string, _ []string, _ string, _ []string) ([]byte, error) {
		return []byte("partial SDK"), errors.New("exit status 1")
	}
	launcher.dependencyInstaller = func() error {
		installCalls.Add(1)
		installEntered <- struct{}{}
		<-allowInstall
		return nil
	}
	launcher.serverCommandStarter = func(_ *exec.Cmd) error {
		startCalls.Add(1)
		return nil
	}

	firstResult := make(chan error, 1)
	secondResult := make(chan error, 1)
	go func() { firstResult <- launcher.manualStartServer(port) }()
	<-installEntered
	go func() { secondResult <- launcher.manualStartServer(port) }()

	secondRepairStarted := false
	var secondErr error
	select {
	case <-installEntered:
		secondRepairStarted = true
	case secondErr = <-secondResult:
	case <-time.After(2 * time.Second):
		t.Fatal("concurrent failed preflight did not reject or enter dependency repair")
	}
	close(allowInstall)

	firstErr := <-firstResult
	if secondRepairStarted {
		secondErr = <-secondResult
	}
	if secondRepairStarted {
		t.Fatal("concurrent failed preflight entered a duplicate dependency repair")
	}
	if firstErr == nil || secondErr == nil {
		t.Fatalf("both failed/concurrent starts should be rejected, first=%v second=%v", firstErr, secondErr)
	}
	if installCalls.Load() != 1 {
		t.Fatalf("failed concurrent preflight installed %d times, expected exactly once", installCalls.Load())
	}
	if startCalls.Load() != 0 {
		t.Fatalf("server started %d time(s) after failed concurrent preflight", startCalls.Load())
	}
}

func TestGoManagedEnvironmentMarksNodeSupervisor(t *testing.T) {
	env := goManagedLauncherEnvironment([]string{"OPEN_BROWSER=false"})
	found := false
	for _, entry := range env {
		if entry == "LTTH_GO_LAUNCHER_MANAGED=true" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("Go-managed launcher environment missing supervisor flag: %#v", env)
	}
}

func TestSelectedPortInUseErrorNamesOwner(t *testing.T) {
	err := selectedPortInUseError(4321, "other-service.exe (PID 99)")
	if err == nil || !strings.Contains(err.Error(), "4321") || !strings.Contains(err.Error(), "other-service.exe") {
		t.Fatalf("expected selected-port owner error, got %v", err)
	}
}

func TestPrepareFreshBackendStartupFailsForForeignSelectedPortWithoutTermination(t *testing.T) {
	launcher := NewLauncher()
	launcher.exeDir = t.TempDir()
	launcher.preferredPort = 4321
	launcher.settings = defaultLauncherSettings()
	launcher.settings.PreferredPort = 4321

	oldPortAvailable := selectedPortAvailable
	oldStopStale := stopStaleLTTHPortOwners
	oldTerminate := terminateProcessTreeByPID
	selectedPortAvailable = func(_ int) bool { return false }
	stopStaleLTTHPortOwners = func(_ *Launcher, _ string) (bool, error) { return false, nil }
	terminated := false
	terminateProcessTreeByPID = func(_ int) error {
		terminated = true
		return nil
	}
	defer func() {
		selectedPortAvailable = oldPortAvailable
		stopStaleLTTHPortOwners = oldStopStale
		terminateProcessTreeByPID = oldTerminate
	}()

	_, err := launcher.prepareFreshBackendStartup("TEST")
	if err == nil || !strings.Contains(err.Error(), "4321") {
		t.Fatalf("expected foreign selected-port error, got %v", err)
	}
	if terminated {
		t.Fatal("foreign selected-port owner must not be terminated")
	}
}

func TestStaleLauncherPIDsExcludeCurrentActiveAndForeignLaunchers(t *testing.T) {
	exePath := `C:\LTTH\launcher.exe`
	processes := []launcherProcessSnapshot{
		{PID: 100, ExecutablePath: exePath, CommandLine: exePath, CreationDate: "20260721120000.000000+120"},
		{PID: 101, ExecutablePath: exePath, CommandLine: exePath, CreationDate: "20260721110000.000000+120"},
		{PID: 102, ExecutablePath: exePath, CommandLine: exePath, CreationDate: "20260721100000.000000+120"},
		{PID: 202, ParentPID: 102, ExecutablePath: `C:\LTTH\runtime\node\node.exe`, CommandLine: `node.exe C:\LTTH\app\launch.js`, CreationDate: "20260721100001.000000+120"},
		{PID: 103, ExecutablePath: `C:\Other\launcher.exe`, CommandLine: `C:\Other\launcher.exe`, CreationDate: "20260721110000.000000+120"},
		{PID: 104, ExecutablePath: exePath, CommandLine: exePath, CreationDate: "20260721130000.000000+120"},
	}

	stale := staleLauncherPIDs(100, exePath, processes)
	if len(stale) != 1 || stale[0] != 101 {
		t.Fatalf("expected only orphan launcher PID 101, got %#v", stale)
	}
}

func TestManagedLTTHProcessRequiresThisInstallationPath(t *testing.T) {
	if isManagedLTTHProcessCommandLine(
		`C:\Other\runtime\node\node.exe C:\Other\app\server.js`,
		`C:\LTTH`,
		`C:\LTTH\app`,
	) {
		t.Fatal("a different installation's runtime Node process must be treated as foreign")
	}
}

func TestResolveNpmCommandForPortableNodeUsesMatchingNpmCLI(t *testing.T) {
	nodeDir := filepath.Join(t.TempDir(), "runtime", "node")
	npmCli := filepath.Join(nodeDir, "node_modules", "npm", "bin", "npm-cli.js")
	if err := os.MkdirAll(filepath.Dir(npmCli), 0755); err != nil {
		t.Fatalf("failed to create npm cli dir: %v", err)
	}

	nodeName := "node"
	if runtime.GOOS == "windows" {
		nodeName = "node.exe"
	}
	nodePath := filepath.Join(nodeDir, nodeName)
	if err := os.WriteFile(nodePath, []byte("node"), 0644); err != nil {
		t.Fatalf("failed to create node placeholder: %v", err)
	}
	if err := os.WriteFile(npmCli, []byte("npm"), 0644); err != nil {
		t.Fatalf("failed to create npm cli placeholder: %v", err)
	}

	launcher := NewLauncher()
	npm := launcher.resolveNpmCommandForNode(nodePath)

	if npm.Command != nodePath {
		t.Fatalf("expected npm command to be portable node %q, got %q", nodePath, npm.Command)
	}
	if len(npm.Args) == 0 || npm.Args[0] != npmCli {
		t.Fatalf("expected first npm arg to be npm cli %q, got %#v", npmCli, npm.Args)
	}
}

func TestNodeCommandEnvironmentPrependsPortableNodeAndRemovesNodeOptions(t *testing.T) {
	nodeDir := filepath.Join(t.TempDir(), "runtime", "node")
	nodeName := "node"
	if runtime.GOOS == "windows" {
		nodeName = "node.exe"
	}
	nodePath := filepath.Join(nodeDir, nodeName)

	env := nodeCommandEnvironment([]string{
		"NODE_OPTIONS=--require bad.js",
		"NPM_CONFIG_NODE_OPTIONS=--require bad.js",
		"Path=C:\\OtherTools",
	}, nodePath)

	for _, entry := range env {
		upper := strings.ToUpper(entry)
		if strings.HasPrefix(upper, "NODE_OPTIONS=") || strings.HasPrefix(upper, "NPM_CONFIG_NODE_OPTIONS=") {
			t.Fatalf("node option leaked into child environment: %s", entry)
		}
	}

	pathValue := ""
	for _, entry := range env {
		key, value, ok := strings.Cut(entry, "=")
		if ok && strings.EqualFold(key, "Path") {
			pathValue = value
			break
		}
	}
	if pathValue == "" {
		t.Fatal("expected path entry in environment")
	}
	if got := strings.Split(pathValue, string(os.PathListSeparator))[0]; got != nodeDir {
		t.Fatalf("expected node dir to be first path entry, got %q from %q", got, pathValue)
	}
}

func TestLauncherStatusPayloadIncludesExternallyDetectedServer(t *testing.T) {
	port, closeServer := startLauncherHealthTestServer(t, 4343, "LTTH - Pup Cids little TikTool Helper")
	defer closeServer()

	launcher := NewLauncher()
	launcher.exeDir = t.TempDir()
	launcher.preferredPort = port

	payload := launcher.statusPayload()

	if payload["serverRunning"] != true {
		t.Fatalf("expected externally detected server to be reported as running, got %#v", payload["serverRunning"])
	}
	if payload["serverPort"] != port {
		t.Fatalf("expected serverPort %d, got %#v", port, payload["serverPort"])
	}
	if payload["vacuumAvailable"] != false {
		t.Fatalf("expected VACUUM to be unavailable while external server is running, got %#v", payload["vacuumAvailable"])
	}
}

func TestLauncherStatusPayloadDoesNotRunHeavyDiagnostics(t *testing.T) {
	launcher := NewLauncher()
	launcher.exeDir = t.TempDir()
	launcher.preferredPort = 3000

	payload := launcher.statusPayload()
	if _, ok := payload["diagnostics"]; ok {
		t.Fatal("statusPayload must not include diagnostics because status is polled frequently")
	}
}

func TestWindowsConsoleCommandsAreHidden(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows console-window behavior only applies on Windows")
	}

	cmd := hiddenCommand("netstat", "-ano")
	if cmd.SysProcAttr == nil {
		t.Fatal("hiddenCommand should set SysProcAttr on Windows")
	}
	if cmd.SysProcAttr.CreationFlags&createNoWindow == 0 {
		t.Fatalf("hiddenCommand should set CREATE_NO_WINDOW, flags=%#x", cmd.SysProcAttr.CreationFlags)
	}
}

func TestRepairMojibakeTextRestoresCommonLauncherText(t *testing.T) {
	input := "PrÃ¼fe Ã„nderungen âœ… âš ï¸"
	got := repairMojibakeText(input)
	want := "Prüfe Änderungen ✅ ⚠️"
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestLauncherTranslationFallbacksCoverTemplateKeys(t *testing.T) {
	launcher := NewLauncher()
	launcher.locale = "de"
	launcher.translations = map[string]interface{}{}

	requiredKeys := []string{
		"app_name",
		"profile.title",
		"profile.no_profiles",
		"tabs.changelog",
		"tabs.api_keys",
		"tabs.community",
		"tabs.logging",
		"status.progress",
		"status.initializing",
		"changelog.title",
		"changelog.loading",
		"changelog.error",
		"api_keys.title",
		"api_keys.intro",
		"api_keys.mandatory_warning",
		"api_keys.fallback_warning",
		"api_keys.elevenlabs.description",
		"api_keys.openai.description",
		"api_keys.siliconflow.description",
		"api_keys.fishAudio.description",
		"community.title",
		"community.intro",
		"community.help_appreciated",
		"community.links.repo",
		"community.links.discussions",
		"community.links.issues",
		"community.links.discord",
		"community.contribute",
		"community.contribute_text",
		"footer.powered_by",
		"theme.label",
		"theme.daymode",
		"theme.nightmode",
		"theme.highcontrast",
		"options.keep_open",
		"options.keep_open_hint",
		"options.open_app",
		"options.app_not_ready",
		"options.app_ready",
		"logs.title",
		"logs.intro",
		"logs.loading",
		"logs.empty",
		"logs.error",
	}

	for _, key := range requiredKeys {
		got := launcher.getTranslation(key)
		if got == "" || got == key {
			t.Fatalf("missing launcher translation fallback for %q, got %q", key, got)
		}
	}
}

func TestLauncherSettingsRoundTripAndDefaults(t *testing.T) {
	launcher := NewLauncher()
	launcher.exeDir = t.TempDir()

	settings := launcher.loadSettings()
	if settings.Locale != "de" || settings.Theme != "night" || settings.PreferredPort != 3000 {
		t.Fatalf("unexpected default settings: %#v", settings)
	}
	if !settings.KeepLauncherOpen {
		t.Fatal("launcher should keep open by default")
	}
	if settings.UpdateChannel != updateChannelStable {
		t.Fatalf("launcher should default to stable update channel, got %q", settings.UpdateChannel)
	}

	settings.Locale = "en"
	settings.Theme = "day"
	settings.PreferredPort = 4321
	settings.KeepLauncherOpen = false
	settings.SafeMode = true
	settings.UpdateChannel = updateChannelBeta
	settings.FirstRunComplete = true
	if err := launcher.saveSettings(settings); err != nil {
		t.Fatalf("saveSettings failed: %v", err)
	}

	loaded := launcher.loadSettings()
	if loaded.Locale != "en" || loaded.Theme != "day" || loaded.PreferredPort != 4321 ||
		loaded.KeepLauncherOpen || !loaded.SafeMode || loaded.UpdateChannel != updateChannelBeta || !loaded.FirstRunComplete {
		t.Fatalf("settings did not round trip: %#v", loaded)
	}
}

func TestCollectDiagnosticsReportsCoreLauncherHealth(t *testing.T) {
	launcher := NewLauncher()
	launcher.exeDir = t.TempDir()
	launcher.appDir = filepath.Join(launcher.exeDir, "app")
	launcher.configDir = filepath.Join(launcher.exeDir, "config")
	launcher.userConfigsDir = filepath.Join(launcher.configDir, "user_configs")
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to reserve test port: %v", err)
	}
	_, portText, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		listener.Close()
		t.Fatalf("failed to split test port: %v", err)
	}
	freePort, err := strconv.Atoi(portText)
	listener.Close()
	if err != nil {
		t.Fatalf("failed to parse test port: %v", err)
	}
	launcher.preferredPort = freePort
	nodePath, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node executable not available for diagnostics test")
	}
	launcher.nodePath = nodePath
	launcher.selectedProfile = "pupcid"
	if err := os.MkdirAll(filepath.Join(launcher.appDir, "node_modules", "express"), 0755); err != nil {
		t.Fatalf("failed to create fake node_modules: %v", err)
	}
	if err := os.MkdirAll(launcher.userConfigsDir, 0755); err != nil {
		t.Fatalf("failed to create fake user config dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(launcher.userConfigsDir, "pupcid.db"), []byte("db"), 0644); err != nil {
		t.Fatalf("failed to create fake profile db: %v", err)
	}

	items := launcher.collectDiagnostics()
	byID := map[string]DiagnosticItem{}
	for _, item := range items {
		byID[item.ID] = item
	}

	for _, id := range []string{"node", "dependencies", "preferred_port", "profile", "database"} {
		item, ok := byID[id]
		if !ok {
			t.Fatalf("diagnostic item %q missing from %#v", id, items)
		}
		if id == "node" && item.Status == diagnosticWarning {
			continue
		}
		if item.Status != diagnosticOK {
			t.Fatalf("expected diagnostic %q to be ok, got %#v", id, item)
		}
	}
}

func TestProfileBackupIsCreatedBeforeMaintenance(t *testing.T) {
	launcher := NewLauncher()
	launcher.exeDir = t.TempDir()
	launcher.configDir = filepath.Join(launcher.exeDir, "config")
	launcher.userConfigsDir = filepath.Join(launcher.configDir, "user_configs")
	if err := os.MkdirAll(launcher.userConfigsDir, 0755); err != nil {
		t.Fatalf("failed to create user config dir: %v", err)
	}
	dbPath := filepath.Join(launcher.userConfigsDir, "pupcid.db")
	if err := os.WriteFile(dbPath, []byte("profile database"), 0644); err != nil {
		t.Fatalf("failed to create profile db: %v", err)
	}

	backupPath, err := launcher.createProfileBackup("pupcid", "vacuum")
	if err != nil {
		t.Fatalf("createProfileBackup failed: %v", err)
	}
	data, err := os.ReadFile(backupPath)
	if err != nil {
		t.Fatalf("failed to read backup: %v", err)
	}
	if string(data) != "profile database" {
		t.Fatalf("backup content mismatch: %q", string(data))
	}
	if !strings.Contains(backupPath, filepath.Join("profile-backups", "pupcid")) {
		t.Fatalf("backup should live in profile-backups/pupcid, got %s", backupPath)
	}
}

func TestPluginFailureLinesAreClassifiedByPluginID(t *testing.T) {
	logText := strings.Join([]string{
		"2026-04-30 [error] Plugin soundboard init() failed: missing file",
		"2026-04-30 [error] Failed to require plugin entry file C:/app/plugins/quiz-show/main.js: syntax error",
		"2026-04-30 [error] unrelated backend error",
	}, "\n")

	failures := classifyPluginFailures(logText)
	if len(failures) != 2 {
		t.Fatalf("expected 2 plugin failures, got %#v", failures)
	}
	if failures[0].PluginID != "soundboard" || failures[1].PluginID != "quiz-show" {
		t.Fatalf("unexpected plugin IDs: %#v", failures)
	}
}

func TestSelectReleaseForUpdateChannel(t *testing.T) {
	releases := []GitHubRelease{
		{TagName: "launcher-v1.3.25", Prerelease: false, ZipballURL: "https://example.invalid/launcher.zip"},
		{TagName: "v1.4.0-beta.2", Prerelease: true, ZipballURL: "https://example.invalid/beta.zip"},
		{TagName: "v1.3.21", Prerelease: false, ZipballURL: "https://example.invalid/stable.zip"},
	}

	stable, err := selectReleaseForChannel(releases, updateChannelStable)
	if err != nil {
		t.Fatalf("stable release selection failed: %v", err)
	}
	if stable.TagName != "v1.3.21" {
		t.Fatalf("expected stable release v1.3.21, got %s", stable.TagName)
	}

	beta, err := selectReleaseForChannel(releases, updateChannelBeta)
	if err != nil {
		t.Fatalf("beta release selection failed: %v", err)
	}
	if beta.TagName != "v1.4.0-beta.2" {
		t.Fatalf("expected beta release v1.4.0-beta.2, got %s", beta.TagName)
	}

	if _, err := selectReleaseForChannel(releases, updateChannelLocal); err == nil {
		t.Fatal("local snapshot channel must not select a network release")
	}
}

func TestPruneUpdateBackupsKeepsNewestTwo(t *testing.T) {
	backupRoot := t.TempDir()
	want := map[string][]byte{
		"2026-07-05_10-00-00-v1.3.20": nil,
		"2026-07-06_10-00-00-v1.3.21": nil,
		"2026-07-07_10-00-00-v1.3.22": nil,
	}
	for name := range want {
		appDir := filepath.Join(backupRoot, name, "app")
		if err := os.MkdirAll(appDir, 0755); err != nil {
			t.Fatalf("failed to create backup %s: %v", name, err)
		}
		want[name] = []byte("synthetic backup payload: " + name)
		if err := os.WriteFile(filepath.Join(appDir, "fixture.txt"), want[name], 0600); err != nil {
			t.Fatalf("failed to write backup fixture %s: %v", name, err)
		}
	}

	err := pruneUpdateBackups(backupRoot, 2)
	if err == nil || !strings.Contains(err.Error(), "no backups removed") {
		t.Fatalf("expected fail-closed pruning error, got %v", err)
	}

	entries, err := os.ReadDir(backupRoot)
	if err != nil {
		t.Fatalf("failed to read backup root: %v", err)
	}
	if len(entries) != len(want) {
		t.Fatalf("expected all %d backups to remain, got %d", len(want), len(entries))
	}
	for _, entry := range entries {
		name := entry.Name()
		payload, ok := want[name]
		if !ok || !entry.IsDir() {
			t.Fatalf("unexpected backup entry after fail-closed pruning: %q", name)
		}
		got, err := os.ReadFile(filepath.Join(backupRoot, name, "app", "fixture.txt"))
		if err != nil {
			t.Fatalf("backup payload %s was not preserved: %v", name, err)
		}
		if !bytes.Equal(got, payload) {
			t.Fatalf("backup payload %s changed: got %q, want %q", name, got, payload)
		}
	}
}

func TestNodeVersionRecommendationUsesSemverRange(t *testing.T) {
	cases := []struct {
		version string
		status  string
	}{
		{"v16.20.2", diagnosticError},
		{"v18.19.0", diagnosticOK},
		{"v22.14.0", diagnosticOK},
		{"v24.13.0", diagnosticWarning},
		{"not-a-version", diagnosticError},
	}

	for _, tc := range cases {
		got := nodeVersionDiagnostic(tc.version)
		if got.Status != tc.status {
			t.Fatalf("nodeVersionDiagnostic(%q) status = %s, expected %s: %#v", tc.version, got.Status, tc.status, got)
		}
	}
}

func TestShouldUseGlobalNodeVersionRejectsTooNewRuntime(t *testing.T) {
	cases := []struct {
		version string
		want    bool
	}{
		{"v18.19.0", true},
		{"v22.14.0", true},
		{"v24.16.0", false},
		{"v16.20.2", false},
		{"unknown", false},
	}

	for _, tc := range cases {
		if got := shouldUseGlobalNodeVersion(tc.version); got != tc.want {
			t.Fatalf("shouldUseGlobalNodeVersion(%q) = %v, expected %v", tc.version, got, tc.want)
		}
	}
}
