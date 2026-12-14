package proxy

import (
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"sidecart/config"
	"sidecart/internal/api"
)

type NginxManagerService struct {
	mu        sync.Mutex
	appConfig *config.ApplicationConfig
	config    api.SidecartConfig
	cmd       *exec.Cmd
}

func NewNginxManagerService(appConfig *config.ApplicationConfig) *NginxManagerService {
	return &NginxManagerService{appConfig: appConfig}
}

func (s *NginxManagerService) ApplyConfig(cfg api.SidecartConfig) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.config = cfg

	model, err := buildModel(s.appConfig, cfg)
	if err != nil {
		return err
	}
	rendered, err := render(model)
	if err != nil {
		return err
	}
	if err := s.applyRendered(rendered); err != nil {
		return err
	}
	return s.startOrReload()
}

func (s *NginxManagerService) applyRendered(rendered []byte) error {
	confDir := filepath.Dir(s.appConfig.NginxConfPath)
	if err := os.MkdirAll(confDir, 0o755); err != nil {
		return fmt.Errorf("create nginx conf dir: %w", err)
	}
	if err := os.MkdirAll(filepath.Join(s.appConfig.NginxPrefix, "logs"), 0o755); err != nil {
		return fmt.Errorf("create nginx logs dir: %w", err)
	}

	tmp, err := os.CreateTemp(confDir, "nginx.conf.*")
	if err != nil {
		return fmt.Errorf("create temp nginx config: %w", err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)

	if _, err := tmp.Write(rendered); err != nil {
		tmp.Close()
		return fmt.Errorf("write temp nginx config: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp nginx config: %w", err)
	}

	if err := s.validateConfig(tmpPath); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, s.appConfig.NginxConfPath); err != nil {
		return fmt.Errorf("replace nginx config: %w", err)
	}
	return nil
}

func (s *NginxManagerService) validateConfig(confPath string) error {
	cmd := exec.Command(s.appConfig.NginxBinary, "-t", "-c", confPath, "-p", s.appConfig.NginxPrefix)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("nginx config validation failed: %s", out)
	}
	return nil
}

func (s *NginxManagerService) startOrReload() error {
	if s.cmd == nil || s.cmd.Process == nil {
		return s.start()
	}
	if err := s.cmd.Process.Signal(syscall.SIGHUP); err != nil {
		log.Printf("nginx reload failed (%v), starting nginx", err)
		return s.start()
	}
	return nil
}

func (s *NginxManagerService) start() error {
	logDir := filepath.Join(s.appConfig.NginxPrefix, "logs")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		return fmt.Errorf("create nginx logs dir: %w", err)
	}

	cmd := exec.Command(s.appConfig.NginxBinary, "-c", s.appConfig.NginxConfPath, "-p", s.appConfig.NginxPrefix, "-g", "daemon off;")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start nginx: %w", err)
	}

	s.cmd = cmd
	go s.supervise(cmd)
	return nil
}

func (s *NginxManagerService) supervise(cmd *exec.Cmd) {
	err := cmd.Wait()
	if err == nil {
		return
	}
	log.Printf("nginx exited unexpectedly: %v", err)

	backoff := time.Second
	for {
		time.Sleep(backoff)

		s.mu.Lock()
		if s.cmd != cmd {
			s.mu.Unlock()
			return
		}
		restartErr := s.start()
		s.mu.Unlock()
		if restartErr == nil {
			return
		}

		log.Printf("nginx restart failed: %v", restartErr)
		if backoff < 30*time.Second {
			backoff *= 2
		}
	}
}

func (s *NginxManagerService) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.cmd == nil {
		return nil
	}
	cmd := s.cmd
	s.cmd = nil
	if cmd.Process == nil {
		return nil
	}
	err := cmd.Process.Signal(syscall.SIGTERM)
	if errors.Is(err, os.ErrProcessDone) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("stop nginx: %w", err)
	}
	return nil
}
