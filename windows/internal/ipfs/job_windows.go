//go:build windows

package ipfs

import (
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	daemonJobOnce   sync.Once
	daemonJobHandle windows.Handle
)

// ensureDaemonJob creates a Windows Job Object configured with
// JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE so the OS kernel guarantees every spawned
// Kubo daemon terminates automatically when the Kinpage process exits.
func ensureDaemonJob() windows.Handle {
	daemonJobOnce.Do(func() {
		job, err := windows.CreateJobObject(nil, nil)
		if err != nil {
			return
		}
		var info windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
		info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
		if _, err := windows.SetInformationJobObject(
			job,
			windows.JobObjectExtendedLimitInformation,
			uintptr(unsafe.Pointer(&info)),
			uint32(unsafe.Sizeof(info)),
		); err != nil {
			_ = windows.CloseHandle(job)
			return
		}
		daemonJobHandle = job
	})
	return daemonJobHandle
}

func assignDaemonJob(pid int) {
	if pid <= 0 {
		return
	}
	job := ensureDaemonJob()
	if job == 0 {
		return
	}
	proc, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(pid))
	if err != nil {
		return
	}
	defer windows.CloseHandle(proc)
	_ = windows.AssignProcessToJobObject(job, proc)
}
