package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"

	"aris.study/pkg/arisstudy"
)

const (
	devPollInterval                   = 500 * time.Millisecond
	developmentGraphViewerPort        = "5174"
	developmentGraphViewerURL         = "http://127.0.0.1:" + developmentGraphViewerPort
	developmentProcessShutdownTimeout = 3 * time.Second
)

// devServe keeps Vite running for frontend HMR and restarts the Go backend
// whenever backend source or authored content changes.
func devServe(serveArgs []string) error {
	for _, arg := range serveArgs {
		if arg == "-h" || arg == "--help" {
			fmt.Println("usage: aris.study dev-serve [serve flags]\n\nruns the learner and graph-viewer development frontends and restarts the Go backend when backend source or authored content changes")
			return nil
		}
	}
	backendURL := "http://" + serveAddress(serveArgs)
	courseRoot := serveCourseRoot(serveArgs)
	greatWorksRoot := serveGreatWorksRoot(serveArgs)
	frontend := exec.Command("npm", "run", "dev:learn")
	frontend.Stdout = os.Stdout
	frontend.Stderr = os.Stderr
	frontend.Stdin = os.Stdin
	frontend.Env = append(os.Environ(), "ARIS_STUDY_API="+backendURL)
	frontend.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := frontend.Start(); err != nil {
		return fmt.Errorf("start Vite: %w", err)
	}
	defer stopProcessGroup(frontend)

	frontendDone := make(chan error, 1)
	go func() { frontendDone <- frontend.Wait() }()

	stamp, err := developmentSourceStamp(".", courseRoot, greatWorksRoot)
	if err != nil {
		return err
	}
	backend, backendDone, err := startDevelopmentBackend(serveArgs)
	if err != nil {
		return err
	}
	defer func() {
		if backend != nil {
			stopProcessGroup(backend)
		}
	}()

	fmt.Fprintf(os.Stderr, "development frontend: http://127.0.0.1:5173 (backend %s)\n", backendURL)
	ticker := time.NewTicker(devPollInterval)
	defer ticker.Stop()
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)

	for {
		select {
		case <-signals:
			return nil
		case err := <-frontendDone:
			if err == nil {
				return errors.New("Vite stopped unexpectedly")
			}
			return fmt.Errorf("Vite stopped: %w", err)
		case err := <-backendDone:
			backend = nil
			backendDone = nil
			if err != nil {
				fmt.Fprintf(os.Stderr, "backend stopped: %v; waiting for a backend source or authored content change\n", err)
			} else {
				fmt.Fprintln(os.Stderr, "backend stopped; waiting for a backend source or authored content change")
			}
		case <-ticker.C:
			nextStamp, stampErr := developmentSourceStamp(".", courseRoot, greatWorksRoot)
			if stampErr != nil {
				fmt.Fprintf(os.Stderr, "watch backend sources and authored content: %v\n", stampErr)
				continue
			}
			if nextStamp == stamp {
				continue
			}
			stamp = nextStamp
			fmt.Fprintln(os.Stderr, "Backend source or authored content changed; restarting backend...")
			if backend != nil {
				stopProcessGroup(backend)
				<-backendDone
			}
			backend, backendDone, err = startDevelopmentBackend(serveArgs)
			if err != nil {
				fmt.Fprintf(os.Stderr, "restart backend: %v\n", err)
				backend = nil
				backendDone = nil
			}
		}
	}
}

func startDevelopmentBackend(serveArgs []string) (*exec.Cmd, <-chan error, error) {
	command := exec.Command("go", developmentBackendArgs(serveArgs)...)
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	command.Stdin = os.Stdin
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := command.Start(); err != nil {
		return nil, nil, fmt.Errorf("start backend: %w", err)
	}
	done := make(chan error, 1)
	go func() { done <- command.Wait() }()
	return command, done, nil
}

func developmentBackendArgs(serveArgs []string) []string {
	return append([]string{"run", "./cmd/aris.study", "serve", "--graph-viewer"}, serveArgs...)
}

func startDevelopmentGraphViewer(backendURL string) (*exec.Cmd, <-chan error, error) {
	command := exec.Command(
		"npm", "run", "dev", "--workspace", "@aris.study/view-graph", "--",
		"--port", developmentGraphViewerPort,
		"--strictPort",
	)
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	command.Env = append(os.Environ(), "ARIS_STUDY_API="+backendURL)
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := command.Start(); err != nil {
		return nil, nil, fmt.Errorf("start graph viewer: %w", err)
	}
	done := make(chan error, 1)
	go func() { done <- command.Wait() }()
	return command, done, nil
}

func stopDevelopmentProcess(command *exec.Cmd, done <-chan error) {
	if command == nil {
		return
	}
	stopProcessGroup(command)
	if done == nil {
		return
	}
	select {
	case <-done:
	case <-time.After(developmentProcessShutdownTimeout):
		if command.Process != nil {
			_ = syscall.Kill(-command.Process.Pid, syscall.SIGKILL)
		}
		<-done
	}
}

func stopProcessGroup(command *exec.Cmd) {
	if command == nil || command.Process == nil {
		return
	}
	if err := syscall.Kill(-command.Process.Pid, syscall.SIGTERM); err != nil && !errors.Is(err, os.ErrProcessDone) {
		_ = command.Process.Kill()
	}
}

func serveAddress(args []string) string {
	for index, arg := range args {
		if strings.HasPrefix(arg, "--addr=") {
			return strings.TrimPrefix(arg, "--addr=")
		}
		if arg == "--addr" && index+1 < len(args) {
			return args[index+1]
		}
	}
	return "127.0.0.1:8080"
}

func serveCourseRoot(args []string) string {
	for index, arg := range args {
		if strings.HasPrefix(arg, "--courses=") {
			if value := strings.TrimPrefix(arg, "--courses="); value != "" {
				return value
			}
		}
		if arg == "--courses" && index+1 < len(args) {
			if value := args[index+1]; value != "" {
				return value
			}
		}
	}
	return arisstudy.DefaultCourseRoot
}

func serveGreatWorksRoot(args []string) string {
	for index, arg := range args {
		if strings.HasPrefix(arg, "--great-works=") {
			return strings.TrimPrefix(arg, "--great-works=")
		}
		if arg == "--great-works" && index+1 < len(args) {
			return args[index+1]
		}
	}
	return arisstudy.DefaultGreatWorksRoot
}

func developmentSourceStamp(root, courseRoot string, additionalContentRoots ...string) (string, error) {
	var entries []string
	for _, relativeRoot := range []string{"cmd", "pkg"} {
		directory := filepath.Join(root, relativeRoot)
		err := filepath.WalkDir(directory, func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() || filepath.Ext(path) != ".go" {
				return nil
			}
			info, err := entry.Info()
			if err != nil {
				return err
			}
			entries = append(entries, fmt.Sprintf("%s:%d:%d", path, info.Size(), info.ModTime().UnixNano()))
			return nil
		})
		if err != nil {
			return "", err
		}
	}
	for _, name := range []string{"go.mod", "go.sum"} {
		path := filepath.Join(root, name)
		info, err := os.Stat(path)
		if err != nil {
			return "", err
		}
		entries = append(entries, fmt.Sprintf("%s:%d:%d", path, info.Size(), info.ModTime().UnixNano()))
	}
	contentRoots := append([]string{courseRoot}, additionalContentRoots...)
	for _, contentRoot := range contentRoots {
		if strings.TrimSpace(contentRoot) == "" {
			continue
		}
		if !filepath.IsAbs(contentRoot) {
			contentRoot = filepath.Join(root, contentRoot)
		}
		err := filepath.WalkDir(contentRoot, func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() {
				if path != contentRoot && strings.HasPrefix(entry.Name(), ".") {
					return filepath.SkipDir
				}
				return nil
			}
			name := strings.ToLower(entry.Name())
			if filepath.Ext(name) != ".json" || strings.HasSuffix(name, ".source-map.json") || name == "builtin-baseline.json" {
				return nil
			}
			info, err := entry.Info()
			if err != nil {
				return err
			}
			entries = append(entries, fmt.Sprintf("%s:%d:%d", path, info.Size(), info.ModTime().UnixNano()))
			return nil
		})
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
	}
	sort.Strings(entries)
	return strings.Join(entries, "\n"), nil
}
