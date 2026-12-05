package main

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"runtime"
	"time"

	"vivazipline/internal/bridge"
	"vivazipline/internal/engine"
	"vivazipline/internal/uiapp"
)

func init() {
	if runtime.GOOS == "darwin" {
		runtime.LockOSThread()
	}
}

func main() {
	if origin, ok := bridge.NativeHostCaller(os.Args[1:]); ok {
		os.Exit(bridge.RunNativeHostMain(origin))
	}
	if len(os.Args) == 2 && os.Args[1] == "--unregister" {
		bridge.UnregisterCopy()
		return
	}

	req, err := engine.ParseCLI(os.Args[1:], runtime.GOOS == "windows")
	if err != nil {
		engine.CLIMessage("VivaZipline: "+err.Error()+"\n\n"+engine.CLIUsage, true)
		os.Exit(2)
	}
	if req.Help {
		engine.CLIMessage(engine.CLIUsage, false)
		return
	}
	if req.Version {
		engine.CLIMessage(engine.VersionText(), false)
		return
	}

	dataDir := engine.AppDataDir()
	_ = engine.MakePrivateDir(dataDir)

	lock, err := engine.LockInstance(dataDir)
	if errors.Is(err, engine.ErrLocked) {
		os.Exit(engine.SendToRunning(req))
	}

	var ln net.Listener
	port := engine.DefaultPort()
	if lock == nil {
		if ln, err = net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port)); err != nil {
			os.Exit(engine.SendToRunning(req))
		}
	} else if ln, port, err = engine.ListenApp(); err != nil {
		engine.CLIMessage("VivaZipline: "+err.Error(), true)
		os.Exit(1)
	}

	if !req.Empty() || req.Quit {
		ln.Close()
		lock.ReleaseLock()
		os.Exit(engine.RunWithoutApp(req))
	}

	_ = engine.OpenLog(dataDir)
	engine.SetupCrashOutput(dataDir)

	mgr := engine.NewManager(dataDir)
	srv := bridge.NewServer(mgr, port, func() {
		mgr.Shutdown()
		os.Exit(0)
	})
	hs := &http.Server{Handler: srv.Handler(), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		_ = hs.Serve(ln)
	}()

	if err := engine.WriteRunFile(dataDir, port, os.Getpid(), srv.Token()); err != nil {
		engine.Logf("couldn't write run.json: %v", err)
	}
	go bridge.RegisterNativeHost(dataDir)
	mgr.StartBackgroundLoops()
	go engine.StartClipboardMonitor(mgr)

	silentOnly := !req.Empty() && (req.Silent || len(req.URLs) == 0)
	if !req.Empty() {
		if _, err := mgr.ApplyCLI(req); err != nil {
			engine.CLIMessage(engine.CLIPrefix(err.Error()), true)
		}
	}

	startHidden := req.NoWindow || silentOnly
	if err := uiapp.Run(mgr, srv, startHidden); err != nil {
		fmt.Fprintln(os.Stderr, "VivaZipline UI error:", err)
		mgr.Shutdown()
	}

	_ = hs.Close()
	engine.RemoveRunFile(dataDir, os.Getpid())
	engine.Logf("VivaZipline stopped")
	engine.CloseLog()
	lock.ReleaseLock()
}
