package bridge

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"

	"vivazipline/internal/engine"
)

const (
	nmHostName   = "app.vivazipline.host"
	firefoxExtID = "vivazipline@vivazipline.dev"
	nmMaxOut     = 1 << 20
	nmMaxIn      = 64 << 20
)

var chromeExtIDs = func() []string {
	ids := []string{"oogcbnoijbeekgjdkkjcbdbnhhjjbalf"}
	if extra := strings.TrimSpace(os.Getenv("VIVAZIPLINE_CHROME_EXT_IDS")); extra != "" {
		for _, part := range strings.Split(extra, ",") {
			if id := strings.TrimSpace(part); id != "" {
				ids = append(ids, id)
			}
		}
	}
	return ids
}()

// NativeHostCaller reports the browser extension origin/id when started as a native messaging host.
func NativeHostCaller(args []string) (string, bool) {
	if len(args) >= 1 && strings.HasPrefix(args[0], "chrome-extension://") {
		return args[0], true
	}
	if len(args) >= 2 && args[1] == firefoxExtID {
		return args[1], true
	}
	return "", false
}

type hostReq struct {
	ID      int64           `json:"id"`
	Path    string          `json:"path"`
	Body    json.RawMessage `json:"body,omitempty"`
	Timeout int             `json:"timeout,omitempty"`
	Start   bool            `json:"start,omitempty"`
	Ver     string          `json:"ver,omitempty"`
	MinApp  string          `json:"minApp,omitempty"`
	Leave   bool            `json:"leave,omitempty"`
}

type nativeHost struct {
	in       io.Reader
	out      io.Writer
	dir      string
	origin   string
	launch   func() error
	startFor time.Duration
	waitSecs int
	idleFor  time.Duration

	outMu    sync.Mutex
	mu       sync.Mutex
	app      *engine.AppLink
	launched time.Time
	ver      string
	minApp   string
	gen      int64
	leave    bool
	busy     int
	active   time.Time
}

var errTooLarge = errors.New("the reply is too large for the browser")
var hostPathRe = regexp.MustCompile(`^[a-z]{1,24}$`)

// RunNativeHostMain runs the stdin/stdout native messaging host loop.
func RunNativeHostMain(origin string) int {
	exe, err := os.Executable()
	if err != nil {
		return 1
	}
	h := &nativeHost{
		in: os.Stdin, out: os.Stdout, dir: engine.AppDataDir(), origin: origin,
		startFor: 10 * time.Second, waitSecs: 25, gen: -1, idleFor: 5 * time.Second,
		launch: func() error { return startFromHost(exec.Command(exe, "--nowindow")) },
	}
	if h.run(context.Background()) != nil {
		return 1
	}
	return 0
}

func (h *nativeHost) run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	h.mu.Lock()
	h.active = time.Now()
	h.mu.Unlock()
	h.send(map[string]any{"type": "hello", "host": engine.AppVersion})
	leave := make(chan struct{}, 1)
	go h.wakeLoop(ctx, leave)
	msgs, errs := make(chan []byte), make(chan error, 1)
	go func() {
		for {
			b, err := readNativeMsg(h.in)
			if err != nil {
				errs <- err
				return
			}
			select {
			case msgs <- b:
			case <-ctx.Done():
				return
			}
		}
	}()
	take := func(b []byte) {
		var req hostReq
		if json.Unmarshal(b, &req) != nil || req.ID == 0 {
			return
		}
		h.mu.Lock()
		h.busy++
		h.active = time.Now()
		h.mu.Unlock()
		go func() {
			defer func() {
				h.mu.Lock()
				h.busy--
				h.active = time.Now()
				h.mu.Unlock()
			}()
			h.handle(ctx, req)
		}()
	}
	for {
		select {
		case b := <-msgs:
			take(b)
		case err := <-errs:
			if err == io.EOF {
				return nil
			}
			return err
		case <-leave:
			select {
			case b := <-msgs:
				take(b)
			default:
				h.mu.Lock()
				idle := h.busy == 0 && time.Since(h.active) >= h.idleFor
				h.mu.Unlock()
				if idle {
					return nil
				}
			}
		}
	}
}

func readNativeMsg(r io.Reader) ([]byte, error) {
	var n [4]byte
	if _, err := io.ReadFull(r, n[:]); err != nil {
		return nil, err
	}
	size := binary.NativeEndian.Uint32(n[:])
	if size > nmMaxIn {
		return nil, fmt.Errorf("a message of %d bytes is too large", size)
	}
	b := make([]byte, size)
	if _, err := io.ReadFull(r, b); err != nil {
		return nil, io.ErrUnexpectedEOF
	}
	return b, nil
}

func (h *nativeHost) send(v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if len(b) > nmMaxOut {
		return errTooLarge
	}
	msg := make([]byte, 4+len(b))
	binary.NativeEndian.PutUint32(msg, uint32(len(b)))
	copy(msg[4:], b)
	h.outMu.Lock()
	defer h.outMu.Unlock()
	_, err = h.out.Write(msg)
	return err
}

func (h *nativeHost) handle(ctx context.Context, req hostReq) {
	reply := map[string]any{"id": req.ID}
	if !hostPathRe.MatchString(req.Path) || req.Path == "cli" || req.Path == "wait" || req.Path == "pair" {
		reply["status"], reply["error"] = 400, "not an extension request"
		h.send(reply)
		return
	}
	h.mu.Lock()
	h.ver, h.minApp = clip(req.Ver, 20), clip(req.MinApp, 20)
	h.leave = h.leave || req.Leave
	h.mu.Unlock()
	start := req.Start
	a, err := h.appFor(req.ID, start)
	if err != nil {
		reply["status"], reply["error"] = 0, err.Error()
		h.send(reply)
		return
	}
	method, body := "GET", []byte(nil)
	if len(req.Body) > 0 && string(req.Body) != "null" {
		method, body = "POST", req.Body
	}
	timeout := time.Duration(req.Timeout) * time.Millisecond
	if timeout < time.Second || timeout > 2*time.Minute {
		timeout = time.Minute
	}
	res, err := a.DoCtx(ctx, method, "api/ext/"+req.Path, body, h.headers(), timeout, true)
	if err != nil && !errors.Is(err, engine.ErrNotZipline) && ctx.Err() == nil {
		h.dropApp(a)
		if _, ferr := engine.FindApp(h.dir); ferr != nil {
			if a, err = h.appFor(req.ID, start); err == nil {
				res, err = a.DoCtx(ctx, method, "api/ext/"+req.Path, body, h.headers(), timeout, true)
			}
		}
	}
	if err != nil {
		h.dropApp(a)
		reply["status"], reply["error"] = 0, err.Error()
		h.send(reply)
		return
	}
	data, _ := io.ReadAll(io.LimitReader(res.Body, nmMaxOut+1))
	res.Body.Close()
	reply["status"], reply["app"], reply["minExt"] = res.StatusCode, res.Header.Get("X-Zipline-Version"), res.Header.Get("X-Zipline-Min-Ext")
	if json.Valid(data) {
		reply["body"] = json.RawMessage(data)
	}
	if h.send(reply) == errTooLarge {
		h.send(map[string]any{"id": req.ID, "status": 0, "error": errTooLarge.Error()})
	}
}

func (h *nativeHost) headers() http.Header {
	h.mu.Lock()
	defer h.mu.Unlock()
	hdr := http.Header{}
	hdr.Set("X-Zipline-Via", "native")
	hdr.Set("X-Zipline-Ext-Origin", h.origin)
	if h.ver != "" {
		hdr.Set("X-Zipline-Ext-Version", h.ver)
	}
	if h.minApp != "" {
		hdr.Set("X-Zipline-Min-App", h.minApp)
	}
	return hdr
}

func (h *nativeHost) appFor(id int64, start bool) (*engine.AppLink, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.app != nil {
		return h.app, nil
	}
	if a, err := engine.FindApp(h.dir); err == nil {
		h.app = a
		return a, nil
	} else if !start || h.launch == nil {
		return nil, err
	}
	h.send(map[string]any{"id": id, "type": "starting"})
	if time.Since(h.launched) > h.startFor {
		if err := h.launch(); err != nil {
			return nil, fmt.Errorf("couldn't start Zipline: %v", err)
		}
		h.launched = time.Now()
	}
	a, err := engine.WaitApp(h.dir, h.startFor)
	if err != nil {
		return nil, errors.New("Zipline didn't start in time")
	}
	h.app, h.launched = a, time.Time{}
	return a, nil
}

func (h *nativeHost) dropApp(a *engine.AppLink) {
	h.mu.Lock()
	if h.app == a {
		h.app = nil
	}
	h.mu.Unlock()
}

func (h *nativeHost) wakeLoop(ctx context.Context, leave chan<- struct{}) {
	pause := func(d time.Duration) {
		select {
		case <-ctx.Done():
		case <-time.After(d):
		}
	}
	for ctx.Err() == nil {
		h.mu.Lock()
		a := h.app
		h.mu.Unlock()
		if a == nil {
			found, err := engine.FindApp(h.dir)
			if err != nil {
				h.mu.Lock()
				idle := h.leave && h.idleFor > 0 && h.busy == 0 && time.Since(h.active) >= h.idleFor
				h.mu.Unlock()
				if idle {
					select {
					case leave <- struct{}{}:
					default:
					}
				}
				every := 2 * time.Second
				if h.idleFor > 0 {
					every = min(every, h.idleFor/4)
				}
				pause(every)
				continue
			}
			h.mu.Lock()
			if h.app == nil {
				h.app = found
			}
			a = h.app
			h.mu.Unlock()
			h.send(map[string]any{"type": "wake"})
		}
		res, err := a.DoCtx(ctx, "GET", fmt.Sprintf("api/ext/wait?t=%d&gen=%d", h.waitSecs, h.gen), nil, h.headers(), time.Duration(h.waitSecs+10)*time.Second, true)
		if err != nil {
			h.dropApp(a)
			pause(time.Second)
			continue
		}
		var out struct {
			Wake bool  `json:"wake"`
			Gen  int64 `json:"gen"`
		}
		json.NewDecoder(io.LimitReader(res.Body, 4096)).Decode(&out)
		res.Body.Close()
		if res.StatusCode != 200 {
			pause(2 * time.Second)
			continue
		}
		h.mu.Lock()
		h.active = time.Now()
		h.mu.Unlock()
		h.gen = out.Gen
		if out.Wake {
			h.send(map[string]any{"type": "wake"})
		}
	}
}
