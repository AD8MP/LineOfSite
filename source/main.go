// LineofSight.exe — ham radio line-of-sight planner.
//
// The planner itself is the embedded web page (LineofSight.html). This program
// serves it on a private localhost port and opens it in its own Edge app window.
// The page pings the program every few seconds; when the window is closed the
// pings stop and the program exits. Starting it again while it is already
// running just opens another window on the running instance.
package main

import (
	_ "embed"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

//go:embed LineofSight.html
var page string

// A fixed port keeps the page's origin stable, so saved inputs (localStorage) survive restarts.
const port = 48173

const heartbeat = `<script>
(()=>{const ping=()=>fetch('/ping',{cache:'no-store'}).catch(()=>{});ping();setInterval(ping,3000);
addEventListener('pagehide',()=>{try{navigator.sendBeacon('/bye')}catch(e){}});})();
</script>
</body>`

var (
	mu       sync.Mutex
	lastSeen = time.Now()
	byeAt    time.Time
)

func touch() { mu.Lock(); lastSeen = time.Now(); byeAt = time.Time{}; mu.Unlock() }

func main() {
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	url := "http://" + addr + "/"

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		// Probably already running: if so, just open another window on it.
		c := http.Client{Timeout: 2 * time.Second}
		if r, e := c.Get(url + "ping"); e == nil && r.Header.Get("X-App") == "LineofSight" {
			r.Body.Close()
			openWindow(url)
			return
		}
		fatal(fmt.Sprintf("Could not start: port %d is in use by another program.\n\n%v", port, err))
	}

	html := strings.Replace(page, "</body>", heartbeat, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		touch()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		fmt.Fprint(w, html)
	})
	mux.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		touch()
		w.Header().Set("X-App", "LineofSight")
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/bye", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		byeAt = time.Now()
		mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
	})
	go http.Serve(ln, mux)

	openWindow(url)

	// Exit shortly after the last window closes. Browsers slow timers in
	// minimised windows to about once a minute, hence the long idle limit.
	for range time.Tick(time.Second) {
		mu.Lock()
		closed := !byeAt.IsZero() && time.Since(byeAt) > 8*time.Second
		idle := time.Since(lastSeen) > 150*time.Second
		mu.Unlock()
		if closed || idle {
			os.Exit(0)
		}
	}
}

// openWindow opens url in an app-style window: Edge, then Chrome, then the default browser.
func openWindow(url string) {
	var cands []string
	for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles", "LocalAppData"} {
		base := os.Getenv(env)
		if base == "" {
			continue
		}
		cands = append(cands,
			filepath.Join(base, `Microsoft\Edge\Application\msedge.exe`),
			filepath.Join(base, `Google\Chrome\Application\chrome.exe`))
	}
	for _, exe := range cands {
		if _, err := os.Stat(exe); err == nil {
			if exec.Command(exe, "--app="+url, "--window-size=1400,900").Start() == nil {
				return
			}
		}
	}
	if exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start() != nil {
		fatal("Could not open a browser window. Open this address in your browser:\n" + url)
	}
}

func fatal(msg string) {
	t, _ := syscall.UTF16PtrFromString("Line-of-sight planner")
	m, _ := syscall.UTF16PtrFromString(msg)
	syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), 0x10)
	os.Exit(1)
}
