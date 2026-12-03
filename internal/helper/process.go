package helper

import (
	"errors"
	"os"
	"os/exec"
	"sync"
)

// Process владеет исключительно встроенным тестовым помощником своего EXE.
type Process struct {
	mu         sync.Mutex
	cmd        *exec.Cmd
	done       chan struct{}
	executable string
	args       []string
}

// New фиксирует путь текущей программы; пользовательские пути/аргументы не принимаются.
func New() (*Process, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	return &Process{executable: exe, args: []string{"--demo-helper"}}, nil
}

// Start запускает один безопасный дочерний процесс и возвращает его PID.
func (p *Process) Start() (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.cmd != nil {
		select {
		case <-p.done:
			p.cmd = nil
		default:
			return 0, errors.New("помощник уже запущен")
		}
	}
	cmd := exec.Command(p.executable, p.args...)
	if err := cmd.Start(); err != nil {
		return 0, err
	}
	p.cmd = cmd
	p.done = make(chan struct{})
	done := p.done
	go func() { _ = cmd.Wait(); close(done) }()
	return cmd.Process.Pid, nil
}

// Stop завершает только процесс, созданный данным объектом.
func (p *Process) Stop() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.cmd == nil {
		return nil
	}
	select {
	case <-p.done:
	default:
		if err := p.cmd.Process.Kill(); err != nil && !errors.Is(err, os.ErrProcessDone) {
			return err
		}
		<-p.done
	}
	p.cmd = nil
	return nil
}

// Running проверяет состояние своего процесса, не перечисляя чужие процессы.
func (p *Process) Running() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.cmd == nil {
		return false
	}
	select {
	case <-p.done:
		return false
	default:
		return true
	}
}
