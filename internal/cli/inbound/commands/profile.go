package commands

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
)

// profileSession owns optional CPU and heap profile outputs for one command
// run. Empty paths disable the matching profile.
type profileSession struct {
	cpuFile *os.File
	memFile *os.File
}

// startProfiles opens the requested profile files and starts CPU profiling.
func startProfiles(cpuPath, memPath string) (*profileSession, error) {
	s := &profileSession{}
	if cpuPath != "" {
		f, err := os.Create(cpuPath) //nolint:gosec // profile path is supplied by the operator
		if err != nil {
			return nil, fmt.Errorf("create cpu profile %s: %w", cpuPath, err)
		}
		if err := pprof.StartCPUProfile(f); err != nil {
			_ = f.Close()
			return nil, fmt.Errorf("start cpu profile %s: %w", cpuPath, err)
		}
		s.cpuFile = f
	}
	if memPath != "" {
		f, err := os.Create(memPath) //nolint:gosec // profile path is supplied by the operator
		if err != nil {
			if s.cpuFile != nil {
				pprof.StopCPUProfile()
				_ = s.cpuFile.Close()
			}
			return nil, fmt.Errorf("create memory profile %s: %w", memPath, err)
		}
		s.memFile = f
	}
	return s, nil
}

// finish stops CPU profiling and writes the heap profile, if requested.
func (s *profileSession) finish() error {
	if s == nil {
		return nil
	}
	var errs []error
	if s.cpuFile != nil {
		pprof.StopCPUProfile()
		if err := s.cpuFile.Close(); err != nil {
			errs = append(errs, fmt.Errorf("close cpu profile: %w", err))
		}
	}
	if s.memFile != nil {
		runtime.GC()
		if err := pprof.WriteHeapProfile(s.memFile); err != nil {
			errs = append(errs, fmt.Errorf("write memory profile: %w", err))
		}
		if err := s.memFile.Close(); err != nil {
			errs = append(errs, fmt.Errorf("close memory profile: %w", err))
		}
	}
	return errors.Join(errs...)
}
