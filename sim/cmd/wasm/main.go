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

//go:wasmexport sim_load_campaign
func simLoadCampaign(idx uint32) {
	engine.LoadCampaignLevel(int(idx))
}

//go:wasmexport sim_load_classic
func simLoadClassic() {
	engine.LoadClassicReference()
}

//go:wasmexport sim_load_daily
func simLoadDaily(dateKey uint32) {
	engine.LoadDaily(dateKey)
}

//go:wasmexport sim_load_random
func simLoadRandom(seed uint32, diffTier uint32, themeIdx int32) {
	engine.LoadRandom(seed, int(diffTier), int(themeIdx))
}

//go:wasmexport sim_load_custom
func simLoadCustom(seed uint32, cols uint32, rows uint32, themeIdx int32, mechMask uint32) {
	engine.LoadCustomGenerated(seed, int(cols), int(rows), int(themeIdx), mechMask)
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
func simTapWorld(wx, wz float32, allowEmpty uint32) uint32 {
	if engine.TapWorld(wx, wz, allowEmpty != 0) {
		return 1
	}
	return 0
}

//go:wasmexport sim_right_click_world
func simRightClickWorld(wx, wz float32) uint32 {
	if engine.RightClickWorld(wx, wz) {
		return 1
	}
	return 0
}

//go:wasmexport sim_hover_world
func simHoverWorld(wx, wz float32) uint32 {
	return uint32(engine.HoverWorld(wx, wz))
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

//go:wasmexport sim_props_ptr
func simPropsPtr() uint32 {
	return uint32(uintptr(unsafe.Pointer(&engine.PropTelemetry[0])))
}

//go:wasmexport sim_props_len
func simPropsLen() uint32 {
	return sim.PropTelemetryFloats
}
