package main

import (
	"errors"
	"fmt"
	"strings"
	"syscall"
	"unsafe"
)

const (
	present          = 0x02
	serviceProperty  = 0x04
	deviceStarted    = 0x08
	deviceHasProblem = 0x400
	registryString   = 1
	maxDeviceID      = 200
	noMoreItems      = syscall.Errno(259)
	invalidData      = syscall.Errno(13)
)

var (
	setupAPI  = syscall.NewLazyDLL("setupapi.dll")
	cfgMgr    = syscall.NewLazyDLL("cfgmgr32.dll")
	getClass  = setupAPI.NewProc("SetupDiGetClassDevsW")
	enumDev   = setupAPI.NewProc("SetupDiEnumDeviceInfo")
	getID     = setupAPI.NewProc("SetupDiGetDeviceInstanceIdW")
	getProp   = setupAPI.NewProc("SetupDiGetDeviceRegistryPropertyW")
	destroy   = setupAPI.NewProc("SetupDiDestroyDeviceInfoList")
	getStatus = cfgMgr.NewProc("CM_Get_DevNode_Status")

	// GUID_DEVCLASS_DISPLAY
	displayClass = syscall.GUID{Data1: 0x4d36e968, Data2: 0xe325, Data3: 0x11ce, Data4: [8]byte{0xbf, 0xc1, 0x08, 0x00, 0x2b, 0xe1, 0x03, 0x18}}
)

type deviceInfo struct {
	Size     uint32
	Class    syscall.GUID
	DevInst  uint32
	Reserved uintptr
}

type adapter struct {
	InstanceID  string `json:"instanceId"`
	Service     string `json:"service"`
	Started     bool   `json:"started"`
	ProblemCode uint32 `json:"problemCode"`
	Ready       bool   `json:"ready"`
}

func probeAdapters(selector string) ([]adapter, error) {
	gpus := make([]adapter, 0)
	handle, _, err := getClass.Call(uintptr(unsafe.Pointer(&displayClass)), 0, 0, present)
	if handle == ^uintptr(0) {
		return gpus, fmt.Errorf("enumerate present display adapters: %w", err)
	}
	defer destroy.Call(handle)

	var probeError error
	for index := uintptr(0); ; index++ {
		info := deviceInfo{Size: uint32(unsafe.Sizeof(deviceInfo{}))}
		ok, _, err := enumDev.Call(handle, index, uintptr(unsafe.Pointer(&info)))
		if ok == 0 {
			if err != noMoreItems {
				probeError = errors.Join(probeError, fmt.Errorf("read display adapter %d: %w", index, err))
			}
			return gpus, probeError
		}
		idBuffer := [maxDeviceID]uint16{}
		ok, _, err = getID.Call(handle, uintptr(unsafe.Pointer(&info)), uintptr(unsafe.Pointer(&idBuffer[0])), maxDeviceID, 0)
		if ok == 0 {
			probeError = errors.Join(probeError, fmt.Errorf("read display adapter instance ID: %w", err))
			continue
		}
		id := syscall.UTF16ToString(idBuffer[:])
		if !matchesGPU(id, selector) {
			continue
		}
		gpu, err := readAdapter(handle, &info, id)
		gpus = append(gpus, gpu)
		probeError = errors.Join(probeError, err)
	}
}

func matchesGPU(id, selector string) bool {
	id = strings.ToUpper(id)
	if selector != "" {
		return id == selector || strings.HasPrefix(id, selector+"&") || strings.HasPrefix(id, selector+"\\")
	}
	for _, vendor := range []string{"10DE", "1002", "8086"} {
		if strings.HasPrefix(id, "PCI\\VEN_"+vendor+"&") {
			return true
		}
	}
	return false
}

func readAdapter(handle uintptr, info *deviceInfo, id string) (adapter, error) {
	gpu := adapter{InstanceID: id}
	var status uint32
	code, _, _ := getStatus.Call(uintptr(unsafe.Pointer(&status)), uintptr(unsafe.Pointer(&gpu.ProblemCode)), uintptr(info.DevInst), 0)
	if code != 0 {
		return gpu, fmt.Errorf("read status for %s: CONFIGRET %#x", id, code)
	}
	gpu.Started = status&deviceStarted != 0
	if status&deviceHasProblem != 0 {
		return gpu, nil
	}
	gpu.ProblemCode = 0
	if !gpu.Started {
		return gpu, nil
	}

	var valueType uint32
	service := [256]uint16{}
	ok, _, err := getProp.Call(handle, uintptr(unsafe.Pointer(info)), serviceProperty,
		uintptr(unsafe.Pointer(&valueType)), uintptr(unsafe.Pointer(&service[0])), unsafe.Sizeof(service), 0)
	if ok == 0 {
		if err == invalidData {
			return gpu, nil
		}
		return gpu, fmt.Errorf("read display driver service for %s: %w", id, err)
	}
	if valueType == registryString {
		gpu.Service = syscall.UTF16ToString(service[:])
		gpu.Ready = gpu.Service != "" && !strings.EqualFold(gpu.Service, "BasicDisplay")
	}
	return gpu, nil
}
