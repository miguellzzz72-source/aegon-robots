package dmc4000

import (
	"go.aegonrobots.com/utils/usb"
)

func init() {
	usbFilter = usb.NewSearchFilter("IOUserSerial", "usbserial-")
}
