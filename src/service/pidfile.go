package service

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
)

// PIDFile holds an exclusively locked PID file descriptor for a running service instance.
// @brief Manage a flock-locked PID file across the service lifetime.
// @details Keeps the locked file descriptor open until Release verifies identity via os.SameFile.
// @satisfies DES-105 DES-110 REQ-062
type PIDFile struct {
	path string
	file *os.File
	pid  int
}

// AcquirePIDFile creates parent directories, locks path with non-blocking flock, and writes pid.
// @brief Acquire an exclusive PID file lock and persist the decimal PID.
// @details Rejects duplicate running instances on EWOULDBLOCK/EAGAIN; overwrites stale PID files and fsyncs.
// @param path Filesystem path of the PID file.
// @param pid Process ID to record (uses os.Getpid() when <= 0).
// @return Locked PIDFile handle or an error if another instance holds the lock.
// @satisfies CTN-014 DES-110 REQ-062
func AcquirePIDFile(path string, pid int) (*PIDFile, error) {
	if pid <= 0 {
		pid = os.Getpid()
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, fmt.Errorf("create pid directory: %w", err)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return nil, fmt.Errorf("open pid file %s: %w", path, err)
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) || errors.Is(err, syscall.EAGAIN) {
			return nil, fmt.Errorf("pid file %s is already locked by another running instance", path)
		}
		return nil, fmt.Errorf("lock pid file %s: %w", path, err)
	}
	if err := f.Truncate(0); err != nil {
		_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		_ = f.Close()
		return nil, fmt.Errorf("truncate pid file %s: %w", path, err)
	}
	if _, err := f.Seek(0, 0); err != nil {
		_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		_ = f.Close()
		return nil, fmt.Errorf("seek pid file %s: %w", path, err)
	}
	if _, err := f.WriteString(strconv.Itoa(pid) + "\n"); err != nil {
		_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		_ = f.Close()
		return nil, fmt.Errorf("write pid file %s: %w", path, err)
	}
	if err := f.Sync(); err != nil {
		_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		_ = f.Close()
		return nil, fmt.Errorf("sync pid file %s: %w", path, err)
	}
	return &PIDFile{path: path, file: f, pid: pid}, nil
}

// Path returns the filesystem path of the PID file.
// @brief Return the PID file path.
// @details Complexity: O(1). Side effects: none.
// @return Filesystem path string.
// @satisfies DES-110
func (p *PIDFile) Path() string {
	if p == nil {
		return ""
	}
	return p.path
}

// PID returns the process ID written into the PID file.
// @brief Return the recorded PID.
// @details Complexity: O(1). Side effects: none.
// @return Integer PID.
// @satisfies DES-110
func (p *PIDFile) PID() int {
	if p == nil {
		return 0
	}
	return p.pid
}

// Release removes the PID file only if it still refers to the opened inode, then unlocks and closes it.
// @brief Safely remove and unlock the PID file on service exit.
// @details Compares os.File.Stat against os.Stat via os.SameFile before unlinking. Idempotent on repeated calls.
// @return Error if unlock or close fails.
// @satisfies DES-110 REQ-066 REQ-067
func (p *PIDFile) Release() error {
	if p == nil || p.file == nil {
		return nil
	}
	f := p.file
	p.file = nil

	var removeErr error
	openedInfo, err1 := f.Stat()
	pathInfo, err2 := os.Stat(p.path)
	if err1 == nil && err2 == nil && os.SameFile(openedInfo, pathInfo) {
		if err := os.Remove(p.path); err != nil && !errors.Is(err, os.ErrNotExist) {
			removeErr = err
		}
	}
	unlockErr := syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
	closeErr := f.Close()
	return errors.Join(removeErr, unlockErr, closeErr)
}
