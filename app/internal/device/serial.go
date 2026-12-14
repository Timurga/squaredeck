package device

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"go.bug.st/serial"
	"go.bug.st/serial/enumerator"
)

// BaudRate only matters for boards with a USB-UART bridge such as the CH340;
// native USB ignores it. The firmware must use the same rate.
const BaudRate = 921600

// USB vendor ids of the chips found on ESP32-S3 boards. A port with one of
// these is offered first, but any port can be chosen.
var likelyVendors = map[string]string{
	"303A": "Espressif USB",
	"1A86": "CH340",
}

// Port is a serial port the screen might be on.
type Port struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Likely      bool   `json:"likely"`
}

// ListPorts returns the serial ports, likely screens first.
func ListPorts() ([]Port, error) {
	list, err := enumerator.GetDetailedPortsList()
	if err != nil {
		return nil, fmt.Errorf("listing serial ports: %w", err)
	}
	ports := make([]Port, 0, len(list))
	for _, p := range list {
		ports = append(ports, describe(p))
	}
	slices.SortFunc(ports, func(a, b Port) int {
		if a.Likely != b.Likely {
			if a.Likely {
				return -1
			}
			return 1
		}
		return cmp.Compare(a.Name, b.Name)
	})
	return ports, nil
}

func describe(p *enumerator.PortDetails) Port {
	port := Port{Name: p.Name}
	if !p.IsUSB {
		return port
	}
	vid := strings.ToUpper(p.VID)
	chip, likely := likelyVendors[vid]
	port.Likely = likely
	switch {
	case p.Product != "":
		port.Description = p.Product
	case likely:
		port.Description = chip
	default:
		port.Description = fmt.Sprintf("USB %s:%s", vid, strings.ToUpper(p.PID))
	}
	return port
}

// Open opens the screen's serial port.
//
// RTS stays off: on ESP32 boards RTS drives the chip's reset line, so raising
// it would restart the screen. DTR is on, which USB CDC stacks such as TinyUSB
// read as "a program is listening".
func Open(name string) (serial.Port, error) {
	p, err := serial.Open(name, &serial.Mode{
		BaudRate:          BaudRate,
		InitialStatusBits: &serial.ModemOutputBits{DTR: true, RTS: false},
	})
	if err != nil {
		return nil, fmt.Errorf("opening %s: %w", name, err)
	}
	return p, nil
}
