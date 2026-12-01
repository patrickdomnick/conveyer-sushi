//go:build tinygo.wasm

package main

import (
	"unsafe"

	"github.com/patrickdomnick/conveyer-sushi/sim"
)

var engine sim.Engine

func main() {
	engine.Reset()
}

//go:wasmexport sim_reset
func simReset() {
	engine.Reset()
}

//go:wasmexport sim_restart
func simRestart() {
	engine.RestartLevel()
}

//go:wasmexport sim_load_level
func simLoadLevel(idx uint32) {
	engine.LoadBuiltinLevel(int(idx))
}

//go:wasmexport sim_set_theme
func simSetTheme(idx uint32) {
	engine.SetTheme(int(idx))
}

//go:wasmexport sim_step
func simStep(dt float32) {
	engine.Step(dt)
}

//go:wasmexport sim_tap_world
func simTapWorld(wx, wz float32) uint32 {
	if engine.TapWorld(wx, wz) {
		return 1
	}
	return 0
}

//go:wasmexport sim_tap_node
func simTapNode(idx uint32) uint32 {
	if engine.TapNode(int(idx)) {
		return 1
	}
	return 0
}

//go:wasmexport sim_cycle_edge
func simCycleEdge(nodeA, nodeB uint32) uint32 {
	if engine.CycleEdgeByNodes(int(nodeA), int(nodeB)) {
		return 1
	}
	return 0
}

//go:wasmexport sim_begin_drag
func simBeginDrag(wx, wz float32) int32 {
	return int32(engine.BeginDrag(wx, wz))
}

//go:wasmexport sim_update_drag
func simUpdateDrag(wx, wz float32) int32 {
	return int32(engine.UpdateDrag(wx, wz))
}

//go:wasmexport sim_end_drag
func simEndDrag(wx, wz float32) uint32 {
	if engine.EndDrag(wx, wz) {
		return 1
	}
	return 0
}

//go:wasmexport sim_undo
func simUndo() uint32 {
	if engine.Undo() {
		return 1
	}
	return 0
}

//go:wasmexport sim_scene_ptr
func simScenePtr() uint32 {
	return uint32(uintptr(unsafe.Pointer(&engine.Scene[0])))
}

//go:wasmexport sim_scene_len
func simSceneLen() uint32 {
	return sim.SceneFloats
}

//go:wasmexport sim_state_ptr
func simStatePtr() uint32 {
	return uint32(uintptr(unsafe.Pointer(&engine.State[0])))
}

//go:wasmexport sim_state_len
func simStateLen() uint32 {
	return sim.StateFloats
}

//go:wasmexport sim_nodes_ptr
func simNodesPtr() uint32 {
	return uint32(uintptr(unsafe.Pointer(&engine.NodeTelemetry[0])))
}

//go:wasmexport sim_nodes_len
func simNodesLen() uint32 {
	return sim.NodeTelemetryFloats
}

//go:wasmexport sim_edges_ptr
func simEdgesPtr() uint32 {
	return uint32(uintptr(unsafe.Pointer(&engine.EdgeTelemetry[0])))
}

//go:wasmexport sim_edges_len
func simEdgesLen() uint32 {
	return sim.EdgeTelemetryFloats
}

//go:wasmexport sim_custom_level_ptr
func simCustomLevelPtr() uint32 {
	return uint32(uintptr(unsafe.Pointer(&engine.CustomLevelBuf[0])))
}

//go:wasmexport sim_custom_level_len
func simCustomLevelLen() uint32 {
	return sim.CustomLevelBufFloats
}

//go:wasmexport sim_load_custom_level
func simLoadCustomLevel(nodeCount int32) uint32 {
	if engine.LoadCustomLevel(int(nodeCount)) {
		return 1
	}
	return 0
}
