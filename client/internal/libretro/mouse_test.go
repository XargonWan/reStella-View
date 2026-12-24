package libretro

import "testing"

func TestMouseDeliversQueuedMovesInSmallSteps(t *testing.T) {
	c := &Core{}
	c.MoveMouse(10, -3)
	var xs, ys []int16
	for c.MousePending() {
		c.mu.Lock()
		xs = append(xs, int16(uint16(c.mouseState(0))))
		ys = append(ys, int16(uint16(c.mouseState(1))))
		c.mu.Unlock()
	}
	if len(xs) != 3 || xs[0] != 4 || xs[1] != 4 || xs[2] != 2 || ys[0] != -3 || ys[1] != 0 {
		t.Fatalf("x %v y %v", xs, ys)
	}
	c.SetMouseButton(MouseLeft, true)
	if c.mouseState(MouseLeft) != 1 || c.mouseState(MouseRight) != 0 {
		t.Fatal("left button not reported")
	}
}

func TestInputCallbackRoutesTheMouseDevice(t *testing.T) {
	c := &Core{}
	current = c
	defer func() { current = nil }()
	c.MoveMouse(-2, 0)
	c.SetMouseButton(MouseRight, true)
	if v := int16(uint16(inputCallback(0, DeviceMouse, 0, 0))); v != -2 {
		t.Fatalf("mouse x %d", v)
	}
	if inputCallback(0, DeviceMouse, 0, MouseRight) != 1 || inputCallback(0, DeviceJoypad, 0, BtnB) != 0 {
		t.Fatal("device routing")
	}
}

func TestMouseInPortTwoLeavesTheJoypadInPortOne(t *testing.T) {
	c := &Core{mousePort: 1}
	current = c
	defer func() { current = nil }()
	c.SetButton(BtnA, true)
	c.MoveMouse(3, 0)
	if inputCallback(0, DeviceMouse, 0, 0) != 0 || inputCallback(1, DeviceMouse, 0, 0) != 3 || inputCallback(0, DeviceJoypad, 0, BtnA) != 1 {
		t.Fatal("port routing")
	}
}
