package bluetooth

import (
	"fmt"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	setupapi = windows.NewLazySystemDLL("setupapi.dll")

	procSetupDiGetClassDevs          = setupapi.NewProc("SetupDiGetClassDevsW")
	procSetupDiEnumDeviceInfo        = setupapi.NewProc("SetupDiEnumDeviceInfo")
	procSetupDiGetDeviceInstanceId   = setupapi.NewProc("SetupDiGetDeviceInstanceIdW")
	procSetupDiSetClassInstallParams = setupapi.NewProc("SetupDiSetClassInstallParamsW")
	procSetupDiCallClassInstaller    = setupapi.NewProc("SetupDiCallClassInstaller")
	procSetupDiDestroyDeviceInfoList = setupapi.NewProc("SetupDiDestroyDeviceInfoList")
)

const (
	DIGCF_PRESENT    = 0x00000002
	DIGCF_ALLCLASSES = 0x00000004

	DIF_PROPERTYCHANGE = 0x00000012
	DICS_ENABLE        = 0x00000001
	DICS_DISABLE       = 0x00000002
	DICS_FLAG_GLOBAL   = 0x00000001
)

type SP_DEVINFO_DATA struct {
	CbSize    uint32
	ClassGuid windows.GUID
	DevInst   uint32
	Reserved  uintptr
}

type SP_CLASSINSTALL_HEADER struct {
	CbSize          uint32
	InstallFunction uint32
}

type SP_PROPCHANGE_PARAMS struct {
	ClassInstallHeader SP_CLASSINSTALL_HEADER
	StateChange        uint32
	Scope              uint32
	HwProfile          uint32
}

// LogFunc receives diagnostic messages.
type LogFunc func(format string, args ...any)

func guidString(g windows.GUID) string {
	return fmt.Sprintf(
		"{%08X-%04X-%04X-%02X%02X-%02X%02X%02X%02X%02X%02X}",
		g.Data1, g.Data2, g.Data3,
		g.Data4[0], g.Data4[1], g.Data4[2], g.Data4[3],
		g.Data4[4], g.Data4[5], g.Data4[6], g.Data4[7],
	)
}

// ResetDeviceConnection tries to recover a Bluetooth device without removing
// its pairing: it toggles every installed Bluetooth service and restarts the
// matching PnP device nodes (HID, audio, ...). Every step goes to logf.
func ResetDeviceConnection(rawInfo *BLUETOOTH_DEVICE_INFO, addressStr string, logf LogFunc) error {
	if logf == nil {
		logf = func(string, ...any) {}
	}

	logf("reset %s: begin", addressStr)

	var firstErr error
	services := EnumerateDeviceServices(rawInfo)
	logf("reset %s: %d installed services", addressStr, len(services))

	for _, svc := range services {
		ret, _, _ := procBluetoothSetServiceState.Call(
			0,
			uintptr(unsafe.Pointer(rawInfo)),
			uintptr(unsafe.Pointer(&svc)),
			uintptr(BLUETOOTH_SERVICE_DISABLE),
		)
		logf("reset %s: disable %s -> 0x%x", addressStr, guidString(svc), ret)
	}

	time.Sleep(700 * time.Millisecond)

	for _, svc := range services {
		ret, _, _ := procBluetoothSetServiceState.Call(
			0,
			uintptr(unsafe.Pointer(rawInfo)),
			uintptr(unsafe.Pointer(&svc)),
			uintptr(BLUETOOTH_SERVICE_ENABLE),
		)
		logf("reset %s: enable %s -> 0x%x", addressStr, guidString(svc), ret)
		if ret != 0 && firstErr == nil {
			firstErr = fmt.Errorf("service enable failed: 0x%x", ret)
		}
	}

	if err := resetDeviceNodes(addressStr, logf); err != nil && firstErr == nil {
		firstErr = err
	}

	logf("reset %s: done (err=%v)", addressStr, firstErr)
	return firstErr
}

// resetDeviceNodes disables and re-enables every PnP node whose instance ID
// contains the Bluetooth address. Requires sufficient privileges; failures
// are logged and reported but don't stop the reset.
func resetDeviceNodes(addressStr string, logf LogFunc) error {
	hDevInfo, _, callErr := procSetupDiGetClassDevs.Call(
		0,
		0,
		0,
		DIGCF_PRESENT|DIGCF_ALLCLASSES,
	)
	if hDevInfo == ^uintptr(0) {
		return fmt.Errorf("SetupDiGetClassDevs failed: %v", callErr)
	}
	defer procSetupDiDestroyDeviceInfoList.Call(hDevInfo)

	addr := strings.ToUpper(addressStr)

	var nodes []SP_DEVINFO_DATA
	var ids []string

	var data SP_DEVINFO_DATA
	data.CbSize = uint32(unsafe.Sizeof(data))

	for i := 0; ; i++ {
		ret, _, _ := procSetupDiEnumDeviceInfo.Call(hDevInfo, uintptr(i), uintptr(unsafe.Pointer(&data)))
		if ret == 0 {
			break
		}

		var buf [1024]uint16
		var required uint32
		ret, _, _ = procSetupDiGetDeviceInstanceId.Call(
			hDevInfo,
			uintptr(unsafe.Pointer(&data)),
			uintptr(unsafe.Pointer(&buf[0])),
			uintptr(len(buf)),
			uintptr(unsafe.Pointer(&required)),
		)
		if ret == 0 {
			continue
		}

		instanceID := syscall.UTF16ToString(buf[:])
		if !strings.Contains(strings.ToUpper(instanceID), addr) {
			continue
		}
		nodes = append(nodes, data)
		ids = append(ids, instanceID)
	}

	logf("reset %s: %d matching device nodes", addressStr, len(nodes))

	var firstErr error
	for i := range nodes {
		if err := changeDeviceState(hDevInfo, &nodes[i], false); err != nil {
			logf("reset %s: disable %s failed: %v", addressStr, ids[i], err)
			if firstErr == nil {
				firstErr = err
			}
		} else {
			logf("reset %s: disabled %s", addressStr, ids[i])
		}
	}

	time.Sleep(500 * time.Millisecond)

	// Re-enable in reverse order so parent nodes come back first.
	for i := len(nodes) - 1; i >= 0; i-- {
		if err := changeDeviceState(hDevInfo, &nodes[i], true); err != nil {
			logf("reset %s: enable %s failed: %v", addressStr, ids[i], err)
			if firstErr == nil {
				firstErr = err
			}
		} else {
			logf("reset %s: enabled %s", addressStr, ids[i])
		}
	}

	return firstErr
}

func changeDeviceState(set uintptr, data *SP_DEVINFO_DATA, enable bool) error {
	var params SP_PROPCHANGE_PARAMS
	params.ClassInstallHeader.CbSize = uint32(unsafe.Sizeof(SP_CLASSINSTALL_HEADER{}))
	params.ClassInstallHeader.InstallFunction = DIF_PROPERTYCHANGE
	if enable {
		params.StateChange = DICS_ENABLE
	} else {
		params.StateChange = DICS_DISABLE
	}
	params.Scope = DICS_FLAG_GLOBAL
	params.HwProfile = 0

	ret, _, err := procSetupDiSetClassInstallParams.Call(
		set,
		uintptr(unsafe.Pointer(data)),
		uintptr(unsafe.Pointer(&params)),
		unsafe.Sizeof(params),
	)
	if ret == 0 {
		return fmt.Errorf("SetupDiSetClassInstallParams: %v", err)
	}

	ret, _, err = procSetupDiCallClassInstaller.Call(
		DIF_PROPERTYCHANGE,
		set,
		uintptr(unsafe.Pointer(data)),
	)
	if ret == 0 {
		return fmt.Errorf("SetupDiCallClassInstaller: %v", err)
	}
	return nil
}
